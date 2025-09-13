package main

import (
	"context"
	"log"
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
	log.Println("Starting SystemMetricsChecker for Privycs server metrics...")

	smc.ticker = time.NewTicker(5 * time.Second)

	go func() {
		defer smc.ticker.Stop()

		for {
			select {
			case <-smc.ticker.C:
				smc.collectAndSendMetrics()
			case <-smc.stopCh:
				log.Println("SystemMetricsChecker stopped")
				return
			}
		}
	}()

	log.Println("SystemMetricsChecker started successfully")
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

	// Collect local system metrics
	systemData := &SystemMetricsData{
		MetricType: "system",
		Timestamp:  time.Now(),
		AgentID:    "privycs-server", // This is the Privycs server, not a VPN agent
		Location:   "privycs-frontend-server",
	}

	// CPU Metrics
	if cpuPercent, err := cpu.PercentWithContext(ctx, time.Second, false); err == nil && len(cpuPercent) > 0 {
		systemData.CPUUsage = cpuPercent[0]
	}

	// Memory Metrics
	if memInfo, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		systemData.MemoryUsage = memInfo.UsedPercent
		systemData.MemoryTotal = int64(memInfo.Total)
	}

	// Disk Metrics
	if diskInfo, err := disk.UsageWithContext(ctx, "/"); err == nil {
		systemData.DiskUsage = diskInfo.UsedPercent
		systemData.DiskTotal = int64(diskInfo.Total)
	}

	// Load Average
	if loadInfo, err := load.AvgWithContext(ctx); err == nil {
		systemData.LoadAverage = loadInfo.Load1
	}

	// Process Count (approximation)
	systemData.ProcessCount = runtime.NumGoroutine()

	// Connected Agents Count - actual connected agent count (NOT VPN peers!)
	smc.connectedAgentsMu.RLock()
	systemData.ConnectedAgents = smc.connectedAgents
	smc.connectedAgentsMu.RUnlock()
	log.Printf("DEBUG: Connected agents to gateway: %d", systemData.ConnectedAgents)

	// Active Network Connections - for the local main server
	systemData.ActiveConnections = smc.getActiveNetworkConnections()
	log.Printf("DEBUG: Gateway active network connections: %d", systemData.ActiveConnections)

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
		} else {
			// Fallback: exclude loopback, sum other interfaces
			for _, stat := range netStats {
				if stat.Name != "lo" && stat.Name != "loopback" {
					systemData.NetworkBytesReceived += stat.BytesRecv
					systemData.NetworkBytesSent += stat.BytesSent
					systemData.NetworkPacketsRecv += stat.PacketsRecv
					systemData.NetworkPacketsSent += stat.PacketsSent
				}
			}
		}
	}

	// External Connectivity Tests (async)
	go smc.updateExternalLatency()
	systemData.ExternalLatency = smc.latencyProviders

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

		smc.gateway.BroadcastToFrontendClients(message)
		log.Printf("DEBUG: SystemMetricsChecker FULL MESSAGE: %+v", message)
		log.Printf("DEBUG: SystemMetricsChecker sent system metrics - CPU: %.1f%%, Memory: %.1f%%, Agents: %d",
			systemData.CPUUsage, systemData.MemoryUsage, systemData.ConnectedAgents)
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

	log.Printf("DEBUG: Gateway Active connections - TCP: %d, TCP6: %d, UDP: %d, Total: %d", tcpCount, tcp6Count, udpCount, connections)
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

// ORIGINAL FUNCTION COMMENTED OUT FOR REFERENCE
/*
func (smc *SystemMetricsChecker) getVPNPeerCountFromAgents() int {
	smc.gateway.agentsMutex.RLock()
	defer smc.gateway.agentsMutex.RUnlock()

	totalActivePeers := 0
	totalAgents := len(smc.gateway.agents)

	log.Printf("DEBUG: getVPNPeerCountFromAgents - checking %d total agents", totalAgents)
	// Code removed - moved to dedicated VPN metrics processor
	// See gateway VPN metrics handler for proper implementation
}
*/
