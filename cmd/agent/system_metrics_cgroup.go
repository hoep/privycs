package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// =============================================================================
// CGROUP V2 — CONTAINER-SCOPED SYSTEM METRICS
// =============================================================================
//
// Why this exists:
//
// gopsutil's `cpu.Percent`/`load.Avg` read `/proc/stat` and `/proc/loadavg`.
// Inside an LXC, those files reflect the HOST's CPU, not the container's.
// Two LXCs on the same Proxmox node will report identical, host-wide values
// — wrong for per-agent monitoring.
//
// cgroup v2 exposes container-scoped counters at /sys/fs/cgroup. We prefer
// those when available, falling back to gopsutil on bare metal / non-cgroup
// hosts (where the two views coincide anyway).
//
// Functions in this file are pure file reads — no allocations beyond strings
// and no side effects.

// CgroupCPUStat holds a single reading of cgroup v2 cpu.stat.
type CgroupCPUStat struct {
	UsageMicros uint64 // sum of user+system CPU time across all cores in the cgroup
	ReadAt      time.Time
}

// readCgroupCPUStat reads /sys/fs/cgroup/cpu.stat (cgroup v2).
// Returns ok=false if the file is missing or unreadable (cgroup v1 / non-Linux).
func readCgroupCPUStat() (CgroupCPUStat, bool) {
	data, err := os.ReadFile("/sys/fs/cgroup/cpu.stat")
	if err != nil {
		return CgroupCPUStat{}, false
	}
	now := time.Now()
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	var usage uint64
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "usage_usec ") {
			parts := strings.Fields(line)
			if len(parts) == 2 {
				if v, err := strconv.ParseUint(parts[1], 10, 64); err == nil {
					usage = v
				}
			}
		}
	}
	if usage == 0 {
		return CgroupCPUStat{}, false
	}
	return CgroupCPUStat{UsageMicros: usage, ReadAt: now}, true
}

// CPU delta state — accessed only from the metrics ticker goroutine, but
// guarded by a mutex for safety since gopsutil internals may share threads.
var (
	cpuDeltaMu   sync.Mutex
	cpuDeltaPrev CgroupCPUStat
)

// CgroupCPUPercentDelta returns the CPU usage of this container since the
// last call, normalized to a percentage of the effective core count.
//   - First call after process start: returns (0, false, true) — no prior reading
//   - Subsequent calls: returns (percentage, true, true)
//   - cgroup not available: returns (0, false, false) — caller should fall back
//
// The third return value indicates whether cgroup is supported at all.
func CgroupCPUPercentDelta(effectiveCores int) (percent float64, haveDelta bool, cgroupOK bool) {
	current, ok := readCgroupCPUStat()
	if !ok {
		return 0, false, false
	}

	cpuDeltaMu.Lock()
	prev := cpuDeltaPrev
	cpuDeltaPrev = current
	cpuDeltaMu.Unlock()

	if prev.ReadAt.IsZero() {
		// First reading — no delta available yet
		return 0, false, true
	}

	deltaCPUMicros := float64(current.UsageMicros - prev.UsageMicros)
	deltaWallMicros := float64(current.ReadAt.Sub(prev.ReadAt).Microseconds())
	if deltaWallMicros <= 0 || effectiveCores < 1 {
		return 0, false, true
	}

	// (CPU time used / wall time elapsed) gives total core-equivalents used.
	// Divide by core count to express as a percentage of the available CPU
	// budget. Cap at 100% — minor over-readings happen when the cgroup
	// counter ticks during the sample window.
	pct := (deltaCPUMicros / deltaWallMicros) / float64(effectiveCores) * 100.0
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return pct, true, true
}

// CgroupCPUPressure reads /sys/fs/cgroup/cpu.pressure (PSI) and returns the
// "some" 10-second average — the fraction of time at least one task in the
// cgroup was stalled waiting for CPU. Range 0–100.
//
// This is the container-scoped equivalent of /proc/loadavg. A value above
// ~50% indicates CPU contention.
//
// Returns ok=false on non-PSI-enabled kernels.
func CgroupCPUPressure() (avg10 float64, ok bool) {
	data, err := os.ReadFile("/sys/fs/cgroup/cpu.pressure")
	if err != nil {
		return 0, false
	}
	// Format:
	// some avg10=0.00 avg60=0.00 avg300=0.00 total=NNNN
	// full avg10=0.00 avg60=0.00 avg300=0.00 total=NNNN
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "some ") {
			continue
		}
		for _, kv := range strings.Fields(line) {
			if strings.HasPrefix(kv, "avg10=") {
				if v, err := strconv.ParseFloat(strings.TrimPrefix(kv, "avg10="), 64); err == nil {
					return v, true
				}
			}
		}
	}
	return 0, false
}

// CgroupMemory returns container-scoped memory usage.
// Reads /sys/fs/cgroup/memory.current (bytes used) and memory.max (limit,
// or "max" meaning no limit → falls back to host memory).
//
// Returns (used, total, ok). ok=false on non-cgroup-v2.
func CgroupMemory() (used, total int64, ok bool) {
	usedData, err := os.ReadFile("/sys/fs/cgroup/memory.current")
	if err != nil {
		return 0, 0, false
	}
	usedVal, err := strconv.ParseInt(strings.TrimSpace(string(usedData)), 10, 64)
	if err != nil || usedVal <= 0 {
		return 0, 0, false
	}

	maxData, err := os.ReadFile("/sys/fs/cgroup/memory.max")
	if err != nil {
		return 0, 0, false
	}
	maxStr := strings.TrimSpace(string(maxData))
	if maxStr == "max" {
		// No cgroup limit — caller should use host memory as denominator
		return usedVal, 0, true
	}
	maxVal, err := strconv.ParseInt(maxStr, 10, 64)
	if err != nil || maxVal <= 0 {
		return 0, 0, false
	}
	return usedVal, maxVal, true
}

// CgroupEffectiveCores returns the number of CPUs assigned to this cgroup
// via cpuset.cpus.effective. Returns 0 if not available.
//
// This duplicates DetectEffectiveCores from suricata_tuning_manager.go
// intentionally — that one is in the suricata-specific module; we want
// this metrics file to stand on its own.
func CgroupEffectiveCores() int {
	if data, err := os.ReadFile("/sys/fs/cgroup/cpuset.cpus.effective"); err == nil {
		if n := parseCpuList(strings.TrimSpace(string(data))); n > 0 {
			return n
		}
	}
	if data, err := os.ReadFile("/sys/fs/cgroup/cpuset/cpuset.cpus"); err == nil {
		if n := parseCpuList(strings.TrimSpace(string(data))); n > 0 {
			return n
		}
	}
	return 0
}
