package main

import (
	"context"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

// SystemMetrics represents collected system metrics
type SystemMetrics struct {
	CPUUsage        float64
	MemoryUsage     float64
	MemoryTotal     int64
	MemoryUsed      int64
	MemoryAvailable int64
	DiskUsage       float64
	DiskTotal       int64
	LoadAverage     float64 // Load1 for backward compatibility
	LoadAvg1m       float64
	LoadAvg5m       float64
	LoadAvg15m      float64
	ProcessCount    int
	UptimeSeconds   int64

	// System Information
	OSName           string
	OSVersion        string
	KernelVersion    string
	Architecture     string
	CPUModel         string
	CPUCores         int
	CPUThreads       int
	PrimaryInterface string
	RootDiskUsageGB  float64
	RootDiskTotalGB  float64
}

// NetworkMetric represents network interface metrics
type NetworkMetric struct {
	InterfaceName   string
	BytesReceived   uint64
	BytesSent       uint64
	PacketsReceived uint64
	PacketsSent     uint64
	ErrorsIn        uint64
	ErrorsOut       uint64
	DropIn          uint64
	DropOut         uint64
	IsUp            bool
}

// saturateUint64ToInt64 safely converts uint64 to int64 with saturation at MaxInt64
// Used for metrics where overflow is acceptable (display values get capped at max)
func saturateUint64ToInt64(val uint64) int64 {
	if val > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(val)
}

// collectSystemMetrics collects system-level metrics
func (c *WSMetricsCollector) collectSystemMetrics(ctx context.Context) *SystemMetrics {
	metrics := &SystemMetrics{}

	// CPU usage (interval=0 uses cached values, non-blocking)
	cpuPercent, err := cpu.PercentWithContext(ctx, 0, false)
	if err == nil && len(cpuPercent) > 0 {
		metrics.CPUUsage = cpuPercent[0]
	}

	// Memory usage - read directly from /proc/meminfo for accuracy (like htop/free/Proxmox)
	memTotal, memUsed, memAvailable := getMemoryFromProc()
	metrics.MemoryTotal = memTotal
	metrics.MemoryUsed = memUsed
	metrics.MemoryAvailable = memAvailable

	// Calculate percentage
	if metrics.MemoryTotal > 0 {
		metrics.MemoryUsage = float64(metrics.MemoryUsed) / float64(metrics.MemoryTotal) * 100.0
	} else {
		metrics.MemoryUsage = 0
	}

	// Disk usage - safe conversion with saturation
	diskInfo, err := disk.UsageWithContext(ctx, "/")
	if err == nil {
		metrics.DiskUsage = diskInfo.UsedPercent
		metrics.DiskTotal = saturateUint64ToInt64(diskInfo.Total)
	}

	// Load average (1min, 5min, 15min)
	loadInfo, err := load.AvgWithContext(ctx)
	if err == nil {
		metrics.LoadAverage = loadInfo.Load1 // Backward compatibility
		metrics.LoadAvg1m = loadInfo.Load1
		metrics.LoadAvg5m = loadInfo.Load5
		metrics.LoadAvg15m = loadInfo.Load15
	}

	// Process count
	processes, err := process.ProcessesWithContext(ctx)
	if err == nil {
		metrics.ProcessCount = len(processes)
	}

	// System uptime - read directly from /proc/uptime for accuracy
	uptimeData, err := os.ReadFile("/proc/uptime") // #nosec G304 -- static system proc path
	if err == nil {
		// /proc/uptime format: "uptime_seconds idle_seconds"
		parts := strings.Fields(string(uptimeData))
		if len(parts) > 0 {
			if uptimeFloat, err := strconv.ParseFloat(parts[0], 64); err == nil {
				metrics.UptimeSeconds = int64(uptimeFloat)
			}
		}
	}

	// Collect static system information (these rarely change, so we collect them every time for simplicity)
	c.collectStaticSystemInfo(metrics)

	return metrics
}

// collectStaticSystemInfo collects static system information
func (c *WSMetricsCollector) collectStaticSystemInfo(metrics *SystemMetrics) {
	// OS Information from /etc/os-release
	if osData, err := os.ReadFile("/etc/os-release"); err == nil { // #nosec G304 -- static system configuration path
		lines := strings.Split(string(osData), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "PRETTY_NAME=") {
				metrics.OSName = strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
			} else if strings.HasPrefix(line, "VERSION=") {
				metrics.OSVersion = strings.Trim(strings.TrimPrefix(line, "VERSION="), "\"")
			}
		}
	}

	// Kernel Version
	if unameData, err := os.ReadFile("/proc/version"); err == nil { // #nosec G304 -- static system proc path
		parts := strings.Fields(string(unameData))
		if len(parts) >= 3 {
			metrics.KernelVersion = parts[2]
		}
	}

	// Architecture
	metrics.Architecture = runtime.GOARCH

	// CPU Information from /proc/cpuinfo
	if cpuData, err := os.ReadFile("/proc/cpuinfo"); err == nil { // #nosec G304 -- static system proc path
		lines := strings.Split(string(cpuData), "\n")
		physicalCores := make(map[string]bool)
		logicalCores := 0

		for _, line := range lines {
			if strings.HasPrefix(line, "model name") && metrics.CPUModel == "" {
				parts := strings.Split(line, ":")
				if len(parts) == 2 {
					metrics.CPUModel = strings.TrimSpace(parts[1])
				}
			} else if strings.HasPrefix(line, "physical id") {
				parts := strings.Split(line, ":")
				if len(parts) == 2 {
					physicalCores[strings.TrimSpace(parts[1])] = true
				}
			} else if strings.HasPrefix(line, "processor") {
				logicalCores++
			}
		}
		metrics.CPUCores = len(physicalCores)
		if metrics.CPUCores == 0 {
			metrics.CPUCores = runtime.NumCPU() // Fallback
		}
		metrics.CPUThreads = logicalCores
		if metrics.CPUThreads == 0 {
			metrics.CPUThreads = runtime.NumCPU() // Fallback
		}
	}

	// Primary Network Interface (first non-loopback interface with IP)
	if interfaces, err := net.Interfaces(); err == nil {
		for _, iface := range interfaces {
			if iface.Name != "lo" && len(iface.Addrs) > 0 {
				metrics.PrimaryInterface = iface.Name
				break
			}
		}
	}

	// Root Disk Usage
	if diskInfo, err := disk.Usage("/"); err == nil {
		metrics.RootDiskUsageGB = float64(diskInfo.Used) / (1024 * 1024 * 1024)
		metrics.RootDiskTotalGB = float64(diskInfo.Total) / (1024 * 1024 * 1024)
	}
}

