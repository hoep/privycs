package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ============================================================================
// OPENVPN METRICS COLLECTOR - PHASE 4.6
// ============================================================================
//
// This file implements periodic metrics collection from OpenVPN interfaces.
// Collects client connection status, traffic statistics, and sends to Gateway.
//
// Architecture Compliance:
// - Runs as background goroutine in Agent
// - Collects metrics via management interface
// - Sends metrics to Gateway via WebSocket ONLY
// - NO direct database access

// OpenVPNMetricsCollector handles periodic metrics collection
type OpenVPNMetricsCollector struct {
	agent         *WebSocketAgent
	interfaces    map[string]*OpenVPNInterfaceState
	checkInterval time.Duration
	intervalMutex sync.RWMutex
	stopCh        chan struct{}
	restartCh     chan struct{} // Signal to restart ticker with new interval
	mutex         sync.RWMutex
}

// OpenVPNInterfaceState tracks interface state
type OpenVPNInterfaceState struct {
	Name            string
	ManagementPort  int
	LastCheck       time.Time
	PreviousClients map[string]*OpenVPNClientSnapshot // Track clients for connect/disconnect detection
}

// OpenVPNClientSnapshot stores client data for comparison between collection cycles
type OpenVPNClientSnapshot struct {
	CommonName     string
	RealAddress    string
	VirtualAddress string
	ConnectedSince int64
}

// ============================================================================
// TODO-4.6.1: Implement OpenVPNMetricsCollector struct
// ============================================================================

// NewOpenVPNMetricsCollector creates a new metrics collector
func NewOpenVPNMetricsCollector(agent *WebSocketAgent) *OpenVPNMetricsCollector {
	return &OpenVPNMetricsCollector{
		agent:         agent,
		interfaces:    make(map[string]*OpenVPNInterfaceState),
		checkInterval: 30 * time.Second, // Default, will be updated from Gateway config
		stopCh:        make(chan struct{}),
		restartCh:     make(chan struct{}, 1), // Buffered to avoid blocking
	}
}

// UpdateInterval updates the collection interval and restarts the ticker
func (c *OpenVPNMetricsCollector) UpdateInterval(newInterval time.Duration) {
	c.intervalMutex.Lock()
	oldInterval := c.checkInterval
	c.checkInterval = newInterval
	c.intervalMutex.Unlock()

	if oldInterval != newInterval {
		log.Printf("[INFO] agent: OpenVPN metrics collector interval changed: %v -> %v", oldInterval, newInterval)
		// Signal restart (non-blocking)
		select {
		case c.restartCh <- struct{}{}:
		default:
		}
	}
}

// getInterval returns the current interval (thread-safe)
func (c *OpenVPNMetricsCollector) getInterval() time.Duration {
	c.intervalMutex.RLock()
	defer c.intervalMutex.RUnlock()
	return c.checkInterval
}

// ============================================================================
// TODO-4.6.2: Implement Start()
// ============================================================================

// Start begins metrics collection
func (c *OpenVPNMetricsCollector) Start() {
	log.Printf("[INFO] agent: Starting OpenVPN metrics collector (interval: %v)", c.checkInterval)

	// Discover existing interfaces on startup
	c.discoverInterfaces()

	// Start collection loop
	go c.collectionLoop()
}

// ============================================================================
// TODO-4.6.3: Implement Stop()
// ============================================================================

// Stop stops metrics collection
func (c *OpenVPNMetricsCollector) Stop() {
	log.Printf("[INFO] agent: Stopping OpenVPN metrics collector")
	close(c.stopCh)
}

// ============================================================================
// TODO-4.6.4: Implement collectMetrics()
// ============================================================================

// collectionLoop runs periodic metrics collection
func (c *OpenVPNMetricsCollector) collectionLoop() {
	interval := c.getInterval()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.collectAllMetrics()
		case <-c.restartCh:
			// Restart ticker with new interval
			ticker.Stop()
			newInterval := c.getInterval()
			ticker = time.NewTicker(newInterval)
			log.Printf("[INFO] agent: OpenVPN metrics collector ticker restarted with interval: %v", newInterval)
		case <-c.stopCh:
			return
		}
	}
}

// collectAllMetrics collects metrics from all interfaces
func (c *OpenVPNMetricsCollector) collectAllMetrics() {
	// Rediscover interfaces periodically
	c.discoverInterfaces()

	c.mutex.RLock()
	interfaces := make([]*OpenVPNInterfaceState, 0, len(c.interfaces))
	for _, iface := range c.interfaces {
		interfaces = append(interfaces, iface)
	}
	c.mutex.RUnlock()

	// Collect from each interface
	for _, iface := range interfaces {
		if err := c.collectInterfaceMetrics(iface); err != nil {
			log.Printf("[ERROR] agent: Failed to collect metrics for %s: %v", iface.Name, err)
		}
	}
}

