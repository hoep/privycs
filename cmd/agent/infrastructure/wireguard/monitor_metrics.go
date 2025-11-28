package wireguard

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// collectMetrics collects current WireGuard metrics
func (m *WireGuardMonitor) collectMetrics() error {
	logger.Debug("agent: collectMetrics() starting")
	interfaces, err := m.getActiveInterfaces()
	if err != nil {
		return fmt.Errorf("failed to get active interfaces: %w", err)
	}
	logger.Debug("agent: Got %d active interfaces", len(interfaces))

	// Build current active interfaces set
	currentInterfaces := make(map[string]bool)
	for _, iface := range interfaces {
		currentInterfaces[iface] = true
	}

	// Detect interface state changes
	logger.Debug("agent: Acquiring lock for state detection")
	m.mu.Lock()
	logger.Debug("agent: Lock acquired")

	// Check for new interfaces (interface_up events)
	for iface := range currentInterfaces {
		if !m.lastSeenInterfaces[iface] {
			// Interface came up
			logger.Info("agent: Interface %s came UP - notifying gateway", iface)
			m.mu.Unlock() // Unlock before sending message
			logger.Debug("agent: Lock released before sending UP message")
			m.sendInterfaceStateChange(iface, "up")
			m.mu.Lock() // Re-lock
			logger.Debug("agent: Lock re-acquired after sending UP message")
		}
	}

	// Check for removed interfaces (interface_down events)
	for iface := range m.lastSeenInterfaces {
		if !currentInterfaces[iface] {
			// Interface went down
			logger.Info("agent: Interface %s went DOWN - notifying gateway", iface)
			m.mu.Unlock() // Unlock before sending message
			logger.Debug("agent: Lock released before sending DOWN message")
			m.sendInterfaceStateChange(iface, "down")
			m.mu.Lock() // Re-lock
			logger.Debug("agent: Lock re-acquired after sending DOWN message")
		}
	}

	// Update last seen interfaces
	m.lastSeenInterfaces = currentInterfaces
	m.mu.Unlock()
	logger.Debug("agent: collectMetrics() completed")

	// Collect metrics for active interfaces
	for _, iface := range interfaces {
		// Get runtime stats from wg show
		stats, err := m.getInterfaceStats(iface)
		if err != nil {
			// logger.Error("getting stats for %s: %v", iface, err)
			continue
		}

		// Skip database peer metrics update in WebSocket-only mode
		// Metrics are sent via WebSocket to gateway instead

		// Detect peer connections for auto-routing trigger
		if err := m.detectPeerConnections(iface, stats); err != nil {
			logger.Warning("detecting peer connections for %s: %v", iface, err)
		}

		// Measure latency to connected peers
		if err := m.measurePeerLatency(iface); err != nil {
			// logger.Error("measuring latency for %s: %v", iface, err)
		}

		// Store time series metrics
		if err := m.storeMetrics(iface, stats); err != nil {
			// logger.Error("storing metrics for %s: %v", iface, err)
		}
	}

	return nil
}

// sendInterfaceStateChange sends interface up/down event to gateway
func (m *WireGuardMonitor) sendInterfaceStateChange(interfaceName, state string) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		logger.Warning("agent: Cannot send interface state change - WebSocket agent not available")
		return
	}

	message := GatewayMessage{
		Type:      "interface_state_change",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_name": interfaceName,
			"state":          state, // "up" or "down"
			"timestamp":      time.Now().Unix(),
		},
	}

	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("agent: Failed to send interface state change for %s: %v", interfaceName, err)
	} else {
		logger.Debug("agent: Sent interface %s state change: %s", interfaceName, state)
	}
}

// getActiveInterfaces returns list of active WireGuard interfaces
func (m *WireGuardMonitor) getActiveInterfaces() ([]string, error) {
	cmd := exec.Command("sudo", "wg", "show", "interfaces")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get interfaces: %w", err)
	}

	interfaces := strings.Fields(strings.TrimSpace(string(output)))
	return interfaces, nil
}

