package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ShieldMetricsCollector collects active overlay client connection data
type ShieldMetricsCollector struct {
	agentID               string
	wsAgent               *WebSocketAgent
	interval              time.Duration
	intervalMutex         sync.RWMutex
	stopCh                chan bool
	restartCh             chan bool // Signal to restart ticker with new interval
	stopped               bool
	namespaceLatencyCache map[string]float64
	latencyMutex          sync.RWMutex
}

// ShieldConnectionMetric represents a single overlay client connection
type ShieldConnectionMetric struct {
	// Client Info
	PeerName      string `json:"peer_name"`
	PeerPublicKey string `json:"peer_public_key"`
	InterfaceName string `json:"interface_name"`
	InterfaceRole string `json:"interface_role"`

	// Client Location (from endpoint IP - GeoIP placeholder)
	ClientIP          string  `json:"client_ip"`
	ClientCountry     string  `json:"client_country"`
	ClientCountryCode string  `json:"client_country_code"`
	ClientCity        string  `json:"client_city"`
	ClientLatitude    float64 `json:"client_latitude"`
	ClientLongitude   float64 `json:"client_longitude"`

	// Exit Point Info
	ExitPeerName    string  `json:"exit_peer_name"`
	ExitNamespace   string  `json:"exit_namespace"`
	ExitCountry     string  `json:"exit_country"`
	ExitCountryCode string  `json:"exit_country_code"`
	ExitCity        string  `json:"exit_city"`
	ExitLatitude    float64 `json:"exit_latitude"`
	ExitLongitude   float64 `json:"exit_longitude"`

	// Metrics
	LatencyMs         float64 `json:"latency_ms"`
	BandwidthUpMbps   float64 `json:"bandwidth_up_mbps"`
	BandwidthDownMbps float64 `json:"bandwidth_down_mbps"`
	PacketLoss        float64 `json:"packet_loss"`

	// Routing (gateway determines policy based on exit point selection)
	RoutingVia string `json:"routing_via"`

	// Status
	ConnectionStatus    string    `json:"connection_status"`
	LastHandshake       time.Time `json:"last_handshake"`
	LastHandshakeAgo    int64     `json:"last_handshake_ago"` // Seconds
	TransferRX          uint64    `json:"transfer_rx"`
	TransferTX          uint64    `json:"transfer_tx"`
	AllowedIPs          string    `json:"allowed_ips"`
	PersistentKeepalive int       `json:"persistent_keepalive"`
}

// OverlayInterface represents an overlay_clients interface
type OverlayInterface struct {
	Name          string
	InterfaceRole string
}

// ShieldPeerData represents peer data from wg show (for shield metrics)
type ShieldPeerData struct {
	PublicKey           string
	Endpoint            string
	AllowedIPs          string
	LatestHandshake     time.Time
	TransferRX          uint64
	TransferTX          uint64
	PersistentKeepalive int
}

// ExitPointInfo represents exit point routing information
// Agent only reports facts - gateway determines routing policy
type ExitPointInfo struct {
	ExitPeerName  string
	ExitNamespace string
	ExitEndpoint  string
}

// NewShieldMetricsCollector creates a new shield metrics collector
func NewShieldMetricsCollector(agentID string, wsAgent *WebSocketAgent) *ShieldMetricsCollector {
	return &ShieldMetricsCollector{
		agentID:               agentID,
		wsAgent:               wsAgent,
		interval:              30 * time.Second, // Default, will be updated from Gateway config
		stopCh:                make(chan bool),
		restartCh:             make(chan bool, 1), // Buffered to avoid blocking
		namespaceLatencyCache: make(map[string]float64),
	}
}

// UpdateInterval updates the collection interval and restarts the ticker
func (c *ShieldMetricsCollector) UpdateInterval(newInterval time.Duration) {
	c.intervalMutex.Lock()
	oldInterval := c.interval
	c.interval = newInterval
	c.intervalMutex.Unlock()

	if oldInterval != newInterval {
		logger.Info("Shield metrics collector interval changed: %v -> %v", oldInterval, newInterval)
		// Signal restart (non-blocking)
		select {
		case c.restartCh <- true:
		default:
		}
	}
}