// collectInterfaceMetrics collects metrics from a single interface
func (c *OpenVPNMetricsCollector) collectInterfaceMetrics(iface *OpenVPNInterfaceState) error {
	log.Printf("[DEBUG] agent: Collecting metrics from %s (port %d)", iface.Name, iface.ManagementPort)

	// Connect to management interface
	mgmt := NewOpenVPNManagementClient("127.0.0.1", iface.ManagementPort, "")
	if err := mgmt.Connect(); err != nil {
		return fmt.Errorf("connect to management interface: %w", err)
	}
	defer func() { _ = mgmt.Close() }()

	// Get status
	status, err := mgmt.GetStatus()
	if err != nil {
		return err
	}

	// Get load stats
	loadStats, err := mgmt.GetLoadStats()
	if err != nil {
		log.Printf("[DEBUG] agent: Failed to get load stats for %s: %v", iface.Name, err)
		loadStats = &LoadStats{} // Use empty stats
	}

	// Log status info
	log.Printf("[DEBUG] agent: OpenVPN status for %s: %d clients connected", iface.Name, len(status.Clients))
	for _, client := range status.Clients {
		log.Printf("[DEBUG] agent: - Client: %s (VirtAddr: %s, RealAddr: %s)", client.CommonName, client.VirtualAddress, client.RealAddress)
	}

	// Ping each connected client to measure latency
	for i, client := range status.Clients {
		if client.VirtualAddress != "" {
			status.Clients[i].LatencyMs = pingVPNPeer(client.VirtualAddress)
		}
	}

	// Detect client connect/disconnect events by comparing with previous state
	c.detectClientEvents(iface, status)

	// Send metrics to Gateway via WebSocket
	c.sendMetrics(iface.Name, status, loadStats)

	// Update last check time
	c.mutex.Lock()
	if state, exists := c.interfaces[iface.Name]; exists {
		state.LastCheck = time.Now()
	}
	c.mutex.Unlock()

	return nil
}

// detectClientEvents compares current clients with previous state and sends connect/disconnect events
func (c *OpenVPNMetricsCollector) detectClientEvents(iface *OpenVPNInterfaceState, status *OpenVPNStatus) {
	// Build current clients map (key: CommonName)
	currentClients := make(map[string]*OpenVPNClientSnapshot)
	for _, client := range status.Clients {
		currentClients[client.CommonName] = &OpenVPNClientSnapshot{
			CommonName:     client.CommonName,
			RealAddress:    client.RealAddress,
			VirtualAddress: client.VirtualAddress,
			ConnectedSince: client.ConnectedSince,
		}
	}

	// Get previous clients (thread-safe)
	c.mutex.RLock()
	previousClients := iface.PreviousClients
	if previousClients == nil {
		previousClients = make(map[string]*OpenVPNClientSnapshot)
	}
	c.mutex.RUnlock()

	// Detect new clients (in current but not in previous)
	for cn, client := range currentClients {
		if _, existed := previousClients[cn]; !existed {
			log.Printf("[INFO] agent: OpenVPN client connected: %s on %s (VirtAddr: %s)", cn, iface.Name, client.VirtualAddress)
			c.sendClientConnectEvent(iface.Name, client)
		}
	}

	// Detect disconnected clients (in previous but not in current)
	for cn, client := range previousClients {
		if _, exists := currentClients[cn]; !exists {
			log.Printf("[INFO] agent: OpenVPN client disconnected: %s from %s", cn, iface.Name)
			c.sendClientDisconnectEvent(iface.Name, client)
		}
	}

	// Detect IP changes for existing clients (border-crossing scenario).
	// When a VPN client crosses a country border, the tunnel survives but the
	// client's public IP changes. We detect this by comparing RealAddress
	// (host:port) between polling cycles and notify the gateway so it can
	// re-evaluate geo/latency-based routing without a full disconnect/reconnect.
	for cn, current := range currentClients {
		if previous, existed := previousClients[cn]; existed {
			currentIP := extractIPFromRealAddress(current.RealAddress)
			previousIP := extractIPFromRealAddress(previous.RealAddress)
			if currentIP != "" && previousIP != "" && currentIP != previousIP {
				log.Printf("[INFO] agent: OpenVPN client IP changed: %s on %s (%s -> %s)",
					cn, iface.Name, previousIP, currentIP)
				c.sendClientIPChangedEvent(iface.Name, current, previousIP)
			}
		}
	}

	// Update previous clients for next cycle (thread-safe)
	c.mutex.Lock()
	iface.PreviousClients = currentClients
	c.mutex.Unlock()
}

