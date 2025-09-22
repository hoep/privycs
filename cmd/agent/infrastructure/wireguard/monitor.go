package wireguard

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// WireGuardMonitor handles monitoring and syncing WireGuard configurations (WebSocket-only)
type WireGuardMonitor struct {
	agentID          string
	configDir        string
	checkInterval    time.Duration
	stopChan         chan struct{}
	configTimestamps map[string]int64 // map[filename]mtime
	mu               sync.RWMutex
	encryption       *EncryptionService
	wsAgent          WebSocketAgentInterface // Interface for WebSocket communication
}

// Interface represents a WireGuard interface configuration
type Interface struct {
	ID              int
	Name            string
	Type            string // "server", "client", "routing"
	ListenPort      *int
	PrivateKey             string // Plain text (only in memory)
	PrivateKeyEncrypted    string // Encrypted for database storage
	PublicKey       string
	Address         []string
	DNS             []string
	MTU             int
	PreUp           string
	PostUp          string
	PreDown         string
	PostDown        string
	ConfigFilePath  string
	ConfigFileMTime int64
	Status          string
	Peers           []Peer
}

// Peer represents a WireGuard peer configuration
type Peer struct {
	ID                  int
	InterfaceID         int
	PublicKey           string
	PeerName            string
	PresharedKey              string // Plain text (only in memory)  
	PresharedKeyEncrypted     string // Encrypted for database storage
	Endpoint            string
	ConnectedIP         string // Actual IP address extracted from endpoint
	AllowedIPs          []string
	PersistentKeepalive *int
	PeerType            string // "routing", "client", "server"
	LastHandshake       *time.Time
	RxBytes             int64
	TxBytes             int64
	IsConnected         bool
	LatencyMs           *float64
}

// NewWireGuardMonitor creates a new WireGuard configuration monitor (WebSocket-only)
func NewWireGuardMonitor(agentID string, checkInterval time.Duration) (*WireGuardMonitor, error) {
	// WebSocket-only mode - no database connection
	monitor := &WireGuardMonitor{
		agentID:          agentID,
		configDir:        "/etc/wireguard",
		checkInterval:    checkInterval,
		stopChan:         make(chan struct{}),
		configTimestamps: make(map[string]int64),
		encryption:       nil, // Will be initialized when encryption key is available
	}

// log.Printf("WireGuard monitor initialized for agent %s with %v check interval", agentID, checkInterval)
	return monitor, nil
}

// Start begins monitoring WireGuard configurations
func (m *WireGuardMonitor) Start() {
// log.Printf("Starting WireGuard monitoring for agent %s", m.agentID)

	// Wait for encryption key to be available before starting
	go m.waitForEncryptionKeyAndStart()
}

// waitForEncryptionKeyAndStart waits for encryption key availability and then starts monitoring
func (m *WireGuardMonitor) waitForEncryptionKeyAndStart() {
	// Poll for encryption key availability
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopChan:
			return
		case <-ticker.C:
			if m.isEncryptionKeyAvailable() {
				log.Printf("Encryption key available - starting WireGuard monitoring")
				m.startMonitoring()
				return
			}
		}
	}
}

// isEncryptionKeyAvailable checks if encryption key is available from WebSocket agent
func (m *WireGuardMonitor) isEncryptionKeyAvailable() bool {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		return false
	}
	return wsAgent.HasEncryptionKey()
}

// initializeEncryption initializes encryption service with dynamic key
func (m *WireGuardMonitor) initializeEncryption() error {
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		return fmt.Errorf("WebSocket agent not available")
	}

	encryptionKey := wsAgent.GetEncryptionKey()
	if encryptionKey == "" {
		return fmt.Errorf("encryption key not available")
	}

	encryption, err := NewEncryptionService(encryptionKey)
	if err != nil {
		return fmt.Errorf("failed to initialize encryption: %w", err)
	}

	m.mu.Lock()
	m.encryption = encryption
	m.mu.Unlock()

	log.Printf("Encryption service initialized successfully")
	return nil
}

