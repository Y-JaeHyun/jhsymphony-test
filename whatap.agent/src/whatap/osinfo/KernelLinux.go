package osinfo

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// ParseKernelStat reads /proc/stat and populates KernelStat.
// ProcsRunning / ProcsBlocked are instantaneous values.
// RawForks, RawInterrupts, RawCtxSwitch are cumulative counters.
func ParseKernelStat(stat *KernelStat) error {
	f, err := os.Open("/proc/stat")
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
		switch fields[0] {
		case "processes":
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			stat.RawForks = v
		case "intr":
			// first value after "intr" is total interrupt count
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			stat.RawInterrupts = v
		case "ctxt":
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			stat.RawCtxSwitch = v
		case "procs_running":
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			stat.ProcsRunning = v
		case "procs_blocked":
			v, _ := strconv.ParseUint(fields[1], 10, 64)
			stat.ProcsBlocked = v
		}
	}
	return scanner.Err()
}

// ComputeKernelRates calculates per-second rates for cumulative kernel counters.
// runq / blockq are kept as instantaneous values (not rate-converted).
func ComputeKernelRates(prev, curr *KernelStat, elapsedSecs float64) {
	if elapsedSecs <= 0 {
		return
	}

	delta := func(a, b uint64) float32 {
		if b >= a {
			return float32(float64(b-a) / elapsedSecs)
		}
		return 0
	}

	curr.Fork = delta(prev.RawForks, curr.RawForks)
	curr.Interrupt = delta(prev.RawInterrupts, curr.RawInterrupts)
	curr.CtxSwitch = delta(prev.RawCtxSwitch, curr.RawCtxSwitch)

	// instantaneous values — no rate conversion
	curr.RunQ = curr.ProcsRunning
	curr.BlockQ = curr.ProcsBlocked
}
