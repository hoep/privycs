package main

import (
	"fmt"
	"math"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// getMetricValue returns Agent's formatted value if available, otherwise returns fallback
func getMetricValue(vpnData map[string]interface{}, key string, fallback interface{}) interface{} {

	// First check root level
	if value, exists := vpnData[key]; exists && value != nil {
		// Skip null/nil values
		if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
			logger.Info("Found '%s' at root level: %s", key, strVal)
			return value
		}
	}

	// Check nested under "data" key
	if dataMap, ok := vpnData["data"].(map[string]interface{}); ok {
		logger.Info("Checking data level for '%s'", key)
		logger.Info("Available keys in dataMap: %v", func() []string {
			keys := []string{}
			for k := range dataMap {
				keys = append(keys, k)
			}
			return keys
		}())
		if value, exists := dataMap[key]; exists && value != nil {
			// Skip null/nil values
			if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
				logger.Info("Found '%s' at data level: %s", key, strVal)
				return value
			}
		}

		// Check double-nested under "data.data" key (Agent wraps in extra data layer)
		if innerDataMap, ok := dataMap["data"].(map[string]interface{}); ok {
			logger.Info("Checking data.data level for '%s'", key)
			if value, exists := innerDataMap[key]; exists && value != nil {
				// Skip null/nil values
				if strVal, ok := value.(string); ok && strVal != "" && strVal != "<nil>" {
					logger.Info("Found '%s' at data.data level: %s", key, strVal)
					return value
				}
			}
		}
	}

	logger.Info("Could not find valid '%s', using fallback: %v", key, fallback)
	// Return fallback calculated value
	return fallback
}

// calculateFrontendMetrics processes raw VPN performance data from Agent
func (g *Gateway) calculateFrontendMetrics(performance, traffic map[string]interface{}, vpnData map[string]interface{}) map[string]interface{} {
	metrics := map[string]interface{}{
		"throughput":  "0 B/s",
		"packet_loss": "0%",
		// Don't set default latency - only set if we have valid measurements
	}

	// Check if Agent already provides formatted values - if so, don't override them
	agentHasLatency := getMetricValue(vpnData, "latency", nil) != nil
	agentHasPacketLoss := getMetricValue(vpnData, "packet_loss", nil) != nil
	agentHasThroughput := getMetricValue(vpnData, "throughput", nil) != nil

	logger.Info("Agent formatted values check: latency=%v, packet_loss=%v, throughput=%v", agentHasLatency, agentHasPacketLoss, agentHasThroughput)

	// Extract traffic data for throughput calculation
	if traffic != nil {
		if interfacesRaw, exists := traffic["interfaces"]; exists {
			// Handle nested interfaces structure: map[interfaces:map[wgMobile1:...]]
			var interfaces map[string]interface{}
			if nestedInterfaces, ok := interfacesRaw.(map[string]interface{}); ok {
				if innerInterfaces, exists := nestedInterfaces["interfaces"]; exists {
					if innerMap, ok := innerInterfaces.(map[string]interface{}); ok {
						interfaces = innerMap
					}
				} else {
					interfaces = nestedInterfaces
				}
			}

			if interfaces != nil {
				totalRxBytes := uint64(0)
				totalTxBytes := uint64(0)

				for _, ifaceData := range interfaces {
					if ifaceMap, ok := ifaceData.(map[string]interface{}); ok {
						if rxBytes, exists := ifaceMap["rx_bytes"]; exists {
							// Handle both uint64 and float64 from JSON
							if rx, ok := rxBytes.(uint64); ok {
								totalRxBytes += rx
							} else if rxFloat, ok := rxBytes.(float64); ok {
								totalRxBytes += uint64(rxFloat)
							}
						}
						if txBytes, exists := ifaceMap["tx_bytes"]; exists {
							// Handle both uint64 and float64 from JSON
							if tx, ok := txBytes.(uint64); ok {
								totalTxBytes += tx
							} else if txFloat, ok := txBytes.(float64); ok {
								totalTxBytes += uint64(txFloat)
							}
						}
					}
				}

				// Calculate throughput rate using historical data only if Agent doesn't provide formatted value
				if !agentHasThroughput {
					throughputRate := g.calculateThroughputRate(totalRxBytes, totalTxBytes)
					metrics["throughput"] = throughputRate
					logger.Info("Gateway calculated throughput: %s", throughputRate)
				} else {
					logger.Info("Skipping throughput calculation - Agent has formatted value")
				}
			}
		}
	}

	// Extract packet loss data
	if performance != nil {
		if packetLossRaw, exists := performance["interface_packet_loss"]; exists {
			// Handle nested structure: map[interface_packet_loss:map[wgMobile1:0.30]]
			var packetLossMap map[string]float64
			if nestedPacketLoss, ok := packetLossRaw.(map[string]interface{}); ok {
				if innerPacketLoss, exists := nestedPacketLoss["interface_packet_loss"]; exists {
					if innerMap, ok := innerPacketLoss.(map[string]interface{}); ok {
						packetLossMap = make(map[string]float64)
						for k, v := range innerMap {
							if lossFloat, ok := v.(float64); ok {
								packetLossMap[k] = lossFloat
							}
						}
					}
				} else if directMap, ok := packetLossRaw.(map[string]float64); ok {
					packetLossMap = directMap
				}
			}

			if packetLossMap != nil {
				totalLoss := float64(0)
				interfaceCount := 0

				for _, loss := range packetLossMap {
					totalLoss += loss
					interfaceCount++
				}

				if interfaceCount > 0 && !agentHasPacketLoss {
					avgLoss := totalLoss / float64(interfaceCount)
					metrics["packet_loss"] = fmt.Sprintf("%.1f%%", avgLoss)
					logger.Info("Gateway calculated packet_loss: %.1f%%", avgLoss)
				} else if agentHasPacketLoss {
					logger.Info("Skipping packet_loss calculation - Agent has formatted value")
				}
			}
		}
	}

	// Extract latency data
	if performance != nil {
		if latenciesRaw, exists := performance["peer_latencies"]; exists {
			// Handle nested structure: map[peer_latencies:map[10.100.110.3:46.1]]
			var latenciesMap map[string]float64
			if nestedLatencies, ok := latenciesRaw.(map[string]interface{}); ok {
				if innerLatencies, exists := nestedLatencies["peer_latencies"]; exists {
					if innerMap, ok := innerLatencies.(map[string]interface{}); ok {
						latenciesMap = make(map[string]float64)
						for k, v := range innerMap {
							if latFloat, ok := v.(float64); ok {
								latenciesMap[k] = latFloat
							}
						}
					}
				} else if directMap, ok := latenciesRaw.(map[string]float64); ok {
					latenciesMap = directMap
				}
			}

			if latenciesMap != nil && len(latenciesMap) > 0 {
				// Calculate average from individual peer latencies
				totalLatency := float64(0)
				peerCount := 0

				for _, latency := range latenciesMap {
					// Skip unrealistic latency values (> 200ms, < 1ms) - filter out high outliers
					if latency > 1.0 && latency < 200.0 {
						totalLatency += latency
						peerCount++
					}
				}

				if peerCount > 0 && !agentHasLatency {
					avgLatency := totalLatency / float64(peerCount)
					metrics["latency"] = fmt.Sprintf("%.1f ms", avgLatency)
					logger.Info("Gateway calculated latency: %.1f ms", avgLatency)
				} else if agentHasLatency {
					logger.Info("Skipping latency calculation - Agent has formatted value")
				}
			}
		}
	}

	return metrics
}