// getInterval returns the current interval (thread-safe)
func (c *ShieldMetricsCollector) getInterval() time.Duration {
	c.intervalMutex.RLock()
	defer c.intervalMutex.RUnlock()
	return c.interval
}

// Start begins periodic shield metrics collection
func (c *ShieldMetricsCollector) Start(ctx context.Context) {
	interval := c.getInterval()
	logger.Info("Starting Shield metrics collector (interval: %v)", interval)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Send initial metrics immediately
	if err := c.SendShieldMetrics(ctx); err != nil {
		logger.Error("Initial shield metrics send failed: %v", err)
	}

	for {
		select {
		case <-ticker.C:
			if err := c.SendShieldMetrics(ctx); err != nil {
				logger.Error("Shield metrics send failed: %v", err)
			}
		case <-c.restartCh:
			// Restart ticker with new interval
			ticker.Stop()
			newInterval := c.getInterval()
			ticker = time.NewTicker(newInterval)
			logger.Info("Shield metrics collector ticker restarted with interval: %v", newInterval)
		case <-c.stopCh:
			logger.Info("Shield metrics collector stopped")
			return
		case <-ctx.Done():
			logger.Info("Shield metrics collector context cancelled")
			return
		}
	}
}

// Stop stops the shield metrics collector
func (c *ShieldMetricsCollector) Stop() {
	if c.stopped {
		logger.Debug("Shield metrics collector already stopped")
		return
	}
	c.stopped = true
	close(c.stopCh)
}

