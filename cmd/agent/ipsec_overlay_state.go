package main

import (
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IPSEC OVERLAY STATE MANAGEMENT
// ============================================================================
//
// This file manages the local state of IPSec overlay exits on the agent.
// State is memory-only and refreshed from Gateway on each startup.
//
// Analog to WireGuard and OpenVPN overlay state management.

// IPSecOverlayExitEntry represents a single IPSec overlay exit in state
type IPSecOverlayExitEntry struct {
	ExitName       string    `json:"exit_name"`
	ExitID         int       `json:"exit_id"`
	InterfaceID    int       `json:"interface_id"`
	ConnectionName string    `json:"connection_name"`
	ServerHostname string    `json:"server_hostname"`
	ServerPort     int       `json:"server_port"`
	Autostart      bool      `json:"autostart"`
	Status         string    `json:"status"` // inactive, starting, active, error, stopping
	LatencyMs      int       `json:"latency_ms"`
	LastStart      time.Time `json:"last_start,omitempty"`
	LastError      string    `json:"last_error,omitempty"`
	RetryCount     int       `json:"retry_count"`

	// Authentication
	AuthMethod string `json:"auth_method"` // psk, pubkey, eap
	LocalID    string `json:"local_id"`
	RemoteID   string `json:"remote_id"`

	// Traffic metrics
	BytesSent     uint64    `json:"bytes_sent"`
	BytesReceived uint64    `json:"bytes_received"`
	LastTrafficAt time.Time `json:"last_traffic_at,omitempty"`
}

// IPSecOverlayState manages the local state of IPSec overlay exits
type IPSecOverlayState struct {
	Exits     map[string]*IPSecOverlayExitEntry `json:"exits"` // key = exit_name
	UpdatedAt time.Time                         `json:"updated_at"`
	AgentID   string                            `json:"agent_id"`
	mu        sync.RWMutex
}

// NewIPSecOverlayState creates a new IPSec overlay state manager
func NewIPSecOverlayState(agentID string) *IPSecOverlayState {
	return &IPSecOverlayState{
		Exits:   make(map[string]*IPSecOverlayExitEntry),
		AgentID: agentID,
	}
}

// Load initializes empty state - data comes exclusively from Gateway via WebSocket
func (s *IPSecOverlayState) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Exits = make(map[string]*IPSecOverlayExitEntry)
	logger.Info("IPSec overlay state initialized (empty) - waiting for Gateway data via WebSocket")
	return nil
}

// Save updates in-memory state timestamp only - NO disk persistence
func (s *IPSecOverlayState) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.UpdatedAt = time.Now()
	return nil
}

// SetExit adds or updates an exit entry
func (s *IPSecOverlayState) SetExit(entry *IPSecOverlayExitEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Exits[entry.ExitName] = entry
}

// GetExit returns an exit entry by exit name
func (s *IPSecOverlayState) GetExit(exitName string) (*IPSecOverlayExitEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.Exits[exitName]
	return entry, ok
}

// RemoveExit removes an exit entry
func (s *IPSecOverlayState) RemoveExit(exitName string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.Exits, exitName)
}

// GetAutostartExits returns all exits with autostart=true
func (s *IPSecOverlayState) GetAutostartExits() []*IPSecOverlayExitEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*IPSecOverlayExitEntry
	for _, entry := range s.Exits {
		if entry.Autostart {
			result = append(result, entry)
		}
	}
	return result
}

// GetAllExits returns all exit entries
func (s *IPSecOverlayState) GetAllExits() []*IPSecOverlayExitEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*IPSecOverlayExitEntry
	for _, entry := range s.Exits {
		result = append(result, entry)
	}
	return result
}

// ToSyncMessage creates a message for sending to Gateway
func (s *IPSecOverlayState) ToSyncMessage() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	exits := make([]map[string]interface{}, 0, len(s.Exits))
	manager := NewIPSecNamespaceManager()

	for _, entry := range s.Exits {
		namespaceExists := manager.NamespaceExists(entry.ExitName)
		healthy, healthMsg := manager.CheckNamespaceHealth(entry.ExitName)

		actualStatus := entry.Status
		if actualStatus == "" {
			switch {
			case healthy:
				actualStatus = "active"
			case namespaceExists:
				actualStatus = "partial"
			default:
				actualStatus = "inactive"
			}
		}

		exits = append(exits, map[string]interface{}{
			"exit_name":       entry.ExitName,
			"exit_id":         entry.ExitID,
			"interface_id":    entry.InterfaceID,
			"connection_name": entry.ConnectionName,
			"server_hostname": entry.ServerHostname,
			"server_port":     entry.ServerPort,
			"autostart":       entry.Autostart,
			"status":          actualStatus,
			"latency_ms":      entry.LatencyMs,
			"last_start":      entry.LastStart,
			"last_error":      entry.LastError,
			"retry_count":     entry.RetryCount,
			"namespace_up":    namespaceExists,
			"healthy":         healthy,
			"health_msg":      healthMsg,
			"bytes_tx":        entry.BytesSent,
			"bytes_rx":        entry.BytesReceived,
			"last_traffic":    entry.LastTrafficAt,
		})
	}

	return map[string]interface{}{
		"agent_id":   s.AgentID,
		"exits":      exits,
		"updated_at": time.Now(),
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// IsIPSecNamespaceRunning checks if an IPSec namespace exists and is running
func IsIPSecNamespaceRunning(exitName string) bool {
	manager := NewIPSecNamespaceManager()
	return manager.NamespaceExists(exitName)
}

// IsIPSecTunnelActive checks if an IPSec tunnel is active in the namespace
func IsIPSecTunnelActive(exitName string) bool {
	manager := NewIPSecNamespaceManager()
	if !manager.NamespaceExists(exitName) {
		return false
	}

	// Check for ESTABLISHED SA
	output, err := manager.GetSAStatusInNamespace(exitName)
	if err != nil {
		return false
	}

	return containsEstablishedSA(string(output))
}

// containsEstablishedSA checks if swanctl output contains an established SA
func containsEstablishedSA(output string) bool {
	// swanctl --list-sas output contains "ESTABLISHED" for active connections
	return len(output) > 0 && (contains(output, "ESTABLISHED") || contains(output, "INSTALLED"))
}

// contains is a simple string contains helper
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
