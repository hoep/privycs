package wireguard

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// InterfaceSyncPayload is sent from agent to gateway with encrypted keys
type InterfaceSyncPayload struct {
	AgentID             string            `json:"agent_id"`
	InterfaceName       string            `json:"interface_name"`
	InterfaceType       string            `json:"interface_type"`           // Legacy: kept for backward compatibility
	InterfaceRole       string            `json:"interface_role,omitempty"` // NEW: server, routing, overlay
	InterfaceMode       string            `json:"interface_mode,omitempty"` // NEW: server, client, hybrid
	ListenPort          *int              `json:"listen_port"`
	PrivateKeyEncrypted string            `json:"private_key_encrypted"`
	PublicKey           string            `json:"public_key"`
	Address             []string          `json:"address"`
	DNS                 []string          `json:"dns"`
	MTU                 int               `json:"mtu"`
	PreUp               []string          `json:"pre_up"`
	PostUp              []string          `json:"post_up"`
	PreDown             []string          `json:"pre_down"`
	PostDown            []string          `json:"post_down"`
	ConfigFilePath      string            `json:"config_file_path"`
	ConfigFileMTime     int64             `json:"config_file_mtime"`
	Status              string            `json:"status"`
	Peers               []PeerSyncPayload `json:"peers"`
	Timestamp           time.Time         `json:"timestamp"`
}

// PeerSyncPayload is sent from agent to gateway with encrypted preshared key
type PeerSyncPayload struct {
	PublicKey             string     `json:"public_key"`
	PeerName              string     `json:"peer_name"`
	PresharedKeyEncrypted string     `json:"preshared_key_encrypted"`
	Endpoint              string     `json:"endpoint"`
	ConnectedIP           string     `json:"connected_ip"`
	AllowedIPs            []string   `json:"allowed_ips"`
	PersistentKeepalive   *int       `json:"persistent_keepalive"`
	PeerType              string     `json:"peer_type"`
	LastHandshake         *time.Time `json:"last_handshake,omitempty"`
	RxBytes               int64      `json:"rx_bytes"`
	TxBytes               int64      `json:"tx_bytes"`
	IsConnected           bool       `json:"is_connected"`
	LatencyMs             *float64   `json:"latency_ms,omitempty"`
}

// sendInterfaceToGateway sends encrypted interface data to gateway
func (m *WireGuardMonitor) sendInterfaceToGateway(iface *Interface) error {
	// Convert peers to sync payload format
	var peerPayloads []PeerSyncPayload
	for _, peer := range iface.Peers {
		peerPayloads = append(peerPayloads, PeerSyncPayload{
			PublicKey:             peer.PublicKey,
			PeerName:              peer.PeerName,
			PresharedKeyEncrypted: peer.PresharedKeyEncrypted,
			Endpoint:              peer.Endpoint,
			ConnectedIP:           peer.ConnectedIP,
			AllowedIPs:            peer.AllowedIPs,
			PersistentKeepalive:   peer.PersistentKeepalive,
			PeerType:              peer.PeerType,
			LastHandshake:         peer.LastHandshake,
			RxBytes:               peer.RxBytes,
			TxBytes:               peer.TxBytes,
			IsConnected:           peer.IsConnected,
			LatencyMs:             peer.LatencyMs,
		})
	}

	// Auto-detect role and mode from config file
	var interfaceRole, interfaceMode string
	if iface.ConfigFilePath != "" {
		if role, mode, err := DetectRoleAndMode(iface.ConfigFilePath); err == nil {
			interfaceRole = role
			interfaceMode = mode
			fmt.Printf("[DEBUG] Detected %s: role=%s, mode=%s\n", iface.Name, role, mode)
		} else {
			fmt.Printf("[ERROR] Failed to detect role/mode for %s: %v\n", iface.Name, err)
		}
	} else {
		fmt.Printf("[WARN] No config file path for interface %s\n", iface.Name)
	}

	// Create payload with encrypted keys
	payload := InterfaceSyncPayload{
		AgentID:             m.agentID,
		InterfaceName:       iface.Name,
		InterfaceType:       iface.Type,
		InterfaceRole:       interfaceRole,
		InterfaceMode:       interfaceMode,
		ListenPort:          iface.ListenPort,
		PrivateKeyEncrypted: iface.PrivateKeyEncrypted,
		PublicKey:           iface.PublicKey,
		Address:             iface.Address,
		DNS:                 iface.DNS,
		MTU:                 iface.MTU,
		PreUp:               iface.PreUp,
		PostUp:              iface.PostUp,
		PreDown:             iface.PreDown,
		PostDown:            iface.PostDown,
		ConfigFilePath:      iface.ConfigFilePath,
		ConfigFileMTime:     iface.ConfigFileMTime,
		Status:              iface.Status,
		Peers:               peerPayloads,
		Timestamp:           time.Now(),
	}

	return m.sendToGateway("wireguard_interface_sync", payload)
}