// CollectShieldMetrics collects all active overlay client connections
func (c *ShieldMetricsCollector) CollectShieldMetrics(ctx context.Context) ([]*ShieldConnectionMetric, error) {
	metrics := []*ShieldConnectionMetric{}

	// 1. Get all overlay_clients interfaces (from /etc/wireguard and ip link)
	interfaces, err := c.getOverlayClientInterfaces(ctx)
	if err != nil {
		logger.Warning("Failed to get overlay client interfaces: %v", err)
		return metrics, nil // Return empty metrics, not error
	}

	if len(interfaces) == 0 {
		logger.Debug("No overlay_clients interfaces found")
		return metrics, nil
	}

	logger.Debug("Found %d overlay_clients interfaces", len(interfaces))

	// 2. For each overlay_clients interface, get active peers
	for _, iface := range interfaces {
		activePeers, err := c.getActivePeers(ctx, iface.Name)
		if err != nil {
			logger.Warning("Failed to get active peers for %s: %v", iface.Name, err)
			continue
		}

		if len(activePeers) == 0 {
			logger.Debug("No active peers on interface %s", iface.Name)
			continue
		}

		logger.Debug("Interface %s has %d active peers", iface.Name, len(activePeers))

		// 3. For each peer, get routing and exit information
		for _, peer := range activePeers {
			// Get which exit point this peer is using
			exitInfo, err := c.getExitPointInfo(ctx, peer.PublicKey, iface.Name)
			if err != nil {
				logger.Debug("No exit info for peer %s on %s: %v", peer.PublicKey[:16], iface.Name, err)
				// Skip peers without routing configuration
				continue
			}

			// Parse endpoint IP for GeoIP
			clientIP := c.parseEndpointIP(peer.Endpoint)

			// Skip peers without a valid endpoint IP (e.g., "(none)" means peer never connected)
			if clientIP == "" {
				logger.Debug("Skipping peer %s - no endpoint IP (never connected or currently offline)", peer.PublicKey[:16])
				continue
			}

			clientGeo := c.mockGeoIPLookup(clientIP)

			// Get exit point geo location (mock for now)
			exitGeo := c.mockExitGeoLocation(exitInfo.ExitNamespace)

			// Get namespace latency (ping to exit point via tunnel)
			// This measures Gateway->Exit latency through the WireGuard tunnel
			latency := c.getNamespaceLatency(ctx, exitInfo.ExitNamespace)

			// Calculate handshake age
			handshakeAgo := int64(0)
			if !peer.LatestHandshake.IsZero() {
				handshakeAgo = int64(time.Since(peer.LatestHandshake).Seconds())
			}

			// Build metric
			metric := &ShieldConnectionMetric{
				PeerName:      peer.PublicKey, // Use public key as unique identifier
				PeerPublicKey: peer.PublicKey,
				InterfaceName: iface.Name,
				InterfaceRole: "overlay_clients",

				ClientIP:          clientIP,
				ClientCountry:     clientGeo.Country,
				ClientCountryCode: clientGeo.CountryCode,
				ClientCity:        clientGeo.City,
				ClientLatitude:    clientGeo.Latitude,
				ClientLongitude:   clientGeo.Longitude,

				ExitPeerName:    exitInfo.ExitPeerName,
				ExitNamespace:   exitInfo.ExitNamespace,
				ExitCountry:     exitGeo.Country,
				ExitCountryCode: exitGeo.CountryCode,
				ExitCity:        exitGeo.City,
				ExitLatitude:    exitGeo.Latitude,
				ExitLongitude:   exitGeo.Longitude,

				LatencyMs:         latency,
				BandwidthUpMbps:   float64(peer.TransferTX) / (1024 * 1024), // Bytes to MB
				BandwidthDownMbps: float64(peer.TransferRX) / (1024 * 1024),
				PacketLoss:        0, // TODO: Implement packet loss calculation

				RoutingVia: fmt.Sprintf("%s -> %s", iface.Name, exitInfo.ExitPeerName),

				ConnectionStatus:    c.determineConnectionStatus(peer),
				LastHandshake:       peer.LatestHandshake,
				LastHandshakeAgo:    handshakeAgo,
				TransferRX:          peer.TransferRX,
				TransferTX:          peer.TransferTX,
				AllowedIPs:          peer.AllowedIPs,
				PersistentKeepalive: peer.PersistentKeepalive,
			}

			metrics = append(metrics, metric)
		}
	}

	logger.Info("Collected %d shield connection metrics", len(metrics))
	return metrics, nil
}

// SendShieldMetrics sends shield metrics to gateway via WebSocket
func (c *ShieldMetricsCollector) SendShieldMetrics(ctx context.Context) error {
	metrics, err := c.CollectShieldMetrics(ctx)
	if err != nil {
		return fmt.Errorf("failed to collect shield metrics: %w", err)
	}

	// Send to gateway via WebSocket
	message := GatewayMessage{
		Type: "overlay_shield_metrics",
		Data: map[string]interface{}{
			"agent_id":    c.agentID,
			"timestamp":   time.Now().Unix(),
			"connections": metrics,
			"count":       len(metrics),
		},
	}

	if err := c.wsAgent.SendMessage(message); err != nil {
		return fmt.Errorf("failed to send shield metrics: %w", err)
	}

	logger.Debug("Sent %d shield connection metrics to gateway", len(metrics))
	return nil
}

// ============================================================================
// HELPER METHODS
// ============================================================================

