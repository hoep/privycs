package main

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// WSMetricsCollector collects metrics and sends them via WebSocket
type WSMetricsCollector struct {
	agentID       string
	location      string
	wsAgent       *WebSocketAgent
	vpnManager    VPNManagerInterface  // Add VPN manager for interface stats
	vpnCollector  *VPNMetricsCollector // Comprehensive VPN metrics collector
	collectTicker *time.Ticker         // System + Network metrics ticker (sends system message)
	vpnTicker     *time.Ticker         // VPN metrics ticker (sends VPN message, separate interval)
	stopCh        chan bool
	vpnStopCh     chan bool  // Separate stop channel for VPN ticker
	stopped       bool       // Track if collector has been stopped to prevent double-close panic
	started       bool       // Track if Start ran, so a second Start() is a safe no-op
	mu            sync.Mutex // Guards started/stopped against concurrent Start/Stop
	// Cached WireGuard data to avoid multiple wg show calls
	cachedWgData *WireGuardData
	lastWgUpdate time.Time
}

// VPNManagerInterface defines methods needed from VPN manager
type VPNManagerInterface interface {
	GetInterfaceStats() []map[string]interface{}
}

// NewWSMetricsCollector creates a new WebSocket metrics collector
func NewWSMetricsCollector(agentID, location string, wsAgent *WebSocketAgent, vpnManager VPNManagerInterface) *WSMetricsCollector {
	return &WSMetricsCollector{
		agentID:      agentID,
		location:     location,
		wsAgent:      wsAgent,
		vpnManager:   vpnManager,
		vpnCollector: NewVPNMetricsCollector(),
		stopCh:       make(chan bool),
		vpnStopCh:    make(chan bool),
	}
}

// Start starts the metrics collection with separate intervals for system and VPN metrics
func (c *WSMetricsCollector) Start() {
	// Idempotent: a second Start() while already running is a no-op. Without this
	// guard, calling Start() again re-assigns the tickers and spawns a duplicate
	// collection goroutine that races on the shared collector state.
	c.mu.Lock()
	if c.started {
		c.mu.Unlock()
		logger.Debug("WebSocket metrics collector already started, skipping")
		return
	}
	c.started = true
	c.mu.Unlock()

	logger.Info("Starting WebSocket metrics collector for agent %s", c.agentID)

	// Start System + Network metrics ticker using runtime config
	systemInterval := c.wsAgent.GetMetricsCollectionInterval()
	systemTicker := time.NewTicker(systemInterval)
	c.collectTicker = systemTicker
	logger.Info("System metrics collection interval: %v", systemInterval)

	go func() {
		// CRITICAL FIX: Send initial metrics IMMEDIATELY on startup
		// Don't wait for first ticker interval to avoid 30+ second delay in frontend
		c.collectAndSendSystemMetrics()

		for {
			select {
			case <-systemTicker.C:
				c.collectAndSendSystemMetrics()
			case <-c.stopCh:
				return
			}
		}
	}()

	// Start VPN metrics ticker with separate interval from runtime config
	// Add 500ms offset to avoid collision with system metrics ticker
	time.Sleep(500 * time.Millisecond) // Offset VPN ticker by 500ms

	// Read interval AFTER sleep to get updated value from system_config if received during startup
	vpnInterval := c.wsAgent.GetVPNMonitorInterval()
	vpnTicker := time.NewTicker(vpnInterval)
	c.vpnTicker = vpnTicker
	logger.Info("VPN metrics collection interval: %v (offset: 500ms)", vpnInterval)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("VPN metrics goroutine PANIC: %v", r)
			}
		}()

		// CRITICAL FIX: Send initial VPN metrics IMMEDIATELY after offset
		// Don't wait for first ticker interval to avoid 30+ second delay in frontend
		c.collectAndSendVPNMetrics()

		for {
			select {
			case <-vpnTicker.C:
				c.collectAndSendVPNMetrics()
			case <-c.vpnStopCh:
				return
			}
		}
	}()
}

// Stop stops the metrics collection for both system and VPN metrics
func (c *WSMetricsCollector) Stop() {
	// Prevent double-close panic by checking if already stopped (mutex-guarded so
	// concurrent Stop/Start observe a consistent flag).
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		logger.Debug("[DEBUG] WebSocket metrics collector already stopped, skipping")
		return
	}
	c.stopped = true
	c.mu.Unlock()

	logger.Info("[INFO] Stopping WebSocket metrics collector")

	// Stop system metrics ticker
	close(c.stopCh)
	if c.collectTicker != nil {
		c.collectTicker.Stop()
	}

	// Stop VPN metrics ticker
	close(c.vpnStopCh)
	if c.vpnTicker != nil {
		c.vpnTicker.Stop()
	}
}

