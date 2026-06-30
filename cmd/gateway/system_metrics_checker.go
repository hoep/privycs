package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/net"
)

// SystemMetricsChecker collects local system metrics and external connectivity tests
// for the Privycs frontend server (not VPN servers)
type SystemMetricsChecker struct {
	gateway           *Gateway
	ticker            *time.Ticker
	stopCh            chan bool
	connectedAgents   int
	connectedAgentsMu sync.RWMutex

	// External connectivity test providers
	latencyProviders []LatencyProvider

	// CPU tracking for accurate measurements (like top/htop/Proxmox).
	// Why: getCPUUsagePercent is called from multiple independent tickers
	// (the internal 5s checker AND every browser client's 2s ticker). Each
	// call to /proc/stat updates lastCPUStats. When two calls land within
	// ~50ms (which happens whenever ticker phases align), the second call
	// gets a tiny delta window where any brief goroutine burst inflates
	// the percentage to 90-100%. Caching the result with a minimum sample
	// interval gives a stable, honest measurement regardless of how many
	// callers there are or how their phases interfere.
	lastCPUStats     cpuStats
	cpuStatsMu       sync.Mutex
	cachedCPUPercent float64
	lastCPUSampleAt  time.Time
}

// cpuStats holds CPU time values from /proc/stat
type cpuStats struct {
	user    uint64
	nice    uint64
	system  uint64
	idle    uint64
	iowait  uint64
	irq     uint64
	softirq uint64
	steal   uint64
	total   uint64
	busy    uint64
}

// LatencyProvider represents external connectivity test endpoints
type LatencyProvider struct {
	Name    string  `json:"name"`
	Host    string  `json:"host"`
	Icon    string  `json:"icon"` // microsoft, google, cloudflare
	Latency float64 `json:"latency"`
}

// SystemMetricsData represents the complete system metrics payload
type SystemMetricsData struct {
	MetricType string    `json:"metric_type"`
	Timestamp  time.Time `json:"timestamp"`
	AgentID    string    `json:"agent_id"`
	Location   string    `json:"location"`

	// Local Privycs server metrics
	CPUUsage      float64 `json:"cpu_usage"`
	MemoryUsage   float64 `json:"memory_usage"`
	MemoryTotal   int64   `json:"memory_total"`
	MemoryUsed    int64   `json:"memory_used"`
	DiskUsage     float64 `json:"disk_usage"`
	DiskTotal     int64   `json:"disk_total"`
	LoadAverage   float64 `json:"load_average"`
	ProcessCount  int     `json:"process_count"`
	UptimeSeconds int64   `json:"uptime_seconds"`

	// Connected agents info
	ConnectedAgents int `json:"connected_agents"`

	// Active network connections
	ActiveConnections int `json:"active_connections"`

	// Network metrics
	NetworkBytesReceived uint64 `json:"network_bytes_received"`
	NetworkBytesSent     uint64 `json:"network_bytes_sent"`
	NetworkPacketsRecv   uint64 `json:"network_packets_recv"`
	NetworkPacketsSent   uint64 `json:"network_packets_sent"`

	// External connectivity tests
	ExternalLatency []LatencyProvider `json:"external_latency"`
}

// saturateUint64ToInt64 safely converts uint64 to int64 with saturation at MaxInt64
// Used for metrics where overflow is acceptable (display values get capped at max)
func saturateUint64ToInt64(val uint64) int64 {
	if val > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(val)
}

// NewSystemMetricsChecker creates a new system metrics checker
func NewSystemMetricsChecker(gateway *Gateway) *SystemMetricsChecker {
	return &SystemMetricsChecker{
		gateway: gateway,
		stopCh:  make(chan bool),

		// Configure external latency test providers
		latencyProviders: []LatencyProvider{
			{Name: "Microsoft Azure", Host: "azure.microsoft.com", Icon: "microsoft"},
			{Name: "Google Cloud", Host: "cloud.google.com", Icon: "google"},
			{Name: "Cloudflare", Host: "1.1.1.1", Icon: "cloudflare"},
		},
	}
}