// getOverlayClientInterfaces gets all overlay_clients interfaces
// Uses ip link to find active interfaces, then checks /etc/wireguard configs
func (c *ShieldMetricsCollector) getOverlayClientInterfaces(ctx context.Context) ([]OverlayInterface, error) {
	interfaces := []OverlayInterface{}

	// Strategy: Get ALL WireGuard interfaces, then check their config files for role marker
	// Config files should have comment: # Interface-Role: overlay_clients

	// First, get all WireGuard + AmneziaWG interfaces from system (requires sudo).
	// wg and awg use separate netlink families so each tool only lists its own variant.
	wgCmd := execCommandContext(ctx, "wg", "show", "interfaces")
	wgOut, wgErr := wgCmd.CombinedOutput()
	awgCmd := execCommandContext(ctx, "awg", "show", "interfaces")
	awgOut, _ := awgCmd.CombinedOutput()
	if wgErr != nil && len(awgOut) == 0 {
		logger.Debug("Failed to get WG/AWG interfaces: %v", wgErr)
		return interfaces, nil
	}

	// Parse interface names (space-separated, possibly across both outputs)
	ifaceNames := append(
		strings.Fields(strings.TrimSpace(string(wgOut))),
		strings.Fields(strings.TrimSpace(string(awgOut)))...,
	)

	// For each interface, check if it's an overlay_clients interface.
	// AWG interfaces store the same role-marker comment but live in
	// /etc/amnezia/amneziawg/; fall back to that path when the vanilla
	// path is missing.
	for _, ifName := range ifaceNames {
		// Check config file for role marker comment: # Interface-Role: overlay_clients
		configPath := fmt.Sprintf("/etc/wireguard/%s.conf", ifName)
		// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
		configData, err := os.ReadFile(configPath)
		if err != nil {
			awgPath := fmt.Sprintf("/etc/amnezia/amneziawg/%s.conf", ifName)
			// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
			if awgData, awgErr := os.ReadFile(awgPath); awgErr == nil {
				configData = awgData
				configPath = awgPath
				err = nil
			}
		}

		isOverlayClient := false
		if err == nil {
			// Check for role marker in config
			if strings.Contains(string(configData), "# Interface-Role: overlay_clients") ||
				strings.Contains(string(configData), "#Interface-Role:overlay_clients") {
				isOverlayClient = true
				logger.Debug("Found overlay_clients marker in %s config", ifName)
			}
		}

		// If no config or no marker, include all interfaces and let peer routing filter later
		// This ensures we don't miss interfaces due to missing/incomplete configs
		if !isOverlayClient {
			logger.Debug("No role marker for %s, including as potential overlay_clients", ifName)
			isOverlayClient = true // Include all WireGuard interfaces by default
		}

		if isOverlayClient {
			interfaces = append(interfaces, OverlayInterface{
				Name:          ifName,
				InterfaceRole: "overlay_clients",
			})
		}
	}

	logger.Debug("Found %d potential overlay_clients interfaces (will filter by peer routing)", len(interfaces))
	return interfaces, nil
}

// getActivePeers gets active peers for a WireGuard interface
func (c *ShieldMetricsCollector) getActivePeers(ctx context.Context, interfaceName string) ([]ShieldPeerData, error) {
	peers := []ShieldPeerData{}

	// Try wg show dump first, fall back to awg show dump for AmneziaWG interfaces.
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := execCommandContext(ctx, "wg", "show", interfaceName, "dump")
	output, err := cmd.CombinedOutput()
	if err != nil {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		awgCmd := execCommandContext(ctx, "awg", "show", interfaceName, "dump")
		output, err = awgCmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("wg/awg show failed: %w", err)
		}
	}

	lines := strings.Split(string(output), "\n")
	// Skip first line (interface line) and empty lines
	for i, line := range lines {
		if i == 0 || line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}

		// Parse wg dump format:
		// PublicKey Preshared Endpoint AllowedIPs LatestHandshake TransferRX TransferTX PersistentKeepalive
		peer := ShieldPeerData{
			PublicKey:  fields[0],
			Endpoint:   fields[2],
			AllowedIPs: fields[3],
		}

		// Parse handshake timestamp
		if handshakeUnix, err := strconv.ParseInt(fields[4], 10, 64); err == nil && handshakeUnix > 0 {
			peer.LatestHandshake = time.Unix(handshakeUnix, 0)
		}

		// Parse transfer stats
		if rx, err := strconv.ParseUint(fields[5], 10, 64); err == nil {
			peer.TransferRX = rx
		}
		if tx, err := strconv.ParseUint(fields[6], 10, 64); err == nil {
			peer.TransferTX = tx
		}

		// Parse keepalive
		if keepalive, err := strconv.Atoi(fields[7]); err == nil {
			peer.PersistentKeepalive = keepalive
		}

		peers = append(peers, peer)
	}

	return peers, nil
}

