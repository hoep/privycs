package wireguard

import (
	"bufio"
	"database/sql"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

// WireGuardMonitor handles monitoring and syncing WireGuard configurations
type WireGuardMonitor struct {
	db               *sql.DB
	agentID          string
	configDir        string
	checkInterval    time.Duration
	stopChan         chan struct{}
	configTimestamps map[string]int64 // map[filename]mtime
	mu               sync.RWMutex
}

// Interface represents a WireGuard interface configuration
type Interface struct {
	ID              int
	Name            string
	Type            string // "server", "client", "routing"
	ListenPort      *int
	PrivateKey      string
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
	PresharedKey        string
	Endpoint            string
	AllowedIPs          []string
	PersistentKeepalive *int
	PeerType            string // "routing", "client", "server"
	LastHandshake       *time.Time
	RxBytes             int64
	TxBytes             int64
	IsConnected         bool
	LatencyMs           *float64
}

// NewWireGuardMonitor creates a new WireGuard configuration monitor
func NewWireGuardMonitor(dbConnString, agentID string, checkInterval time.Duration) (*WireGuardMonitor, error) {
	db, err := sql.Open("postgres", dbConnString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	monitor := &WireGuardMonitor{
		db:               db,
		agentID:          agentID,
		configDir:        "/etc/wireguard",
		checkInterval:    checkInterval,
		stopChan:         make(chan struct{}),
		configTimestamps: make(map[string]int64),
	}

// log.Printf("WireGuard monitor initialized for agent %s with %v check interval", agentID, checkInterval)
	return monitor, nil
}

// Start begins monitoring WireGuard configurations
func (m *WireGuardMonitor) Start() {
// log.Printf("Starting WireGuard monitoring for agent %s", m.agentID)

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
		case <-m.stopChan:
// log.Printf("Stopping WireGuard monitoring for agent %s", m.agentID)
			return
		}
	}
}

