package main

import (
	"context"
	"log"
	"time"
)

// WSMetricsCollector collects metrics and sends them via WebSocket
type WSMetricsCollector struct {
	agentID       string
	location      string
	wsAgent       *WebSocketAgent
	vpnManager    VPNManagerInterface  // Add VPN manager for interface stats
	vpnCollector  *VPNMetricsCollector // Comprehensive VPN metrics collector
	collectTicker *time.Ticker
	stopCh        chan bool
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
	}
}

// Start starts the metrics collection
func (c *WSMetricsCollector) Start() {
	// log.Printf("Starting WebSocket metrics collector for agent %s", c.agentID)

	interval := getMetricsCollectionInterval()
	c.collectTicker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-c.collectTicker.C:
				c.collectAndSend()
			case <-c.stopCh:
				return
			}
		}
	}()
}

// Stop stops the metrics collection
func (c *WSMetricsCollector) Stop() {
	// log.Println("Stopping WebSocket metrics collector")
	close(c.stopCh)
	if c.collectTicker != nil {
		c.collectTicker.Stop()
	}
}

// collectAndSend collects system metrics and sends them to gateway
func (c *WSMetricsCollector) collectAndSend() {
	startTime := time.Now()
	log.Printf("[DEBUG] collectAndSend() STARTED at %v", startTime)
	defer func() {
		duration := time.Since(startTime)
		log.Printf("[DEBUG] collectAndSend() COMPLETED - took %v", duration)
	}()

	ctx := context.Background()

	// Collect system metrics
	t1 := time.Now()
	systemMetrics := c.collectSystemMetrics(ctx)
	log.Printf("[DEBUG] collectSystemMetrics took %v", time.Since(t1))

	t2 := time.Now()
	networkMetrics := c.collectNetworkMetrics(ctx)
	log.Printf("[DEBUG] collectNetworkMetrics took %v", time.Since(t2))

	// Use cached WireGuard data for efficiency
	t3 := time.Now()
	c.updateWireGuardCache()
	log.Printf("[DEBUG] updateWireGuardCache took %v", time.Since(t3))

	t4 := time.Now()
	vpnMetrics := c.collectVPNInterfaceMetricsFromCache(ctx)
	log.Printf("[DEBUG] collectVPNInterfaceMetricsFromCache took %v", time.Since(t4))

	// WebSocket collector handles system, network, and VPN interface metrics

	// Create consolidated metrics message with clean JSON structure
	consolidatedMetrics := map[string]interface{}{
		"metric_type": "agent_metrics",
		"timestamp":   time.Now(),
		"agent_id":    c.agentID,
		"location":    c.location,
	}

	// Add system metrics
	if systemMetrics != nil {
		consolidatedMetrics["system"] = map[string]interface{}{
			"cpu_usage":           systemMetrics.CPUUsage,
			"memory_usage":        systemMetrics.MemoryUsage,
			"memory_total":        systemMetrics.MemoryTotal,
			"disk_usage":          systemMetrics.DiskUsage,
			"disk_total":          systemMetrics.DiskTotal,
			"load_average":        systemMetrics.LoadAverage,
			"load_avg_1m":         systemMetrics.LoadAvg1m,
			"load_avg_5m":         systemMetrics.LoadAvg5m,
			"load_avg_15m":        systemMetrics.LoadAvg15m,
			"process_count":       systemMetrics.ProcessCount,
			"uptime_seconds":      systemMetrics.UptimeSeconds,
			"os_name":             systemMetrics.OSName,
			"os_version":          systemMetrics.OSVersion,
			"kernel_version":      systemMetrics.KernelVersion,
			"architecture":        systemMetrics.Architecture,
			"cpu_model":           systemMetrics.CPUModel,
			"cpu_cores":           systemMetrics.CPUCores,
			"cpu_threads":         systemMetrics.CPUThreads,
			"primary_interface":   systemMetrics.PrimaryInterface,
			"root_disk_usage_gb":  systemMetrics.RootDiskUsageGB,
			"root_disk_total_gb":  systemMetrics.RootDiskTotalGB,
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
			}
			networkInterfaces = append(networkInterfaces, networkInterface)
		}

		consolidatedMetrics["network"] = map[string]interface{}{
			"interfaces": networkInterfaces,
		}
	}

	// Send single consolidated metrics message
	c.wsAgent.SendMetrics(consolidatedMetrics)

	// WebSocket collector only handles system metrics - VPN metrics are handled by VPN metrics collector exclusively
}












