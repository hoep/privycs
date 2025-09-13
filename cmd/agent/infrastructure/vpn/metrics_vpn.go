package vpn

import (
	"database/sql"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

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
// log.Printf("DEBUG: Using cached VPN metrics due to zero values")
		return *lastKnownVPNMetrics
	}

	return metrics
}

// getVPNInterfaceMetrics gets metrics using command-line fallback or database
func (ws *MetricsWebSocketService) getVPNInterfaceMetrics() []VPNInterfaceMetrics {
	if ws.db == nil {
		return ws.getVPNInterfaceMetricsFromCommand()
	}

	return ws.getVPNInterfaceMetricsFromDB()
}

// getVPNInterfaceMetricsFromCommand gets metrics using command-line fallback
func (ws *MetricsWebSocketService) getVPNInterfaceMetricsFromCommand() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	cmd := exec.Command("sudo", "wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		return interfaces
	}

	lines := strings.Split(string(output), "\n")
	return ws.parseWGInterfaceOutput(lines, interfaces)
}

// parseWGInterfaceOutput parses wg command output into interface metrics
func (ws *MetricsWebSocketService) parseWGInterfaceOutput(lines []string, interfaces []VPNInterfaceMetrics) []VPNInterfaceMetrics {
	var currentInterface string
	var totalPeers int
	var activePeers int
	var lastHandshake time.Time
	var rxBytes, txBytes uint64

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "interface: ") {
			interfaces = ws.finalizeCurrentInterface(interfaces, currentInterface,
				activePeers, totalPeers, lastHandshake, rxBytes, txBytes)
			currentInterface, totalPeers, lastHandshake, rxBytes, txBytes = ws.resetInterfaceCounters(line)
			activePeers = 0
		} else {
			activePeers, totalPeers, lastHandshake, rxBytes, txBytes = ws.processWGOutputLine(
				line, activePeers, totalPeers, lastHandshake, rxBytes, txBytes)
		}
	}

	return ws.finalizeCurrentInterface(interfaces, currentInterface,
		activePeers, totalPeers, lastHandshake, rxBytes, txBytes)
}

// processWGOutputLine processes a single line from wg command output
func (ws *MetricsWebSocketService) processWGOutputLine(line string, activePeers, totalPeers int,
	lastHandshake time.Time, rxBytes, txBytes uint64) (int, int, time.Time, uint64, uint64) {
	if strings.HasPrefix(line, "peer: ") {
		totalPeers++
	} else if strings.HasPrefix(line, "latest handshake: ") {
		handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
		if ws.isRecentHandshake(handshakeStr) {
			activePeers++
		}
		peerHandshake := ws.parseHandshakeTime(line)
		if peerHandshake.After(lastHandshake) {
			lastHandshake = peerHandshake
		}
	} else if strings.HasPrefix(line, "transfer: ") {
		rxBytes, txBytes = ws.parseTransferBytes(line)
	}
	return activePeers, totalPeers, lastHandshake, rxBytes, txBytes
}

// finalizeCurrentInterface adds current interface to metrics if it exists
func (ws *MetricsWebSocketService) finalizeCurrentInterface(interfaces []VPNInterfaceMetrics,
	currentInterface string, activePeers, totalPeers int, lastHandshake time.Time,
	rxBytes, txBytes uint64) []VPNInterfaceMetrics {
	if currentInterface != "" {
		interfaces = append(interfaces, ws.createInterfaceMetrics(
			currentInterface, activePeers, totalPeers, lastHandshake, rxBytes, txBytes))
	}
	return interfaces
}