// Start begins collecting system metrics every 5 seconds
func (smc *SystemMetricsChecker) Start() error {
	// logger.Info("Starting SystemMetricsChecker for Privycs server metrics...")

	smc.ticker = time.NewTicker(5 * time.Second)

	go func() {
		defer smc.ticker.Stop()

		for {
			select {
			case <-smc.ticker.C:
				smc.collectAndSendMetrics()
			case <-smc.stopCh:
				// logger.Info("SystemMetricsChecker stopped")
				return
			}
		}
	}()

	// logger.Info("SystemMetricsChecker started successfully")
	return nil
}

// Stop stops the metrics collection
func (smc *SystemMetricsChecker) Stop() {
	close(smc.stopCh)
}

// UpdateConnectedAgents updates the count of connected agents
func (smc *SystemMetricsChecker) UpdateConnectedAgents(count int) {
	smc.connectedAgentsMu.Lock()
	smc.connectedAgents = count
	smc.connectedAgentsMu.Unlock()
}

// gatewayMetricsIdentity returns the gateway host's own metrics identity --
// (agentID, location) derived from the system agent id / hostname, never a
// hardcoded "privycs-server". The same key is used by the read endpoints so
// written and queried metrics line up. Mirrors BrowserClient.gatewayIdentity.
func gatewayMetricsIdentity(g *Gateway) (agentID, location string) {
	location, _ = os.Hostname()
	if location == "" {
		location = "unknown"
	}
	agentID = location
	if g != nil && g.systemAgentManager != nil {
		if id := g.systemAgentManager.GetSystemAgentID(); id != "" {
			agentID = id
		}
	}
	return agentID, location
}