// startMonitoring starts the actual monitoring process
func (m *WireGuardMonitor) startMonitoring() {
	// Initialize encryption service first
	if err := m.initializeEncryption(); err != nil {
		log.Printf("ERROR: Failed to initialize encryption: %v", err)
		return
	}

	// Initial sync
	if err := m.syncConfigurations(); err != nil {
// log.Printf("Error during initial sync: %v", err)
	}

	ticker := time.NewTicker(m.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := m.checkAndSync(); err != nil {
// log.Printf("Error checking WireGuard configs: %v", err)
			}
			if err := m.collectMetrics(); err != nil {
// log.Printf("Error collecting WireGuard metrics: %v", err)
			}
			if err := m.collectPeerTrafficMetrics(); err != nil {
// log.Printf("Error collecting peer traffic metrics: %v", err)
			}
		case <-m.stopChan:
// log.Printf("Stopping WireGuard monitoring for agent %s", m.agentID)
			return
		}
	}
}

// Stop stops the monitoring
func (m *WireGuardMonitor) Stop() {
	close(m.stopChan)
	// No database to close in WebSocket-only mode
}

// SetWebSocketAgent sets the WebSocket agent for gateway communication
func (m *WireGuardMonitor) SetWebSocketAgent(wsAgent WebSocketAgentInterface) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wsAgent = wsAgent
}

// getWebSocketAgent returns the WebSocket agent instance
func (m *WireGuardMonitor) getWebSocketAgent() WebSocketAgentInterface {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.wsAgent
}

// checkAndSync checks for configuration changes and syncs if needed
func (m *WireGuardMonitor) checkAndSync() error {
	// List all .conf files in /etc/wireguard
	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Check for changes
	hasChanges := false
	currentConfigs := make(map[string]int64)

	for _, file := range configFiles {
		info, err := os.Stat(file)
		if err != nil {
// log.Printf("Error stating file %s: %v", file, err)
			continue
		}

		mtime := info.ModTime().Unix()
		currentConfigs[file] = mtime

		if oldMtime, exists := m.configTimestamps[file]; !exists || oldMtime != mtime {
			hasChanges = true
// log.Printf("Detected change in %s (old: %d, new: %d)", file, oldMtime, mtime)
		}
	}

	// Check for deleted configs
	for file := range m.configTimestamps {
		if _, exists := currentConfigs[file]; !exists {
			hasChanges = true
// log.Printf("Detected deletion of %s", file)
		}
	}

	if hasChanges {
		m.configTimestamps = currentConfigs
		return m.syncConfigurations()
	}

	return nil
}

// listConfigFiles lists all WireGuard config files
func (m *WireGuardMonitor) listConfigFiles() ([]string, error) {
	// Use sudo to list files in /etc/wireguard
	cmd := exec.Command("sudo", "find", m.configDir, "-name", "*.conf", "-type", "f")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list config files: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	var files []string
	for _, line := range lines {
		if line != "" {
			files = append(files, line)
		}
	}

	return files, nil
}

// syncConfigurations syncs all WireGuard configurations via WebSocket (no direct database access)
func (m *WireGuardMonitor) syncConfigurations() error {
// log.Printf("Syncing WireGuard configurations for agent %s", m.agentID)

	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	// WebSocket-only mode: No direct database operations
	// All data is sent to Gateway via WebSocket

	for _, configFile := range configFiles {
		interfaceName := strings.TrimSuffix(filepath.Base(configFile), ".conf")

		// Parse configuration file
		iface, err := m.parseConfigFile(configFile)
		if err != nil {
// log.Printf("Error parsing %s: %v", configFile, err)
			continue
		}

		iface.Name = interfaceName
		iface.ConfigFilePath = configFile

		// Get file modification time
		info, err := os.Stat(configFile)
		if err == nil {
			iface.ConfigFileMTime = info.ModTime().Unix()
		}

		// Check if interface is active
		if m.isInterfaceActive(interfaceName) {
			iface.Status = "active"
		} else {
			iface.Status = "inactive"
		}

		// Determine interface type
		iface.Type = m.determineInterfaceType(iface)

		// Encrypt sensitive keys before sending to gateway
		if err := m.encryptInterfaceKeys(iface); err != nil {
// log.Printf("Error encrypting keys for interface %s: %v", interfaceName, err)
			continue
		}

		// Send encrypted data to gateway (not direct database save)
		if err := m.sendInterfaceToGateway(iface); err != nil {
// log.Printf("Error saving interface %s: %v", interfaceName, err)
		}
	}

	// Skip cleanup in WebSocket-only mode (no database operations)
	// Cleanup is handled by gateway when receiving interface sync data

	return nil
}

