package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayNamespaceEntry represents a single overlay namespace in state
type OverlayNamespaceEntry struct {
	PeerName    string    `json:"peer_name"`
	PeerID      int       `json:"peer_id"`
	InterfaceID int       `json:"interface_id"`
	Autostart   bool      `json:"autostart"`
	ConfigHash  string    `json:"config_hash"`
	Status      string    `json:"status"` // inactive, starting, active, error, stopping
	LastStart   time.Time `json:"last_start,omitempty"`
	LastError   string    `json:"last_error,omitempty"`
	RetryCount  int       `json:"retry_count"`
	VethSubnet  string    `json:"veth_subnet,omitempty"` // Allocated subnet from Gateway (e.g., "10.156.248.0/28")
	// WG config data from Gateway config sync (used to regenerate config file if missing)
	PublicKey     string `json:"public_key,omitempty"`
	Endpoint      string `json:"endpoint,omitempty"`
	AllowedIPs    string `json:"allowed_ips,omitempty"`
	PresharedKey  string `json:"preshared_key,omitempty"`
	PrivateKey    string `json:"private_key,omitempty"`
	Keepalive     int    `json:"keepalive,omitempty"`
	WGInterfaceIP string `json:"wg_interface_ip,omitempty"` // Tunnel IP (e.g. "192.168.9.140/24")
}

// OverlayState manages the local state of overlay namespaces
type OverlayState struct {
	Namespaces     map[string]*OverlayNamespaceEntry `json:"namespaces"` // key = peer_name
	UpdatedAt      time.Time                         `json:"updated_at"`
	AgentID        string                            `json:"agent_id"`
	mu             sync.RWMutex
	filePath       string
	configSyncDone chan struct{} // Closed when overlay_config_sync has populated state
	syncOnce       sync.Once     // Ensures configSyncDone is closed exactly once
	startupDone    chan struct{} // Closed when startup sequence has completed (veths are ready)
	startupOnce    sync.Once     // Ensures startupDone is closed exactly once
}

const (
	defaultStatePath   = "/var/lib/privycs/overlay-state.json"
	maxRetryCount      = 3
	retryDelaySeconds  = 5
	namespacePrefix    = "ns-"
	vethHostPrefix     = "veth0-" // legacy name, only still deleted on cleanup
	wireguardConfigDir = "/etc/wireguard"
)

// NewOverlayState creates a new overlay state manager
func NewOverlayState(agentID string) *OverlayState {
	return &OverlayState{
		Namespaces:     make(map[string]*OverlayNamespaceEntry),
		AgentID:        agentID,
		filePath:       defaultStatePath,
		configSyncDone: make(chan struct{}),
		startupDone:    make(chan struct{}),
	}
}

// MarkConfigSyncDone signals that overlay_config_sync has populated the state.
// Safe to call multiple times; only the first call has effect.
func (s *OverlayState) MarkConfigSyncDone() {
	s.syncOnce.Do(func() {
		close(s.configSyncDone)
		logger.Info("Overlay state config sync marked as done")
	})
}

// WaitForConfigSync blocks until overlay_config_sync has completed or timeout expires.
// Returns true if sync completed, false on timeout.
func (s *OverlayState) WaitForConfigSync(timeout time.Duration) bool {
	select {
	case <-s.configSyncDone:
		return true
	case <-time.After(timeout):
		return false
	}
}

// MarkStartupDone signals that the startup sequence has completed and veths are ready.
// Safe to call multiple times; only the first call has effect.
func (s *OverlayState) MarkStartupDone() {
	s.startupOnce.Do(func() {
		close(s.startupDone)
		logger.Info("Overlay startup sequence marked as done (veths ready)")
	})
}

// WaitForStartup blocks until the startup sequence has completed or timeout expires.
// Returns true if startup completed, false on timeout.
func (s *OverlayState) WaitForStartup(timeout time.Duration) bool {
	select {
	case <-s.startupDone:
		return true
	case <-time.After(timeout):
		return false
	}
}

