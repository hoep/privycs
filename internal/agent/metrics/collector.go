package metrics

import (
	"context"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// SystemMetrics represents collected system metrics
type SystemMetrics struct {
	Timestamp time.Time              `json:"timestamp"`
	CPU       CPUMetrics             `json:"cpu"`
	Memory    MemoryMetrics          `json:"memory"`
	Network   NetworkMetrics         `json:"network"`
	Disk      DiskMetrics            `json:"disk"`
	Process   ProcessMetrics         `json:"process"`
	System    SystemInfo             `json:"system"`
	Custom    map[string]interface{} `json:"custom,omitempty"`
}

// CPUMetrics contains CPU-related metrics
type CPUMetrics struct {
	Usage         float64  `json:"usage_percent"`
	LoadAverage1  float64  `json:"load_avg_1m"`
	LoadAverage5  float64  `json:"load_avg_5m"`
	LoadAverage15 float64  `json:"load_avg_15m"`
	Cores         int      `json:"cores"`
	Times         CPUTimes `json:"times"`
}

// CPUTimes contains CPU time statistics
type CPUTimes struct {
	User    uint64 `json:"user"`
	Nice    uint64 `json:"nice"`
	System  uint64 `json:"system"`
	Idle    uint64 `json:"idle"`
	IOWait  uint64 `json:"iowait"`
	IRQ     uint64 `json:"irq"`
	SoftIRQ uint64 `json:"softirq"`
}

// MemoryMetrics contains memory-related metrics
type MemoryMetrics struct {
	Total     uint64  `json:"total_bytes"`
	Available uint64  `json:"available_bytes"`
	Used      uint64  `json:"used_bytes"`
	Free      uint64  `json:"free_bytes"`
	Usage     float64 `json:"usage_percent"`
	SwapTotal uint64  `json:"swap_total_bytes"`
	SwapUsed  uint64  `json:"swap_used_bytes"`
	SwapFree  uint64  `json:"swap_free_bytes"`
}

// NetworkMetrics contains network-related metrics
type NetworkMetrics struct {
	Interfaces map[string]InterfaceMetrics `json:"interfaces"`
	Total      InterfaceMetrics            `json:"total"`
}

// InterfaceMetrics contains per-interface network metrics
type InterfaceMetrics struct {
	BytesReceived   uint64 `json:"bytes_received"`
	BytesSent       uint64 `json:"bytes_sent"`
	PacketsReceived uint64 `json:"packets_received"`
	PacketsSent     uint64 `json:"packets_sent"`
	ErrorsReceived  uint64 `json:"errors_received"`
	ErrorsSent      uint64 `json:"errors_sent"`
	DroppedReceived uint64 `json:"dropped_received"`
	DroppedSent     uint64 `json:"dropped_sent"`
}

// DiskMetrics contains disk-related metrics
type DiskMetrics struct {
	Filesystems map[string]FilesystemMetrics `json:"filesystems"`
	Total       FilesystemMetrics            `json:"total"`
}

// FilesystemMetrics contains per-filesystem disk metrics
type FilesystemMetrics struct {
	Total      uint64  `json:"total_bytes"`
	Used       uint64  `json:"used_bytes"`
	Available  uint64  `json:"available_bytes"`
	Usage      float64 `json:"usage_percent"`
	Inodes     uint64  `json:"inodes"`
	InodesUsed uint64  `json:"inodes_used"`
}

// ProcessMetrics contains agent process-specific metrics
type ProcessMetrics struct {
	PID        int     `json:"pid"`
	MemoryRSS  uint64  `json:"memory_rss_bytes"`
	MemoryVMS  uint64  `json:"memory_vms_bytes"`
	CPUPercent float64 `json:"cpu_percent"`
	OpenFiles  int     `json:"open_files"`
	Threads    int     `json:"threads"`
	Goroutines int     `json:"goroutines"`
}

// SystemInfo contains system information
type SystemInfo struct {
	Hostname string `json:"hostname"`
	OS       string `json:"os"`
	Platform string `json:"platform"`
	Arch     string `json:"arch"`
	Kernel   string `json:"kernel"`
	Uptime   uint64 `json:"uptime_seconds"`
}

// Collector collects system metrics
type Collector struct {
	interval      time.Duration
	buffer        []SystemMetrics
	bufferMutex   sync.RWMutex
	maxBufferSize int
	running       bool
	runMutex      sync.RWMutex
	ctx           context.Context
	cancel        context.CancelFunc
	lastCPUTimes  CPUTimes
	lastNetStats  map[string]InterfaceMetrics
}

// NewCollector creates a new metrics collector
func NewCollector(intervalSeconds int) *Collector {
	return &Collector{
		interval:      time.Duration(intervalSeconds) * time.Second,
		buffer:        make([]SystemMetrics, 0, 1000),
		maxBufferSize: 1000,
		lastNetStats:  make(map[string]InterfaceMetrics),
	}
}

// Start begins metrics collection
func (c *Collector) Start(ctx context.Context) error {
	c.runMutex.Lock()
	defer c.runMutex.Unlock()

	if c.running {
		return fmt.Errorf("collector is already running")
	}

	c.ctx, c.cancel = context.WithCancel(ctx)
	c.running = true

	go c.collect()
	return nil
}

// Stop stops metrics collection
func (c *Collector) Stop() error {
	c.runMutex.Lock()
	defer c.runMutex.Unlock()

	if !c.running {
		return nil
	}

	c.cancel()
	c.running = false
	return nil
}

// GetMetrics returns current buffered metrics
func (c *Collector) GetMetrics() []SystemMetrics {
	c.bufferMutex.RLock()
	defer c.bufferMutex.RUnlock()

	metrics := make([]SystemMetrics, len(c.buffer))
	copy(metrics, c.buffer)
	return metrics
}

// GetLatestMetrics returns the most recent metrics
func (c *Collector) GetLatestMetrics() *SystemMetrics {
	c.bufferMutex.RLock()
	defer c.bufferMutex.RUnlock()

	if len(c.buffer) == 0 {
		return nil
	}

	return &c.buffer[len(c.buffer)-1]
}

// ClearBuffer clears the metrics buffer
func (c *Collector) ClearBuffer() {
	c.bufferMutex.Lock()
	defer c.bufferMutex.Unlock()

	c.buffer = c.buffer[:0]
}

// collect runs the metrics collection loop
func (c *Collector) collect() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			metrics := c.collectMetrics()
			c.bufferMetrics(metrics)
		}
	}
}

