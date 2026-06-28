package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OPENVPN OVERLAY STATE MANAGEMENT
// ============================================================================
//
// This file manages the local state of OpenVPN overlay exits on the agent.
// State is memory-only and refreshed from Gateway on each startup.
//
// Key differences from WireGuard overlay state:
// - Uses exit terminology (exit_name, exit_id) instead of peer terminology
// - Tracks provider_id for multi-provider support
// - Tracks DCO (Data Channel Offload) setting per exit

// OvpnOverlayExitEntry represents a single OpenVPN overlay exit in state
type OvpnOverlayExitEntry struct {
	ExitName   string `json:"exit_name"`
	ExitID     int    `json:"exit_id"`
	ProviderID int    `json:"provider_id"`
	Autostart  bool   `json:"autostart"`
	ConfigHash string `json:"config_hash"`
	UseDCO     bool   `json:"use_dco"`
	// VethSubnet is the Gateway-sent veth subnet CIDR (e.g. "10.201.5.0/30").
	// When non-empty it is the single source of truth for this exit's veth IPs
	// and MUST be applied verbatim (the agent has no DB access). It is empty for
	// legacy exits / Gateways that send no CIDR, in which case the agent falls
	// back to CalculateOvpnVethSubnet(ExitID). See ResolveOvpnVethSubnet.
	VethSubnet string    `json:"veth_subnet,omitempty"`
	Status     string    `json:"status"` // inactive, starting, active, error, stopping
	LatencyMs  int       `json:"latency_ms"`
	LastStart  time.Time `json:"last_start,omitempty"`
	LastError  string    `json:"last_error,omitempty"`
	RetryCount int       `json:"retry_count"`

	// Traffic metrics (collected from veth interface stats)
	BytesSent     uint64    `json:"bytes_sent"`
	BytesReceived uint64    `json:"bytes_received"`
	LastTrafficAt time.Time `json:"last_traffic_at,omitempty"`
}

// OvpnOverlayState manages the local state of OpenVPN overlay exits
type OvpnOverlayState struct {
	Exits          map[string]*OvpnOverlayExitEntry `json:"exits"` // key = exit_name
	UpdatedAt      time.Time                        `json:"updated_at"`
	AgentID        string                           `json:"agent_id"`
	mu             sync.RWMutex
	configSyncDone chan struct{} // Closed when ovpn_overlay_config_sync has populated state
	syncOnce       sync.Once     // Ensures configSyncDone is closed exactly once
}

const (
	// Same prefix as WireGuard for consistent naming
	ovpnNamespacePrefix = "ns-"
)

// NewOvpnOverlayState creates a new OpenVPN overlay state manager
func NewOvpnOverlayState(agentID string) *OvpnOverlayState {
	return &OvpnOverlayState{
		Exits:          make(map[string]*OvpnOverlayExitEntry),
		AgentID:        agentID,
		configSyncDone: make(chan struct{}),
	}
}

// MarkConfigSyncDone signals that ovpn_overlay_config_sync has populated the state.
// Safe to call multiple times; only the first call has effect.
func (s *OvpnOverlayState) MarkConfigSyncDone() {
	s.syncOnce.Do(func() {
		close(s.configSyncDone)
		logger.Info("OpenVPN overlay config sync marked as done")
	})
}

// WaitForConfigSync blocks until ovpn_overlay_config_sync has completed or timeout expires.
// Returns true if sync completed, false on timeout.
func (s *OvpnOverlayState) WaitForConfigSync(timeout time.Duration) bool {
	select {
	case <-s.configSyncDone:
		return true
	case <-time.After(timeout):
		return false
	}
}

// Load initializes empty state - data comes exclusively from Gateway via WebSocket
// IMPORTANT: Local state file is NOT used. All data comes from Gateway.
func (s *OvpnOverlayState) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Initialize empty state - Gateway will populate via WebSocket
	s.Exits = make(map[string]*OvpnOverlayExitEntry)
	logger.Info("OpenVPN overlay state initialized (empty) - waiting for Gateway data via WebSocket")
	return nil
}

// Save updates in-memory state timestamp only - NO disk persistence
// IMPORTANT: Local state file is NOT used. All data comes from Gateway.
func (s *OvpnOverlayState) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.UpdatedAt = time.Now()
	// No disk write - state is memory-only, refreshed from Gateway on each startup
	return nil
}

// SetExit adds or updates an exit entry
func (s *OvpnOverlayState) SetExit(entry *OvpnOverlayExitEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Exits[entry.ExitName] = entry
}

// GetExit returns an exit entry by exit name
func (s *OvpnOverlayState) GetExit(exitName string) (*OvpnOverlayExitEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.Exits[exitName]
	return entry, ok
}

// RemoveExit removes an exit entry
func (s *OvpnOverlayState) RemoveExit(exitName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Exits, exitName)
}