// Load initializes empty state - data comes exclusively from Gateway via WebSocket
// IMPORTANT: Local state file is NO LONGER used. All data comes from Gateway.
func (s *OverlayState) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Initialize empty state - Gateway will populate via WebSocket
	s.Namespaces = make(map[string]*OverlayNamespaceEntry)
	logger.Info("Overlay state initialized (empty) - waiting for Gateway data via WebSocket")
	return nil
}

// Save updates in-memory state timestamp only - NO disk persistence
// IMPORTANT: Local state file is NO LONGER used. All data comes from Gateway.
func (s *OverlayState) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.UpdatedAt = time.Now()
	return nil
}

// SetNamespace adds or updates a namespace entry.
//
// MERGE SEMANTICS (race protection): if an entry already exists for this
// peer, Gateway-sourced fields (VethSubnet, keys, endpoint, IDs) on the
// existing entry are NEVER overwritten with EMPTY values from a partial
// caller. An empty incoming value means "the caller did not have this
// field", not "clear it".
//
// Without this, ActivateNamespace / discovery paths (which build entries
// without the Gateway-allocated subnet) could clobber the subnet that
// overlay_config_sync had just populated. After the local-subnet fallback
// was removed (commit 7abea0ae), a clobbered subnet made startNamespace
// fail hard with "no Gateway subnet" and the peer stayed permanently
// stuck in Status="error" with no self-healing path.
//
// The existing pointer is mutated in place so concurrent readers that
// already hold a reference observe the merged fields.
func (s *OverlayState) SetNamespace(entry *OverlayNamespaceEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.Namespaces[entry.PeerName]
	if !ok {
		s.Namespaces[entry.PeerName] = entry
		return
	}

	// Identity / lifecycle fields: take the caller's value when meaningful.
	if entry.PeerID != 0 {
		existing.PeerID = entry.PeerID
	}
	if entry.InterfaceID != 0 {
		existing.InterfaceID = entry.InterfaceID
	}
	existing.Autostart = entry.Autostart
	if entry.ConfigHash != "" {
		existing.ConfigHash = entry.ConfigHash
	}
	if entry.Status != "" {
		existing.Status = entry.Status
	}
	if !entry.LastStart.IsZero() {
		existing.LastStart = entry.LastStart
	}
	if entry.LastError != "" {
		existing.LastError = entry.LastError
	}
	if entry.RetryCount != 0 {
		existing.RetryCount = entry.RetryCount
	}

	// Gateway-sourced fields: only overwrite when the incoming value is
	// non-empty. This is the core race protection.
	if entry.VethSubnet != "" {
		existing.VethSubnet = entry.VethSubnet
	}
	if entry.PublicKey != "" {
		existing.PublicKey = entry.PublicKey
	}
	if entry.Endpoint != "" {
		existing.Endpoint = entry.Endpoint
	}
	if entry.AllowedIPs != "" {
		existing.AllowedIPs = entry.AllowedIPs
	}
	if entry.PresharedKey != "" {
		existing.PresharedKey = entry.PresharedKey
	}
	if entry.PrivateKey != "" {
		existing.PrivateKey = entry.PrivateKey
	}
	if entry.Keepalive != 0 {
		existing.Keepalive = entry.Keepalive
	}
	if entry.WGInterfaceIP != "" {
		existing.WGInterfaceIP = entry.WGInterfaceIP
	}
}

// GetNamespace returns a namespace entry by peer name
func (s *OverlayState) GetNamespace(peerName string) (*OverlayNamespaceEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.Namespaces[peerName]
	return entry, ok
}

// RemoveNamespace removes a namespace entry
func (s *OverlayState) RemoveNamespace(peerName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Namespaces, peerName)
}

// GetNamespaceByPeerID returns a namespace entry by peer ID
// This is useful when we only have the peer ID and need to look up the VethSubnet
func (s *OverlayState) GetNamespaceByPeerID(peerID int) (*OverlayNamespaceEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, entry := range s.Namespaces {
		if entry.PeerID == peerID {
			return entry, true
		}
	}
	return nil, false
}