// WebSocketAgentInterface defines the interface for WebSocket communication
type WebSocketAgentInterface interface {
	SendMessage(msg GatewayMessage) error
	GetEncryptionKey() string
	HasEncryptionKey() bool
}

// GatewayMessage represents messages sent to/from gateway
type GatewayMessage struct {
	Type      string      `json:"type"`
	AgentID   string      `json:"agent_id"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
	RequestID string      `json:"request_id,omitempty"`
}

// sendToGateway sends data to gateway via WebSocket
func (m *WireGuardMonitor) sendToGateway(messageType string, payload interface{}) error {
	// Get the WebSocket agent instance (needs to be injected)
	wsAgent := m.getWebSocketAgent()
	if wsAgent == nil {
		return fmt.Errorf("WebSocket agent not available")
	}

	// Create gateway message
	gatewayMsg := GatewayMessage{
		Type:      messageType,
		AgentID:   m.agentID,
		Data:      payload,
		Timestamp: time.Now(),
	}

	// Send via WebSocket
	return wsAgent.SendMessage(gatewayMsg)
}

// syncAllInterfaces sends all interfaces to gateway (for initial sync)
func (m *WireGuardMonitor) syncAllInterfaces() error {
	configFiles, err := m.listConfigFiles()
	if err != nil {
		return fmt.Errorf("failed to list config files: %w", err)
	}

	for _, configFile := range configFiles {
		interfaceName := strings.TrimSuffix(filepath.Base(configFile), ".conf")

		// Skip namespace configs - these are VPN exit point interfaces managed via overlay_providers
		// They should NOT be synced as separate interfaces
		if m.isNamespaceConfig(interfaceName) {
			continue
		}

		// Parse configuration file
		iface, err := m.parseConfigFile(configFile)
		if err != nil {
			// log.Printf("Error parsing %s: %v", configFile, err)
			continue
		}

		iface.Name = interfaceName
		iface.ConfigFilePath = configFile

		// Get file modification time
		if info, err := os.Stat(configFile); err == nil {
			iface.ConfigFileMTime = info.ModTime().Unix()
		}

		// Check if interface is active
		if m.isInterfaceActive(interfaceName) {
			iface.Status = "active"

			// Merge runtime stats (handshake, traffic, connected status) from wg show
			m.mergeRuntimeStats(iface)
		} else {
			iface.Status = "inactive"
		}

		// Determine interface type
		iface.Type = m.determineInterfaceType(iface)

		// Encrypt sensitive keys
		if err := m.encryptInterfaceKeys(iface); err != nil {
			// log.Printf("Error encrypting keys for interface %s: %v", interfaceName, err)
			continue
		}

		// Send to gateway
		if err := m.sendInterfaceToGateway(iface); err != nil {
			// log.Printf("Error syncing interface %s to gateway: %v", interfaceName, err)
		}
	}

	return nil
}

// mergeRuntimeStats merges runtime statistics from 'wg show' into parsed interface data
func (m *WireGuardMonitor) mergeRuntimeStats(iface *Interface) {
	stats, err := m.getInterfaceStats(iface.Name)
	if err != nil {
		return
	}

	// Create a map of peers by public key for quick lookup
	peerMap := make(map[string]*Peer)
	for i := range iface.Peers {
		peerMap[iface.Peers[i].PublicKey] = &iface.Peers[i]
	}

	// Merge runtime stats into peers
	for pubKey, peerStats := range stats.Peers {
		if peer, exists := peerMap[pubKey]; exists {
			// Update runtime values
			peer.LastHandshake = peerStats.LastHandshake
			peer.RxBytes = peerStats.RxBytes
			peer.TxBytes = peerStats.TxBytes
			peer.Endpoint = peerStats.Endpoint
			peer.ConnectedIP = peerStats.ConnectedIP

			// Calculate IsConnected based on handshake time (< 3 minutes = connected)
			if peerStats.LastHandshake != nil {
				peer.IsConnected = time.Since(*peerStats.LastHandshake) < 3*time.Minute
			} else {
				peer.IsConnected = false
			}
		}
	}
}

// isNamespaceConfig checks if an interface belongs to a network namespace
// These configs are VPN exit point interfaces and should not be synced as separate interfaces
func (m *WireGuardMonitor) isNamespaceConfig(interfaceName string) bool {
	// Check if a namespace with this name exists (ns-{interfaceName})
	namespaceName := "ns-" + interfaceName

	// Check if namespace exists by trying to list it
	cmd := exec.Command("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Check if our namespace is in the list
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		// Format: "ns-NAME (id: X)" or just "ns-NAME"
		parts := strings.Fields(line)
		if len(parts) > 0 && parts[0] == namespaceName {
			return true
		}
	}

	return false
}
