package vpn

// GetTrafficMetrics returns current VPN traffic metrics
func (avm *AgentVPNManager) GetTrafficMetrics() map[string]interface{} {
	// Get the global metrics service instance if available
	if globalMetricsService != nil {
		return globalMetricsService.GetCurrentTrafficMetrics()
	}

	// Return empty if not available
	return map[string]interface{}{
		"throughput_display": "0 B/s",
		"rx_bytes":           0,
		"tx_bytes":           0,
	}
}

// GetPerformanceMetrics returns current VPN performance metrics
func (avm *AgentVPNManager) GetPerformanceMetrics() map[string]interface{} {
	// Get the global metrics service instance if available
	if globalMetricsService != nil {
		return globalMetricsService.GetCurrentPerformanceMetrics()
	}

	// Use the last known global latency
	return map[string]interface{}{
		"latency":      float64(GetLastVPNLatency()),
		"packet_loss":  0.0,
		"availability": 100.0,
	}
}
