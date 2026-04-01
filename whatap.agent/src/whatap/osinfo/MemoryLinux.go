package osinfo

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// ParseMemInfo reads /proc/meminfo and populates the provided LinuxMemoryStat.
func ParseMemInfo(stat *LinuxMemoryStat) error {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		val, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		// /proc/meminfo values are in kB; convert to bytes
		valBytes := val * 1024

		switch key {
		case "MemTotal":
			stat.Total = valBytes
		case "MemFree":
			stat.Free = valBytes
		case "MemAvailable":
			stat.Available = valBytes
		case "Buffers":
			stat.Buffers = valBytes
		case "Cached":
			stat.Cached = valBytes
		case "SwapTotal":
			stat.SwapTotal = valBytes
		case "SwapFree":
			stat.SwapFree = valBytes
		case "Shmem":
			stat.Shared = valBytes // shared memory in bytes
		}
	}
	return scanner.Err()
}

// ParseVMStat reads /proc/vmstat and updates raw cumulative counters in stat.
// The caller is responsible for computing per-second rates using previous values.
func ParseVMStat(stat *LinuxMemoryStat) error {
	f, err := os.Open("/proc/vmstat")
	if err != nil {
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		val, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "pgfault":
			stat.RawPgFault = val
		case "pgmajfault":
			stat.RawPgMajFault = val
		case "pgscan_kswapd", "pgscan_direct":
			stat.RawScanned += val
		case "pgfree":
			stat.RawFreed = val
		case "pgscan_steal", "pgsteal_kswapd", "pgsteal_direct":
			stat.RawSteal += val
		}
	}
	return scanner.Err()
}

// ComputeMemRates calculates per-second rates given previous and current stats
// and the elapsed time in seconds. Results are stored in the current stat.
func ComputeMemRates(prev, curr *LinuxMemoryStat, elapsedSecs float64) {
	if elapsedSecs <= 0 {
		return
	}

	delta := func(a, b uint64) float32 {
		if b >= a {
			return float32(float64(b-a) / elapsedSecs)
		}
		return 0
	}

	curr.PageFaultsPs = delta(prev.RawPgFault, curr.RawPgFault)
	curr.PageMajFaults = delta(prev.RawPgMajFault, curr.RawPgMajFault)
	curr.Scanned = delta(prev.RawScanned, curr.RawScanned)
	curr.Freed = delta(prev.RawFreed, curr.RawFreed)
	curr.Steal = delta(prev.RawSteal, curr.RawSteal)
}