// collectMetrics collects current system metrics
func (c *Collector) collectMetrics() SystemMetrics {
	return SystemMetrics{
		Timestamp: time.Now().UTC(),
		CPU:       c.collectCPUMetrics(),
		Memory:    c.collectMemoryMetrics(),
		Network:   c.collectNetworkMetrics(),
		Disk:      c.collectDiskMetrics(),
		Process:   c.collectProcessMetrics(),
		System:    c.collectSystemInfo(),
	}
}

// bufferMetrics adds metrics to buffer
func (c *Collector) bufferMetrics(metrics SystemMetrics) {
	c.bufferMutex.Lock()
	defer c.bufferMutex.Unlock()

	c.buffer = append(c.buffer, metrics)

	if len(c.buffer) > c.maxBufferSize {
		c.buffer = c.buffer[len(c.buffer)-c.maxBufferSize:]
	}
}

// collectCPUMetrics collects CPU metrics
func (c *Collector) collectCPUMetrics() CPUMetrics {
	metrics := CPUMetrics{
		Cores: runtime.NumCPU(),
	}

	if data, err := os.ReadFile("/proc/stat"); err == nil {
		lines := strings.Split(string(data), "\n")
		if len(lines) > 0 && strings.HasPrefix(lines[0], "cpu ") {
			fields := strings.Fields(lines[0])
			if len(fields) >= 8 {
				metrics.Times = CPUTimes{
					User:    parseUint64(fields[1]),
					Nice:    parseUint64(fields[2]),
					System:  parseUint64(fields[3]),
					Idle:    parseUint64(fields[4]),
					IOWait:  parseUint64(fields[5]),
					IRQ:     parseUint64(fields[6]),
					SoftIRQ: parseUint64(fields[7]),
				}

				metrics.Usage = c.calculateCPUUsage(metrics.Times)
			}
		}
	}

	if data, err := os.ReadFile("/proc/loadavg"); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 3 {
			metrics.LoadAverage1, _ = strconv.ParseFloat(fields[0], 64)
			metrics.LoadAverage5, _ = strconv.ParseFloat(fields[1], 64)
			metrics.LoadAverage15, _ = strconv.ParseFloat(fields[2], 64)
		}
	}

	c.lastCPUTimes = metrics.Times
	return metrics
}