// sendClientConnectEvent sends openvpn_client_connect event to Gateway
func (c *OpenVPNMetricsCollector) sendClientConnectEvent(interfaceName string, client *OpenVPNClientSnapshot) {
	applyOpenVPNClientLANRoutes(interfaceName, client.CommonName)
	_ = c.agent.SendMessage(GatewayMessage{
		Type: "openvpn_client_connect",
		Data: map[string]interface{}{
			"interface_name":  interfaceName,
			"client_name":     client.CommonName,
			"common_name":     client.CommonName,
			"real_address":    client.RealAddress,
			"virtual_address": client.VirtualAddress,
			"connected_since": client.ConnectedSince,
			"timestamp":       time.Now().Unix(),
		},
	})
	log.Printf("[INFO] agent: Sent openvpn_client_connect event for %s on %s", client.CommonName, interfaceName)
}

// sendClientDisconnectEvent sends openvpn_client_disconnect event to Gateway
func (c *OpenVPNMetricsCollector) sendClientDisconnectEvent(interfaceName string, client *OpenVPNClientSnapshot) {
	_ = c.agent.SendMessage(GatewayMessage{
		Type: "openvpn_client_disconnect",
		Data: map[string]interface{}{
			"interface_name":  interfaceName,
			"client_name":     client.CommonName,
			"common_name":     client.CommonName,
			"real_address":    client.RealAddress,
			"virtual_address": client.VirtualAddress,
			"timestamp":       time.Now().Unix(),
		},
	})
	log.Printf("[INFO] agent: Sent openvpn_client_disconnect event for %s from %s", client.CommonName, interfaceName)
}

// sendClientIPChangedEvent sends openvpn_client_ip_changed event to Gateway
// when an existing client's public IP changes (e.g., border crossing)
func (c *OpenVPNMetricsCollector) sendClientIPChangedEvent(interfaceName string, client *OpenVPNClientSnapshot, previousIP string) {
	_ = c.agent.SendMessage(GatewayMessage{
		Type: "openvpn_client_ip_changed",
		Data: map[string]interface{}{
			"interface_name":  interfaceName,
			"client_name":     client.CommonName,
			"common_name":     client.CommonName,
			"real_address":    client.RealAddress,
			"virtual_address": client.VirtualAddress,
			"previous_ip":     previousIP,
			"connected_since": client.ConnectedSince,
			"timestamp":       time.Now().Unix(),
		},
	})
	log.Printf("[INFO] agent: Sent openvpn_client_ip_changed event for %s on %s (prev=%s)", client.CommonName, interfaceName, previousIP)
}

// extractIPFromRealAddress extracts the IP portion from an OpenVPN RealAddress.
// Handles formats: "1.2.3.4:port", "udp:1.2.3.4:port", "udp6:[::1]:port", etc.
func extractIPFromRealAddress(addr string) string {
	if addr == "" {
		return ""
	}

	// Remove protocol prefix (udp:, udp6:, tcp:, tcp6:)
	cleaned := addr
	if idx := strings.Index(cleaned, ":"); idx != -1 {
		prefix := cleaned[:idx]
		if prefix == "udp" || prefix == "udp6" || prefix == "tcp" || prefix == "tcp6" {
			cleaned = cleaned[idx+1:]
		}
	}

	// Handle IPv6 in brackets: [IPv6]:port -> IPv6
	if strings.HasPrefix(cleaned, "[") {
		if endBracket := strings.Index(cleaned, "]"); endBracket != -1 {
			return cleaned[1:endBracket]
		}
	}

	// Handle IPv4:port -> IPv4
	if lastColon := strings.LastIndex(cleaned, ":"); lastColon != -1 {
		return cleaned[:lastColon]
	}

	return cleaned
}

// ============================================================================
// TODO-4.6.5: Implement discoverInterfaces()
// ============================================================================