// GetAutostartNamespaces returns all namespaces with autostart=true
func (s *OverlayState) GetAutostartNamespaces() []*OverlayNamespaceEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*OverlayNamespaceEntry
	for _, entry := range s.Namespaces {
		if entry.Autostart {
			result = append(result, entry)
		}
	}
	return result
}

// GetAllNamespaces returns all namespace entries
func (s *OverlayState) GetAllNamespaces() []*OverlayNamespaceEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*OverlayNamespaceEntry
	for _, entry := range s.Namespaces {
		result = append(result, entry)
	}
	return result
}

// CalculateConfigHash generates SHA256 hash of WireGuard config
func CalculateConfigHash(configContent string) string {
	hash := sha256.Sum256([]byte(configContent))
	return hex.EncodeToString(hash[:])
}

// GetRunningNamespaces returns list of currently running overlay namespaces
func GetRunningNamespaces() ([]string, error) {
	cmd := execCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var namespaces []string
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, line := range lines {
		// Format: "ns-AT-VIE-001 (id: 0)" or just "ns-AT-VIE-001"
		parts := strings.Fields(line)
		if len(parts) > 0 && strings.HasPrefix(parts[0], namespacePrefix) {
			// Extract peer name from namespace name
			peerName := strings.TrimPrefix(parts[0], namespacePrefix)
			namespaces = append(namespaces, peerName)
		}
	}
	return namespaces, nil
}

// IsNamespaceRunning checks if a specific namespace is running
func IsNamespaceRunning(peerName string) bool {
	namespace := namespacePrefix + peerName
	cmd := execCommand("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), namespace)
}

// IsWireGuardRunningInNamespace checks if WireGuard (or AmneziaWG) is running
// inside the namespace. wgShowInterface tries wg then falls back to awg so
// both variants report correctly.
func IsWireGuardRunningInNamespace(peerName string) bool {
	namespace := namespacePrefix + peerName
	_, err := wgShowInterface(namespace, peerName)
	return err == nil
}

// GetNamespaceStatus returns detailed status of a namespace. peerID names the
// veth pair (v0-<id> / v1-<id>); with peerID 0 the veth fields stay false.
func GetNamespaceStatus(peerName string, peerID int) map[string]interface{} {
	namespace := namespacePrefix + peerName
	status := map[string]interface{}{
		"peer_name":        peerName,
		"namespace":        namespace,
		"namespace_exists": false,
		"wireguard_up":     false,
		"veth_host_up":     false,
		"veth_ns_up":       false,
	}

	// Check namespace exists
	if !IsNamespaceRunning(peerName) {
		return status
	}
	status["namespace_exists"] = true

	// Check WireGuard / AmneziaWG interface. wgShowInterface tries wg then
	// falls back to awg so both variants report correctly.
	if output, err := wgShowInterface(namespace, peerName); err == nil {
		status["wireguard_up"] = true
		// Parse handshake info
		if strings.Contains(string(output), "latest handshake") {
			status["has_handshake"] = true
		}
	}

	if peerID <= 0 {
		return status
	}

	// Check veth host side
	vethHost := fmt.Sprintf("v0-%d", peerID)
	// #nosec G204 -- vethHost is constructed from a validated integer peer ID
	vethHostCmd := execCommand("ip", "link", "show", vethHost)
	if err := vethHostCmd.Run(); err == nil {
		status["veth_host_up"] = true
	}

	// Check veth namespace side
	vethNs := fmt.Sprintf("v1-%d", peerID)
	// #nosec G204 -- namespace and vethNs are constructed with validated prefixes and internal identifiers
	vethNsCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "show", vethNs)
	if err := vethNsCmd.Run(); err == nil {
		status["veth_ns_up"] = true
	}

	return status
}

