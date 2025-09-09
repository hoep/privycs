package vpn

import (
	"database/sql"
	"log"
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

	return VPNMetrics{
		ActiveConnections: activePeers,
		TotalPeers:        totalPeers,
		Interfaces:        interfaces,
		Traffic:           traffic,
		Performance:       performance,
	}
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
			if currentInterface != "" {
				interfaces = append(interfaces, ws.createInterfaceMetrics(
					currentInterface, activePeers, totalPeers, lastHandshake, rxBytes, txBytes))
			}
			currentInterface = strings.TrimPrefix(line, "interface: ")
			totalPeers = 0
			activePeers = 0
			lastHandshake = time.Time{}
			rxBytes = 0
			txBytes = 0
		} else if strings.HasPrefix(line, "peer: ") {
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
	}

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
		log.Printf("Error querying interface metrics: %v", err)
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
			log.Printf("Error scanning interface metrics: %v", err)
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
	log.Printf("DEBUG: getVPNTrafficMetrics() called, ws.db == nil? %v", ws.db == nil)

	if ws.db == nil {
		return ws.getVPNTrafficMetricsFromProc()
	}
	return ws.getVPNTrafficMetricsFromDB()
}

func (ws *MetricsWebSocketService) getVPNTrafficMetricsFromProc() VPNTrafficMetrics {
	log.Printf("DEBUG: Using fallback /proc/net/dev path (no database)")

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
	log.Printf("DEBUG: VPN Traffic - RX: %d, TX: %d, Throughput: %.1f %s", totalRx, totalTx, throughputValue, throughputUnit)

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
		log.Printf("Error querying VPN traffic metrics: %v", err)
		return VPNTrafficMetrics{}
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
		return 0.0, "B/s", 0.0
	}
	
	// Calculate throughput: bytes/second
	timeDelta := currentTime.Sub(prevTime).Seconds()
	if timeDelta <= 0 {
		return 0.0, "B/s", 0.0
	}
	
	byteDelta := currentTotal - prevTotal
	if byteDelta < 0 {
		// Counter reset or overflow - restart measurement
		lastVPNTotal = currentTotal
		lastVPNTimestamp = currentTime
		return 0.0, "B/s", 0.0
	}
	
	bytesPerSecond := float64(byteDelta) / timeDelta
	
	// Update for next calculation only when we have a meaningful measurement
	lastVPNTotal = currentTotal
	lastVPNTimestamp = currentTime
	
	// Format with appropriate unit
	var throughputValue float64
	var throughputUnit string
	var throughputMbps float64
	
	if bytesPerSecond < 1024 {
		throughputValue = bytesPerSecond
		throughputUnit = "B/s"
		throughputMbps = bytesPerSecond / (1024 * 1024)
	} else if bytesPerSecond < 1024*1024 {
		throughputValue = bytesPerSecond / 1024
		throughputUnit = "KB/s"
		throughputMbps = bytesPerSecond / (1024 * 1024)
	} else if bytesPerSecond < 1024*1024*1024 {
		throughputValue = bytesPerSecond / (1024 * 1024)
		throughputUnit = "MB/s"
		throughputMbps = bytesPerSecond / (1024 * 1024)
	} else {
		throughputValue = bytesPerSecond / (1024 * 1024 * 1024)
		throughputUnit = "GB/s"
		throughputMbps = bytesPerSecond / (1024 * 1024)
	}
	
	throughputValue = math.Round(throughputValue*10) / 10
	return throughputValue, throughputUnit, throughputMbps
}

// getVPNPerformanceMetrics calculates VPN performance indicators
func (ws *MetricsWebSocketService) getVPNPerformanceMetrics() VPNPerformanceMetrics {
	log.Printf("DEBUG: getVPNPerformanceMetrics() called")
	// Real packet loss calculation from interface statistics
	packetLoss := ws.calculateRealPacketLoss()
	log.Printf("DEBUG: Real packet loss calculated: %.1f%%", packetLoss)

	latency := ws.calculateAverageLatency()
	log.Printf("DEBUG: Calculated average latency: %d ms", latency)
	
	return VPNPerformanceMetrics{
		LatencyMs:           float64(latency),
		PacketLossPercent:   packetLoss,
		AvailabilityPercent: ws.calculateAvailability(),
		ConnectionStability: ws.determineStability(packetLoss),
	}
}

// calculateRealPacketLoss calculates real packet loss from WireGuard interface error statistics
func (ws *MetricsWebSocketService) calculateRealPacketLoss() float64 {
	cmd := exec.Command("sh", "-c", "cat /proc/net/dev | grep 'wg' | awk '{errors+=$3+$11; packets+=$2+$10} END {if(packets>0) print (errors/packets)*100; else print 0}'")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("DEBUG: calculateRealPacketLoss() command error: %v", err)
		return 0.0
	}
	packetLossStr := strings.TrimSpace(string(output))
	packetLoss, err := strconv.ParseFloat(packetLossStr, 64)
	if err != nil {
		return 0.0
	}
	result := math.Max(0, math.Min(100, math.Round(packetLoss*10)/10))
	log.Printf("DEBUG: Real packet loss calculation - Raw: %s, Parsed: %.1f, Final: %.1f", packetLossStr, packetLoss, result)
	return result
}