// discoverInterfaces discovers active OpenVPN interfaces
func (c *OpenVPNMetricsCollector) discoverInterfaces() {
	// List all .conf files in /etc/openvpn/server/
	confFiles, err := filepath.Glob(filepath.Join(openVPNServerConfigDir, "*.conf"))
	if err != nil {
		log.Printf("[ERROR] agent: Failed to discover OpenVPN interfaces: %v", err)
		return
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	// An interface whose config file is gone was deleted; the loop below only
	// visits existing files, so without this it would be polled until restart.
	present := make(map[string]bool, len(confFiles))
	for _, confPath := range confFiles {
		present[strings.TrimSuffix(filepath.Base(confPath), ".conf")] = true
	}
	c.pruneDeletedInterfaces(present)

	// Check each config file
	for _, confPath := range confFiles {
		interfaceName := strings.TrimSuffix(filepath.Base(confPath), ".conf")

		// Check if service is running
		serviceName := "openvpn-server@" + interfaceName
		cmd := execCommand("systemctl", "is-active", serviceName)
		output, _ := cmd.Output()

		if strings.TrimSpace(string(output)) == "active" {
			// Parse management port from config (default: 7505)
			managementPort := c.parseManagementPort(confPath)

			// Add or update interface
			if _, exists := c.interfaces[interfaceName]; !exists {
				c.interfaces[interfaceName] = &OpenVPNInterfaceState{
					Name:            interfaceName,
					ManagementPort:  managementPort,
					LastCheck:       time.Time{},
					PreviousClients: make(map[string]*OpenVPNClientSnapshot),
				}
				log.Printf("[INFO] agent: Discovered OpenVPN interface: %s (management port: %d)", interfaceName, managementPort)
			}
		} else {
			// Remove inactive interface
			if _, exists := c.interfaces[interfaceName]; exists {
				delete(c.interfaces, interfaceName)
				log.Printf("[INFO] agent: Removed inactive OpenVPN interface: %s", interfaceName)
			}
		}
	}
}

// pruneDeletedInterfaces drops tracked interfaces that have no config file
// any more. The caller holds c.mutex.
func (c *OpenVPNMetricsCollector) pruneDeletedInterfaces(present map[string]bool) {
	for name := range c.interfaces {
		if !present[name] {
			delete(c.interfaces, name)
			log.Printf("[INFO] agent: Removed deleted OpenVPN interface: %s", name)
		}
	}
}

// parseManagementPort extracts management port from config file using sudo
func (c *OpenVPNMetricsCollector) parseManagementPort(confPath string) int {
	// Use sudo cat to read root-owned config files
	cmd := execCommand("cat", confPath)
	data, err := cmd.Output()
	if err != nil {
		log.Printf("[ERROR] agent: Failed to read config %s: %v", confPath, err)
		return 7505 // Default port
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "management ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				var port int
				if _, err := fmt.Sscanf(parts[2], "%d", &port); err == nil {
					return port
				}
			}
		}
	}

	return 7505 // Default port
}

// ============================================================================
// TODO-4.6.6: Implement sendClientMetrics()
// ============================================================================

// sendMetrics sends metrics to Gateway via WebSocket
func (c *OpenVPNMetricsCollector) sendMetrics(interfaceName string, status *OpenVPNStatus, loadStats *LoadStats) {
	// Calculate packet loss for tun interfaces
	tunPacketLoss := calculatePacketLossForInterface("tun")

	// Build clients array
	clients := make([]map[string]interface{}, 0, len(status.Clients))
	for _, client := range status.Clients {
		clientMap := map[string]interface{}{
			"common_name":     client.CommonName,
			"real_address":    client.RealAddress,
			"virtual_address": client.VirtualAddress,
			"bytes_received":  client.BytesReceived,
			"bytes_sent":      client.BytesSent,
			"connected_since": client.ConnectedSince,
			"latency_ms":      client.LatencyMs,
		}
		clients = append(clients, clientMap)
	}

	// Find packet loss for this interface (tun0, tun1, etc.)
	// OpenVPN tun devices are named tunN, try common patterns
	var packetLoss float64
	for tunName, loss := range tunPacketLoss {
		// Use the first tun interface found (typically matches the OpenVPN interface)
		_ = tunName
		packetLoss = loss
		break
	}

	// Send openvpn_client_stats message to Gateway
	_ = c.agent.SendMessage(GatewayMessage{
		Type: "openvpn_client_stats",
		Data: map[string]interface{}{
			"interface_name":      interfaceName,
			"clients":             clients,
			"num_clients":         loadStats.NumClients,
			"bytes_in":            loadStats.BytesIn,
			"bytes_out":           loadStats.BytesOut,
			"packet_loss_percent": packetLoss,
			"timestamp":           time.Now().Unix(),
		},
	})

	log.Printf("[DEBUG] agent: Sent OpenVPN metrics for %s: %d clients, %d bytes in, %d bytes out",
		interfaceName, loadStats.NumClients, loadStats.BytesIn, loadStats.BytesOut)
}

// AddInterface adds an interface to monitor
func (c *OpenVPNMetricsCollector) AddInterface(name string, managementPort int) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.interfaces[name] = &OpenVPNInterfaceState{
		Name:            name,
		ManagementPort:  managementPort,
		LastCheck:       time.Time{},
		PreviousClients: make(map[string]*OpenVPNClientSnapshot),
	}

	log.Printf("[INFO] agent: Added OpenVPN interface to metrics collector: %s (port: %d)", name, managementPort)
}

// RemoveInterface removes an interface from monitoring
func (c *OpenVPNMetricsCollector) RemoveInterface(name string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.interfaces, name)
	log.Printf("[INFO] agent: Removed OpenVPN interface from metrics collector: %s", name)
}
