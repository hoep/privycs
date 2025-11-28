package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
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
}

// OverlayState manages the local state of overlay namespaces
type OverlayState struct {
	Namespaces map[string]*OverlayNamespaceEntry `json:"namespaces"` // key = peer_name
	UpdatedAt  time.Time                         `json:"updated_at"`
	AgentID    string                            `json:"agent_id"`
	mu         sync.RWMutex
	filePath   string
}

const (
	defaultStatePath    = "/var/lib/privycs/overlay-state.json"
	maxRetryCount       = 3
	retryDelaySeconds   = 5
	namespacePrefix     = "ns-"
	vethHostPrefix      = "veth0-"
	vethNamespacePrefix = "veth1-"
	wireguardConfigDir  = "/etc/wireguard"
)

// NewOverlayState creates a new overlay state manager
func NewOverlayState(agentID string) *OverlayState {
	return &OverlayState{
		Namespaces: make(map[string]*OverlayNamespaceEntry),
		AgentID:    agentID,
		filePath:   defaultStatePath,
	}
}

// Load reads state from disk
func (s *OverlayState) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Ensure directory exists
	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	data, err := os.ReadFile(s.filePath)
	if os.IsNotExist(err) {
		// No state file yet - start fresh
		logger.Info("No overlay state file found, starting fresh")
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read state file: %w", err)
	}

	if err := json.Unmarshal(data, s); err != nil {
		logger.Warning("Failed to parse state file, starting fresh: %v", err)
		s.Namespaces = make(map[string]*OverlayNamespaceEntry)
		return nil
	}

	logger.Info("Loaded overlay state with %d namespaces", len(s.Namespaces))
	return nil
}

// Save writes state to disk
func (s *OverlayState) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Write atomically via temp file
	tmpPath := s.filePath + ".tmp"
	// #nosec G306 -- overlay state file needs 0640 for agent service and admin access
	if err := os.WriteFile(tmpPath, data, 0640); err != nil {
		return fmt.Errorf("failed to write temp state file: %w", err)
	}

	if err := os.Rename(tmpPath, s.filePath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to rename state file: %w", err)
	}

	return nil
}

// SetNamespace adds or updates a namespace entry
func (s *OverlayState) SetNamespace(entry *OverlayNamespaceEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Namespaces[entry.PeerName] = entry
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
	cmd := exec.Command("ip", "netns", "list")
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
	cmd := exec.Command("ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), namespace)
}

// IsWireGuardRunningInNamespace checks if WireGuard is running inside namespace
func IsWireGuardRunningInNamespace(peerName string) bool {
	namespace := namespacePrefix + peerName
	// #nosec G204 -- namespace and peerName are validated internal identifiers with fixed prefix
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName)
	err := cmd.Run()
	return err == nil
}