// CleanupNamespace removes all resources for a namespace (legacy, tries both naming schemes)
func CleanupNamespace(peerName string) error {
	namespace := namespacePrefix + peerName
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")

	logger.Info("Cleaning up namespace resources for %s", peerName)

	// Step 1: Stop WireGuard in namespace (ignore errors)
	// #nosec G204 -- namespace is validated with fixed prefix, configPath is trusted filesystem path
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", configPath)
	_ = cmd.Run() // Ignore error - might not be running

	// Step 2: Delete namespace (this also removes interfaces inside)
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd = execCommand("ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 3: Try to delete host-side veth with old naming scheme (might not exist)
	vethHostOld := vethHostPrefix + peerName
	// #nosec G204 -- vethHostOld is constructed with validated prefix and internal identifier
	cmd = execCommand("ip", "link", "delete", vethHostOld)
	_ = cmd.Run() // Ignore error - might not exist

	// Step 4: Delete config file (root-owned /etc/wireguard: needs sudo)
	if err := removeFilesWithSudo(configPath); err != nil {
		logger.Warning("Failed to remove config file %s: %v", configPath, err)
	}

	logger.Info("Cleanup completed for namespace %s", peerName)
	return nil
}

// CleanupNamespaceWithID removes all resources for a namespace using peer ID for veth naming
func CleanupNamespaceWithID(peerName string, peerID int) error {
	namespace := namespacePrefix + peerName
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")

	logger.Info("Cleaning up namespace resources for %s (ID: %d)", peerName, peerID)

	// Step 1: Stop WireGuard in namespace (ignore errors)
	// #nosec G204 -- namespace is validated with fixed prefix, configPath is trusted filesystem path
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", configPath)
	_ = cmd.Run() // Ignore error - might not be running

	// Step 2: Delete namespace (this also removes interfaces inside)
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd = execCommand("ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 3: Delete host-side veth using peer ID naming (v0-{peerID})
	vethHost := fmt.Sprintf("v0-%d", peerID)
	// #nosec G204 -- vethHost is constructed from validated integer peerID with fixed format
	cmd = execCommand("ip", "link", "delete", vethHost)
	_ = cmd.Run() // Ignore error - might not exist

	// Step 4: Delete config file (root-owned /etc/wireguard: needs sudo)
	if err := removeFilesWithSudo(configPath); err != nil {
		logger.Warning("Failed to remove config file %s: %v", configPath, err)
	}

	logger.Info("Cleanup completed for namespace %s (ID: %d)", peerName, peerID)
	return nil
}

// CleanupNamespaceWithIPTables removes all resources for a namespace including iptables rules
// This is used when the veth subnet changes and we need to cleanup old NAT rules
// vethSubnet: Optional Gateway-allocated subnet - if empty, falls back to calculation
func CleanupNamespaceWithIPTables(peerName string, peerID int, vethSubnet string) error {
	namespace := namespacePrefix + peerName
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")

	logger.Info("Full cleanup of namespace %s (ID: %d, subnet: %s) including iptables", peerName, peerID, vethSubnet)

	// Step 1: Stop WireGuard in namespace (ignore errors)
	// #nosec G204 -- namespace is validated with fixed prefix, configPath is trusted filesystem path
	cmd := execCommand("ip", "netns", "exec", namespace, "wg-quick", "down", configPath)
	_ = cmd.Run() // Ignore error - might not be running

	// Step 2: Get the current veth IP to remove iptables rule
	// IMPORTANT: Use Gateway-allocated VethSubnet (NOT calculated!)
	var vethNsIP, vethHostIPNoMask, subnetCIDR string
	if vethSubnet != "" {
		_, vethNsIP, vethHostIPNoMask, subnetCIDR = parseSubnetToVethIPs(vethSubnet)
		logger.Debug("Cleanup using Gateway-allocated subnet %s for %s", vethSubnet, peerName)
	} else {
		// Fallback: calculate (may be wrong!)
		_, vethNsIP, vethHostIPNoMask, subnetCIDR = CalculateVethSubnet(peerID)
		logger.Warning("Cleanup: No VethSubnet provided for %s, using calculated IPs (may be incorrect!)", peerName)
	}

	// Step 3: Remove NAT rule for this namespace's veth IP
	if vethNsIP != "" {
		// #nosec G204 -- vethNsIP is derived from validated subnet
		cmd = execCommand("iptables", "-t", "nat", "-D", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		if err := cmd.Run(); err != nil {
			logger.Debug("iptables NAT rule removal (might not exist): %v", err)
		} else {
			logger.Info("Removed iptables NAT rule for %s", vethNsIP)
		}
	}

	// Step 4: Delete namespace (this also removes interfaces inside)
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd = execCommand("ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 5: Delete host-side veth using peer ID naming (v0-{peerID})
	vethHost := fmt.Sprintf("v0-%d", peerID)
	// #nosec G204 -- vethHost is constructed from validated integer peerID with fixed format
	cmd = execCommand("ip", "link", "delete", vethHost)
	_ = cmd.Run() // Ignore error - might not exist

	// Step 6: Remove any routes to old veth subnet
	if subnetCIDR != "" {
		// #nosec G204 -- subnetCIDR is derived from validated subnet
		cmd = execCommand("ip", "route", "del", subnetCIDR)
		_ = cmd.Run() // Ignore error
	}
	if vethHostIPNoMask != "" {
		// #nosec G204 -- vethHostIPNoMask is derived from validated subnet
		cmd = execCommand("ip", "route", "del", vethHostIPNoMask+"/32")
		_ = cmd.Run() // Ignore error
	}

	// Note: Config file is NOT deleted - we need it for rebuild
	logger.Info("Full cleanup completed for namespace %s (ID: %d)", peerName, peerID)
	return nil
}

// SyncResult contains results of syncing state with running namespaces
type SyncResult struct {
	Running        []string // Namespaces currently running
	Expected       []string // Namespaces expected to run (autostart=true)
	NeedStart      []string // Expected but not running
	Orphaned       []string // Running but not in state file
	ConfigMismatch []string // Running but config hash changed
}

// SyncWithSystem compares state file with actual running namespaces
func (s *OverlayState) SyncWithSystem() (*SyncResult, error) {
	running, err := GetRunningNamespaces()
	if err != nil {
		return nil, err
	}

	result := &SyncResult{
		Running: running,
	}

	// Build maps for comparison
	runningMap := make(map[string]bool)
	for _, ns := range running {
		runningMap[ns] = true
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// Find expected namespaces and check what needs to start
	for peerName, entry := range s.Namespaces {
		if entry.Autostart {
			result.Expected = append(result.Expected, peerName)
			if !runningMap[peerName] {
				result.NeedStart = append(result.NeedStart, peerName)
			}
		}
	}

	// Find orphaned namespaces (running but not in state)
	for _, peerName := range running {
		if _, exists := s.Namespaces[peerName]; !exists {
			result.Orphaned = append(result.Orphaned, peerName)
		}
	}

	return result, nil
}

// ToSyncMessage creates a message for sending to gateway
// Uses entry.Status from health recovery (ping-based) when available
func (s *OverlayState) ToSyncMessage() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	namespaces := make([]map[string]interface{}, 0, len(s.Namespaces))
	for _, entry := range s.Namespaces {
		// Get live namespace/WG status for additional info
		isRunning := IsNamespaceRunning(entry.PeerName)
		wgUp := IsWireGuardRunningInNamespace(entry.PeerName)

		// Use entry.Status from health recovery (ping-based) if set
		// This reflects actual connectivity, not just namespace existence
		actualStatus := entry.Status
		if actualStatus == "" {
			// Fallback: determine status from namespace/WG state
			switch {
			case isRunning && wgUp:
				actualStatus = "active"
			case isRunning:
				actualStatus = "partial"
			default:
				actualStatus = "inactive"
			}
		}

		namespaces = append(namespaces, map[string]interface{}{
			"peer_name":    entry.PeerName,
			"peer_id":      entry.PeerID,
			"interface_id": entry.InterfaceID,
			"autostart":    entry.Autostart,
			"config_hash":  entry.ConfigHash,
			"status":       actualStatus,
			"last_start":   entry.LastStart,
			"last_error":   entry.LastError,
			"retry_count":  entry.RetryCount,
			"namespace_up": isRunning,
			"wireguard_up": wgUp,
		})
	}

	return map[string]interface{}{
		"agent_id":   s.AgentID,
		"namespaces": namespaces,
		"updated_at": time.Now(),
	}
}
