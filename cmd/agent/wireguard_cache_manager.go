package main

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// WireGuardPeerData represents peer data from wg show dump
type WireGuardPeerData struct {
	PublicKey     string
	Endpoint      string
	AllowedIPs    string
	HandshakeTime int64
	RxBytes       uint64
	TxBytes       uint64
	IsActive      bool
	LatencyMs     float64
}

// WireGuardInterfaceData represents interface data from wg show dump
type WireGuardInterfaceData struct {
	Name  string
	Peers []WireGuardPeerData
}

// WireGuardData caches all WireGuard data from single wg show all dump call
type WireGuardData struct {
	Interfaces []WireGuardInterfaceData
	Timestamp  time.Time
}

// VPNPeerMetric represents VPN peer metrics
type VPNPeerMetric struct {
	InterfaceName string    `json:"interface_name"`
	PeerPublicKey string    `json:"peer_public_key"`
	PeerEndpoint  string    `json:"peer_endpoint"`
	AllowedIPs    string    `json:"allowed_ips"`
	Status        string    `json:"status"`
	BytesReceived uint64    `json:"bytes_received"`
	BytesSent     uint64    `json:"bytes_sent"`
	LastHandshake time.Time `json:"last_handshake"`
	HandshakeAgo  string    `json:"handshake_ago"`
	LatencyMs     float64   `json:"latency_ms"`
	IsActive      bool      `json:"is_active"`
}

// VPNInterfaceMetric represents VPN interface metrics with peer counts
type VPNInterfaceMetric struct {
	InterfaceName     string          `json:"interface_name"`
	InterfaceType     string          `json:"interface_type"`
	Status            string          `json:"status"`
	ConnectedPeers    int             `json:"connected_peers"`
	TotalPeers        int             `json:"total_peers"`
	BytesReceived     uint64          `json:"bytes_received"`
	BytesSent         uint64          `json:"bytes_sent"`
	LastHandshake     time.Time       `json:"last_handshake"`
	ThroughputMbps    float64         `json:"throughput_mbps"`
	LatencyMs         float64         `json:"latency_ms"`
	PacketLossPercent float64         `json:"packet_loss_percent"`
	Peers             []VPNPeerMetric `json:"peers"`
}

// updateWireGuardCache updates cached WireGuard data using single wg show all dump call
func (c *WSMetricsCollector) updateWireGuardCache() {
	// Cache data for 1 second to avoid multiple calls per collection cycle
	if c.cachedWgData != nil && time.Since(c.lastWgUpdate) < time.Second {
		return
	}

	// Single wg show all dump call for all interfaces and peers in root namespace
	cmd := exec.Command("sudo", "wg", "show", "all", "dump")
	output, err := cmd.Output()
	if err != nil {
		output = []byte{}
	}

	// Also collect from network namespaces (overlay peer interfaces)
	nsOutput := c.collectNamespaceWireGuardDump()
	if nsOutput != "" {
		output = append(output, []byte("\n"+nsOutput)...)
	}

	if len(output) == 0 {
		c.cachedWgData = &WireGuardData{Interfaces: []WireGuardInterfaceData{}, Timestamp: time.Now()}
		c.lastWgUpdate = time.Now()
		return
	}

	c.cachedWgData = c.parseWireGuardDump(string(output))
	c.lastWgUpdate = time.Now()
}

// collectNamespaceWireGuardDump collects WireGuard dump data from all ns-* namespaces
// Interface names are tagged with namespace: "AT-VIE-001@ns-AT-VIE-001" for gateway identification
func (c *WSMetricsCollector) collectNamespaceWireGuardDump() string {
	// Get list of network namespaces
	cmd := exec.Command("sudo", "ip", "netns", "list")
	nsOutput, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(nsOutput))) == 0 {
		return ""
	}

	var allOutput strings.Builder

	// Parse namespaces - format: "ns-AT-VIE-001 (id: 1)"
	lines := strings.Split(string(nsOutput), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Extract namespace name (before space or end of line)
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		nsName := fields[0]

		// Only process ns-* namespaces (overlay peer namespaces)
		if !strings.HasPrefix(nsName, "ns-") {
			continue
		}

		// Run wg show all dump inside namespace
		nsCmd := exec.Command("sudo", "ip", "netns", "exec", nsName, "wg", "show", "all", "dump")
		output, err := nsCmd.Output()
		if err != nil || len(strings.TrimSpace(string(output))) == 0 {
			continue
		}

		// Tag interface names with namespace for gateway identification
		// Transform "interface_name ..." to "interface_name@ns-XXX ..."
		outputLines := strings.Split(string(output), "\n")
		for _, outputLine := range outputLines {
			outputLine = strings.TrimSpace(outputLine)
			if outputLine == "" {
				continue
			}

			outputFields := strings.Fields(outputLine)
			if len(outputFields) < 2 {
				continue
			}

			// Tag the interface name with namespace
			originalIfaceName := outputFields[0]
			taggedIfaceName := originalIfaceName + "@" + nsName
			outputFields[0] = taggedIfaceName

			// Reconstruct line with tagged interface name
			allOutput.WriteString(strings.Join(outputFields, "\t"))
			allOutput.WriteString("\n")
		}
	}

	return allOutput.String()
}