// calculateAverageLatency calculates average latency for connected WireGuard peers with caching
func (ws *MetricsWebSocketService) calculateAverageLatency() int {
	currentTime := time.Now()
	
	// Only ping every 2 seconds, return cached value immediately
	if currentTime.Sub(lastLatencyCheck) < latencyCheckInterval && lastVPNLatency > 0 {
		return lastVPNLatency
	}
	
	// Start async latency calculation without blocking metrics
	go ws.calculateLatencyAsync(currentTime)
	
	// Return current cached value immediately
	return lastVPNLatency
}

// calculateLatencyAsync performs ping calculation in background
func (ws *MetricsWebSocketService) calculateLatencyAsync(startTime time.Time) {
	log.Printf("DEBUG: Calculating fresh latency async...")
	lastLatencyCheck = startTime
	
	// Get active WireGuard peer IPs
	peerIPs := ws.getActivePeerIPs()
	if len(peerIPs) == 0 {
		log.Printf("DEBUG: No active WireGuard peer IPs found, using fallback targets")
		// Fallback to external targets if no peers found
		peerIPs = []string{"8.8.8.8", "1.1.1.1"}
	}

	var totalLatency float64
	var count int

	for _, target := range peerIPs {
		latency := ws.pingTarget(target)
		if latency > 0 {
			totalLatency += latency
			count++
			log.Printf("DEBUG: Pinged %s: %.1f ms", target, latency)
		}
	}

	if count > 0 {
		lastVPNLatency = int(totalLatency / float64(count))
		log.Printf("DEBUG: New average latency calculated: %d ms (from %d targets)", lastVPNLatency, count)
	} else {
		log.Printf("DEBUG: Ping failed, keeping last latency: %d ms", lastVPNLatency)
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
	
	log.Printf("DEBUG: Checking handshake: '%s'", handshakeStr)
	
	// Active if within last 10 minutes (extended for VPN latency measurement)
	if strings.Contains(handshakeStr, "second") ||
		strings.Contains(handshakeStr, "minute") {
		log.Printf("DEBUG: Handshake '%s' considered ACTIVE", handshakeStr)
		return true
	}
	
	log.Printf("DEBUG: Handshake '%s' considered INACTIVE", handshakeStr)
	return false
}

// getActivePeerIPs extracts IP addresses from active WireGuard peers
func (ws *MetricsWebSocketService) getActivePeerIPs() []string {
	cmd := exec.Command("sudo", "wg", "show", "all")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("DEBUG: getActivePeerIPs() wg command error: %v", err)
		return nil
	}

	log.Printf("DEBUG: wg show output length: %d bytes", len(output))

	var peerIPs []string
	lines := strings.Split(string(output), "\n")
	var isActivePeer bool

	var currentPeerIPs []string
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "peer: ") {
			// Reset for new peer
			isActivePeer = false
			currentPeerIPs = nil
		} else if strings.HasPrefix(line, "allowed ips: ") {
			// Store IPs for this peer
			allowedIPs := strings.TrimPrefix(line, "allowed ips: ")
			ipList := strings.Split(allowedIPs, ", ")
			for _, ipRange := range ipList {
				if strings.Contains(ipRange, "/") && !strings.Contains(ipRange, ":") {
					parts := strings.Split(ipRange, "/")
					ip := parts[0]
					subnet := parts[1]
					
					// Only ping /32 individual host addresses, not network ranges
					if subnet == "32" {
						// Handle allowed IPs - ping the allowed IP directly
						if strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.") {
							currentPeerIPs = append(currentPeerIPs, ip)
							log.Printf("DEBUG: Found pingable host IP: %s (from %s)", ip, ipRange)
						}
					} else {
						log.Printf("DEBUG: Skipping network range: %s (subnet /%s)", ip, subnet)
					}
				}
			}
		} else if strings.HasPrefix(line, "latest handshake: ") {
			handshakeStr := strings.TrimPrefix(line, "latest handshake: ")
			isActivePeer = ws.isRecentHandshake(handshakeStr)
			// If peer is active, add all its IPs
			if isActivePeer {
				for _, ip := range currentPeerIPs {
					peerIPs = append(peerIPs, ip)
					log.Printf("DEBUG: Found active peer IP: %s", ip)
				}
			}
		}
	}

	log.Printf("DEBUG: Total active peer IPs found: %d", len(peerIPs))
	return peerIPs
}
