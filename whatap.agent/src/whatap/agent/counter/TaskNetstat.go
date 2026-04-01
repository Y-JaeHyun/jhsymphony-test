package counter

import (
	"whatap/osinfo"
)

// TaskNetstat collects TCP connection-state counts and file descriptor counts.
// It emits two categories:
//   - "server_netstat"  — always (legacy compatibility)
//   - "infra_netstat"   — when CategoryV2Enabled is true
type TaskNetstat struct {
	CategoryV2Enabled bool
}

// NewTaskNetstat creates a new TaskNetstat.
func NewTaskNetstat(categoryV2Enabled bool) *TaskNetstat {
	return &TaskNetstat{CategoryV2Enabled: categoryV2Enabled}
}

// buildPack converts a NetstatStat into a field map using the canonical field names.
func buildNetstatPack(s *osinfo.NetstatStat) map[string]interface{} {
	return map[string]interface{}{
		"netstat_Established":   s.Established,
		"netstat_SynSent":       s.SynSent,
		"netstat_SynRecv":       s.SynRecv,
		"netstat_FinWait1":      s.FinWait1,
		"netstat_FinWait2":      s.FinWait2,
		"netstat_Time_Wait":     s.TimeWait,
		"netstat_Close":         s.Close,
		"netstat_CloseWait":     s.CloseWait,
		"netstat_LastAck":       s.LastAck,
		"netstat_Listen":        s.Listen,
		"netstat_Closing":       s.Closing,
		"Server_Filedescriptors": s.FileDescriptors,
	}
}

// CollectResult holds collected packs indexed by category name.
type CollectResult struct {
	Category string
	Fields   map[string]interface{}
}

// Collect returns packs for the applicable categories.
func (t *TaskNetstat) Collect() ([]CollectResult, error) {
	stat := &osinfo.NetstatStat{}
	if err := osinfo.ParseNetstat(stat); err != nil {
		return nil, err
	}

	fields := buildNetstatPack(stat)

	results := []CollectResult{
		{Category: "server_netstat", Fields: fields},
	}

	if t.CategoryV2Enabled {
		results = append(results, CollectResult{
			Category: "infra_netstat",
			Fields:   fields,
		})
	}

	return results, nil
}
