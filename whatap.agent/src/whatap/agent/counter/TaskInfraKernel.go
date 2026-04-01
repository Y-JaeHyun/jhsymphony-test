package counter

import (
	"time"

	"whatap/osinfo"
)

// TaskInfraKernel collects kernel metrics for the infra_kernal category.
// All items are reported as per-second rates where applicable:
//   - fork, interrupt, ctxswitch: per-second rates (delta / elapsed)
//   - runq, blockq: instantaneous values (not rate-convertible)
type TaskInfraKernel struct {
	prev     *osinfo.KernelStat
	prevTime time.Time
}

// NewTaskInfraKernel creates a new TaskInfraKernel.
func NewTaskInfraKernel() *TaskInfraKernel {
	return &TaskInfraKernel{}
}

// Collect gathers kernel stats and returns a Pack for "infra_kernal" category.
func (t *TaskInfraKernel) Collect() (map[string]interface{}, error) {
	curr := &osinfo.KernelStat{}
	now := time.Now()

	if err := osinfo.ParseKernelStat(curr); err != nil {
		return nil, err
	}

	if t.prev != nil {
		elapsed := now.Sub(t.prevTime).Seconds()
		osinfo.ComputeKernelRates(t.prev, curr, elapsed)
	}

	t.prev = curr
	t.prevTime = now

	pack := map[string]interface{}{
		// per-second rates
		"fork":      curr.Fork,
		"interrupt": curr.Interrupt,
		"ctxswitch": curr.CtxSwitch,
		// instantaneous counts (not rate-converted; procs_running/blocked are snapshots)
		"runq":   int64(curr.RunQ),
		"blockq": int64(curr.BlockQ),
	}

	return pack, nil
}