// collectAndSendMetrics collects all system metrics and sends to frontend
func (smc *SystemMetricsChecker) collectAndSendMetrics() {
	ctx := context.Background()
	timestamp := time.Now()

	// Identity for this gateway host's own metrics -- never a hardcoded
	// "privycs-server"; the same key is used by the read endpoints.
	agentID, location := gatewayMetricsIdentity(smc.gateway)

	// Create repository.ServerMetric for database storage
	serverMetric := &repository.ServerMetric{
		Timestamp:        timestamp,
		ServerID:         location,
		AgentID:          "gateway-agent",
		CollectionSource: "system-metrics-checker",
		DataQualityScore: 1.0,
		Hostname:         location,
	}

	// Collect local system metrics (legacy structure for WebSocket)
	systemData := &SystemMetricsData{
		MetricType: "system",
		Timestamp:  timestamp,
		AgentID:    agentID,
		Location:   location,
	}

	// CPU Metrics - read directly from /proc/stat for accuracy (like top/htop/Proxmox)
	// This calculates the delta between samples, giving accurate CPU usage percentage
	cpuUsage := smc.getCPUUsagePercent()
	systemData.CPUUsage = cpuUsage
	serverMetric.CPUUsagePercent = cpuUsage
	serverMetric.CPUCores = runtime.NumCPU()

	// Memory Metrics - read directly from /proc/meminfo for htop/free/Proxmox compatibility
	memTotal, memUsed, memAvailable, memFree, memCached, memBuffers := getGatewayMemoryFromProc()
	systemData.MemoryTotal = memTotal
	systemData.MemoryUsed = memUsed

	// Calculate percentage
	if systemData.MemoryTotal > 0 {
		systemData.MemoryUsage = float64(systemData.MemoryUsed) / float64(systemData.MemoryTotal) * 100.0
	} else {
		systemData.MemoryUsage = 0
	}

	// Convert to repository.ServerMetric format (MB)
	serverMetric.MemoryUsagePercent = systemData.MemoryUsage
	serverMetric.MemoryTotalMB = memTotal / (1024 * 1024)
	serverMetric.MemoryUsedMB = memUsed / (1024 * 1024)
	serverMetric.MemoryAvailableMB = memAvailable / (1024 * 1024)
	serverMetric.MemoryFreeMB = memFree / (1024 * 1024)
	serverMetric.MemoryCachedMB = memCached / (1024 * 1024)
	serverMetric.MemoryBuffersMB = memBuffers / (1024 * 1024)

	// Disk Metrics
	if diskInfo, err := disk.UsageWithContext(ctx, "/"); err == nil {
		systemData.DiskUsage = diskInfo.UsedPercent
		systemData.DiskTotal = saturateUint64ToInt64(diskInfo.Total)

		// Convert to repository.ServerMetric format (GB) - safe conversion with saturation
		serverMetric.DiskUsagePercent = diskInfo.UsedPercent
		serverMetric.DiskTotalGB = saturateUint64ToInt64(diskInfo.Total / (1024 * 1024 * 1024))
		serverMetric.DiskUsedGB = saturateUint64ToInt64(diskInfo.Used / (1024 * 1024 * 1024))
		serverMetric.DiskAvailableGB = saturateUint64ToInt64(diskInfo.Free / (1024 * 1024 * 1024))
	}

	// Load Average
	if loadInfo, err := load.AvgWithContext(ctx); err == nil {
		systemData.LoadAverage = loadInfo.Load1
		serverMetric.CPULoadAvg1m = loadInfo.Load1
		serverMetric.CPULoadAvg5m = loadInfo.Load5
		serverMetric.CPULoadAvg15m = loadInfo.Load15
	}

	// Process Count (approximation)
	systemData.ProcessCount = runtime.NumGoroutine()
	serverMetric.ProcessesTotal = runtime.NumGoroutine()
	serverMetric.ProcessesRunning = 1 // Gateway is running
	serverMetric.ProcessesSleeping = runtime.NumGoroutine() - 1

	// Connected Agents Count - actual connected agent count (NOT VPN peers!)
	smc.connectedAgentsMu.RLock()
	systemData.ConnectedAgents = smc.connectedAgents
	smc.connectedAgentsMu.RUnlock()

	// Map connected agents to VPN metrics
	serverMetric.VPNActiveConnections = smc.connectedAgents
	serverMetric.VPNTotalPeers = smc.connectedAgents

	// Active Network Connections - for the local main server
	systemData.ActiveConnections = smc.getActiveNetworkConnections()
	serverMetric.NetworkTotalConnections = smc.getActiveNetworkConnections()
	serverMetric.NetworkEstablishedConnections = smc.getActiveNetworkConnections()

	// Network Metrics - ONLY eth0, exclude loopback
	if netStats, err := net.IOCountersWithContext(ctx, true); err == nil && len(netStats) > 0 {
		// Find eth0 interface (exclude loopback which has massive internal traffic)
		var eth0Stats *net.IOCountersStat
		for i, stat := range netStats {
			if stat.Name == "eth0" {
				eth0Stats = &netStats[i]
				break
			}
		}

		if eth0Stats != nil {
			systemData.NetworkBytesReceived = eth0Stats.BytesRecv
			systemData.NetworkBytesSent = eth0Stats.BytesSent
			systemData.NetworkPacketsRecv = eth0Stats.PacketsRecv
			systemData.NetworkPacketsSent = eth0Stats.PacketsSent

			// Convert to repository.ServerMetric format (MB/s - requires rate calculation)
			// For now, store raw bytes and calculate rates in database
			serverMetric.NetworkRXMBPerSec = float64(eth0Stats.BytesRecv) / (1024 * 1024)
			serverMetric.NetworkTXMBPerSec = float64(eth0Stats.BytesSent) / (1024 * 1024)
		} else {
			// Fallback: exclude loopback, sum other interfaces
			var totalRX, totalTX uint64
			for _, stat := range netStats {
				if stat.Name != "lo" && stat.Name != "loopback" {
					totalRX += stat.BytesRecv
					totalTX += stat.BytesSent
					systemData.NetworkBytesReceived += stat.BytesRecv
					systemData.NetworkBytesSent += stat.BytesSent
					systemData.NetworkPacketsRecv += stat.PacketsRecv
					systemData.NetworkPacketsSent += stat.PacketsSent
				}
			}
			serverMetric.NetworkRXMBPerSec = float64(totalRX) / (1024 * 1024)
			serverMetric.NetworkTXMBPerSec = float64(totalTX) / (1024 * 1024)
		}
	}

	// External Connectivity Tests (async)
	go smc.updateExternalLatency()
	systemData.ExternalLatency = smc.latencyProviders

	// Store server metrics in database
	// SystemMetricsChecker storing metrics
	if smc.gateway != nil && smc.gateway.dbManager != nil {
		// Writing server metrics to database
		if err := smc.gateway.dbManager.WriteServerMetrics([]*repository.ServerMetric{serverMetric}); err != nil {
			fmt.Printf("Failed to write server metrics to database: %v\n", err)
		}
	}

	// Send metrics to all connected frontend clients
	if smc.gateway != nil {
		// Format as system metrics (not VPN metrics)
		message := map[string]interface{}{
			"type":      "metrics",
			"agent_id":  agentID,
			"location":  location,
			"timestamp": time.Now(),
			"data": map[string]interface{}{
				"source":                 "system_metrics_checker",
				"metric_category":        "system_metrics",
				"metric_type":            "system",
				"agent_id":               agentID,
				"location":               location,
				"cpu_usage":              systemData.CPUUsage,
				"memory_usage":           systemData.MemoryUsage,
				"memory_total":           systemData.MemoryTotal,
				"memory_used":            systemData.MemoryUsed,
				"disk_usage":             systemData.DiskUsage,
				"disk_total":             systemData.DiskTotal,
				"load_average":           systemData.LoadAverage,
				"process_count":          systemData.ProcessCount,
				"uptime_seconds":         systemData.UptimeSeconds,
				"connected_agents":       systemData.ConnectedAgents,
				"active_connections":     systemData.ActiveConnections,
				"network_bytes_received": systemData.NetworkBytesReceived,
				"network_bytes_sent":     systemData.NetworkBytesSent,
				"network_packets_recv":   systemData.NetworkPacketsRecv,
				"network_packets_sent":   systemData.NetworkPacketsSent,
				"external_latency":       systemData.ExternalLatency,
				"timestamp":              systemData.Timestamp,
			},
		}

		// DEBUG: Log message structure before broadcasting
		logger.Info("[BROADCAST] Sending system metrics: cpu=%.2f%%, memory=%.2f%%, disk=%.2f%%",
			systemData.CPUUsage, systemData.MemoryUsage, systemData.DiskUsage)

		// CRITICAL DEBUG: Marshal message to JSON to see EXACTLY what's being sent
		if jsonBytes, err := json.Marshal(message); err == nil {
			logger.Info("[BROADCAST-JSON] Full message: %s", string(jsonBytes))
		} else {
			logger.Info("[BROADCAST-JSON] ERROR marshaling: %v", err)
		}

		smc.gateway.BroadcastToFrontendClients(message)
	}
}