// Stop stops the monitoring
func (m *WireGuardMonitor) Stop() {
	close(m.stopChan)
	if m.db != nil {
		m.db.Close()
	}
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

// syncConfigurations syncs all WireGuard configurations to the database
func (m *WireGuardMonitor) syncConfigurations() error {
// log.Printf("Syncing WireGuard configurations for agent %s", m.agentID)

	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	// Mark all interfaces as inactive first
	if _, err := m.db.Exec(
		"UPDATE wireguard_interfaces SET status = 'inactive' WHERE agent_id = $1",
		m.agentID,
	); err != nil {
// log.Printf("Error marking interfaces as inactive: %v", err)
	}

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

		// Save to database
		if err := m.saveInterface(iface); err != nil {
// log.Printf("Error saving interface %s: %v", interfaceName, err)
		}
	}

	// Delete interfaces that no longer have config files
	if err := m.cleanupDeletedInterfaces(configFiles); err != nil {
// log.Printf("Error cleaning up deleted interfaces: %v", err)
	}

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
func (m *WireGuardMonitor) saveInterface(iface *Interface) error {
	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Upsert interface
	var interfaceID int
	err = tx.QueryRow(`
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, listen_port, private_key,
			public_key, address, dns, mtu, pre_up, post_up, pre_down, post_down,
			config_file_path, config_file_mtime, status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (agent_id, interface_name) DO UPDATE SET
			interface_type = EXCLUDED.interface_type,
			listen_port = EXCLUDED.listen_port,
			private_key = EXCLUDED.private_key,
			public_key = EXCLUDED.public_key,
			address = EXCLUDED.address,
			dns = EXCLUDED.dns,
			mtu = EXCLUDED.mtu,
			pre_up = EXCLUDED.pre_up,
			post_up = EXCLUDED.post_up,
			pre_down = EXCLUDED.pre_down,
			post_down = EXCLUDED.post_down,
			config_file_path = EXCLUDED.config_file_path,
			config_file_mtime = EXCLUDED.config_file_mtime,
			status = EXCLUDED.status,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id`,
		m.agentID, iface.Name, iface.Type, iface.ListenPort, iface.PrivateKey,
		iface.PublicKey, strings.Join(iface.Address, ","), strings.Join(iface.DNS, ","),
		iface.MTU, iface.PreUp, iface.PostUp, iface.PreDown, iface.PostDown,
		iface.ConfigFilePath, iface.ConfigFileMTime, iface.Status,
	).Scan(&interfaceID)

	if err != nil {
		return fmt.Errorf("failed to save interface: %w", err)
	}

	// Delete existing peers for this interface
	if _, err := tx.Exec("DELETE FROM wireguard_peers WHERE interface_id = $1", interfaceID); err != nil {
		return fmt.Errorf("failed to delete existing peers: %w", err)
	}

	// Insert peers
	for _, peer := range iface.Peers {
		_, err := tx.Exec(`
			INSERT INTO wireguard_peers (
				interface_id, public_key, peer_name, preshared_key, endpoint,
				allowed_ips, persistent_keepalive, peer_type
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			interfaceID, peer.PublicKey, peer.PeerName, peer.PresharedKey,
			peer.Endpoint, strings.Join(peer.AllowedIPs, ","),
			peer.PersistentKeepalive, peer.PeerType,
		)
		if err != nil {
			return fmt.Errorf("failed to save peer: %w", err)
		}
	}

	return tx.Commit()
}

// cleanupDeletedInterfaces removes interfaces that no longer have config files
func (m *WireGuardMonitor) cleanupDeletedInterfaces(currentConfigFiles []string) error {
	// Get list of current interface names
	currentInterfaces := make(map[string]bool)
	for _, file := range currentConfigFiles {
		name := strings.TrimSuffix(filepath.Base(file), ".conf")
		currentInterfaces[name] = true
	}

	// Get all interfaces from database
	rows, err := m.db.Query(
		"SELECT interface_name FROM wireguard_interfaces WHERE agent_id = $1",
		m.agentID,
	)
	if err != nil {
		return fmt.Errorf("failed to query interfaces: %w", err)
	}
	defer rows.Close()

	var toDelete []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			continue
		}
		if !currentInterfaces[name] {
			toDelete = append(toDelete, name)
		}
	}

	// Delete interfaces that no longer exist
	for _, name := range toDelete {
// log.Printf("Deleting interface %s (config file removed)", name)
		_, err := m.db.Exec(
			"DELETE FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2",
			m.agentID, name,
		)
		if err != nil {
// log.Printf("Error deleting interface %s: %v", name, err)
		}
	}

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

		// Update peer status and collect metrics
		if err := m.updatePeerMetrics(iface, stats); err != nil {
// log.Printf("Error updating peer metrics for %s: %v", iface, err)
		}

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
					Endpoint: fields[2],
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

// updatePeerMetrics updates peer metrics in the database
func (m *WireGuardMonitor) updatePeerMetrics(interfaceName string, stats *InterfaceStats) error {
	// Get interface ID
	var interfaceID int
	err := m.db.QueryRow(
		"SELECT id FROM wireguard_interfaces WHERE agent_id = $1 AND interface_name = $2",
		m.agentID, interfaceName,
	).Scan(&interfaceID)
	if err != nil {
		return fmt.Errorf("failed to get interface ID: %w", err)
	}

	// Update each peer
	for peerPubKey, peerStats := range stats.Peers {
		// Determine if peer is connected (handshake within last 3 minutes)
		isConnected := false
		if peerStats.LastHandshake != nil {
			timeSinceHandshake := time.Since(*peerStats.LastHandshake)
			isConnected = timeSinceHandshake < 3*time.Minute
		}

		_, err := m.db.Exec(`
			UPDATE wireguard_peers SET
				endpoint = $1,
				last_handshake = $2,
				rx_bytes = $3,
				tx_bytes = $4,
				is_connected = $5,
				updated_at = CURRENT_TIMESTAMP
			WHERE interface_id = $6 AND public_key = $7`,
			peerStats.Endpoint, peerStats.LastHandshake,
			peerStats.RxBytes, peerStats.TxBytes, isConnected,
			interfaceID, peerPubKey,
		)
		if err != nil {
// log.Printf("Error updating peer %s: %v", peerPubKey, err)
		}
	}

	return nil
}

// measurePeerLatency measures latency to connected peers
func (m *WireGuardMonitor) measurePeerLatency(interfaceName string) error {
	// Get interface and connected peers
	rows, err := m.db.Query(`
		SELECT p.id, p.endpoint, p.allowed_ips
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1 AND i.interface_name = $2 AND p.is_connected = true`,
		m.agentID, interfaceName,
	)
	if err != nil {
		return fmt.Errorf("failed to get peers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var peerID int
		var endpoint, allowedIPs string
		if err := rows.Scan(&peerID, &endpoint, &allowedIPs); err != nil {
			continue
		}

		// Extract IP from endpoint or use first allowed IP
		var targetIP string
		if endpoint != "" && endpoint != "(none)" {
			if host, _, err := net.SplitHostPort(endpoint); err == nil {
				targetIP = host
			}
		}

		if targetIP == "" {
			// Use first allowed IP (without CIDR)
			ips := strings.Split(allowedIPs, ",")
			if len(ips) > 0 {
				if ip, _, err := net.ParseCIDR(strings.TrimSpace(ips[0])); err == nil {
					targetIP = ip.String()
				}
			}
		}

		if targetIP == "" {
			continue
		}

		// Ping the peer (requires sudo for reliability)
		latency := m.pingHost(targetIP)
		if latency > 0 {
			_, err := m.db.Exec(
				"UPDATE wireguard_peers SET latency_ms = $1 WHERE id = $2",
				latency, peerID,
			)
			if err != nil {
// log.Printf("Error updating latency for peer %d: %v", peerID, err)
			}
		}
	}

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

// storeMetrics stores time series metrics
func (m *WireGuardMonitor) storeMetrics(interfaceName string, stats *InterfaceStats) error {
	now := time.Now()

	// Calculate aggregate metrics
	var totalRxBytes, totalTxBytes int64
	var connectedPeers int
	var avgLatency float64
	var latencyCount int

	// Get peer metrics from database
	rows, err := m.db.Query(`
		SELECT p.public_key, p.rx_bytes, p.tx_bytes, p.is_connected, p.latency_ms, p.last_handshake
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.agent_id = $1 AND i.interface_name = $2`,
		m.agentID, interfaceName,
	)
	if err != nil {
		return fmt.Errorf("failed to get peer metrics: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pubKey string
		var rxBytes, txBytes int64
		var isConnected bool
		var latency sql.NullFloat64
		var lastHandshake sql.NullTime

		if err := rows.Scan(&pubKey, &rxBytes, &txBytes, &isConnected, &latency, &lastHandshake); err != nil {
			continue
		}

		totalRxBytes += rxBytes
		totalTxBytes += txBytes

		if isConnected {
			connectedPeers++
		}

		if latency.Valid {
			avgLatency += latency.Float64
			latencyCount++
		}

		// Store individual peer metrics
		var handshakeSecondsAgo *int
		if lastHandshake.Valid {
			seconds := int(time.Since(lastHandshake.Time).Seconds())
			handshakeSecondsAgo = &seconds
		}

		_, err := m.db.Exec(`
			INSERT INTO wireguard_metrics_timeseries (
				time, agent_id, interface_name, peer_public_key,
				rx_bytes, tx_bytes, latency_ms, last_handshake_seconds_ago
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			now, m.agentID, interfaceName, pubKey,
			rxBytes, txBytes, latency, handshakeSecondsAgo,
		)
		if err != nil {
// log.Printf("Error storing peer metrics: %v", err)
		}
	}

	// Calculate average latency
	if latencyCount > 0 {
		avgLatency = avgLatency / float64(latencyCount)
	}

	// Store interface-level metrics
	totalPeers := len(stats.Peers)
	_, err = m.db.Exec(`
		INSERT INTO wireguard_metrics_timeseries (
			time, agent_id, interface_name, peer_public_key,
			rx_bytes, tx_bytes, latency_ms,
			connected_peers, total_peers
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		now, m.agentID, interfaceName, "INTERFACE_SUMMARY",
		totalRxBytes, totalTxBytes, avgLatency,
		connectedPeers, totalPeers,
	)

	if err != nil {
		return fmt.Errorf("failed to store interface metrics: %w", err)
	}

	return nil
}
