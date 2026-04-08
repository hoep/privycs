package vpn

import (
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// getVPNPerformanceMetrics calculates VPN performance indicators
func (ws *MetricsWebSocketService) getVPNPerformanceMetrics() VPNPerformanceMetrics {
	// Real packet loss calculation from interface statistics
	packetLoss := ws.calculateRealPacketLoss()

	latency := ws.calculateAverageLatency()

	return VPNPerformanceMetrics{
		LatencyMs:           float64(latency),
		PacketLossPercent:   packetLoss,
		AvailabilityPercent: ws.calculateAvailability(),
		ConnectionStability: ws.determineStability(packetLoss),
	}
}

// calculateRealPacketLoss calculates real packet loss from WireGuard interface error statistics
func (ws *MetricsWebSocketService) calculateRealPacketLoss() float64 {
	currentTime := time.Now()

	// Check if we should use cached value (within 5 seconds)
	metricsCacheMutex.RLock()
	if !lastPacketLossTime.IsZero() && currentTime.Sub(lastPacketLossTime) < 5*time.Second && lastKnownPacketLoss > 0 {
		cachedValue := lastKnownPacketLoss
		metricsCacheMutex.RUnlock()
		return cachedValue
	}
	metricsCacheMutex.RUnlock()

	// Read /proc/net/dev directly (no shell) and calculate packet loss for wg interfaces
	procData, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		// Return cached value if available
		metricsCacheMutex.RLock()
		if lastKnownPacketLoss > 0 {
			cachedValue := lastKnownPacketLoss
			metricsCacheMutex.RUnlock()
			return cachedValue
		}
		metricsCacheMutex.RUnlock()
		return 0.0
	}

	var totalErrors, totalPackets float64
	for _, line := range strings.Split(string(procData), "\n") {
		if !strings.Contains(line, "wg") {
			continue
		}
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 11 {
			continue
		}
		rxErrs, _ := strconv.ParseFloat(fields[3], 64)
		txErrs, _ := strconv.ParseFloat(fields[11], 64)
		rxPkts, _ := strconv.ParseFloat(fields[2], 64)
		txPkts, _ := strconv.ParseFloat(fields[10], 64)
		totalErrors += rxErrs + txErrs
		totalPackets += rxPkts + txPkts
	}

	var packetLoss float64
	if totalPackets > 0 {
		packetLoss = (totalErrors / totalPackets) * 100
	}
	if err != nil {
		// Return cached value if available
		metricsCacheMutex.RLock()
		if lastKnownPacketLoss > 0 {
			cachedValue := lastKnownPacketLoss
			metricsCacheMutex.RUnlock()
			return cachedValue
		}
		metricsCacheMutex.RUnlock()
		return 0.0
	}

	result := math.Max(0, math.Min(100, math.Round(packetLoss*10)/10))

	// Cache the result if it's valid (> 0)
	if result > 0 {
		metricsCacheMutex.Lock()
		lastKnownPacketLoss = result
		lastPacketLossTime = currentTime
		metricsCacheMutex.Unlock()
	} else if result == 0 {
		// If current is 0, use cached if available
		metricsCacheMutex.RLock()
		if lastKnownPacketLoss > 0 && currentTime.Sub(lastPacketLossTime) < 30*time.Second {
			cachedValue := lastKnownPacketLoss
			metricsCacheMutex.RUnlock()
			return cachedValue
		}
		metricsCacheMutex.RUnlock()
	}

	return result
}

// calculatePacketLossPerInterface calculates packet loss for each WireGuard interface
func (ws *MetricsWebSocketService) calculatePacketLossPerInterface() map[string]float64 {
	// Read /proc/net/dev directly (no shell)
	procData, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return make(map[string]float64)
	}

	interfacePacketLoss := make(map[string]float64)
	var lines []string
	for _, line := range strings.Split(string(procData), "\n") {
		if strings.Contains(line, "wg") {
			lines = append(lines, line)
		}
	}

	for _, line := range lines {
		if line == "" {
			continue
		}

		// Parse /proc/net/dev format: interface: rxBytes rxPackets rxErrs ... txBytes txPackets txErrs ...
		fields := strings.Fields(line)
		if len(fields) < 11 {
			continue
		}

		interfaceName := strings.TrimSuffix(fields[0], ":")
		if !strings.HasPrefix(interfaceName, "wg") {
			continue
		}

		// RX: bytes=1, packets=2, errs=3, drop=4, fifo=5, frame=6, compressed=7, multicast=8
		// TX: bytes=9, packets=10, errs=11, drop=12, fifo=13, colls=14, carrier=15, compressed=16
		rxPackets, rxErr1 := strconv.ParseFloat(fields[2], 64)  // RX packets
		rxErrors, rxErr2 := strconv.ParseFloat(fields[3], 64)   // RX errors
		txPackets, txErr1 := strconv.ParseFloat(fields[10], 64) // TX packets
		txErrors, txErr2 := strconv.ParseFloat(fields[11], 64)  // TX errors

		if rxErr1 != nil || rxErr2 != nil || txErr1 != nil || txErr2 != nil {
			continue
		}

		totalPackets := rxPackets + txPackets
		totalErrors := rxErrors + txErrors

		var packetLoss float64
		if totalPackets > 0 {
			packetLoss = (totalErrors / totalPackets) * 100
		}

		// Round to 1 decimal place and limit to 0-100%
		packetLoss = math.Max(0, math.Min(100, math.Round(packetLoss*10)/10))
		interfacePacketLoss[interfaceName] = packetLoss

		//	interfaceName, totalPackets, totalErrors, packetLoss)
	}

	return interfacePacketLoss
}

// calculateAvailability calculates VPN availability percentage
func (ws *MetricsWebSocketService) calculateAvailability() float64 {
	// Simple availability check - if we can query interfaces, it's available
	interfaces := ws.getVPNInterfaceMetrics()
	if len(interfaces) > 0 {
		return 99.9 // High availability if interfaces are responding
	}
	return 0.0
}

// determineStability determines connection stability based on packet loss
func (ws *MetricsWebSocketService) determineStability(packetLoss float64) string {
	if packetLoss < 1.0 {
		return "excellent"
	} else if packetLoss < 3.0 {
		return "good"
	} else if packetLoss < 10.0 {
		return "fair"
	}
	return "poor"
}

// isRecentHandshake determines if a handshake time indicates an active connection
func (ws *MetricsWebSocketService) isRecentHandshake(handshakeStr string) bool {
	if handshakeStr == "" || handshakeStr == "never" {
		return false
	}

	// Parse the handshake time string to determine if peer is active
	// WireGuard shows: "X seconds ago", "X minutes ago", "X hours ago", "X days ago"
	parts := strings.Fields(handshakeStr)
	if len(parts) < 2 {
		return false
	}

	// Get the numeric value
	value, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}

	// Check the time unit and determine if active
	// Consider peers active if handshake was within last 3 hours
	switch {
	case strings.Contains(parts[1], "second"):
		return true
	case strings.Contains(parts[1], "minute"):
		return true
	case strings.Contains(parts[1], "hour"):
		// Active if less than 2 hours (more strict threshold)
		if value < 2 {
			return true
		}
		return false
	default:
		// Days or anything else is considered inactive
		return false
	}
}