// GetAutostartExits returns all exits with autostart=true
func (s *OvpnOverlayState) GetAutostartExits() []*OvpnOverlayExitEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*OvpnOverlayExitEntry
	for _, entry := range s.Exits {
		if entry.Autostart {
			result = append(result, entry)
		}
	}
	return result
}

// GetAllExits returns all exit entries
func (s *OvpnOverlayState) GetAllExits() []*OvpnOverlayExitEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*OvpnOverlayExitEntry
	for _, entry := range s.Exits {
		result = append(result, entry)
	}
	return result
}

// GetExitsByProvider returns all exits for a specific provider
func (s *OvpnOverlayState) GetExitsByProvider(providerID int) []*OvpnOverlayExitEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*OvpnOverlayExitEntry
	for _, entry := range s.Exits {
		if entry.ProviderID == providerID {
			result = append(result, entry)
		}
	}
	return result
}

// OvpnOverlaySyncResult contains results of syncing state with running namespaces
type OvpnOverlaySyncResult struct {
	Running        []string // Exits currently running
	Expected       []string // Exits expected to run (autostart=true)
	NeedStart      []string // Expected but not running
	Orphaned       []string // Running but not in state
	ConfigMismatch []string // Running but config hash changed
}

// SyncWithSystem compares state with actual running OpenVPN overlay namespaces
func (s *OvpnOverlayState) SyncWithSystem() (*OvpnOverlaySyncResult, error) {
	running, err := GetRunningOvpnOverlayNamespaces()
	if err != nil {
		return nil, err
	}

	result := &OvpnOverlaySyncResult{
		Running: running,
	}

	// Build maps for comparison
	runningMap := make(map[string]bool)
	for _, exitName := range running {
		runningMap[exitName] = true
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	// Find expected exits and check what needs to start
	for exitName, entry := range s.Exits {
		if entry.Autostart {
			result.Expected = append(result.Expected, exitName)
			if !runningMap[exitName] {
				result.NeedStart = append(result.NeedStart, exitName)
			}
		}
	}

	// Find orphaned namespaces (running but not in state)
	for _, exitName := range running {
		if _, exists := s.Exits[exitName]; !exists {
			result.Orphaned = append(result.Orphaned, exitName)
		}
	}

	return result, nil
}

// ToSyncMessage creates a message for sending to gateway
// Uses entry.Status from health checks when available
func (s *OvpnOverlayState) ToSyncMessage() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	exits := make([]map[string]interface{}, 0, len(s.Exits))
	for _, entry := range s.Exits {
		// Get live namespace/OpenVPN status for additional info
		isRunning := IsOvpnOverlayNamespaceRunning(entry.ExitName)
		ovpnUp := IsOpenVPNRunningInNamespace(entry.ExitName)

		// Use entry.Status from health checks if set
		actualStatus := entry.Status
		if actualStatus == "" {
			// Fallback: determine status from namespace/OpenVPN state
			switch {
			case isRunning && ovpnUp:
				actualStatus = "active"
			case isRunning:
				actualStatus = "partial"
			default:
				actualStatus = "inactive"
			}
		}

		// Calculate veth info for namespace tracking (used by Gateway for connected count).
		// Prefer the Gateway-sent CIDR (round-trips the authoritative value); fall back to local math.
		veth0, veth1 := GetOvpnVethNames(entry.ExitID)
		vethHostIP, vethNsIP, _, vethSubnet := ResolveOvpnVethSubnet(entry)
		namespace := GetOvpnNamespaceName(entry.ExitName)

		exits = append(exits, map[string]interface{}{
			"exit_name":      entry.ExitName,
			"exit_id":        entry.ExitID,
			"provider_id":    entry.ProviderID,
			"autostart":      entry.Autostart,
			"config_hash":    entry.ConfigHash,
			"use_dco":        entry.UseDCO,
			"status":         actualStatus,
			"latency_ms":     entry.LatencyMs,
			"last_start":     entry.LastStart,
			"last_error":     entry.LastError,
			"retry_count":    entry.RetryCount,
			"namespace_up":   isRunning,
			"openvpn_up":     ovpnUp,
			"namespace":      namespace,
			"veth_host":      veth0,
			"veth_host_ip":   vethHostIP,
			"veth_namespace": veth1,
			"veth_ns_ip":     vethNsIP,
			"veth_subnet":    vethSubnet,
			// Traffic metrics (collected from veth interface stats)
			// Note: JSON tags match Gateway's OvpnOverlayExitStatusUpdate struct
			"bytes_tx":     entry.BytesSent,     // TX = data sent by tunnel to internet
			"bytes_rx":     entry.BytesReceived, // RX = data received by tunnel from internet
			"last_traffic": entry.LastTrafficAt,
		})
	}

	return map[string]interface{}{
		"agent_id":   s.AgentID,
		"exits":      exits,
		"updated_at": time.Now(),
	}
}

// ============================================================================
// CLEANUP HELPERS
// ============================================================================