// updateExternalLatency tests connectivity to external providers

// GetCurrentMetrics returns the current system metrics data
func (smc *SystemMetricsChecker) GetCurrentMetrics() map[string]interface{} {
	ctx := context.Background()

	metrics := make(map[string]interface{})

	// Get dynamic hostname
	if hostname, err := os.Hostname(); err == nil {
		metrics["hostname"] = hostname
	} else {
		metrics["hostname"] = "unknown"
	}

	// CPU Metrics - use /proc/stat based calculation (non-blocking, accurate like top/htop/Proxmox)
	metrics["cpu_usage"] = smc.getCPUUsagePercent()

	// Memory Metrics - use htop/free/Proxmox compatible calculation
	memTotal, memUsed, memAvailable, _, _, _ := getGatewayMemoryFromProc()

	var memUsage float64
	if memTotal > 0 {
		memUsage = float64(memUsed) / float64(memTotal) * 100.0
	}

	metrics["memory_usage"] = memUsage
	metrics["memory_total"] = memTotal
	metrics["memory_used"] = memUsed
	metrics["memory_available"] = memAvailable

	// Disk Metrics
	if diskInfo, err := disk.UsageWithContext(ctx, "/"); err == nil {
		metrics["disk_usage"] = diskInfo.UsedPercent
		metrics["disk_total"] = saturateUint64ToInt64(diskInfo.Total)
		metrics["disk_used"] = saturateUint64ToInt64(diskInfo.Used)
		metrics["disk_available"] = saturateUint64ToInt64(diskInfo.Free)
	}

	// Load Average
	if loadInfo, err := load.AvgWithContext(ctx); err == nil {
		metrics["load_average"] = loadInfo.Load1
		metrics["load_avg_5m"] = loadInfo.Load5
		metrics["load_avg_15m"] = loadInfo.Load15
	}

	// Process Count
	metrics["process_count"] = runtime.NumGoroutine()
	metrics["cpu_cores"] = runtime.NumCPU()

	// Connected Agents Count
	smc.connectedAgentsMu.RLock()
	metrics["connected_agents"] = smc.connectedAgents
	smc.connectedAgentsMu.RUnlock()

	// Active Network Connections
	metrics["active_connections"] = smc.getActiveNetworkConnections()

	// Network Metrics - ONLY eth0, exclude loopback
	if netStats, err := net.IOCountersWithContext(ctx, true); err == nil && len(netStats) > 0 {
		// Find eth0 interface (exclude loopback which has massive internal traffic)
		var eth0Stats *net.IOCountersStat
		for i, stat := range netStats {
			if stat.Name == "eth0" {
				eth0Stats = &netStats[i]
				break
			}
		}

		if eth0Stats != nil {
			metrics["network_bytes_received"] = eth0Stats.BytesRecv
			metrics["network_bytes_sent"] = eth0Stats.BytesSent
			metrics["network_packets_recv"] = eth0Stats.PacketsRecv
			metrics["network_packets_sent"] = eth0Stats.PacketsSent
		} else {
			// Fallback: exclude loopback, sum other interfaces
			var totalRX, totalTX, totalPktsRX, totalPktsTX uint64
			for _, stat := range netStats {
				if stat.Name != "lo" && stat.Name != "loopback" {
					totalRX += stat.BytesRecv
					totalTX += stat.BytesSent
					totalPktsRX += stat.PacketsRecv
					totalPktsTX += stat.PacketsSent
				}
			}
			metrics["network_bytes_received"] = totalRX
			metrics["network_bytes_sent"] = totalTX
			metrics["network_packets_recv"] = totalPktsRX
			metrics["network_packets_sent"] = totalPktsTX
		}
	}

	metrics["timestamp"] = time.Now()
	return metrics
}