// calculateCPUUsage calculates CPU usage percentage
func (c *Collector) calculateCPUUsage(current CPUTimes) float64 {
	if c.lastCPUTimes.User == 0 {
		return 0.0
	}

	prevTotal := c.lastCPUTimes.User + c.lastCPUTimes.Nice + c.lastCPUTimes.System + c.lastCPUTimes.Idle + c.lastCPUTimes.IOWait + c.lastCPUTimes.IRQ + c.lastCPUTimes.SoftIRQ
	prevIdle := c.lastCPUTimes.Idle + c.lastCPUTimes.IOWait

	currTotal := current.User + current.Nice + current.System + current.Idle + current.IOWait + current.IRQ + current.SoftIRQ
	currIdle := current.Idle + current.IOWait

	totalDiff := currTotal - prevTotal
	idleDiff := currIdle - prevIdle

	if totalDiff == 0 {
		return 0.0
	}

	return 100.0 * (1.0 - float64(idleDiff)/float64(totalDiff))
}

// collectMemoryMetrics collects memory metrics
func (c *Collector) collectMemoryMetrics() MemoryMetrics {
	metrics := MemoryMetrics{}

	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		lines := strings.Split(string(data), "\n")
		memInfo := make(map[string]uint64)

		for _, line := range lines {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				key := strings.TrimSuffix(fields[0], ":")
				value := parseUint64(fields[1]) * 1024
				memInfo[key] = value
			}
		}

		metrics.Total = memInfo["MemTotal"]
		metrics.Available = memInfo["MemAvailable"]
		metrics.Free = memInfo["MemFree"]
		metrics.Used = metrics.Total - metrics.Available

		if metrics.Total > 0 {
			metrics.Usage = 100.0 * float64(metrics.Used) / float64(metrics.Total)
		}

		metrics.SwapTotal = memInfo["SwapTotal"]
		metrics.SwapFree = memInfo["SwapFree"]
		metrics.SwapUsed = metrics.SwapTotal - metrics.SwapFree
	}

	return metrics
}

// collectNetworkMetrics collects network metrics
func (c *Collector) collectNetworkMetrics() NetworkMetrics {
	metrics := NetworkMetrics{
		Interfaces: make(map[string]InterfaceMetrics),
	}

	data, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return metrics
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if name, interfaceMetrics, ok := c.parseNetworkInterface(line); ok {
			metrics.Interfaces[name] = interfaceMetrics
			c.aggregateNetworkMetrics(&metrics.Total, interfaceMetrics)
		}
	}

	return metrics
}

// parseNetworkInterface parses a single network interface line
func (c *Collector) parseNetworkInterface(line string) (string, InterfaceMetrics, bool) {
	if !strings.Contains(line, ":") {
		return "", InterfaceMetrics{}, false
	}

	parts := strings.Split(line, ":")
	if len(parts) != 2 {
		return "", InterfaceMetrics{}, false
	}

	name := strings.TrimSpace(parts[0])
	fields := strings.Fields(parts[1])
	if len(fields) < 16 {
		return "", InterfaceMetrics{}, false
	}

	interfaceMetrics := InterfaceMetrics{
		BytesReceived:   parseUint64(fields[0]),
		PacketsReceived: parseUint64(fields[1]),
		ErrorsReceived:  parseUint64(fields[2]),
		DroppedReceived: parseUint64(fields[3]),
		BytesSent:       parseUint64(fields[8]),
		PacketsSent:     parseUint64(fields[9]),
		ErrorsSent:      parseUint64(fields[10]),
		DroppedSent:     parseUint64(fields[11]),
	}

	return name, interfaceMetrics, true
}

// aggregateNetworkMetrics aggregates interface metrics into total
func (c *Collector) aggregateNetworkMetrics(total *InterfaceMetrics, iface InterfaceMetrics) {
	total.BytesReceived += iface.BytesReceived
	total.BytesSent += iface.BytesSent
	total.PacketsReceived += iface.PacketsReceived
	total.PacketsSent += iface.PacketsSent
	total.ErrorsReceived += iface.ErrorsReceived
	total.ErrorsSent += iface.ErrorsSent
	total.DroppedReceived += iface.DroppedReceived
	total.DroppedSent += iface.DroppedSent
}