// parseConfigFile parses a WireGuard configuration file
func (m *WireGuardMonitor) parseConfigFile(filePath string) (*Interface, error) {
	// Use sudo to read the config file
	cmd := exec.Command("sudo", "cat", filePath)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	iface := &Interface{
		Address: []string{},
		DNS:     []string{},
		Peers:   []Peer{},
		MTU:     1420, // default
	}

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	inPeerSection := false
	var currentPeer *Peer

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Check for section headers
		if line == "[Interface]" {
			inPeerSection = false
			currentPeer = m.finalizeCurrentPeer(iface, currentPeer)
			continue
		}
		if line == "[Peer]" {
			inPeerSection = true
			currentPeer = m.finalizeCurrentPeer(iface, currentPeer)
			currentPeer = &Peer{AllowedIPs: []string{}}
			continue
		}

		// Parse key-value pairs
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if inPeerSection && currentPeer != nil {
			m.parsePeerKeyValue(currentPeer, key, value)
		} else {
			m.parseInterfaceKeyValue(iface, key, value)
		}
	}

	// Add the last peer if exists
	m.finalizeCurrentPeer(iface, currentPeer)

	// Generate public key from private key
	m.generatePublicKeyFromPrivate(iface)

	// Determine peer types
	m.assignPeerTypes(iface)

	return iface, nil
}

// finalizeCurrentPeer adds current peer to interface if it exists
func (m *WireGuardMonitor) finalizeCurrentPeer(iface *Interface, currentPeer *Peer) *Peer {
	if currentPeer != nil {
		iface.Peers = append(iface.Peers, *currentPeer)
	}
	return nil
}

// parseInterfaceKeyValue parses interface configuration key-value pairs
func (m *WireGuardMonitor) parseInterfaceKeyValue(iface *Interface, key, value string) {
	switch key {
	case "PrivateKey":
		iface.PrivateKey = value
	case "ListenPort":
		if port, err := strconv.Atoi(value); err == nil {
			iface.ListenPort = &port
		}
	case "Address":
		addrs := strings.Split(value, ",")
		for _, addr := range addrs {
			iface.Address = append(iface.Address, strings.TrimSpace(addr))
		}
	case "DNS":
		dns := strings.Split(value, ",")
		for _, d := range dns {
			iface.DNS = append(iface.DNS, strings.TrimSpace(d))
		}
	case "MTU":
		if mtu, err := strconv.Atoi(value); err == nil {
			iface.MTU = mtu
		}
	case "PreUp":
		iface.PreUp = value
	case "PostUp":
		iface.PostUp = value
	case "PreDown":
		iface.PreDown = value
	case "PostDown":
		iface.PostDown = value
	}
}

// parsePeerKeyValue parses peer configuration key-value pairs
func (m *WireGuardMonitor) parsePeerKeyValue(peer *Peer, key, value string) {
	switch key {
	case "PublicKey":
		peer.PublicKey = value
	case "PresharedKey":
		peer.PresharedKey = value
	case "Endpoint":
		peer.Endpoint = value
		peer.ConnectedIP = m.extractIPFromEndpoint(value)
	case "AllowedIPs":
		ips := strings.Split(value, ",")
		for _, ip := range ips {
			peer.AllowedIPs = append(peer.AllowedIPs, strings.TrimSpace(ip))
		}
	case "PersistentKeepalive":
		if ka, err := strconv.Atoi(value); err == nil {
			peer.PersistentKeepalive = &ka
		}
	}
}