// ORIGINAL FUNCTION COMMENTED OUT FOR REFERENCE
/*
func (smc *SystemMetricsChecker) getVPNPeerCountFromAgents() int {
	smc.gateway.agentsMutex.RLock()
	defer smc.gateway.agentsMutex.RUnlock()

	totalActivePeers := 0
	totalAgents := len(smc.gateway.agents)


	// Code removed - moved to dedicated VPN metrics processor
	// See gateway VPN metrics handler for proper implementation
}
*/

// getGatewayMemoryFromProc reads memory stats directly from /proc/meminfo
// Uses Proxmox LXC-compatible calculation: Used = Total - Free - Buffers - Cached + Shmem
// This matches what Proxmox VE displays for LXC containers, counting shared memory
// as used memory which is appropriate for containerized environments.
func getGatewayMemoryFromProc() (total int64, used int64, available int64, free int64, cached int64, buffers int64) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, 0, 0, 0
	}

	var memTotal, memFree, memBuffers, memCached, memAvailable, memShmem int64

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
			memBuffers = valueBytes
		case "Cached:":
			memCached = valueBytes
		case "MemAvailable:":
			memAvailable = valueBytes
		case "Shmem:":
			memShmem = valueBytes
		}
	}

	// Proxmox LXC-compatible calculation: Used = Total - Free - Buffers - Cached + Shmem
	// This counts shared memory as used, matching Proxmox VE's display for containers
	memUsed := memTotal - memFree - memBuffers - memCached + memShmem
	if memUsed < 0 {
		memUsed = 0
	}

	return memTotal, memUsed, memAvailable, memFree, memCached, memBuffers
}