// collectAndSend collects system metrics and sends them to gateway
func (c *WSMetricsCollector) collectAndSend() {
	startTime := time.Now()
	logger.Debug("collectAndSend() STARTED at %v", startTime)
	defer func() {
		duration := time.Since(startTime)
		logger.Debug("collectAndSend() COMPLETED - took %v", duration)
	}()

	ctx := context.Background()

	// Collect system metrics
	t1 := time.Now()
	systemMetrics := c.collectSystemMetrics(ctx)
	logger.Debug("collectSystemMetrics took %v", time.Since(t1))

	t2 := time.Now()
	networkMetrics := c.collectNetworkMetrics(ctx)
	logger.Debug("collectNetworkMetrics took %v", time.Since(t2))

	// BULLETPROOF HEALTH CHECK: Collect latencies SYNCHRONOUSLY before getting VPN metrics
	// This ensures all ping results are ready when we build the metrics payload
	t3 := time.Now()
	c.vpnCollector.collectNamespaceLatenciesSync()
	logger.Debug("collectNamespaceLatenciesSync took %v", time.Since(t3))

	// Use cached WireGuard data for efficiency (will use fresh latency data)
	t4 := time.Now()
	c.updateWireGuardCache()
	logger.Debug("updateWireGuardCache took %v", time.Since(t4))

	t5 := time.Now()
	vpnMetrics := c.collectVPNInterfaceMetricsFromCache(ctx)
	logger.Debug("collectVPNInterfaceMetricsFromCache took %v", time.Since(t5))

	// WebSocket collector handles system, network, and VPN interface metrics

	// Create consolidated metrics message with clean JSON structure
	// Mark as cycle_complete=true because we collected latencies synchronously
	consolidatedMetrics := map[string]interface{}{
		"metric_type":    "agent_metrics",
		"timestamp":      time.Now(),
		"agent_id":       c.agentID,
		"location":       c.location,
		"cycle_complete": true, // BULLETPROOF: Latencies collected synchronously
	}

	// Add system metrics
	if systemMetrics != nil {
		consolidatedMetrics["system"] = map[string]interface{}{
			"cpu_usage":          systemMetrics.CPUUsage,
			"memory_usage":       systemMetrics.MemoryUsage,
			"memory_total":       systemMetrics.MemoryTotal,
			"memory_used":        systemMetrics.MemoryUsed,
			"memory_available":   systemMetrics.MemoryAvailable,
			"disk_usage":         systemMetrics.DiskUsage,
			"disk_total":         systemMetrics.DiskTotal,
			"load_average":       systemMetrics.LoadAverage,
			"load_avg_1m":        systemMetrics.LoadAvg1m,
			"load_avg_5m":        systemMetrics.LoadAvg5m,
			"load_avg_15m":       systemMetrics.LoadAvg15m,
			"process_count":      systemMetrics.ProcessCount,
			"uptime_seconds":     systemMetrics.UptimeSeconds,
			"os_name":            systemMetrics.OSName,
			"os_version":         systemMetrics.OSVersion,
			"kernel_version":     systemMetrics.KernelVersion,
			"architecture":       systemMetrics.Architecture,
			"cpu_model":          systemMetrics.CPUModel,
			"cpu_cores":          systemMetrics.CPUCores,
			"cpu_threads":        systemMetrics.CPUThreads,
			"primary_interface":  systemMetrics.PrimaryInterface,
			"root_disk_usage_gb": systemMetrics.RootDiskUsageGB,
			"root_disk_total_gb": systemMetrics.RootDiskTotalGB,
		}
	}

	// Add VPN metrics
	if len(vpnMetrics) > 0 {
		// Calculate totals from VPN interface metrics (from single wg dump)
		totalConnected := 0
		totalPeers := 0
		vpnInterfaces := make([]map[string]interface{}, 0, len(vpnMetrics))

		for _, metric := range vpnMetrics {
			totalConnected += metric.ConnectedPeers
			totalPeers += metric.TotalPeers

			// Convert peer data to interface{} format for JSON
			peersData := make([]map[string]interface{}, len(metric.Peers))
			for i, peer := range metric.Peers {
				peersData[i] = map[string]interface{}{
					"interface_name":  peer.InterfaceName,
					"peer_public_key": peer.PeerPublicKey,
					"peer_endpoint":   peer.PeerEndpoint,
					"allowed_ips":     peer.AllowedIPs,
					"status":          peer.Status,
					"bytes_received":  peer.BytesReceived,
					"bytes_sent":      peer.BytesSent,
					"last_handshake":  peer.LastHandshake,
					"handshake_ago":   peer.HandshakeAgo,
					"latency_ms":      peer.LatencyMs,
					"is_active":       peer.IsActive,
				}
			}

			vpnInterface := map[string]interface{}{
				"name":                metric.InterfaceName,
				"type":                metric.InterfaceType,
				"status":              metric.Status,
				"connected_peers":     metric.ConnectedPeers,
				"total_peers":         metric.TotalPeers,
				"bytes_received":      metric.BytesReceived,
				"bytes_sent":          metric.BytesSent,
				"last_handshake":      metric.LastHandshake,
				"throughput_mbps":     metric.ThroughputMbps,
				"latency_ms":          metric.LatencyMs,
				"packet_loss_percent": metric.PacketLossPercent,
				"peers":               peersData,
			}
			vpnInterfaces = append(vpnInterfaces, vpnInterface)
		}

		// Calculate average latency from interface metrics (consistent source)
		totalLatency := 0.0
		latencyCount := 0
		for _, metric := range vpnMetrics {
			if metric.LatencyMs > 0 {
				totalLatency += metric.LatencyMs
				latencyCount++
			}
		}
		avgLatency := 0.0
		if latencyCount > 0 {
			avgLatency = totalLatency / float64(latencyCount)
		}

		// Get system performance metrics
		throughput := c.calculateRealThroughput()
		packetLoss := c.calculateRealPacketLoss()

		consolidatedMetrics["vpn"] = map[string]interface{}{
			"summary": map[string]interface{}{
				"connected_peers": totalConnected, // Use consistent source from interface metrics
				"total_peers":     totalPeers,     // Use consistent source from interface metrics
				"latency":         avgLatency,     // Use consistent source from interface metrics
				"throughput":      throughput,
				"packet_loss":     packetLoss,
			},
			"interfaces": vpnInterfaces,
			"frag_stats": CollectFragmentationStats(),
		}

	}

	// Add network metrics
	if len(networkMetrics) > 0 {
		networkInterfaces := make([]map[string]interface{}, 0, len(networkMetrics))

		for _, netMetric := range networkMetrics {
			networkInterface := map[string]interface{}{
				"name":             netMetric.InterfaceName,
				"bytes_received":   netMetric.BytesReceived,
				"bytes_sent":       netMetric.BytesSent,
				"packets_received": netMetric.PacketsReceived,
				"packets_sent":     netMetric.PacketsSent,
				"errors_in":        netMetric.ErrorsIn,
				"errors_out":       netMetric.ErrorsOut,
				"drop_in":          netMetric.DropIn,
				"drop_out":         netMetric.DropOut,
				"is_up":            netMetric.IsUp,
			}
			networkInterfaces = append(networkInterfaces, networkInterface)
		}

		consolidatedMetrics["network"] = map[string]interface{}{
			"interfaces": networkInterfaces,
		}
	}

	// Send single consolidated metrics message
	_ = c.wsAgent.SendMetrics(consolidatedMetrics)

	// WebSocket collector only handles system metrics - VPN metrics are handled by VPN metrics collector exclusively
}