// GetNamespaceStatus returns detailed status of a namespace
func GetNamespaceStatus(peerName string) map[string]interface{} {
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

	// Check WireGuard interface
	// #nosec G204 -- namespace and peerName are validated internal identifiers with fixed prefix
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg", "show", peerName)
	if output, err := cmd.Output(); err == nil {
		status["wireguard_up"] = true
		// Parse handshake info
		if strings.Contains(string(output), "latest handshake") {
			status["has_handshake"] = true
		}
	}

	// Check veth host side
	vethHost := vethHostPrefix + peerName
	// #nosec G204 -- vethHost is constructed with validated prefix and internal identifier
	cmd = exec.Command("ip", "link", "show", vethHost)
	if err := cmd.Run(); err == nil {
		status["veth_host_up"] = true
	}

	// Check veth namespace side
	vethNs := vethNamespacePrefix + peerName
	// #nosec G204 -- namespace and vethNs are constructed with validated prefixes and internal identifiers
	cmd = exec.Command("sudo", "ip", "netns", "exec", namespace, "ip", "link", "show", vethNs)
	if err := cmd.Run(); err == nil {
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
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg-quick", "down", configPath)
	_ = cmd.Run() // Ignore error - might not be running

	// Step 2: Delete namespace (this also removes interfaces inside)
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd = exec.Command("sudo", "ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 3: Try to delete host-side veth with old naming scheme (might not exist)
	vethHostOld := vethHostPrefix + peerName
	// #nosec G204 -- vethHostOld is constructed with validated prefix and internal identifier
	cmd = exec.Command("sudo", "ip", "link", "delete", vethHostOld)
	_ = cmd.Run() // Ignore error - might not exist

	// Step 4: Delete config file
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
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
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg-quick", "down", configPath)
	_ = cmd.Run() // Ignore error - might not be running

	// Step 2: Delete namespace (this also removes interfaces inside)
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd = exec.Command("sudo", "ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 3: Delete host-side veth using peer ID naming (v0-{peerID})
	vethHost := fmt.Sprintf("v0-%d", peerID)
	// #nosec G204 -- vethHost is constructed from validated integer peerID with fixed format
	cmd = exec.Command("sudo", "ip", "link", "delete", vethHost)
	_ = cmd.Run() // Ignore error - might not exist

	// Step 4: Delete config file
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		logger.Warning("Failed to remove config file %s: %v", configPath, err)
	}

	logger.Info("Cleanup completed for namespace %s (ID: %d)", peerName, peerID)
	return nil
}

// CleanupNamespaceWithIPTables removes all resources for a namespace including iptables rules
// This is used when the veth subnet changes and we need to cleanup old NAT rules
func CleanupNamespaceWithIPTables(peerName string, peerID int) error {
	namespace := namespacePrefix + peerName
	configPath := filepath.Join(wireguardConfigDir, peerName+".conf")

	logger.Info("Full cleanup of namespace %s (ID: %d) including iptables", peerName, peerID)

	// Step 1: Stop WireGuard in namespace (ignore errors)
	// #nosec G204 -- namespace is validated with fixed prefix, configPath is trusted filesystem path
	cmd := exec.Command("sudo", "ip", "netns", "exec", namespace, "wg-quick", "down", configPath)
	_ = cmd.Run() // Ignore error - might not be running

	// Step 2: Get the current veth IP to remove iptables rule
	// Calculate subnet based on peer ID using current config
	_, vethNsIP, _, _ := CalculateVethSubnet(peerID)

	// Step 3: Remove NAT rule for this namespace's veth IP
	if vethNsIP != "" {
		// #nosec G204 -- vethNsIP is calculated from validated peerID and internal subnet logic
		cmd = exec.Command("sudo", "iptables", "-t", "nat", "-D", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		if err := cmd.Run(); err != nil {
			logger.Debug("iptables NAT rule removal (might not exist): %v", err)
		} else {
			logger.Info("Removed iptables NAT rule for %s", vethNsIP)
		}
	}

	// Step 4: Delete namespace (this also removes interfaces inside)
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd = exec.Command("sudo", "ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 5: Delete host-side veth using peer ID naming (v0-{peerID})
	vethHost := fmt.Sprintf("v0-%d", peerID)
	// #nosec G204 -- vethHost is constructed from validated integer peerID with fixed format
	cmd = exec.Command("sudo", "ip", "link", "delete", vethHost)
	_ = cmd.Run() // Ignore error - might not exist

	// Step 6: Remove any routes to old veth subnet
	_, _, vethHostIPNoMask, subnetCIDR := CalculateVethSubnet(peerID)
	if subnetCIDR != "" {
		// #nosec G204 -- subnetCIDR is calculated from validated peerID and internal subnet logic
		cmd = exec.Command("sudo", "ip", "route", "del", subnetCIDR)
		_ = cmd.Run() // Ignore error
	}
	if vethHostIPNoMask != "" {
		// #nosec G204 -- vethHostIPNoMask is calculated from validated peerID and internal subnet logic
		cmd = exec.Command("sudo", "ip", "route", "del", vethHostIPNoMask+"/32")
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
func (s *OverlayState) ToSyncMessage() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	namespaces := make([]map[string]interface{}, 0, len(s.Namespaces))
	for _, entry := range s.Namespaces {
		// Get live status
		isRunning := IsNamespaceRunning(entry.PeerName)
		wgUp := IsWireGuardRunningInNamespace(entry.PeerName)

		actualStatus := "inactive"
		if isRunning && wgUp {
			actualStatus = "active"
		} else if isRunning {
			actualStatus = "partial"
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