// getInterfaceStats gets runtime statistics for an interface
func (m *WireGuardMonitor) getInterfaceStats(interfaceName string) (*InterfaceStats, error) {
	cmd := exec.Command("sudo", "wg", "show", interfaceName, "dump")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get interface stats: %w", err)
	}

	stats := &InterfaceStats{
		Peers: make(map[string]*PeerStats),
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for i, line := range lines {
		fields := strings.Split(line, "\t")

		if i == 0 {
			// Interface line: private-key public-key listen-port fwmark
			if len(fields) >= 2 {
				stats.PublicKey = fields[1]
			}
		} else {
			// Peer line: public-key preshared-key endpoint allowed-ips latest-handshake rx tx keepalive
			if len(fields) >= 8 {
				peer := &PeerStats{
					Endpoint:    fields[2],
					ConnectedIP: m.extractIPFromEndpoint(fields[2]),
				}

				// Parse allowed IPs
				if fields[3] != "(none)" {
					peer.AllowedIPs = strings.Split(fields[3], ",")
				}

				// Parse handshake time
				if fields[4] != "0" {
					handshakeUnix, _ := strconv.ParseInt(fields[4], 10, 64)
					if handshakeUnix > 0 {
						hs := time.Unix(handshakeUnix, 0)
						peer.LastHandshake = &hs
					}
				}

				// Parse rx/tx bytes
				peer.RxBytes, _ = strconv.ParseInt(fields[5], 10, 64)
				peer.TxBytes, _ = strconv.ParseInt(fields[6], 10, 64)

				// Traffic parsing completed

				// Parse keepalive
				if fields[7] != "off" {
					if ka, err := strconv.Atoi(fields[7]); err == nil {
						peer.PersistentKeepalive = &ka
					}
				}

				stats.Peers[fields[0]] = peer
			}
		}
	}

	return stats, nil
}

// collectPeerTrafficMetrics collects individual peer traffic statistics
func (m *WireGuardMonitor) collectPeerTrafficMetrics() error {
	// Get active interfaces first
	interfaces, err := m.getActiveInterfaces()
	if err != nil {
		return fmt.Errorf("failed to get active interfaces: %w", err)
	}

	// Collect traffic for each interface
	for _, interfaceName := range interfaces {
		stats, err := m.getInterfaceStats(interfaceName)
		if err != nil {
			logger.Error("getting interface stats for %s: %v", interfaceName, err)
			continue
		}

		// Send peer traffic metrics to gateway for timestamp-based storage
		for peerPublicKey, peer := range stats.Peers {
			// Send all peers (including those with 0 traffic for status tracking)
			{
				// Calculate connection status based on last handshake
				isConnected := false
				if peer.LastHandshake != nil {
					// Consider connected if handshake was within last 3 minutes
					isConnected = time.Since(*peer.LastHandshake) < 3*time.Minute
				}

				// Create peer traffic message
				trafficMessage := GatewayMessage{
					Type:      "peer_traffic",
					AgentID:   m.agentID,
					Timestamp: time.Now(),
					Data: map[string]interface{}{
						"interface_name":  interfaceName,
						"peer_public_key": peerPublicKey,
						"rx_bytes":        peer.RxBytes,
						"tx_bytes":        peer.TxBytes,
						"last_handshake":  peer.LastHandshake,
						"connected_ip":    peer.ConnectedIP,
						"is_connected":    isConnected,
						"timestamp":       time.Now().Unix(),
					},
				}

				// Send to gateway via WebSocket
				if m.wsAgent != nil {
					if err := m.wsAgent.SendMessage(trafficMessage); err != nil {
						logger.Error("sending peer traffic metrics to gateway: %v", err)
					}
				}
			}
		}
	}

	return nil
}

