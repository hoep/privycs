package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Previous network bytes for throughput delta calculation
var lastNetworkBytes map[string]uint64 = make(map[string]uint64)
var lastThroughputTime time.Time

// calculateAverageLatency calculates average latency from peer latency data
func (c *WSMetricsCollector) calculateAverageLatency(peerLatencies map[string]interface{}) float64 {
	if peerLatencies == nil || len(peerLatencies) == 0 {
		return 0.0
	}

	// Check if data is already nested under "peer_latencies"
	var latenciesMap map[string]float64
	var ok bool

	// Try nested structure first
	if latenciesData, exists := peerLatencies["peer_latencies"]; exists {
		latenciesMap, ok = latenciesData.(map[string]float64)
	}

	// If not found in nested structure, check if peerLatencies contains direct float64 values
	if !ok {
		latenciesMap = make(map[string]float64)
		for key, value := range peerLatencies {
			if latency, isFloat := value.(float64); isFloat {
				latenciesMap[key] = latency
			}
		}
		ok = len(latenciesMap) > 0
	}

	if len(latenciesMap) == 0 {
		return 0.0
	}

	var totalLatency float64
	var count int

	for _, latency := range latenciesMap {
		if latency > 0 {
			totalLatency += latency
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	return totalLatency / float64(count)
}

// calculatePacketLoss calculates packet loss percentage from interface data
func (c *WSMetricsCollector) calculatePacketLoss(packetLossData map[string]interface{}) float64 {
	if packetLossData == nil || len(packetLossData) == 0 {
		return 0.0
	}

	// Extract the actual packet loss map from the nested structure
	lossData, ok := packetLossData["interface_packet_loss"]
	if !ok {
		return 0.0
	}

	lossMap, ok := lossData.(map[string]float64)
	if !ok {
		return 0.0
	}

	var totalLoss float64
	var count int

	for _, loss := range lossMap {
		if loss >= 0 {
			totalLoss += loss
			count++
		}
	}

	if count == 0 {
		return 0.0
	}

	return totalLoss / float64(count)
}

// calculateRealThroughput calculates actual network throughput delta for WireGuard interfaces
func (c *WSMetricsCollector) calculateRealThroughput() string {
	file, err := os.Open("/proc/net/dev") // #nosec G304 -- static system proc path
	if err != nil {
		return "0 B/s"
	}
	defer func() {
		if err := file.Close(); err != nil {
			// Failed to close file
		}
	}()

	currentBytes := make(map[string]uint64)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.Contains(line, "wg") {
			fields := strings.Fields(line)
			if len(fields) >= 10 {
				interfaceName := strings.TrimSuffix(fields[0], ":")
				if strings.HasPrefix(interfaceName, "wg") {
					rxBytes, _ := strconv.ParseUint(fields[1], 10, 64)
					txBytes, _ := strconv.ParseUint(fields[9], 10, 64)
					currentBytes[interfaceName] = rxBytes + txBytes
				}
			}
		}
	}

	now := time.Now()
	if lastThroughputTime.IsZero() {
		lastThroughputTime = now
		lastNetworkBytes = currentBytes
		return "0 B/s"
	}

	timeDelta := now.Sub(lastThroughputTime).Seconds()
	if timeDelta < 1.0 {
		return "0 B/s"
	}

	var totalBytesDelta uint64
	for ifName, currentBytesValue := range currentBytes {
		if lastBytes, exists := lastNetworkBytes[ifName]; exists {
			if currentBytesValue >= lastBytes {
				totalBytesDelta += currentBytesValue - lastBytes
			} else {
				// Handle counter wrap-around or interface reset
				totalBytesDelta += currentBytesValue
			}
		}
	}

	// Update for next calculation
	lastThroughputTime = now
	lastNetworkBytes = currentBytes

	throughputBps := float64(totalBytesDelta) / timeDelta

	if throughputBps > 1024*1024 {
		return fmt.Sprintf("%.1f MB/s", throughputBps/1024.0/1024.0)
	} else if throughputBps > 1024 {
		return fmt.Sprintf("%.1f KB/s", throughputBps/1024.0)
	}
	return fmt.Sprintf("%.0f B/s", throughputBps)
}

// calculateRealPacketLoss calculates actual packet loss percentage
func (c *WSMetricsCollector) calculateRealPacketLoss() string {
	interfaceStats := c.collectInterfacePacketLoss()
	if packetLossMap, ok := interfaceStats["interface_packet_loss"].(map[string]float64); ok {
		var totalLoss float64
		var interfaceCount int

		for _, loss := range packetLossMap {
			totalLoss += loss
			interfaceCount++
		}

		if interfaceCount > 0 {
			avgLoss := totalLoss / float64(interfaceCount)
			return fmt.Sprintf("%.1f%%", avgLoss)
		}
	}
	return "0.0%"
}