// getExitPointInfo gets routing information for a peer (which exit it uses)
func (c *ShieldMetricsCollector) getExitPointInfo(ctx context.Context, peerPublicKey, interfaceName string) (*ExitPointInfo, error) {
	// Strategy:
	// 1. Get peer's allowed IPs from WireGuard
	// 2. Find routing table via ip rule for client IP
	// 3. Get default route in that table
	// 4. Extract namespace from veth interface
	// 5. Return namespace name as exit peer

	// Get peer info to extract allowed IPs
	peers, err := c.getActivePeers(ctx, interfaceName)
	if err != nil {
		return nil, fmt.Errorf("failed to get peers: %w", err)
	}

	// Find peer by public key
	var clientIP string
	for _, peer := range peers {
		if strings.Contains(peer.PublicKey, peerPublicKey[:16]) {
			// Parse first allowed IP (usually the /32 or /128)
			allowedIPs := strings.Split(peer.AllowedIPs, ",")
			if len(allowedIPs) > 0 {
				// Extract IP without CIDR
				ipCIDR := strings.TrimSpace(allowedIPs[0])
				if strings.Contains(ipCIDR, "/") {
					clientIP = strings.Split(ipCIDR, "/")[0]
				} else {
					clientIP = ipCIDR
				}
			}
			break
		}
	}

	if clientIP == "" {
		return nil, fmt.Errorf("no client IP found for peer")
	}

	logger.Debug("Looking up exit for client IP: %s", clientIP)

	// Get routing table ID for this client IP
	tableID, err := c.getRoutingTableForIP(ctx, clientIP)
	if err != nil {
		return nil, fmt.Errorf("no routing table for IP %s: %w", clientIP, err)
	}

	// Get default route in this routing table
	exitNamespace, exitGateway, err := c.getExitNamespaceFromTable(ctx, tableID)
	if err != nil {
		return nil, fmt.Errorf("failed to get exit namespace: %w", err)
	}

	logger.Debug("Client %s routes via namespace %s (table %s)", clientIP, exitNamespace, tableID)

	exitInfo := &ExitPointInfo{
		ExitPeerName:  exitNamespace, // Namespace name IS the peer name (e.g., AT-PR-104)
		ExitNamespace: "ns-" + exitNamespace,
		ExitEndpoint:  exitGateway,
	}

	return exitInfo, nil
}

