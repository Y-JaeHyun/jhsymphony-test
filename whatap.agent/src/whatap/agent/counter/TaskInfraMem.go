package counter

import (
	"time"

	"whatap/osinfo"
)

// TaskInfraMem collects memory metrics for the infra_mem category.
type TaskInfraMem struct {
	prev      *osinfo.LinuxMemoryStat
	prevTime  time.Time
}

// NewTaskInfraMem creates a new TaskInfraMem.
func NewTaskInfraMem() *TaskInfraMem {
	return &TaskInfraMem{}
}

// Collect gathers current memory stats, computes rates, and returns a Pack
// ready to be sent under the "infra_mem" category.
func (t *TaskInfraMem) Collect() (map[string]interface{}, error) {
	curr := &osinfo.LinuxMemoryStat{}
	now := time.Now()

	if err := osinfo.ParseMemInfo(curr); err != nil {
		return nil, err
	}
	if err := osinfo.ParseVMStat(curr); err != nil {
		return nil, err
	}

	if t.prev != nil {
		elapsed := now.Sub(t.prevTime).Seconds()
		osinfo.ComputeMemRates(t.prev, curr, elapsed)
	}

	t.prev = curr
	t.prevTime = now

	pack := map[string]interface{}{
		"total":         int64(curr.Total),
		"free":          int64(curr.Free),
		"available":     int64(curr.Available),
		"buffers":       int64(curr.Buffers),
		"cached":        int64(curr.Cached),
		"swapTotal":     int64(curr.SwapTotal),
		"swapFree":      int64(curr.SwapFree),
		"shared":        int64(curr.Shared),        // NEW: Shmem in bytes
		"pageFaults":    curr.PageFaultsPs,
		"pageMajFaults": curr.PageMajFaults,        // NEW: major page faults/sec
		"scanned":       curr.Scanned,              // renamed from scanRate
		"freed":         curr.Freed,                // renamed from freeRate
		"steal":         curr.Steal,                // renamed from stealRate
	}

	return pack, nil
}