// collectDiskMetrics collects disk metrics
func (c *Collector) collectDiskMetrics() DiskMetrics {
	metrics := DiskMetrics{
		Filesystems: make(map[string]FilesystemMetrics),
	}

	data, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return metrics
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		if mountpoint, fsMetrics, ok := c.parseFilesystem(fields); ok {
			metrics.Filesystems[mountpoint] = fsMetrics
			c.aggregateDiskMetrics(&metrics.Total, fsMetrics)
		}
	}

	if metrics.Total.Total > 0 {
		metrics.Total.Usage = 100.0 * float64(metrics.Total.Used) / float64(metrics.Total.Total)
	}

	return metrics
}

// parseFilesystem parses filesystem metrics from mount fields
func (c *Collector) parseFilesystem(fields []string) (string, FilesystemMetrics, bool) {
	device := fields[0]
	mountpoint := fields[1]
	fstype := fields[2]

	if !strings.HasPrefix(device, "/dev/") {
		return "", FilesystemMetrics{}, false
	}

	if !c.isSupportedFilesystem(fstype) {
		return "", FilesystemMetrics{}, false
	}

	var stat syscall.Statfs_t
	if err := syscall.Statfs(mountpoint, &stat); err != nil {
		return "", FilesystemMetrics{}, false
	}

	// Safe conversion of block size with validation (should always be positive)
	blockSize := safeInt64ToUint64(stat.Bsize)
	total := stat.Blocks * blockSize
	available := stat.Bavail * blockSize
	used := total - available

	fsMetrics := FilesystemMetrics{
		Total:      total,
		Used:       used,
		Available:  available,
		Usage:      100.0 * float64(used) / float64(total),
		Inodes:     stat.Files,
		InodesUsed: stat.Files - stat.Ffree,
	}

	return mountpoint, fsMetrics, true
}

// isSupportedFilesystem checks if filesystem type is supported
func (c *Collector) isSupportedFilesystem(fstype string) bool {
	return fstype == "ext4" || fstype == "ext3" || fstype == "ext2" || fstype == "xfs" || fstype == "btrfs"
}

// safeInt64ToUint64 safely converts int64 to uint64 with validation
// Used for block size conversions which should always be positive
func safeInt64ToUint64(val int64) uint64 {
	if val < 0 {
		return 0 // Block size should never be negative
	}
	return uint64(val)
}

// saturateUint64ToInt safely converts uint64 to int with saturation
// Used for thread counts and other metrics where overflow is acceptable
func saturateUint64ToInt(val uint64) int {
	if val > math.MaxInt {
		return math.MaxInt
	}
	return int(val)
}

// aggregateDiskMetrics aggregates filesystem metrics into total
func (c *Collector) aggregateDiskMetrics(total *FilesystemMetrics, fs FilesystemMetrics) {
	total.Total += fs.Total
	total.Used += fs.Used
	total.Available += fs.Available
	total.Inodes += fs.Inodes
	total.InodesUsed += fs.InodesUsed
}

// collectProcessMetrics collects agent process metrics
func (c *Collector) collectProcessMetrics() ProcessMetrics {
	metrics := ProcessMetrics{
		PID:        os.Getpid(),
		Goroutines: runtime.NumGoroutine(),
	}

	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	metrics.MemoryRSS = memStats.Alloc
	metrics.MemoryVMS = memStats.Sys

	if data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", metrics.PID)); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 24 {
			// Safe conversion of thread count with saturation
			metrics.Threads = saturateUint64ToInt(parseUint64(fields[19]))
		}
	}

	return metrics
}

// collectSystemInfo collects system information
func (c *Collector) collectSystemInfo() SystemInfo {
	info := SystemInfo{
		OS:   runtime.GOOS,
		Arch: runtime.GOARCH,
	}

	if hostname, err := os.Hostname(); err == nil {
		info.Hostname = hostname
	}

	if data, err := os.ReadFile("/proc/uptime"); err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 1 {
			if uptime, err := strconv.ParseFloat(fields[0], 64); err == nil {
				info.Uptime = uint64(uptime)
			}
		}
	}

	return info
}

// parseUint64 safely parses string to uint64
func parseUint64(s string) uint64 {
	value, _ := strconv.ParseUint(s, 10, 64)
	return value
}