// formatBytes converts bytes to human-readable format
func (g *Gateway) formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// formatBytesPerSecond formats bytes per second in human readable format
func formatBytesPerSecond(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B/s", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB/s", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// calculateThroughputRate calculates throughput rate from current and historical data
func (g *Gateway) calculateThroughputRate(currentRxBytes, currentTxBytes uint64) string {
	const agentKey = "vpn-total" // Use single key for all VPN traffic
	currentTime := time.Now()

	g.throughputMutex.Lock()
	defer g.throughputMutex.Unlock()

	// Get previous data
	previousData, exists := g.throughputHistory[agentKey]
	if !exists {
		// First measurement - store current values and return 0
		g.throughputHistory[agentKey] = &ThroughputData{
			TotalRxBytes: currentRxBytes,
			TotalTxBytes: currentTxBytes,
			Timestamp:    currentTime,
		}
		return "0 B/s"
	}

	// Calculate time difference
	timeDelta := currentTime.Sub(previousData.Timestamp).Seconds()
	if timeDelta < 1.0 {
		// Too short interval, return previous rate or 0
		return "0 B/s"
	}

	// Safe conversion with saturation for byte counters
	saturateUint64 := func(val uint64) int64 {
		if val > math.MaxInt64 {
			return math.MaxInt64
		}
		return int64(val)
	}

	// Calculate byte differences with safe conversion
	rxDelta := saturateUint64(currentRxBytes) - saturateUint64(previousData.TotalRxBytes)
	txDelta := saturateUint64(currentTxBytes) - saturateUint64(previousData.TotalTxBytes)

	// Handle counter resets (should be rare)
	if rxDelta < 0 {
		rxDelta = 0
	}
	if txDelta < 0 {
		txDelta = 0
	}

	// Calculate total throughput rate (RX + TX bytes per second)
	totalDelta := rxDelta + txDelta
	throughputBytesPerSecond := float64(totalDelta) / timeDelta

	// Update stored data for next calculation
	g.throughputHistory[agentKey] = &ThroughputData{
		TotalRxBytes: currentRxBytes,
		TotalTxBytes: currentTxBytes,
		Timestamp:    currentTime,
	}

	// Format as human readable rate
	return formatBytesPerSecond(int64(throughputBytesPerSecond))
}