// collectAndSendSystemMetrics collects and sends system + network metrics only
func (c *WSMetricsCollector) collectAndSendSystemMetrics() {
	startTime := time.Now()
	logger.Debug("collectAndSendSystemMetrics() STARTED at %v", startTime)
	defer func() {
		duration := time.Since(startTime)
		logger.Debug("collectAndSendSystemMetrics() COMPLETED - took %v", duration)
	}()

	ctx := context.Background()

	// Collect system metrics
	systemMetrics := c.collectSystemMetrics(ctx)

	// Collect network metrics
	networkMetrics := c.collectNetworkMetrics(ctx)

	// Create metrics message with system + network only
	consolidatedMetrics := map[string]interface{}{
		"metric_type": "agent_metrics",
		"timestamp":   time.Now(),
		"agent_id":    c.agentID,
		"location":    c.location,
	}

	// Add system metrics
	if systemMetrics != nil {
		consolidatedMetrics["system"] = map[string]interface{}{
			"cpu_usage":          systemMetrics.CPUUsage,
			"memory_usage":       systemMetrics.MemoryUsage,
			"memory_total":       systemMetrics.MemoryTotal,
			"memory_used":        systemMetrics.MemoryUsed,
			"memory_available":   systemMetrics.MemoryAvailable,
			"disk_usage":         systemMetrics.DiskUsage,
			"disk_total":         systemMetrics.DiskTotal,
			"load_average":       systemMetrics.LoadAverage,
			"load_avg_1m":        systemMetrics.LoadAvg1m,
			"load_avg_5m":        systemMetrics.LoadAvg5m,
			"load_avg_15m":       systemMetrics.LoadAvg15m,
			"process_count":      systemMetrics.ProcessCount,
			"uptime_seconds":     systemMetrics.UptimeSeconds,
			"os_name":            systemMetrics.OSName,
			"os_version":         systemMetrics.OSVersion,
			"kernel_version":     systemMetrics.KernelVersion,
			"architecture":       systemMetrics.Architecture,
			"cpu_model":          systemMetrics.CPUModel,
			"cpu_cores":          systemMetrics.CPUCores,
			"cpu_threads":        systemMetrics.CPUThreads,
			"primary_interface":  systemMetrics.PrimaryInterface,
			"root_disk_usage_gb": systemMetrics.RootDiskUsageGB,
			"root_disk_total_gb": systemMetrics.RootDiskTotalGB,
		}
	}

	// Add network metrics
	if len(networkMetrics) > 0 {
		networkInterfaces := make([]map[string]interface{}, 0, len(networkMetrics))

		for _, netMetric := range networkMetrics {
			networkInterface := map[string]interface{}{
				"name":             netMetric.InterfaceName,
				"bytes_received":   netMetric.BytesReceived,
				"bytes_sent":       netMetric.BytesSent,
				"packets_received": netMetric.PacketsReceived,
				"packets_sent":     netMetric.PacketsSent,
				"errors_in":        netMetric.ErrorsIn,
				"errors_out":       netMetric.ErrorsOut,
				"drop_in":          netMetric.DropIn,
				"drop_out":         netMetric.DropOut,
				"is_up":            netMetric.IsUp,
			}
			networkInterfaces = append(networkInterfaces, networkInterface)
		}

		consolidatedMetrics["network"] = map[string]interface{}{
			"interfaces": networkInterfaces,
		}
	}

	// Send system + network metrics (VPN metrics sent separately by VPN ticker)
	_ = c.wsAgent.SendMetrics(consolidatedMetrics)
}