// parseWireGuardDump parses wg show all dump output into structured data
func (c *WSMetricsCollector) parseWireGuardDump(output string) *WireGuardData {
	lines := strings.Split(output, "\n")
	interfaceMap := make(map[string]*WireGuardInterfaceData)

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		interfaceName := fields[0]
		peerKey := fields[1]

		// Skip interface lines (where interface == peer)
		if interfaceName == peerKey {
			continue
		}

		// Get or create interface
		if _, exists := interfaceMap[interfaceName]; !exists {
			interfaceMap[interfaceName] = &WireGuardInterfaceData{
				Name:  interfaceName,
				Peers: []WireGuardPeerData{},
			}
		}

		// Parse peer data
		peer := WireGuardPeerData{
			PublicKey:  peerKey,
			Endpoint:   fields[3],
			AllowedIPs: fields[4],
		}

		// Parse handshake timestamp
		if handshakeStr := fields[5]; handshakeStr != "0" {
			if handshakeUnix, err := strconv.ParseInt(handshakeStr, 10, 64); err == nil {
				peer.HandshakeTime = handshakeUnix
				handshakeTime := time.Unix(handshakeUnix, 0)
				// Peer is active if handshake < 3 minutes old
				peer.IsActive = time.Since(handshakeTime) < 3*time.Minute
			}
		}

		// Parse transfer bytes
		if len(fields) >= 8 {
			peer.RxBytes, _ = strconv.ParseUint(fields[6], 10, 64)
			peer.TxBytes, _ = strconv.ParseUint(fields[7], 10, 64)
		}

		interfaceMap[interfaceName].Peers = append(interfaceMap[interfaceName].Peers, peer)
	}

	// Convert map to slice
	var interfaces []WireGuardInterfaceData
	for _, iface := range interfaceMap {
		interfaces = append(interfaces, *iface)
	}

	return &WireGuardData{
		Interfaces: interfaces,
		Timestamp:  time.Now(),
	}
}

// collectVPNInterfaceMetricsFromCache creates VPN metrics from cached WireGuard data
func (c *WSMetricsCollector) collectVPNInterfaceMetricsFromCache(ctx context.Context) []*VPNInterfaceMetric {
	if c.cachedWgData == nil {
		return nil
	}

	var metrics []*VPNInterfaceMetric
	for _, iface := range c.cachedWgData.Interfaces {
		interfaceMetric := c.createInterfaceMetricFromCache(iface)
		metrics = append(metrics, interfaceMetric)
	}

	return metrics
}