// getCPUStatsFromProc reads CPU stats directly from /proc/stat
// Returns the current CPU time counters for calculating usage percentage
func getCPUStatsFromProc() cpuStats {
	data, err := os.ReadFile("/proc/stat") // #nosec G304 -- static system proc path
	if err != nil {
		return cpuStats{}
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)
			if len(fields) < 8 {
				continue
			}

			// Parse CPU times: user, nice, system, idle, iowait, irq, softirq, steal
			user, _ := strconv.ParseUint(fields[1], 10, 64)
			nice, _ := strconv.ParseUint(fields[2], 10, 64)
			system, _ := strconv.ParseUint(fields[3], 10, 64)
			idle, _ := strconv.ParseUint(fields[4], 10, 64)
			iowait, _ := strconv.ParseUint(fields[5], 10, 64)
			irq, _ := strconv.ParseUint(fields[6], 10, 64)
			softirq, _ := strconv.ParseUint(fields[7], 10, 64)
			var steal uint64
			if len(fields) > 8 {
				steal, _ = strconv.ParseUint(fields[8], 10, 64)
			}

			total := user + nice + system + idle + iowait + irq + softirq + steal
			busy := user + nice + system + irq + softirq + steal

			return cpuStats{
				user:    user,
				nice:    nice,
				system:  system,
				idle:    idle,
				iowait:  iowait,
				irq:     irq,
				softirq: softirq,
				steal:   steal,
				total:   total,
				busy:    busy,
			}
		}
	}

	return cpuStats{}
}

// minCPUSampleInterval is the minimum window between /proc/stat samples
// for a meaningful CPU% calculation. Smaller windows are noise-dominated
// because a single jiffy of activity translates to large percentage swings.
// 1 second matches what top/htop/Proxmox use as their default refresh.
const minCPUSampleInterval = 1 * time.Second

// getCPUUsagePercent calculates CPU usage percentage from /proc/stat
// This method matches how top, htop, and Proxmox calculate CPU usage.
// Calls within minCPUSampleInterval of the previous sample return the
// cached value to prevent multiple concurrent callers (the internal
// 5s ticker plus N browser-client 2s tickers) from racing on /proc/stat
// and producing tiny delta windows that exaggerate the percentage.
func (c *SystemMetricsChecker) getCPUUsagePercent() float64 {
	c.cpuStatsMu.Lock()
	defer c.cpuStatsMu.Unlock()

	now := time.Now()

	// Serve cached value if the previous sample is recent enough
	if !c.lastCPUSampleAt.IsZero() && now.Sub(c.lastCPUSampleAt) < minCPUSampleInterval {
		return c.cachedCPUPercent
	}

	current := getCPUStatsFromProc()

	// First-ever sample: store baseline, no usage to report yet
	if c.lastCPUStats.total == 0 {
		c.lastCPUStats = current
		c.lastCPUSampleAt = now
		return 0
	}

	totalDelta := current.total - c.lastCPUStats.total
	busyDelta := current.busy - c.lastCPUStats.busy

	c.lastCPUStats = current
	c.lastCPUSampleAt = now

	if totalDelta == 0 {
		return c.cachedCPUPercent
	}

	cpuPercent := float64(busyDelta) / float64(totalDelta) * 100.0

	if cpuPercent < 0 {
		cpuPercent = 0
	} else if cpuPercent > 100 {
		cpuPercent = 100
	}

	c.cachedCPUPercent = cpuPercent
	return cpuPercent
}