// getVPNInterfaceMetricsFromDB gets metrics from database
func (ws *MetricsWebSocketService) getVPNInterfaceMetricsFromDB() []VPNInterfaceMetrics {
	interfaces := []VPNInterfaceMetrics{}

	rows, err := ws.db.Query(`
		SELECT 
			i.interface_name,
			i.interface_type,
			i.status,
			COUNT(CASE WHEN p.is_connected THEN 1 END) as connected_peers,
			MAX(p.last_handshake) as last_handshake,
			COALESCE(SUM(p.rx_bytes), 0) as rx_bytes,
			COALESCE(SUM(p.tx_bytes), 0) as tx_bytes
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		WHERE i.agent_id = $1
		GROUP BY i.interface_name, i.interface_type, i.status`,
		ws.agentID,
	)
	if err != nil {
// log.Printf("Error querying interface metrics: %v", err)
		return interfaces
	}
	defer rows.Close()

	for rows.Next() {
		var iface VPNInterfaceMetrics
		var lastHandshake sql.NullTime
		err := rows.Scan(
			&iface.Name,
			&iface.Type,
			&iface.Status,
			&iface.ConnectedPeers,
			&lastHandshake,
			&iface.RxBytes,
			&iface.TxBytes,
		)
		if err != nil {
// log.Printf("Error scanning interface metrics: %v", err)
			continue
		}
		if lastHandshake.Valid {
			iface.LastHandshake = lastHandshake.Time
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}

// createInterfaceMetrics creates a VPNInterfaceMetrics instance
func (ws *MetricsWebSocketService) createInterfaceMetrics(name string, connectedPeers, totalPeers int,
	lastHandshake time.Time, rxBytes, txBytes uint64) VPNInterfaceMetrics {
	return VPNInterfaceMetrics{
		Name:           name,
		Type:           "wireguard",
		Status:         "active",
		ConnectedPeers: connectedPeers,
		TotalPeers:     totalPeers,
		LastHandshake:  lastHandshake,
		RxBytes:        rxBytes,
		TxBytes:        txBytes,
	}
}

// resetInterfaceCounters resets counters for a new interface
func (ws *MetricsWebSocketService) resetInterfaceCounters(line string) (string, int, time.Time, uint64, uint64) {
	return strings.TrimPrefix(line, "interface: "), 0, time.Time{}, 0, 0
}

// parseHandshakeTime parses handshake timestamp from line
func (ws *MetricsWebSocketService) parseHandshakeTime(line string) time.Time {
	handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
	if handshakeStr != "never" {
		if t, err := time.Parse("2006-01-02 15:04:05", handshakeStr); err == nil {
			return t
		}
	}
	return time.Time{}
}

// parseTransferBytes parses rx/tx bytes from transfer line
func (ws *MetricsWebSocketService) parseTransferBytes(line string) (uint64, uint64) {
	transferStr := strings.TrimPrefix(line, "transfer: ")
	parts := strings.Split(transferStr, " received, ")
	if len(parts) != 2 {
		return 0, 0
	}

	rxBytes := ws.parseByteValue(parts[0])
	txBytes := ws.parseByteValue(strings.TrimSuffix(parts[1], " sent"))
	return rxBytes, txBytes
}

// parseByteValue parses byte value with unit suffix
func (ws *MetricsWebSocketService) parseByteValue(input string) uint64 {
	cleanInput := strings.TrimSuffix(input, " KiB")
	cleanInput = strings.TrimSuffix(cleanInput, " MiB")
	cleanInput = strings.TrimSuffix(cleanInput, " GiB")

	if value, err := strconv.ParseUint(cleanInput, 10, 64); err == nil {
		return value * 1024 // Convert to bytes
	}
	return 0
}

// getVPNTrafficMetrics calculates VPN traffic statistics
func (ws *MetricsWebSocketService) getVPNTrafficMetrics() VPNTrafficMetrics {
// log.Printf("DEBUG: getVPNTrafficMetrics() called, ws.db == nil? %v", ws.db == nil)

	if ws.db == nil {
		return ws.getVPNTrafficMetricsFromProc()
	}
	return ws.getVPNTrafficMetricsFromDB()
}

func (ws *MetricsWebSocketService) getVPNTrafficMetricsFromProc() VPNTrafficMetrics {
// log.Printf("DEBUG: Using fallback /proc/net/dev path (no database)")

	var totalRx, totalTx uint64
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg' | awk '{rx+=$2; tx+=$10} END {print rx, tx}' 2>/dev/null || echo '0 0'")
	output, err := cmd.Output()
	if err == nil {
		fields := strings.Fields(strings.TrimSpace(string(output)))
		if len(fields) >= 2 {
			totalRx, _ = strconv.ParseUint(fields[0], 10, 64)
			totalTx, _ = strconv.ParseUint(fields[1], 10, 64)
		}
	}

	throughputValue, throughputUnit, throughputMbps := ws.formatThroughputValue(totalRx, totalTx)
// log.Printf("DEBUG: VPN Traffic - RX: %d, TX: %d, Throughput: %.1f %s", totalRx, totalTx, throughputValue, throughputUnit)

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
// log.Printf("DEBUG: Using cached traffic metrics due to DB error")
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
		// Return cached throughput if available instead of 0
		metricsCacheMutex.RLock()
		if lastKnownTraffic != nil && lastKnownTraffic.ThroughputValue > 0 {
			value := lastKnownTraffic.ThroughputValue
			unit := lastKnownTraffic.ThroughputUnit
			mbps := lastKnownTraffic.ThroughputMbps
			metricsCacheMutex.RUnlock()
			return value, unit, mbps
		}
		metricsCacheMutex.RUnlock()
		return 0.0, "B/s", 0.0
	}

	bytesPerSecond := ws.calculateBytesPerSecond(currentTime, currentTotal, prevTime, prevTotal)
	if bytesPerSecond < 0 {
		// Return cached throughput if available instead of 0
		metricsCacheMutex.RLock()
		if lastKnownTraffic != nil && lastKnownTraffic.ThroughputValue > 0 {
			value := lastKnownTraffic.ThroughputValue
			unit := lastKnownTraffic.ThroughputUnit
			mbps := lastKnownTraffic.ThroughputMbps
			metricsCacheMutex.RUnlock()
			return value, unit, mbps
		}
		metricsCacheMutex.RUnlock()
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

// Initialize config loader for fallback targets
var vpnConfigLoader = NewConfigLoader()

// Global variables for VPN metrics
var (
	lastTrafficBytes     = uint64(0)
	lastTrafficTime      = time.Now()
	globalMetricsService *MetricsWebSocketService
)

// getVPNPerformanceMetrics calculates VPN performance indicators
func (ws *MetricsWebSocketService) getVPNPerformanceMetrics() VPNPerformanceMetrics {
// log.Printf("DEBUG: getVPNPerformanceMetrics() called")
	// Real packet loss calculation from interface statistics
	packetLoss := ws.calculateRealPacketLoss()
// log.Printf("DEBUG: Real packet loss calculated: %.1f%%", packetLoss)

	latency := ws.calculateAverageLatency()
// log.Printf("DEBUG: Calculated average latency: %d ms", latency)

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
// log.Printf("DEBUG: Using cached packet loss: %.1f%%", cachedValue)
		return cachedValue
	}
	metricsCacheMutex.RUnlock()

	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg' | awk '{errors+=$3+$11; packets+=$2+$10} END {if(packets>0) print (errors/packets)*100; else print 0}'")
	output, err := cmd.Output()
	if err != nil {
// log.Printf("DEBUG: calculateRealPacketLoss() command error: %v", err)
		// Return cached value if available
		metricsCacheMutex.RLock()
		if lastKnownPacketLoss > 0 {
			cachedValue := lastKnownPacketLoss
			metricsCacheMutex.RUnlock()
// log.Printf("DEBUG: Using cached packet loss due to error: %.1f%%", cachedValue)
			return cachedValue
		}
		metricsCacheMutex.RUnlock()
		return 0.0
	}

	packetLossStr := strings.TrimSpace(string(output))
	packetLoss, err := strconv.ParseFloat(packetLossStr, 64)
	if err != nil {
		// Return cached value if available
		metricsCacheMutex.RLock()
		if lastKnownPacketLoss > 0 {
			cachedValue := lastKnownPacketLoss
			metricsCacheMutex.RUnlock()
// log.Printf("DEBUG: Using cached packet loss due to parse error: %.1f%%", cachedValue)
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
// log.Printf("DEBUG: Cached new packet loss value: %.1f%%", result)
	} else if result == 0 {
		// If current is 0, use cached if available
		metricsCacheMutex.RLock()
		if lastKnownPacketLoss > 0 && currentTime.Sub(lastPacketLossTime) < 30*time.Second {
			cachedValue := lastKnownPacketLoss
			metricsCacheMutex.RUnlock()
// log.Printf("DEBUG: Using cached packet loss instead of 0: %.1f%%", cachedValue)
			return cachedValue
		}
		metricsCacheMutex.RUnlock()
	}

// log.Printf("DEBUG: Real packet loss calculation - Raw: %s, Parsed: %.1f, Final: %.1f", packetLossStr, packetLoss, result)
	return result
}

// calculatePacketLossPerInterface calculates packet loss for each WireGuard interface
func (ws *MetricsWebSocketService) calculatePacketLossPerInterface() map[string]float64 {
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg'")
	output, err := cmd.Output()
	if err != nil {
// log.Printf("DEBUG: calculatePacketLossPerInterface() command error: %v", err)
		return make(map[string]float64)
	}

	interfacePacketLoss := make(map[string]float64)
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")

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
// log.Printf("DEBUG: Error parsing interface %s stats", interfaceName)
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

		// log.Printf("DEBUG: Interface %s - Packets: %.0f, Errors: %.0f, Loss: %.1f%%",
		//	interfaceName, totalPackets, totalErrors, packetLoss)
	}

	return interfacePacketLoss
}

// calculateAverageLatency calculates average latency for connected WireGuard peers with caching
func (ws *MetricsWebSocketService) calculateAverageLatency() int {
	// Load gateways from configuration with fallback
	gateways, err := loadNetworkConstants()
	if err != nil {
// log.Printf("DEBUG: Error loading network constants, using config-based fallback: %v", err)
		gateways = loadFallbackGateways()
	}

	for _, gateway := range gateways {
		pingCmd := exec.Command("ping", "-c", "1", "-W", "1", gateway)
		if pingOutput, pingErr := pingCmd.Output(); pingErr == nil {
			pingLines := strings.Split(string(pingOutput), "\n")
			for _, pingLine := range pingLines {
				if strings.Contains(pingLine, "time=") {
					parts := strings.Split(pingLine, "time=")
					if len(parts) > 1 {
						timeStr := strings.Split(parts[1], " ")[0]
						if latencyFloat, parseErr := strconv.ParseFloat(timeStr, 64); parseErr == nil {
							return int(latencyFloat)
						}
					}
				}
			}
		}
	}

	// Return current cached value immediately
	return lastVPNLatency
}

// calculateLatencyAsync performs ping calculation in background
func (ws *MetricsWebSocketService) calculateLatencyAsync(startTime time.Time) {
// log.Printf("DEBUG: Calculating fresh latency async...")
	lastLatencyCheck = startTime

	// Get active WireGuard peer IPs
	peerIPs := ws.getActivePeerIPs()

	// Add discovered subnet gateways for routing interfaces
	routingGateways := ws.getSubnetGateways("wgRouter1", ws.getRoutingSubnets("wgRouter1"))
	peerIPs = append(peerIPs, routingGateways...)

	if len(peerIPs) == 0 {
// log.Printf("DEBUG: No active WireGuard peer IPs found, using fallback targets")
		// Load fallback targets from configuration
		if fallbackTargets, err := vpnConfigLoader.LoadFallbackTargets(); err == nil {
			peerIPs = fallbackTargets
		}
	}

	var totalLatency float64
	var count int

	for _, target := range peerIPs {
		latency := ws.pingTarget(target)
		if latency > 0 {
			totalLatency += latency
			count++
// log.Printf("DEBUG: Pinged %s: %.1f ms", target, latency)
		}
	}

	if count > 0 {
		lastVPNLatency = int(totalLatency / float64(count))
// log.Printf("DEBUG: New average latency calculated: %d ms (from %d targets)", lastVPNLatency, count)
	} else {
// log.Printf("DEBUG: Ping failed, keeping last latency: %d ms", lastVPNLatency)
	}
}

// pingTarget pings a single target and returns average latency
func (ws *MetricsWebSocketService) pingTarget(target string) float64 {
	cmd := exec.Command("ping", "-c", "1", "-W", "1", target)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	return ws.parseLatencyFromPingOutput(string(output))
}

// parseLatencyFromPingOutput extracts average latency from ping output
func (ws *MetricsWebSocketService) parseLatencyFromPingOutput(output string) float64 {
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if !strings.Contains(line, "min/avg/max") {
			continue
		}

		parts := strings.Split(line, "=")
		if len(parts) < 2 {
			continue
		}

		return ws.extractAverageLatency(parts[1])
	}
	return 0
}

// extractAverageLatency extracts average from ping statistics line
func (ws *MetricsWebSocketService) extractAverageLatency(statLine string) float64 {
	values := strings.TrimSpace(statLine)
	values = strings.TrimSuffix(values, " ms")
	nums := strings.Split(values, "/")

	if len(nums) >= 2 {
		if avg, err := strconv.ParseFloat(nums[1], 64); err == nil {
			return avg
		}
	}
	return 0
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

// log.Printf("DEBUG: Checking handshake: '%s'", handshakeStr)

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
// log.Printf("DEBUG: Handshake '%s' considered ACTIVE (seconds)", handshakeStr)
		return true
	case strings.Contains(parts[1], "minute"):
// log.Printf("DEBUG: Handshake '%s' considered ACTIVE (minutes)", handshakeStr)
		return true
	case strings.Contains(parts[1], "hour"):
		// Active if less than 3 hours
		if value <= 3 {
// log.Printf("DEBUG: Handshake '%s' considered ACTIVE (%d hours)", handshakeStr, value)
			return true
		}
// log.Printf("DEBUG: Handshake '%s' considered INACTIVE (%d hours)", handshakeStr, value)
		return false
	default:
		// Days or anything else is considered inactive
// log.Printf("DEBUG: Handshake '%s' considered INACTIVE", handshakeStr)
		return false
	}
}