// getRoutingTableForIP finds the routing table ID used for a specific client IP
func (c *ShieldMetricsCollector) getRoutingTableForIP(ctx context.Context, clientIP string) (string, error) {
	// Execute: ip rule list | grep "from <clientIP>"
	cmd := exec.CommandContext(ctx, "ip", "rule", "list")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ip rule list failed: %w", err)
	}

	// Parse output to find table ID
	// Format: "1000:	from 10.100.113.3 lookup 18816"
	// IMPORTANT: Only match priority 1000 rules (overlay routing), NOT lower priority rules (bypass networks)
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		// Must start with "1000:" to match only overlay routing rules
		if !strings.HasPrefix(line, "1000:") {
			continue
		}

		if strings.Contains(line, "from "+clientIP) && strings.Contains(line, "lookup") {
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "lookup" && i+1 < len(parts) {
					tableID := parts[i+1]
					// Skip "main", "local", "default" - we want numeric table IDs
					if tableID == "main" || tableID == "local" || tableID == "default" {
						continue
					}
					logger.Debug("Found routing table %s for IP %s (priority 1000)", tableID, clientIP)
					return tableID, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no routing table found for IP %s (priority 1000)", clientIP)
}

// getExitNamespaceFromTable extracts exit namespace from routing table
func (c *ShieldMetricsCollector) getExitNamespaceFromTable(ctx context.Context, tableID string) (string, string, error) {
	// Execute: ip route show table <tableID>
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "ip", "route", "show", "table", tableID)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("ip route show failed: %w", err)
	}

	// Parse default route
	// Format: "default via 10.200.188.2 dev v0-19937"
	lines := strings.Split(string(output), "\n")
	var vethDevice string
	var gateway string

	for _, line := range lines {
		if strings.HasPrefix(line, "default") {
			parts := strings.Fields(line)
			for i, part := range parts {
				if part == "via" && i+1 < len(parts) {
					gateway = parts[i+1]
				}
				if part == "dev" && i+1 < len(parts) {
					vethDevice = parts[i+1]
				}
			}
			break
		}
	}

	if vethDevice == "" {
		return "", "", fmt.Errorf("no default route in table %s", tableID)
	}

	logger.Debug("Found default route via %s dev %s", gateway, vethDevice)

	// Get namespace from veth device
	// Execute: ip -d link show <vethDevice>
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd = exec.CommandContext(ctx, "ip", "-d", "link", "show", vethDevice)
	output, err = cmd.CombinedOutput()
	if err != nil {
		return "", "", fmt.Errorf("ip link show failed: %w", err)
	}

	// Parse link-netns
	// Format: "link-netns ns-AT-PR-104"
	outputStr := string(output)
	if idx := strings.Index(outputStr, "link-netns "); idx >= 0 {
		remaining := outputStr[idx+len("link-netns "):]
		namespaceFull := strings.Fields(remaining)[0]

		// Extract peer name from namespace (remove "ns-" prefix)
		namespaceName := strings.TrimPrefix(namespaceFull, "ns-")

		logger.Debug("Extracted namespace: %s (peer: %s)", namespaceFull, namespaceName)
		return namespaceName, gateway, nil
	}

	return "", "", fmt.Errorf("no link-netns found for device %s", vethDevice)
}

// getNamespaceLatency retrieves or measures latency to a namespace exit point
// Returns cached value if available, otherwise measures via ping to 1.1.1.1 through namespace
// This measures the full gateway→exit point latency through the VPN tunnel
func (c *ShieldMetricsCollector) getNamespaceLatency(ctx context.Context, namespace string) float64 {
	// Check cache first (cache for 30 seconds to avoid excessive pings)
	c.latencyMutex.RLock()
	if latency, ok := c.namespaceLatencyCache[namespace]; ok {
		c.latencyMutex.RUnlock()
		return latency
	}
	c.latencyMutex.RUnlock()

	// Measure latency by pinging 1.1.1.1 from inside the namespace
	// This gives us the full gateway→exit point latency through the VPN tunnel
	latency := c.collectNamespaceLatency(namespace)

	// Cache result
	c.latencyMutex.Lock()
	c.namespaceLatencyCache[namespace] = latency
	c.latencyMutex.Unlock()

	return latency
}

// collectNamespaceLatency measures VPN tunnel latency via ns-checker subprocess.
func (c *ShieldMetricsCollector) collectNamespaceLatency(namespace string) float64 {
	ok, latency := GetNSChecker().Check(namespace, "1.1.1.1:443", 800*time.Millisecond)
	if ok {
		logger.Debug("[ShieldMetrics] Namespace %s latency: %.2f ms", namespace, latency)
		return latency
	}
	return 0.0
}

// measureLatency measures latency to an endpoint via ping
func (c *ShieldMetricsCollector) measureLatency(ctx context.Context, endpoint string) float64 {
	if endpoint == "" || endpoint == "(none)" {
		return 0
	}

	// Extract IP from endpoint (format: "IP:port")
	ip := endpoint
	if colonIdx := strings.LastIndex(endpoint, ":"); colonIdx > 0 {
		ip = endpoint[:colonIdx]
	}

	// Simple ping measurement
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "ping", "-c", "1", "-W", "1", ip)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0 // Endpoint not reachable
	}

	// Parse ping output for time
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) >= 2 {
				timeStr := strings.Fields(parts[1])[0]
				if latency, err := strconv.ParseFloat(timeStr, 64); err == nil {
					return latency
				}
			}
		}
	}

	return 0
}