// collectNetworkMetrics collects network interface metrics
func (c *WSMetricsCollector) collectNetworkMetrics(ctx context.Context) []*NetworkMetric {
	var metrics []*NetworkMetric

	// Get network interfaces
	interfaces, err := net.InterfacesWithContext(ctx)
	if err != nil {
		// log.Printf("Failed to get network interfaces: %v", err)
		return metrics
	}

	// Get network I/O counters
	ioCounters, err := net.IOCountersWithContext(ctx, true)
	if err != nil {
		// log.Printf("Failed to get network I/O counters: %v", err)
		return metrics
	}

	// Create map for quick lookup
	counterMap := make(map[string]net.IOCountersStat)
	for _, counter := range ioCounters {
		counterMap[counter.Name] = counter
	}

	// Process each interface
	for _, iface := range interfaces {
		// Skip loopback and down interfaces
		flags := iface.Flags
		if len(flags) == 0 {
			continue
		}

		// Check if interface is up and not loopback
		isUp := false
		isLoopback := false

		for _, flag := range flags {
			if flag == "up" {
				isUp = true
			}
			if flag == "loopback" {
				isLoopback = true
			}
		}

		if !isUp || isLoopback {
			continue
		}

		counter, exists := counterMap[iface.Name]
		if !exists {
			continue
		}

		metric := &NetworkMetric{
			InterfaceName:   iface.Name,
			BytesReceived:   counter.BytesRecv,
			BytesSent:       counter.BytesSent,
			PacketsReceived: counter.PacketsRecv,
			PacketsSent:     counter.PacketsSent,
			ErrorsIn:        counter.Errin,
			ErrorsOut:       counter.Errout,
			DropIn:          counter.Dropin,
			DropOut:         counter.Dropout,
			IsUp:            isUp,
		}

		metrics = append(metrics, metric)
	}

	return metrics
}

// SendStatusUpdate sends a status update to the gateway
func (c *WSMetricsCollector) SendStatusUpdate() {
	status := map[string]interface{}{
		"agent_id":       c.agentID,
		"location":       c.location,
		"timestamp":      time.Now(),
		"status":         "operational",
		"go_version":     runtime.Version(),
		"num_cpu":        runtime.NumCPU(),
		"num_goroutines": runtime.NumGoroutine(),
	}

	if err := c.wsAgent.SendStatus(status); err != nil {
		// log.Printf("Failed to send status update: %v", err)
	}
}

// getMemoryFromProc reads memory stats directly from /proc/meminfo
// Uses the same calculation as htop, free, and Proxmox:
// Used = MemTotal - MemFree - Buffers - Cached - SReclaimable
func getMemoryFromProc() (total int64, used int64, available int64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0
	}

	var memTotal, memFree, buffers, cached, sreclaimable, memAvailable int64

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		value, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			continue
		}

		// Convert from KB to bytes
		valueBytes := value * 1024

		switch fields[0] {
		case "MemTotal:":
			memTotal = valueBytes
		case "MemFree:":
			memFree = valueBytes
		case "Buffers:":
			buffers = valueBytes
		case "Cached:":
			cached = valueBytes
		case "SReclaimable:":
			sreclaimable = valueBytes
		case "MemAvailable:":
			memAvailable = valueBytes
		}
	}

	// Calculate used memory like htop/free/Proxmox
	// Primary calculation: Total - Free - Buffers - Cached - SReclaimable
	memUsed := memTotal - memFree - buffers - cached - sreclaimable

	// In virtualized environments (Proxmox, LXC, etc.), the primary calculation
	// can result in negative values if MemAvailable > MemTotal or caching is aggressive.
	// Fallback: use Total - Available, which is more reliable in these cases.
	if memUsed <= 0 && memAvailable > 0 && memAvailable <= memTotal {
		memUsed = memTotal - memAvailable
	}

	// If still negative or zero, try simple Total - Free as last resort
	if memUsed <= 0 && memFree > 0 {
		memUsed = memTotal - memFree
		// Subtract buffers and cached if they're reasonable
		if buffers+cached < memUsed {
			memUsed = memUsed - buffers - cached
		}
	}

	// Final sanity check
	if memUsed < 0 {
		memUsed = 0
	}

	return memTotal, memUsed, memAvailable
}