// encryptInterfaceKeys encrypts sensitive keys before database storage
func (m *WireGuardMonitor) encryptInterfaceKeys(iface *Interface) error {
	// Encrypt interface private key
	if iface.PrivateKey != "" {
		encryptedPrivateKey, err := m.encryption.EncryptKey(iface.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt interface private key: %w", err)
		}
		iface.PrivateKeyEncrypted = encryptedPrivateKey
		
		// Clear plain text private key from memory for security
		m.encryption.ClearKey(&iface.PrivateKey)
	}
	
	// Encrypt peer preshared keys
	for i := range iface.Peers {
		if iface.Peers[i].PresharedKey != "" {
			encryptedPresharedKey, err := m.encryption.EncryptKey(iface.Peers[i].PresharedKey)
			if err != nil {
				return fmt.Errorf("failed to encrypt peer preshared key: %w", err)
			}
			iface.Peers[i].PresharedKeyEncrypted = encryptedPresharedKey
			
			// Clear plain text preshared key from memory for security
			m.encryption.ClearKey(&iface.Peers[i].PresharedKey)
		}
	}
	
	return nil
}

// generatePublicKeyFromPrivate generates public key from private key
func (m *WireGuardMonitor) generatePublicKeyFromPrivate(iface *Interface) {
	if iface.PrivateKey != "" {
		if pubKey, err := m.derivePublicKey(iface.PrivateKey); err == nil {
			iface.PublicKey = pubKey
		}
	}
}

// assignPeerTypes determines peer types for all peers
func (m *WireGuardMonitor) assignPeerTypes(iface *Interface) {
	for i := range iface.Peers {
		iface.Peers[i].PeerType = m.determinePeerType(&iface.Peers[i])
	}
}

// derivePublicKey derives the public key from a private key
func (m *WireGuardMonitor) derivePublicKey(privateKey string) (string, error) {
	cmd := exec.Command("sh", "-c", fmt.Sprintf("echo '%s' | sudo wg pubkey", privateKey))
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to derive public key: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// isInterfaceActive checks if a WireGuard interface is active
func (m *WireGuardMonitor) isInterfaceActive(interfaceName string) bool {
	cmd := exec.Command("sudo", "wg", "show", interfaceName)
	err := cmd.Run()
	return err == nil
}

// determineInterfaceType determines if interface is server, client, or routing
func (m *WireGuardMonitor) determineInterfaceType(iface *Interface) string {
	hasListenPort := iface.ListenPort != nil
	hasRoutingPeers := false

	for _, peer := range iface.Peers {
		for _, allowedIP := range peer.AllowedIPs {
			// Check if it's a subnet (not a /32 address)
			if !strings.HasSuffix(allowedIP, "/32") {
				hasRoutingPeers = true
				break
			}
		}
	}

	if hasRoutingPeers {
		return "routing"
	} else if hasListenPort {
		return "server"
	} else {
		return "client"
	}
}

// determinePeerType determines the type of a peer
func (m *WireGuardMonitor) determinePeerType(peer *Peer) string {
	hasSubnets := false

	for _, allowedIP := range peer.AllowedIPs {
		if !strings.HasSuffix(allowedIP, "/32") {
			hasSubnets = true
			break
		}
	}

	if hasSubnets {
		return "routing"
	} else if peer.Endpoint != "" {
		return "server"
	} else {
		return "client"
	}
}

// saveInterface saves an interface and its peers to the database
// saveInterface - REMOVED: Agent operates in WebSocket-only mode
// Interface data is sent to gateway via WebSocket (sendInterfaceToGateway)
func (m *WireGuardMonitor) saveInterface(iface *Interface) error {
	// WebSocket-only mode: no database operations
	// Data is sent to gateway via sendInterfaceToGateway()
	return nil
}

// cleanupDeletedInterfaces removes interfaces that no longer have config files
// cleanupDeletedInterfaces - REMOVED: Agent operates in WebSocket-only mode
// Gateway handles interface cleanup based on WebSocket sync data
func (m *WireGuardMonitor) cleanupDeletedInterfaces(currentConfigFiles []string) error {
	// WebSocket-only mode: no database operations
	// Interface cleanup is handled by gateway when receiving sync data
	return nil
}

// collectMetrics collects current WireGuard metrics
func (m *WireGuardMonitor) collectMetrics() error {
	interfaces, err := m.getActiveInterfaces()
	if err != nil {
		return fmt.Errorf("failed to get active interfaces: %w", err)
	}

	for _, iface := range interfaces {
		// Get runtime stats from wg show
		stats, err := m.getInterfaceStats(iface)
		if err != nil {
// log.Printf("Error getting stats for %s: %v", iface, err)
			continue
		}

		// Skip database peer metrics update in WebSocket-only mode
		// Metrics are sent via WebSocket to gateway instead

		// Measure latency to connected peers
		if err := m.measurePeerLatency(iface); err != nil {
// log.Printf("Error measuring latency for %s: %v", iface, err)
		}

		// Store time series metrics
		if err := m.storeMetrics(iface, stats); err != nil {
// log.Printf("Error storing metrics for %s: %v", iface, err)
		}
	}

	return nil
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

// InterfaceStats holds runtime statistics for an interface
type InterfaceStats struct {
	PublicKey string
	Peers     map[string]*PeerStats
}

// PeerStats holds runtime statistics for a peer
type PeerStats struct {
	Endpoint            string
	ConnectedIP         string    // Actual IP address extracted from endpoint
	LastHandshake       *time.Time
	RxBytes             int64
	TxBytes             int64
	AllowedIPs          []string
	PersistentKeepalive *int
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
				
				// DEBUG: Log traffic parsing
				if peer.RxBytes > 0 || peer.TxBytes > 0 {
					log.Printf("DEBUG: Parsed peer %s traffic: RX=%d TX=%d", fields[0][:8], peer.RxBytes, peer.TxBytes)
				}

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
			log.Printf("Error getting interface stats for %s: %v", interfaceName, err)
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
						"interface_name":   interfaceName,
						"peer_public_key":  peerPublicKey,
						"rx_bytes":         peer.RxBytes,
						"tx_bytes":         peer.TxBytes,
						"last_handshake":   peer.LastHandshake,
						"connected_ip":     peer.ConnectedIP,
						"is_connected":     isConnected,
						"timestamp":        time.Now().Unix(),
					},
				}

				// Send to gateway via WebSocket
				if m.wsAgent != nil {
					log.Printf("DEBUG: Sending peer traffic - %s/%s RX=%d TX=%d Connected=%t", 
						interfaceName, peerPublicKey[:8], peer.RxBytes, peer.TxBytes, isConnected)
					if err := m.wsAgent.SendMessage(trafficMessage); err != nil {
						log.Printf("Error sending peer traffic metrics to gateway: %v", err)
					}
				}
			}
		}
	}

	return nil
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

