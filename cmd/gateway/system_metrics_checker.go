package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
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
	// log.Println("Starting SystemMetricsChecker for Privycs server metrics...")

	smc.ticker = time.NewTicker(5 * time.Second)

	go func() {
		defer smc.ticker.Stop()

		for {
			select {
			case <-smc.ticker.C:
				smc.collectAndSendMetrics()
			case <-smc.stopCh:
				// log.Println("SystemMetricsChecker stopped")
				return
			}
		}
	}()

	// log.Println("SystemMetricsChecker started successfully")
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

// collectAndSendMetrics collects all system metrics and sends to frontend
func (smc *SystemMetricsChecker) collectAndSendMetrics() {
	ctx := context.Background()
	timestamp := time.Now()

	// Create ServerMetric for database storage
	serverMetric := &ServerMetric{
		Timestamp:        timestamp,
		ServerID:         "privycs-server",
		AgentID:          "gateway-agent",
		CollectionSource: "system-metrics-checker",
		DataQualityScore: 1.0,
	}

	// Get dynamic hostname
	if hostname, err := os.Hostname(); err == nil {
		serverMetric.Hostname = hostname
	} else {
		serverMetric.Hostname = "unknown"
	}

	// Collect local system metrics (legacy structure for WebSocket)
	systemData := &SystemMetricsData{
		MetricType: "system",
		Timestamp:  timestamp,
		AgentID:    "privycs-server",
		Location:   "privycs-frontend-server",
	}

	// CPU Metrics
	if cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false); err == nil && len(cpuPercent) > 0 {
		systemData.CPUUsage = cpuPercent[0]
		serverMetric.CPUUsagePercent = cpuPercent[0]
		serverMetric.CPUCores = runtime.NumCPU()
	}

	// Memory Metrics
	if memInfo, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		// CRITICAL FIX: Validate memory values before using them
		// gopsutil sometimes returns invalid values (MaxUint64) at very low memory usage
		memUsed := memInfo.Used
		memTotal := memInfo.Total
		memUsagePercent := memInfo.UsedPercent

		// Step 1: Check if UsedPercent is insane (> 100, negative, NaN, Inf)
		usedPercentValid := memUsagePercent >= 0 && memUsagePercent <= 100 && !math.IsNaN(memUsagePercent) && !math.IsInf(memUsagePercent, 0)

		// Step 2: Check if memUsed is insane (> memTotal or MaxInt64)
		memUsedValid := memUsed <= memTotal && memUsed < (1<<63-1)

		// Step 3: Fix invalid values using whichever is valid
		if !usedPercentValid && !memUsedValid {
			// BOTH invalid - use Available to calculate
			log.Printf("⚠️  BOTH INVALID! UsedPercent=%f, Used=%d, Total=%d, Available=%d",
				memInfo.UsedPercent, memInfo.Used, memTotal, memInfo.Available)
			if memInfo.Available > 0 && memInfo.Available <= memTotal {
				memUsed = memTotal - memInfo.Available
				memUsagePercent = (float64(memUsed) / float64(memTotal)) * 100.0
				log.Printf("⚠️  FIXED BOTH INVALID - used Available: memUsed=%dMB, percent=%f%%", memUsed/(1024*1024), memUsagePercent)
			} else {
				// Everything is broken - default to safe values
				memUsed = 0
				memUsagePercent = 0.0
				log.Printf("⚠️  FATAL: ALL memory values invalid (Available=%d), using 0", memInfo.Available)
			}
		} else if !usedPercentValid && memUsedValid {
			// UsedPercent invalid, but memUsed is valid - recalculate percent from bytes
			memUsagePercent = (float64(memUsed) / float64(memTotal)) * 100.0
			log.Printf("⚠️  FIXED INVALID UsedPercent: was %f, recalculated to %f%%", memInfo.UsedPercent, memUsagePercent)
		} else if usedPercentValid && !memUsedValid {
			// memUsed invalid, but UsedPercent is valid - recalculate bytes from percent
			memUsed = uint64(float64(memTotal) * memUsagePercent / 100.0)
			log.Printf("⚠️  FIXED INVALID memUsed: was %d, recalculated to %dMB", memInfo.Used, memUsed/(1024*1024))
		}
		// else: both valid, use as-is

		systemData.MemoryUsage = memUsagePercent
		systemData.MemoryTotal = saturateUint64ToInt64(memTotal)
		systemData.MemoryUsed = saturateUint64ToInt64(memUsed)

		// PARANOID LOGGING: Always log to catch the bug (use log.Printf to write to log file)
		log.Printf("[MEMORY] gopsutil=%f%%, validated=%f%%, Total=%dGB, Used=%dMB",
			memInfo.UsedPercent, systemData.MemoryUsage, memTotal/(1024*1024*1024), memUsed/(1024*1024))

		// Convert to ServerMetric format (MB) - safe conversion with saturation
		serverMetric.MemoryUsagePercent = memInfo.UsedPercent
		serverMetric.MemoryTotalMB = saturateUint64ToInt64(memInfo.Total / (1024 * 1024))
		serverMetric.MemoryUsedMB = saturateUint64ToInt64(memInfo.Used / (1024 * 1024))
		serverMetric.MemoryAvailableMB = saturateUint64ToInt64(memInfo.Available / (1024 * 1024))
		serverMetric.MemoryFreeMB = saturateUint64ToInt64(memInfo.Free / (1024 * 1024))
		serverMetric.MemoryCachedMB = saturateUint64ToInt64(memInfo.Cached / (1024 * 1024))
		serverMetric.MemoryBuffersMB = saturateUint64ToInt64(memInfo.Buffers / (1024 * 1024))
	}

	// Disk Metrics
	if diskInfo, err := disk.UsageWithContext(ctx, "/"); err == nil {
		systemData.DiskUsage = diskInfo.UsedPercent
		systemData.DiskTotal = saturateUint64ToInt64(diskInfo.Total)

		// Convert to ServerMetric format (GB) - safe conversion with saturation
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

			// Convert to ServerMetric format (MB/s - requires rate calculation)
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
		if err := smc.gateway.dbManager.WriteServerMetrics([]*ServerMetric{serverMetric}); err != nil {
			fmt.Printf("Failed to write server metrics to database: %v\n", err)
		}
	}

	// Send metrics to all connected frontend clients
	if smc.gateway != nil {
		// Format as system metrics (not VPN metrics)
		message := map[string]interface{}{
			"type":      "metrics",
			"agent_id":  "privycs-server",
			"location":  "privycs-frontend-server",
			"timestamp": time.Now(),
			"data": map[string]interface{}{
				"source":                 "system_metrics_checker",
				"metric_category":        "system_metrics",
				"metric_type":            "system",
				"agent_id":               "privycs-server",
				"location":               "privycs-frontend-server",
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
		log.Printf("[BROADCAST] Sending system metrics: cpu=%.2f%%, memory=%.2f%%, disk=%.2f%%",
			systemData.CPUUsage, systemData.MemoryUsage, systemData.DiskUsage)

		// CRITICAL DEBUG: Marshal message to JSON to see EXACTLY what's being sent
		if jsonBytes, err := json.Marshal(message); err == nil {
			log.Printf("[BROADCAST-JSON] Full message: %s", string(jsonBytes))
		} else {
			log.Printf("[BROADCAST-JSON] ERROR marshaling: %v", err)
		}

		smc.gateway.BroadcastToFrontendClients(message)
	}
}

// updateExternalLatency tests connectivity to external providers
func (smc *SystemMetricsChecker) updateExternalLatency() {
	var wg sync.WaitGroup

	for i := range smc.latencyProviders {
		wg.Add(1)
		go func(provider *LatencyProvider) {
			defer wg.Done()
			provider.Latency = smc.pingHost(provider.Host)
		}(&smc.latencyProviders[i])
	}

	wg.Wait()
}

// pingHost tests connectivity to external host
func (smc *SystemMetricsChecker) pingHost(host string) float64 {
	cmd := exec.Command("ping", "-c", "1", "-W", "2", host)
	output, err := cmd.Output()
	if err != nil {
		return 0.0 // Connection failed
	}

	return smc.parseLatencyFromPingOutput(string(output))
}

// getActiveNetworkConnections counts active TCP/UDP connections for the Gateway server
func (smc *SystemMetricsChecker) getActiveNetworkConnections() int {
	connections := 0
	tcpCount := 0
	tcp6Count := 0
	udpCount := 0

	// Count TCP connections directly from /proc/net/tcp (state 01 = ESTABLISHED)
	if data, err := os.ReadFile("/proc/net/tcp"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			if strings.Contains(line, " 01 ") {
				tcpCount++
			}
		}
		connections += tcpCount
	}

	// Count TCP6 connections if available
	if data, err := os.ReadFile("/proc/net/tcp6"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines[1:] { // Skip header
			if strings.Contains(line, " 01 ") {
				tcp6Count++
			}
		}
		connections += tcp6Count
	}

	// Count UDP connections (active sockets)
	if data, err := os.ReadFile("/proc/net/udp"); err == nil {
		lines := strings.Split(string(data), "\n")
		udpCount = len(lines) - 2 // Subtract header and empty line
		if udpCount < 0 {
			udpCount = 0
		}
		connections += udpCount
	}

	return connections
}