// detectPeerConnections detects new peer connections and triggers auto-routing
func (m *WireGuardMonitor) detectPeerConnections(interfaceName string, stats *InterfaceStats) error {
	// Threshold: consider peer newly connected if handshake within last 3 minutes
	const newConnectionThreshold = 3 * time.Minute

	m.mu.Lock()
	defer m.mu.Unlock()

	// Initialize map if nil (defensive)
	if m.lastSeenPeers == nil {
		m.lastSeenPeers = make(map[string]*PeerConnectionState)
	}

	for peerPublicKey, peerStats := range stats.Peers {
		// Skip peers without recent handshake
		if peerStats.LastHandshake == nil {
			continue
		}

		// Check if this is a recent connection
		timeSinceHandshake := time.Since(*peerStats.LastHandshake)
		isConnected := timeSinceHandshake < newConnectionThreshold

		// Create peer key for tracking
		peerKey := interfaceName + ":" + peerPublicKey

		// Get previous state
		prevState, existed := m.lastSeenPeers[peerKey]

		// Detect NEW connection (wasn't connected before, is connected now)
		if isConnected && (!existed || !prevState.Connected) {
			logger.Info("Detected new peer connection: interface=%s, endpoint=%s",
				interfaceName, peerStats.Endpoint)

			// Update state
			m.lastSeenPeers[peerKey] = &PeerConnectionState{
				PublicKey:     peerPublicKey,
				InterfaceName: interfaceName,
				Endpoint:      peerStats.Endpoint,
				EndpointIP:    peerStats.ConnectedIP,
				LastHandshake: *peerStats.LastHandshake,
				Connected:     true,
				FirstSeenAt:   time.Now(),
			}

			// Send peer_connected event to gateway (unlock before sending)
			m.mu.Unlock()
			m.sendPeerConnectedEvent(interfaceName, peerPublicKey, peerStats)
			m.mu.Lock()
		} else if !isConnected && existed && prevState.Connected {
			// Peer disconnected
			logger.Debug("Peer disconnected: interface=%s, public_key=%s",
				interfaceName, peerPublicKey[:16])

			// Update state to disconnected
			prevState.Connected = false
		} else if isConnected && existed {
			// Update existing connected state
			prevState.LastHandshake = *peerStats.LastHandshake
			prevState.Endpoint = peerStats.Endpoint
			prevState.EndpointIP = peerStats.ConnectedIP
		}
	}

	return nil
}

// sendPeerConnectedEvent sends peer connection event to gateway for auto-routing
func (m *WireGuardMonitor) sendPeerConnectedEvent(interfaceName, peerPublicKey string, peerStats *PeerStats) {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		logger.Warning("Cannot send peer_connected event - WebSocket agent not available")
		return
	}

	message := GatewayMessage{
		Type:      "peer_connected",
		AgentID:   m.agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interface_name":  interfaceName,
			"peer_public_key": peerPublicKey,
			"endpoint":        peerStats.Endpoint,
			"endpoint_ip":     peerStats.ConnectedIP,
			"last_handshake":  peerStats.LastHandshake,
			"allowed_ips":     peerStats.AllowedIPs,
			"timestamp":       time.Now().Unix(),
		},
	}

	if err := wsAgent.SendMessage(message); err != nil {
		logger.Error("Failed to send peer_connected event: %v", err)
	} else {
		logger.Info("Sent peer_connected event for peer on %s (endpoint: %s)",
			interfaceName, peerStats.ConnectedIP)
	}
}

// updatePeerMetrics updates peer metrics in the database
// updatePeerMetrics - REMOVED: Agent operates in WebSocket-only mode
// Peer metrics are sent to gateway via WebSocket (sendInterfaceToGateway)
func (m *WireGuardMonitor) updatePeerMetrics(interfaceName string, stats *InterfaceStats) error {
	// WebSocket-only mode: no database operations
	// Peer metrics are sent to gateway via sendInterfaceToGateway()
	return nil
}

// measurePeerLatency measures latency to connected peers
// measurePeerLatency - REMOVED: Agent operates in WebSocket-only mode
// Latency measurements are handled by gateway or sent via WebSocket
func (m *WireGuardMonitor) measurePeerLatency(interfaceName string) error {
	// WebSocket-only mode: no database operations
	// Latency measurements can be included in WebSocket metrics
	return nil
}

// pingHost pings a host and returns latency in milliseconds
func (m *WireGuardMonitor) pingHost(host string) float64 {
	cmd := exec.Command("sudo", "ping", "-c", "3", "-W", "1", host)
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	// Parse average latency from ping output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "min/avg/max") {
			// Extract avg value: rtt min/avg/max/mdev = 0.123/0.456/0.789/0.123 ms
			parts := strings.Split(line, "=")
			if len(parts) >= 2 {
				values := strings.TrimSpace(parts[1])
				values = strings.TrimSuffix(values, " ms")
				nums := strings.Split(values, "/")
				if len(nums) >= 2 {
					if avg, err := strconv.ParseFloat(nums[1], 64); err == nil {
						return avg
					}
				}
			}
		}
	}

	return 0
}

// storeMetrics - REMOVED: Agent operates in WebSocket-only mode
// Time series metrics are sent to gateway via WebSocket for centralized storage
func (m *WireGuardMonitor) storeMetrics(interfaceName string, stats *InterfaceStats) error {
	// WebSocket-only mode: no database operations
	// Metrics are sent to gateway via WebSocket for centralized time series storage
	return nil
}