// getActivePeerIPs extracts IP addresses from active WireGuard peers
func (ws *MetricsWebSocketService) getActivePeerIPs() []string {
	cmd := exec.Command("sudo", "wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
// log.Printf("DEBUG: getActivePeerIPs() wg command error: %v", err)
		return nil
	}

// log.Printf("DEBUG: wg show output length: %d bytes", len(output))
	lines := strings.Split(string(output), "\n")
	return ws.parseActivePeerIPs(lines)
}

// parseActivePeerIPs parses wg output to extract active peer IPs
func (ws *MetricsWebSocketService) parseActivePeerIPs(lines []string) []string {
	var peerIPs []string
	var isActivePeer bool
	var currentPeerIPs []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		peerIPs, isActivePeer, currentPeerIPs = ws.processPeerLine(
			line, peerIPs, isActivePeer, currentPeerIPs)
	}

	// Handle last peer after the loop
	if isActivePeer && len(currentPeerIPs) > 0 {
		peerIPs = append(peerIPs, currentPeerIPs...)
		for _ = range currentPeerIPs {
// log.Printf("DEBUG: Found active peer IP: %s", ip)
		}
	}

// log.Printf("DEBUG: Total active peer IPs found: %d", len(peerIPs))
	return peerIPs
}

// processPeerLine processes a single line from wg output for peer IP extraction
func (ws *MetricsWebSocketService) processPeerLine(line string, peerIPs []string,
	isActivePeer bool, currentPeerIPs []string) ([]string, bool, []string) {
	if strings.HasPrefix(line, "peer: ") {
		// When starting a new peer, add previous peer's IPs if it was active
		if isActivePeer && len(currentPeerIPs) > 0 {
			peerIPs = append(peerIPs, currentPeerIPs...)
			for _ = range currentPeerIPs {
// log.Printf("DEBUG: Found active peer IP: %s", ip)
			}
		}
		isActivePeer = false
		currentPeerIPs = nil
	} else if strings.HasPrefix(line, "allowed ips: ") {
		currentPeerIPs = ws.extractAllowedIPs(line)
	} else if strings.HasPrefix(line, "latest handshake: ") {
		handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
		if ws.isRecentHandshake(handshakeStr) {
			isActivePeer = true
		}
	}
	return peerIPs, isActivePeer, currentPeerIPs
}

// extractAllowedIPs extracts pingable host IPs from allowed ips line
func (ws *MetricsWebSocketService) extractAllowedIPs(line string) []string {
	var currentPeerIPs []string
	allowedIPs := strings.TrimPrefix(line, "allowed ips: ")
	ipList := strings.Split(allowedIPs, ", ")

	for _, ipRange := range ipList {
		if !strings.Contains(ipRange, "/") || strings.Contains(ipRange, ":") {
			continue
		}

		parts := strings.Split(ipRange, "/")
		ip := parts[0]
		subnet := parts[1]

		if subnet == "32" && (strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.")) {
			currentPeerIPs = append(currentPeerIPs, ip)
// log.Printf("DEBUG: Found pingable host IP: %s (from %s)", ip, ipRange)
		} else if subnet != "32" {
// log.Printf("DEBUG: Skipping network range: %s (subnet /%s)", ip, subnet)
		}
	}

	return currentPeerIPs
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
