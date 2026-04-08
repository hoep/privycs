package vpn

import (
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// getVPNTrafficMetrics calculates VPN traffic statistics
func (ws *MetricsWebSocketService) getVPNTrafficMetrics() VPNTrafficMetrics {

	if ws.db == nil {
		return ws.getVPNTrafficMetricsFromProc()
	}
	return ws.getVPNTrafficMetricsFromDB()
}

func (ws *MetricsWebSocketService) getVPNTrafficMetricsFromProc() VPNTrafficMetrics {

	var totalRx, totalTx uint64
	// Read /proc/net/dev directly (no shell) and parse WireGuard interface lines
	procData, err := os.ReadFile("/proc/net/dev")
	if err == nil {
		for _, line := range strings.Split(string(procData), "\n") {
			if !strings.Contains(line, "wg") {
				continue
			}
			fields := strings.Fields(strings.TrimSpace(line))
			if len(fields) >= 10 {
				// /proc/net/dev format: iface: rx_bytes rx_packets ... tx_bytes tx_packets ...
				// After splitting, field 1 = rx_bytes, field 9 = tx_bytes
				rx, _ := strconv.ParseUint(fields[1], 10, 64)
				tx, _ := strconv.ParseUint(fields[9], 10, 64)
				totalRx += rx
				totalTx += tx
			}
		}
	}

	throughputValue, throughputUnit, throughputMbps := ws.formatThroughputValue(totalRx, totalTx)

	return VPNTrafficMetrics{
		TotalRxBytes:    totalRx,
		TotalTxBytes:    totalTx,
		ThroughputMbps:  throughputMbps,
		ThroughputValue: throughputValue,
		ThroughputUnit:  throughputUnit,
	}
}

func (ws *MetricsWebSocketService) getVPNTrafficMetricsFromDB() VPNTrafficMetrics {
	var totalRx, totalTx uint64

	// Skip database operations in WebSocket-only mode
	if ws.db == nil {
		return VPNTrafficMetrics{}
	}

	err := ws.db.QueryRow(`
		SELECT
			COALESCE(SUM(rx_bytes), 0) as total_rx,
			COALESCE(SUM(tx_bytes), 0) as total_tx
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1`,
		ws.agentID,
	).Scan(&totalRx, &totalTx)

	if err != nil {
		// log.Printf("Error querying VPN traffic metrics: %v", err)
		// Return cached metrics if available
		metricsCacheMutex.RLock()
		defer metricsCacheMutex.RUnlock()
		if lastKnownTraffic != nil {
			return *lastKnownTraffic
		}
		return VPNTrafficMetrics{}
	}

	throughputValue, throughputUnit, throughputMbps := ws.formatThroughputValue(totalRx, totalTx)

	metrics := VPNTrafficMetrics{
		TotalRxBytes:    totalRx,
		TotalTxBytes:    totalTx,
		ThroughputMbps:  throughputMbps,
		ThroughputValue: throughputValue,
		ThroughputUnit:  throughputUnit,
	}

	// Cache good metrics
	if totalRx > 0 || totalTx > 0 {
		metricsCacheMutex.Lock()
		lastKnownTraffic = &metrics
		metricsCacheMutex.Unlock()
	}

	return metrics
}

func (ws *MetricsWebSocketService) formatThroughputValue(totalRx, totalTx uint64) (float64, string, float64) {
	currentTime := time.Now()
	currentTotal := totalRx + totalTx

	// Get previous measurement from global VPN variables
	prevTotal := lastVPNTotal
	prevTime := lastVPNTimestamp

	// Initialize on first run
	if prevTime.IsZero() {
		lastVPNTotal = currentTotal
		lastVPNTimestamp = currentTime
		// Always return 0 on first call for consistent test behavior
		return 0.0, "B/s", 0.0
	}

	bytesPerSecond := ws.calculateBytesPerSecond(currentTime, currentTotal, prevTime, prevTotal)
	if bytesPerSecond < 0 {
		return 0.0, "B/s", 0.0
	}

	// Update for next calculation only when we have a meaningful measurement
	lastVPNTotal = currentTotal
	lastVPNTimestamp = currentTime

	return ws.formatThroughputUnits(bytesPerSecond)
}

// calculateBytesPerSecond calculates throughput in bytes per second
func (ws *MetricsWebSocketService) calculateBytesPerSecond(currentTime time.Time, currentTotal uint64,
	prevTime time.Time, prevTotal uint64) float64 {
	timeDelta := currentTime.Sub(prevTime).Seconds()
	if timeDelta <= 0 {
		return -1
	}

	byteDelta := currentTotal - prevTotal
	if byteDelta < 0 {
		// Counter reset or overflow - restart measurement
		lastVPNTotal = currentTotal
		lastVPNTimestamp = currentTime
		return -1
	}

	return float64(byteDelta) / timeDelta
}

// formatThroughputUnits formats bytes per second into appropriate units
func (ws *MetricsWebSocketService) formatThroughputUnits(bytesPerSecond float64) (float64, string, float64) {
	var throughputValue float64
	var throughputUnit string
	throughputMbps := bytesPerSecond / (1024 * 1024)

	if bytesPerSecond < 1024 {
		throughputValue = bytesPerSecond
		throughputUnit = "B/s"
	} else if bytesPerSecond < 1024*1024 {
		throughputValue = bytesPerSecond / 1024
		throughputUnit = "KB/s"
	} else if bytesPerSecond < 1024*1024*1024 {
		throughputValue = bytesPerSecond / (1024 * 1024)
		throughputUnit = "MB/s"
	} else {
		throughputValue = bytesPerSecond / (1024 * 1024 * 1024)
		throughputUnit = "GB/s"
	}

	throughputValue = math.Round(throughputValue*10) / 10
	return throughputValue, throughputUnit, throughputMbps
}