// parseLatencyFromPingOutput extracts latency from ping command output
func (smc *SystemMetricsChecker) parseLatencyFromPingOutput(output string) float64 {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		// Look for line containing "time=" (e.g., "64 bytes from 1.1.1.1: icmp_seq=1 ttl=59 time=15.2 ms")
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) > 1 {
				timePart := strings.TrimSpace(parts[1])
				// Remove "ms" suffix
				timePart = strings.Replace(timePart, "ms", "", -1)
				timePart = strings.TrimSpace(timePart)

				if latency, err := strconv.ParseFloat(timePart, 64); err == nil {
					return latency
				}
			}
		}
	}
	return 0.0
}

// DEPRECATED: Direct WireGuard access removed - VPN metrics come from agents only
// The gateway should NEVER directly read WireGuard data
// All VPN metrics are collected by agents and sent to gateway for DB storage
func (smc *SystemMetricsChecker) getWireGuardPeerCount() int {
	// This function should not be used anymore
	// VPN data comes from agents via WebSocket
	return 0
}

// DEPRECATED: VPN peer counting moved to dedicated VPN metrics handler
// SystemMetricsChecker only handles local system metrics
// VPN metrics are processed separately and stored in DB
func (smc *SystemMetricsChecker) getVPNPeerCountFromAgents() int {
	// This function should not be used by SystemMetricsChecker
	// VPN metrics are handled by the gateway's VPN metrics processor
	return 0
}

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

	// CPU Metrics
	if cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false); err == nil && len(cpuPercent) > 0 {
		metrics["cpu_usage"] = cpuPercent[0]
	}

	// Memory Metrics
	if memInfo, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		// CRITICAL FIX: Validate memory values before using them
		// gopsutil sometimes returns invalid values (MaxUint64) at very low memory usage
		memUsed := memInfo.Used
		memTotal := memInfo.Total

		// If memUsed is suspiciously large (> memTotal or close to MaxInt64), recalculate
		if memUsed > memTotal || memUsed > (1<<63-1) {
			// gopsutil bug: recalculate from percentage
			if memInfo.UsedPercent > 0 && memInfo.UsedPercent < 100 {
				memUsed = uint64(float64(memTotal) * memInfo.UsedPercent / 100.0)
			} else {
				memUsed = 0
			}
		}

		metrics["memory_usage"] = memInfo.UsedPercent  // Percentage (e.g., 8.9 for 8.9%)
		metrics["memory_total"] = saturateUint64ToInt64(memTotal)  // Bytes
		metrics["memory_used"] = saturateUint64ToInt64(memUsed)    // Bytes (validated)
		metrics["memory_available"] = saturateUint64ToInt64(memInfo.Available)  // Bytes
	}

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
