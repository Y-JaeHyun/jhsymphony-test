package infra

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"time"

	"whatap/osinfo"
)

// processCache holds raw cumulative counters between collections.
type processCache struct {
	rawUtime  uint64
	rawStime  uint64
	rawMinFlt uint64
	rawMajFlt uint64
	collectedAt time.Time
}

var cache = map[int32]*processCache{}

// CollectProcesses reads /proc and returns a list of ProcessPerfInfo for all
// readable processes. totalMemBytes is the system total memory (bytes) used to
// compute pRss.
func CollectProcesses(totalMemBytes uint64) ([]*osinfo.ProcessPerfInfo, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("readdir /proc: %w", err)
	}

	now := time.Now()
	result := make([]*osinfo.ProcessPerfInfo, 0, len(entries))

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		pid64, err := strconv.ParseInt(e.Name(), 10, 32)
		if err != nil {
			continue // not a PID directory
		}
		pid := int32(pid64)

		info, err := collectOne(pid, now, totalMemBytes)
		if err != nil {
			continue // process may have exited; skip silently
		}
		result = append(result, info)
	}
	return result, nil
}

// collectOne gathers metrics for a single PID.
func collectOne(pid int32, now time.Time, totalMemBytes uint64) (*osinfo.ProcessPerfInfo, error) {
	stat, err := readProcStat(pid)
	if err != nil {
		return nil, err
	}

	info := &osinfo.ProcessPerfInfo{
		Pid:       pid,
		Name:      stat.comm,
		Rss:       int64(stat.rss) * int64(os.Getpagesize()),
		RawUtime:  stat.utime,
		RawStime:  stat.stime,
		RawMinFlt: stat.minflt,
		RawMajFlt: stat.majflt,
	}

	// pRss = rss bytes / total memory * 100
	if totalMemBytes > 0 {
		info.PRss = float32(float64(info.Rss) / float64(totalMemBytes) * 100.0)
	}

	// Per-second rates require a previous sample.
	if prev, ok := cache[pid]; ok {
		elapsed := now.Sub(prev.collectedAt).Seconds()
		if elapsed > 0 {
			// CPU user/sys: delta ticks / elapsed / clockTicks * 100
			const clkTck = 100.0 // USER_HZ; portable assumption
			info.CpuUser = float32(float64(diffUint64(prev.rawUtime, stat.utime)) / elapsed / clkTck * 100.0)
			info.CpuSys = float32(float64(diffUint64(prev.rawStime, stat.stime)) / elapsed / clkTck * 100.0)
			info.CpuTime = info.CpuUser + info.CpuSys

			info.MinorFaultsPs = float32(float64(diffUint64(prev.rawMinFlt, stat.minflt)) / elapsed)
			info.MajorFaultsPs = float32(float64(diffUint64(prev.rawMajFlt, stat.majflt)) / elapsed)
		}
	}

	cache[pid] = &processCache{
		rawUtime:    stat.utime,
		rawStime:    stat.stime,
		rawMinFlt:   stat.minflt,
		rawMajFlt:   stat.majflt,
		collectedAt: now,
	}

	// Count open file descriptors via /proc/[pid]/fd readdir.
	info.FdCount = countFDs(pid)

	return info, nil
}

// procStatFields holds fields parsed from /proc/[pid]/stat.
type procStatFields struct {
	comm   string
	utime  uint64
	stime  uint64
	minflt uint64
	majflt uint64
	rss    uint64 // in pages
}

// readProcStat parses /proc/[pid]/stat.
func readProcStat(pid int32) (*procStatFields, error) {
	path := fmt.Sprintf("/proc/%d/stat", pid)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	line := strings.TrimSpace(string(data))

	// The comm field is enclosed in parentheses and may contain spaces/parens.
	// Format: pid (comm) state ...
	lp := strings.Index(line, "(")
	rp := strings.LastIndex(line, ")")
	if lp < 0 || rp < 0 || rp <= lp {
		return nil, fmt.Errorf("malformed stat: %s", path)
	}
	comm := line[lp+1 : rp]

	// Fields after ')' are space-separated; 0-indexed from the third field (state).
	rest := strings.Fields(line[rp+2:])
	// rest indices (0-based from 'state'):
	//   0 = state, 1 = ppid, 2 = pgrp, 3 = session, 4 = tty_nr, 5 = tpgid,
	//   6 = flags, 7 = minflt, 8 = cminflt, 9 = majflt, 10 = cmajflt,
	//   11 = utime, 12 = stime, ..., 21 = rss
	if len(rest) < 22 {
		return nil, fmt.Errorf("too few fields in %s", path)
	}

	parseU := func(s string) uint64 {
		v, _ := strconv.ParseUint(s, 10, 64)
		return v
	}

	return &procStatFields{
		comm:   comm,
		minflt: parseU(rest[7]),
		majflt: parseU(rest[9]),
		utime:  parseU(rest[11]),
		stime:  parseU(rest[12]),
		rss:    parseU(rest[21]),
	}, nil
}

// countFDs returns the number of open file descriptors for pid by reading
// /proc/[pid]/fd directory. Returns 0 if the directory is not readable.
func countFDs(pid int32) int64 {
	path := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	// Filter to only actual entries (not . or ..)
	count := int64(0)
	for _, e := range entries {
		if e.Type()&fs.ModeSymlink != 0 || !e.IsDir() {
			count++
		}
	}
	return count
}

// readProcStatusFDSize reads /proc/[pid]/status and returns the FDSize value.
// This is an alternative to countFDs; kept for reference.
func readProcStatusFDSize(pid int32) (int64, error) {
	path := fmt.Sprintf("/proc/%d/status", pid)
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "FDSize:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				v, _ := strconv.ParseInt(fields[1], 10, 64)
				return v, nil
			}
		}
	}
	return 0, fmt.Errorf("FDSize not found in %s", path)
}

// diffUint64 returns b - a, or 0 if b < a (counter wrap).
func diffUint64(a, b uint64) uint64 {
	if b >= a {
		return b - a
	}
	return 0
}