// collectAndSendVPNMetrics collects and sends VPN metrics only
func (c *WSMetricsCollector) collectAndSendVPNMetrics() {
	startTime := time.Now()
	logger.Info("collectAndSendVPNMetrics() STARTED")
	defer func() {
		duration := time.Since(startTime)
		logger.Info("collectAndSendVPNMetrics() COMPLETED - took %v", duration)
	}()

	ctx := context.Background()

	// BULLETPROOF HEALTH CHECK: Collect latencies SYNCHRONOUSLY before getting VPN metrics
	// This ensures all ping results are available when we collect metrics
	logger.Info("collectAndSendVPNMetrics() -> calling collectNamespaceLatenciesSync() FIRST")
	c.vpnCollector.collectNamespaceLatenciesSync()
	logger.Info("collectAndSendVPNMetrics() -> collectNamespaceLatenciesSync() COMPLETE")

	// Update WireGuard cache (will now have fresh latency data)
	logger.Info("collectAndSendVPNMetrics() -> calling updateWireGuardCache()")
	c.updateWireGuardCache()
	logger.Info("collectAndSendVPNMetrics() -> updateWireGuardCache() done")

	// Collect VPN metrics from cache (parallel with batched latency collection)
	logger.Info("collectAndSendVPNMetrics() -> calling collectVPNInterfaceMetricsFromCache()")
	vpnMetrics := c.collectVPNInterfaceMetricsFromCache(ctx)
	logger.Info("collectAndSendVPNMetrics() -> got %d VPN metrics", len(vpnMetrics))

	if len(vpnMetrics) == 0 {
		// No VPN metrics to send
		logger.Info("collectAndSendVPNMetrics() - No VPN metrics collected, skipping send")
		return
	}

	logger.Info("collectAndSendVPNMetrics() - Collected %d VPN interface metrics", len(vpnMetrics))

	// Create consolidated metrics message for VPN only
	// BULLETPROOF: cycle_complete=true because latencies were collected synchronously
	consolidatedMetrics := map[string]interface{}{
		"metric_type":    "agent_metrics",
		"timestamp":      time.Now(),
		"agent_id":       c.agentID,
		"location":       c.location,
		"cycle_complete": true, // BULLETPROOF: All latencies collected before sending
	}

	// Calculate totals from VPN interface metrics
	totalConnected := 0
	totalPeers := 0
	vpnInterfaces := make([]map[string]interface{}, 0, len(vpnMetrics))

	for _, metric := range vpnMetrics {
		totalConnected += metric.ConnectedPeers
		totalPeers += metric.TotalPeers

		// Convert peer data to interface{} format for JSON
		peersData := make([]map[string]interface{}, len(metric.Peers))
		for i, peer := range metric.Peers {
			peersData[i] = map[string]interface{}{
				"interface_name":  peer.InterfaceName,
				"peer_public_key": peer.PeerPublicKey,
				"peer_endpoint":   peer.PeerEndpoint,
				"allowed_ips":     peer.AllowedIPs,
				"status":          peer.Status,
				"bytes_received":  peer.BytesReceived,
				"bytes_sent":      peer.BytesSent,
				"last_handshake":  peer.LastHandshake,
				"handshake_ago":   peer.HandshakeAgo,
				"latency_ms":      peer.LatencyMs,
				"is_active":       peer.IsActive,
			}
		}

		vpnInterface := map[string]interface{}{
			"name":                metric.InterfaceName,
			"type":                metric.InterfaceType,
			"status":              metric.Status,
			"connected_peers":     metric.ConnectedPeers,
			"total_peers":         metric.TotalPeers,
			"bytes_received":      metric.BytesReceived,
			"bytes_sent":          metric.BytesSent,
			"last_handshake":      metric.LastHandshake,
			"throughput_mbps":     metric.ThroughputMbps,
			"latency_ms":          metric.LatencyMs,
			"packet_loss_percent": metric.PacketLossPercent,
			"peers":               peersData,
		}
		vpnInterfaces = append(vpnInterfaces, vpnInterface)
	}

	// Calculate average latency
	totalLatency := 0.0
	latencyCount := 0
	for _, metric := range vpnMetrics {
		if metric.LatencyMs > 0 {
			totalLatency += metric.LatencyMs
			latencyCount++
		}
	}
	avgLatency := 0.0
	if latencyCount > 0 {
		avgLatency = totalLatency / float64(latencyCount)
	}

	// Get system performance metrics
	throughput := c.calculateRealThroughput()
	packetLoss := c.calculateRealPacketLoss()

	consolidatedMetrics["vpn"] = map[string]interface{}{
		"summary": map[string]interface{}{
			"connected_peers": totalConnected,
			"total_peers":     totalPeers,
			"latency":         avgLatency,
			"throughput":      throughput,
			"packet_loss":     packetLoss,
		},
		"interfaces": vpnInterfaces,
		"frag_stats": CollectFragmentationStats(),
	}

	// Send VPN metrics
	logger.Info("collectAndSendVPNMetrics() - SENDING VPN metrics: connected_peers=%d, total_peers=%d", totalConnected, totalPeers)
	err := c.wsAgent.SendMetrics(consolidatedMetrics)
	if err != nil {
		logger.Error("collectAndSendVPNMetrics() - FAILED to send: %v", err)
	} else {
		logger.Info("collectAndSendVPNMetrics() - SENT successfully")
	}
}

// UpdateVPNInterval updates the VPN metrics collection interval at runtime
// This is called when the Gateway sends updated wireguard_monitor_interval via WebSocket
func (c *WSMetricsCollector) UpdateVPNInterval(newInterval time.Duration) {
	logger.Info("Updating VPN metrics interval to %v", newInterval)

	// Reset ticker with new interval (keeps same channel, so goroutine keeps working)
	if c.vpnTicker != nil {
		c.vpnTicker.Reset(newInterval)
	} else {
		// Ticker not yet created, create new one
		c.vpnTicker = time.NewTicker(newInterval)
	}

	logger.Info("VPN metrics interval updated to %v", newInterval)
}

// UpdateSystemInterval updates the system metrics collection interval at runtime
func (c *WSMetricsCollector) UpdateSystemInterval(newInterval time.Duration) {
	logger.Info("Updating System metrics interval to %v", newInterval)

	// Reset ticker with new interval (keeps same channel, so goroutine keeps working)
	if c.collectTicker != nil {
		c.collectTicker.Reset(newInterval)
	} else {
		// Ticker not yet created, create new one
		c.collectTicker = time.NewTicker(newInterval)
	}

	logger.Info("System metrics interval updated to %v", newInterval)
}