// createInterfaceMetricFromCache creates interface metrics from cached data
func (c *WSMetricsCollector) createInterfaceMetricFromCache(iface WireGuardInterfaceData) *VPNInterfaceMetric {
	totalPeers := len(iface.Peers)
	activePeers := 0
	var totalRxBytes, totalTxBytes uint64
	var lastHandshake time.Time
	var totalLatency float64
	var latencyCount int

	// Convert cached peers to VPNPeerMetric format
	peers := make([]VPNPeerMetric, 0, len(iface.Peers))

	// Collect latency measurements in parallel for all active peers
	type latencyResult struct {
		index   int
		latency float64
	}
	latencyChan := make(chan latencyResult, len(iface.Peers))
	activeCount := 0

	for i, cachedPeer := range iface.Peers {
		peer := VPNPeerMetric{
			InterfaceName: iface.Name,
			PeerPublicKey: cachedPeer.PublicKey,
			PeerEndpoint:  cachedPeer.Endpoint,
			AllowedIPs:    cachedPeer.AllowedIPs,
			BytesReceived: cachedPeer.RxBytes,
			BytesSent:     cachedPeer.TxBytes,
			LatencyMs:     cachedPeer.LatencyMs,
			IsActive:      cachedPeer.IsActive,
		}

		if cachedPeer.HandshakeTime > 0 {
			peer.LastHandshake = time.Unix(cachedPeer.HandshakeTime, 0)
			peer.HandshakeAgo = c.formatHandshakeAgo(peer.LastHandshake)
		}

		if peer.IsActive {
			peer.Status = "active"
			activePeers++
			// Launch parallel latency collection for active peers
			if peer.AllowedIPs != "" && peer.AllowedIPs != "(none)" {
				activeCount++
				// Check if this is a namespace interface (format: IF@ns-NAME)
				if strings.Contains(iface.Name, "@ns-") {
					// For namespace interfaces (VPN exit points), ping from inside the namespace
					parts := strings.SplitN(iface.Name, "@", 2)
					if len(parts) == 2 {
						nsName := parts[1] // e.g., "ns-AT-VIE-001"
						go func(idx int, namespace string) {
							latency := c.collectNamespaceLatency(namespace)
							latencyChan <- latencyResult{index: idx, latency: latency}
						}(i, nsName)
					} else {
						// Fallback to endpoint ping
						go func(idx int, allowedIPs, endpoint string) {
							latency := c.collectPeerLatencyWithEndpoint(allowedIPs, endpoint)
							latencyChan <- latencyResult{index: idx, latency: latency}
						}(i, peer.AllowedIPs, peer.PeerEndpoint)
					}
				} else {
					// For regular peers, ping the endpoint
					go func(idx int, allowedIPs, endpoint string) {
						latency := c.collectPeerLatencyWithEndpoint(allowedIPs, endpoint)
						latencyChan <- latencyResult{index: idx, latency: latency}
					}(i, peer.AllowedIPs, peer.PeerEndpoint)
				}
			}
		} else {
			peer.Status = "inactive"
		}

		totalRxBytes += peer.BytesReceived
		totalTxBytes += peer.BytesSent
		if peer.LastHandshake.After(lastHandshake) {
			lastHandshake = peer.LastHandshake
		}

		peers = append(peers, peer)
	}

	// Collect all latency results with timeout
	latencyMap := make(map[int]float64)
	timeout := time.After(3 * time.Second) // Max 3s total wait for all parallel pings through VPN tunnel
	for i := 0; i < activeCount; i++ {
		select {
		case result := <-latencyChan:
			latencyMap[result.index] = result.latency
		case <-timeout:
			// Timeout - use whatever results we got
			break
		}
	}

	// Apply latency results to peers
	for idx, latency := range latencyMap {
		if idx < len(peers) && latency > 0 {
			peers[idx].LatencyMs = latency
			totalLatency += latency
			latencyCount++
		}
	}

	// Get real traffic data from /proc/net/dev for this interface
	interfaceTrafficRx, interfaceTrafficTx := c.getInterfaceTrafficBytes(iface.Name)

	// Use interface traffic if peer traffic is minimal
	if totalRxBytes < interfaceTrafficRx || totalTxBytes < interfaceTrafficTx {
		totalRxBytes = interfaceTrafficRx
		totalTxBytes = interfaceTrafficTx
	}

	// Calculate average latency
	avgLatency := 0.0
	if latencyCount > 0 {
		avgLatency = totalLatency / float64(latencyCount)
	}

	// Calculate packet loss for this specific interface
	interfacePacketLoss := c.getInterfacePacketLoss(iface.Name)

	return &VPNInterfaceMetric{
		InterfaceName:     iface.Name,
		InterfaceType:     "wireguard",
		Status:            "active",
		ConnectedPeers:    activePeers,
		TotalPeers:        totalPeers,
		BytesReceived:     totalRxBytes,
		BytesSent:         totalTxBytes,
		LastHandshake:     lastHandshake,
		ThroughputMbps:    0.0,
		LatencyMs:         avgLatency,
		PacketLossPercent: interfacePacketLoss,
		Peers:             peers,
	}
}

// formatHandshakeAgo formats time since handshake
func (c *WSMetricsCollector) formatHandshakeAgo(handshakeTime time.Time) string {
	if handshakeTime.IsZero() {
		return "never"
	}
	duration := time.Since(handshakeTime)
	if duration < time.Minute {
		return fmt.Sprintf("%d seconds ago", int(duration.Seconds()))
	} else if duration < time.Hour {
		return fmt.Sprintf("%d minutes ago", int(duration.Minutes()))
	} else if duration < 24*time.Hour {
		return fmt.Sprintf("%d hours ago", int(duration.Hours()))
	}
	return fmt.Sprintf("%d days ago", int(duration.Hours()/24))
}
