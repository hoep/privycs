package vpn

import (
	"fmt"
	"time"
)

// Initialize config loader for fallback targets
var vpnConfigLoader = NewConfigLoader()

// Global variables for VPN metrics
var (
	lastTrafficBytes     = uint64(0)
	lastTrafficTime      = time.Now()
	globalMetricsService *MetricsWebSocketService
)

// resetThroughputState resets the global throughput calculation state (for testing)
func resetThroughputState() {
	lastVPNTotal = 0
	lastVPNTimestamp = time.Time{}
}

// getVPNMetrics collects VPN-specific metrics
func (ws *MetricsWebSocketService) getVPNMetrics() VPNMetrics {
	interfaces := ws.getVPNInterfaceMetrics()
	traffic := ws.getVPNTrafficMetrics()
	performance := ws.getVPNPerformanceMetrics()

	totalPeers := 0
	activePeers := 0

	for _, iface := range interfaces {
		totalPeers += iface.TotalPeers
		if iface.Status == "active" {
			activePeers += iface.ConnectedPeers
		}
	}

	metrics := VPNMetrics{
		ActiveConnections: activePeers,
		TotalPeers:        totalPeers,
		Interfaces:        interfaces,
		Traffic:           traffic,
		Performance:       performance,
	}

	// Cache good metrics and use cache if current metrics are zero
	metricsCacheMutex.Lock()
	defer metricsCacheMutex.Unlock()

	// If we have valid metrics, cache them
	if activePeers > 0 || totalPeers > 0 || traffic.TotalRxBytes > 0 || traffic.TotalTxBytes > 0 {
		lastKnownVPNMetrics = &metrics
	} else if lastKnownVPNMetrics != nil {
		// Use cached metrics if current ones are all zero
		return *lastKnownVPNMetrics
	}

	return metrics
}

// GetLastVPNLatency returns the last calculated VPN latency
func GetLastVPNLatency() int {
	return lastVPNLatency
}

// GetCurrentTrafficMetrics returns current traffic metrics for external use
func (ws *MetricsWebSocketService) GetCurrentTrafficMetrics() map[string]interface{} {
	traffic := ws.getVPNTrafficMetrics()
	result := make(map[string]interface{})

	result["rx_bytes"] = traffic.TotalRxBytes
	result["tx_bytes"] = traffic.TotalTxBytes
	result["throughput_mbps"] = traffic.ThroughputMbps
	// Format throughput for display
	if traffic.ThroughputMbps < 1.0 {
		result["throughput_display"] = fmt.Sprintf("%.1f KB/s", traffic.ThroughputMbps*1024)
	} else {
		result["throughput_display"] = fmt.Sprintf("%.1f MB/s", traffic.ThroughputMbps)
	}

	return result
}

// GetCurrentPerformanceMetrics returns current performance metrics for external use
func (ws *MetricsWebSocketService) GetCurrentPerformanceMetrics() map[string]interface{} {
	perf := ws.getVPNPerformanceMetrics()
	result := make(map[string]interface{})

	// Use the global last known latency which is updated regularly
	result["latency"] = float64(lastVPNLatency)
	result["packet_loss"] = perf.PacketLossPercent
	result["availability"] = perf.AvailabilityPercent

	return result
}