// ============================================================================
// UTILITY METHODS
// ============================================================================

// parseEndpointIP extracts IP from endpoint string
// Handles both IPv4 (IP:port) and IPv6 ([IPv6]:port) formats
func (c *ShieldMetricsCollector) parseEndpointIP(endpoint string) string {
	if endpoint == "" || endpoint == "(none)" {
		return ""
	}

	// Handle IPv6 format: [2001:db8:...]:51418
	if strings.HasPrefix(endpoint, "[") {
		// Find closing bracket
		closeBracket := strings.Index(endpoint, "]")
		if closeBracket > 1 {
			// Extract IPv6 without brackets
			return endpoint[1:closeBracket]
		}
	}

	// Handle IPv4 format: 192.168.1.1:51820
	// Use LastIndex to handle IPv4 correctly (only one colon for port)
	if colonIdx := strings.LastIndex(endpoint, ":"); colonIdx > 0 {
		return endpoint[:colonIdx]
	}

	return endpoint
}

// derivePeerName creates a peer name from public key and allowed IPs
func (c *ShieldMetricsCollector) derivePeerName(publicKey, allowedIPs string) string {
	if allowedIPs != "" {
		// Use first allowed IP as identifier
		ips := strings.Split(allowedIPs, ",")
		if len(ips) > 0 {
			return fmt.Sprintf("client-%s", strings.TrimSpace(ips[0]))
		}
	}
	// Fallback to shortened public key
	if len(publicKey) >= 16 {
		return fmt.Sprintf("peer-%s", publicKey[:8])
	}
	return "unknown-peer"
}

// determineConnectionStatus determines if peer connection is active.
// Returns values matching the DB check constraint valid_connection_status:
// 'active', 'disconnected', 'degraded'
func (c *ShieldMetricsCollector) determineConnectionStatus(peer ShieldPeerData) string {
	if peer.LatestHandshake.IsZero() {
		return "disconnected"
	}

	// RX-counter-primary with hysteresis (a bare handshake-age threshold flaps).
	// See peer_connection_tracker.go.
	connected := peerConnTracker.evaluatePeerConnected(
		"shield|"+peer.PublicKey, peer.TransferRX, peer.LatestHandshake, time.Now())
	if connected {
		return "active"
	}
	return "degraded"
}

// ============================================================================
// MOCK GEOIP (Placeholder - replace with real GeoIP library)
// ============================================================================

type GeoLocation struct {
	Country     string
	CountryCode string
	City        string
	Latitude    float64
	Longitude   float64
}

// mockGeoIPLookup provides placeholder GeoIP data
// TODO: Replace with real GeoIP library (e.g., github.com/oschwald/geoip2-golang)
func (c *ShieldMetricsCollector) mockGeoIPLookup(ip string) *GeoLocation {
	// Placeholder - return unknown location
	return &GeoLocation{
		Country:     "Unknown",
		CountryCode: "XX",
		City:        "Unknown",
		Latitude:    0.0,
		Longitude:   0.0,
	}
}

// mockExitGeoLocation provides placeholder exit point geo data
// TODO: Query from gateway configuration or local cache
func (c *ShieldMetricsCollector) mockExitGeoLocation(namespace string) *GeoLocation {
	// Placeholder - derive from namespace name
	if strings.Contains(namespace, "us-east") {
		return &GeoLocation{
			Country:     "United States",
			CountryCode: "US",
			City:        "New York",
			Latitude:    40.7128,
			Longitude:   -74.0060,
		}
	}

	return &GeoLocation{
		Country:     "Unknown",
		CountryCode: "XX",
		City:        "Unknown",
		Latitude:    0.0,
		Longitude:   0.0,
	}
}