// CleanupOvpnOverlayNamespaceWithIPTables removes all resources including iptables rules
func CleanupOvpnOverlayNamespaceWithIPTables(exitName string, exitID int) error {
	namespace := GetOvpnNamespaceName(exitName)
	authPath := GetOvpnAuthPath(exitName)
	pidPath := GetOvpnPidPath(exitName)
	logPath := GetOvpnLogPath(exitName)
	// Note: Config file NOT deleted - needed for rebuild

	logger.Info("Full cleanup of OpenVPN overlay namespace %s (ID: %d) including iptables", exitName, exitID)

	// Step 1: Stop OpenVPN if running
	// #nosec G304 -- agent reads a system file at an internally-constructed path (config/PID/PKI/sysfs), not unsanitized external input
	if pidBytes, err := os.ReadFile(pidPath); err == nil {
		pid := strings.TrimSpace(string(pidBytes))
		if pid != "" {
			// #nosec G204 -- pid is read from trusted PID file
			_ = execCommand("kill", pid).Run()
			time.Sleep(time.Second)
			// #nosec G204 -- pid is read from trusted PID file
			_ = execCommand("kill", "-9", pid).Run()
		}
	}

	// Step 2: Get the current veth IP to remove iptables rule
	_, vethNsIP, _, _ := CalculateOvpnVethSubnet(exitID)

	// Step 3: Remove NAT rule for this namespace's veth IP
	if vethNsIP != "" {
		// #nosec G204 -- vethNsIP is calculated from validated exitID and internal subnet logic
		cmd := execCommand("iptables", "-t", "nat", "-D", "POSTROUTING", "-s", vethNsIP, "-j", "MASQUERADE")
		if err := cmd.Run(); err != nil {
			logger.Debug("iptables NAT rule removal (might not exist): %v", err)
		} else {
			logger.Info("Removed iptables NAT rule for %s", vethNsIP)
		}
	}

	// Step 4: Delete namespace
	// #nosec G204 -- namespace is validated internal identifier with fixed prefix
	cmd := execCommand("ip", "netns", "delete", namespace)
	if err := cmd.Run(); err != nil {
		logger.Warning("Failed to delete namespace %s: %v", namespace, err)
	}

	// Step 5: Delete host-side veth
	veth0, _ := GetOvpnVethNames(exitID)
	// #nosec G204 -- veth0 is constructed from validated integer exitID with fixed format
	cmd = execCommand("ip", "link", "delete", veth0)
	_ = cmd.Run()

	// Step 6: Remove routes
	_, _, vethHostIPNoMask, subnetCIDR := CalculateOvpnVethSubnet(exitID)
	if subnetCIDR != "" {
		// #nosec G204 -- subnetCIDR is calculated from validated exitID and internal subnet logic
		cmd = execCommand("ip", "route", "del", subnetCIDR)
		_ = cmd.Run()
	}
	if vethHostIPNoMask != "" {
		// #nosec G204 -- vethHostIPNoMask is calculated from validated exitID and internal subnet logic
		cmd = execCommand("ip", "route", "del", vethHostIPNoMask+"/32")
		_ = cmd.Run()
	}

	// Step 7: Delete files (but keep config for potential rebuild)
	_ = os.Remove(authPath)
	_ = os.Remove(pidPath)
	_ = os.Remove(logPath)
	// Note: Config file NOT deleted - needed for rebuild

	logger.Info("Full cleanup completed for OpenVPN overlay namespace %s (ID: %d)", exitName, exitID)
	return nil
}

// VerifyOvpnOverlayConnection checks if OpenVPN connection is working
func VerifyOvpnOverlayConnection(exitName string) (bool, error) {
	namespace := GetOvpnNamespaceName(exitName)

	// Check if namespace exists
	if !IsOvpnOverlayNamespaceRunning(exitName) {
		return false, fmt.Errorf("namespace does not exist")
	}

	// Check if OpenVPN is running
	if !IsOpenVPNRunningInNamespace(exitName) {
		return false, fmt.Errorf("OpenVPN not running")
	}

	// Check if tun interface exists
	tunCmd := execCommand("ip", "netns", "exec", namespace, "ip", "link", "show", "tun0") // #nosec G204
	if tunCmd.Run() != nil {
		return false, fmt.Errorf("tun0 interface not found")
	}

	// Try to ping a known good IP through the tunnel
	// This verifies actual connectivity
	pingCmd := execCommand("ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "3", "8.8.8.8") // #nosec G204
	if pingCmd.Run() != nil {
		return false, fmt.Errorf("ping test failed - tunnel might be down")
	}

	return true, nil
}

// GetOvpnOverlayNamespaceDir returns the netns directory for resolv.conf
func GetOvpnOverlayNamespaceDir(exitName string) string {
	namespace := GetOvpnNamespaceName(exitName)
	return filepath.Join("/etc/netns", namespace)
}
