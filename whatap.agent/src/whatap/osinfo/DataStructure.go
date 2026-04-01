package osinfo

// LinuxMemoryStat holds memory statistics parsed from /proc/meminfo and /proc/vmstat.
type LinuxMemoryStat struct {
	Total        uint64
	Free         uint64
	Available    uint64
	Buffers      uint64
	Cached       uint64
	SwapTotal    uint64
	SwapFree     uint64
	Shared       uint64 // Shmem from /proc/meminfo (bytes)
	PageFaultsPs float32
	PageMajFaults float32 // pgmajfault per second from /proc/vmstat

	// raw counters for rate calculation
	RawPgFault    uint64
	RawPgMajFault uint64

	// swap/scan raw counters
	RawScanned uint64
	RawFreed   uint64
	RawSteal   uint64

	// per-second rates (previously scanRate/freeRate/stealRate)
	Scanned float32
	Freed   float32
	Steal   float32
}

// KernelStat holds kernel statistics from /proc/stat.
type KernelStat struct {
	ProcsRunning uint64
	ProcsBlocked uint64

	// raw cumulative counters
	RawForks      uint64
	RawInterrupts uint64
	RawCtxSwitch  uint64

	// per-second rates
	Fork       float32
	Interrupt  float32
	CtxSwitch  float32
	RunQ       uint64
	BlockQ     uint64
}

// NetstatEntry holds a TCP connection-state count.
type NetstatEntry struct {
	State string
	Count int64
}

// NetstatStat holds all netstat statistics.
type NetstatStat struct {
	Established  int64
	SynSent      int64
	SynRecv      int64
	FinWait1     int64
	FinWait2     int64
	TimeWait     int64
	Close        int64
	CloseWait    int64
	LastAck      int64
	Listen       int64
	Closing      int64
	FileDescriptors int64
}

// ProcessPerfInfo holds per-process performance data.
type ProcessPerfInfo struct {
	Pid         int32
	Name        string
	CpuTime     float32 // total CPU % (user+sys) — kept for compatibility
	CpuUser     float32 // user-mode CPU %
	CpuSys      float32 // kernel-mode CPU %
	Rss         int64
	PRss        float32 // rss as % of total memory
	MinorFaultsPs float32 // minor page faults per second
	MajorFaultsPs float32 // major page faults per second
	FdCount     int64   // open file descriptor count

	// raw cumulative counters for rate calculation
	RawUtime  uint64
	RawStime  uint64
	RawMinFlt uint64
	RawMajFlt uint64
}

// DiskPerf holds disk I/O performance data.
type DiskPerf struct {
	Device      string
	ReadBytes   float32
	WriteBytes  float32
	ReadOps     float32
	WriteOps    float32
	QueueLength float32 // average I/O queue length per second
}

// DiskStat holds disk filesystem statistics.
type DiskStat struct {
	Mountpoint string
	Device     string
	Total      uint64
	Used       uint64
	Free       uint64
	Perf       DiskPerf
}