// extractIPFromEndpoint extracts the IP address from a WireGuard endpoint string
// Supports both IPv4 and IPv6 formats:
// - IPv4: "192.168.1.1:51820" -> "192.168.1.1"
// - IPv6: "[2001:db8::1]:51820" -> "2001:db8::1"
// - Hostnames: "example.com:51820" -> "" (empty, as we need actual IP)
func (m *WireGuardMonitor) extractIPFromEndpoint(endpoint string) string {
	if endpoint == "" || endpoint == "(none)" {
		return ""
	}

	// Handle IPv6 format: [2001:db8::1]:51820
	if strings.HasPrefix(endpoint, "[") {
		closeBracketPos := strings.Index(endpoint, "]")
		if closeBracketPos > 1 {
			return endpoint[1:closeBracketPos] // Extract IPv6 without brackets
		}
		return ""
	}

	// Handle IPv4 format: 192.168.1.1:51820
	colonPos := strings.LastIndex(endpoint, ":")
	if colonPos > 0 {
		potentialIP := endpoint[:colonPos]
		// Basic check if it's an IP (contains only digits, dots, or colons)
		if m.isValidIPFormat(potentialIP) {
			return potentialIP
		}
	}

	return "" // Hostname or invalid format - return empty
}

// isValidIPFormat checks if a string looks like an IP address (IPv4 or IPv6)
func (m *WireGuardMonitor) isValidIPFormat(ip string) bool {
	// Quick format check - contains only valid IP characters
	for _, char := range ip {
		if !((char >= '0' && char <= '9') || 
			 (char >= 'a' && char <= 'f') || 
			 (char >= 'A' && char <= 'F') || 
			 char == '.' || char == ':') {
			return false // Contains invalid characters for IP
		}
	}
	
	// Basic format validation
	if strings.Contains(ip, ".") {
		// Likely IPv4 - should have 3 dots
		return strings.Count(ip, ".") == 3
	} else if strings.Contains(ip, ":") {
		// Likely IPv6 - should have at least 2 colons
		return strings.Count(ip, ":") >= 2
	}
	
	return false
}
