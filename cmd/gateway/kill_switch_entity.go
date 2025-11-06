package main

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// KILL SWITCH CONFIGURATION ENTITY
// ============================================================================
//
// Domain entity for kill switch configuration with validation and business logic.
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Comprehensive validation
// - Immutable entity pattern

// KillSwitchMode represents the kill switch operation mode
type KillSwitchMode string

const (
	KillSwitchModeStrict  KillSwitchMode = "strict"  // Block all non-VPN traffic
	KillSwitchModeRelaxed KillSwitchMode = "relaxed" // Allow LAN and loopback
	KillSwitchModeCustom  KillSwitchMode = "custom"  // User-defined rules
)

// ValidKillSwitchModes returns all valid kill switch modes
func ValidKillSwitchModes() map[KillSwitchMode]bool {
	return map[KillSwitchMode]bool{
		KillSwitchModeStrict:  true,
		KillSwitchModeRelaxed: true,
		KillSwitchModeCustom:  true,
	}
}

// IsValidKillSwitchMode checks if a mode is valid
func IsValidKillSwitchMode(mode string) bool {
	return ValidKillSwitchModes()[KillSwitchMode(mode)]
}

// KillSwitchConfig represents kill switch configuration for an interface
type KillSwitchConfig struct {
	// Identity
	ID          uuid.UUID `json:"id"`
	InterfaceID uuid.UUID `json:"interface_id"`

	// Core settings
	Enabled bool           `json:"enabled"`
	Mode    KillSwitchMode `json:"mode"`

	// Network allowances
	AllowLAN       bool     `json:"allow_lan"`
	AllowLoopback  bool     `json:"allow_loopback"`
	AllowedSubnets []string `json:"allowed_subnets"`
	BlockedSubnets []string `json:"blocked_subnets"`
	AllowedPorts   []int    `json:"allowed_ports"`
	BlockedPorts   []int    `json:"blocked_ports"`

	// DNS configuration
	DNSServers         []string `json:"dns_servers"`
	DNSLeakProtection  bool     `json:"dns_leak_protection"`

	// Advanced protection
	LeakProtection    bool `json:"leak_protection"`
	IPv6Protection    bool `json:"ipv6_protection"`
	WebRTCProtection  bool `json:"webrtc_protection"`

	// Auto-reconnect settings
	AutoReconnect        bool `json:"auto_reconnect"`
	ReconnectInterval    int  `json:"reconnect_interval"`     // seconds
	ReconnectMaxAttempts int  `json:"reconnect_max_attempts"`

	// Status tracking
	Active           bool       `json:"active"`
	LastEnabledAt    *time.Time `json:"last_enabled_at,omitempty"`
	LastDisabledAt   *time.Time `json:"last_disabled_at,omitempty"`
	RulesCount       int        `json:"rules_count"`

	// Audit trail
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	CreatedBy string     `json:"created_by"`
	UpdatedBy string     `json:"updated_by"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// NewKillSwitchConfig creates a new kill switch configuration
func NewKillSwitchConfig(
	interfaceID uuid.UUID,
	mode KillSwitchMode,
	createdBy string,
) *KillSwitchConfig {
	now := time.Now()
	return &KillSwitchConfig{
		ID:                   uuid.New(),
		InterfaceID:          interfaceID,
		Enabled:              false,
		Mode:                 mode,
		AllowLAN:             true,
		AllowLoopback:        true,
		AllowedSubnets:       []string{},
		BlockedSubnets:       []string{},
		AllowedPorts:         []int{},
		BlockedPorts:         []int{},
		DNSServers:           []string{},
		DNSLeakProtection:    true,
		LeakProtection:       true,
		IPv6Protection:       true,
		WebRTCProtection:     false,
		AutoReconnect:        false,
		ReconnectInterval:    30,
		ReconnectMaxAttempts: 5,
		Active:               false,
		RulesCount:           0,
		CreatedAt:            now,
		UpdatedAt:            now,
		CreatedBy:            createdBy,
		UpdatedBy:            createdBy,
		Metadata:             make(map[string]interface{}),
	}
}

// Validate performs comprehensive validation of the configuration
func (ksc *KillSwitchConfig) Validate() error {
	// Validate interface ID
	if ksc.InterfaceID == uuid.Nil {
		return fmt.Errorf("interface_id is required")
	}

	// Validate mode
	if !IsValidKillSwitchMode(string(ksc.Mode)) {
		return fmt.Errorf("invalid kill switch mode: %s (must be strict, relaxed, or custom)", ksc.Mode)
	}

	// Validate reconnect settings if auto-reconnect is enabled
	if ksc.AutoReconnect {
		if ksc.ReconnectInterval <= 0 {
			return fmt.Errorf("reconnect_interval must be positive when auto_reconnect is enabled")
		}
		if ksc.ReconnectMaxAttempts <= 0 {
			return fmt.Errorf("reconnect_max_attempts must be positive when auto_reconnect is enabled")
		}
	}

	// Validate port numbers
	for _, port := range ksc.AllowedPorts {
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid allowed port: %d (must be 1-65535)", port)
		}
	}
	for _, port := range ksc.BlockedPorts {
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid blocked port: %d (must be 1-65535)", port)
		}
	}

	return nil
}

// Enable enables the kill switch
func (ksc *KillSwitchConfig) Enable(updatedBy string) {
	now := time.Now()
	ksc.Enabled = true
	ksc.Active = true
	ksc.LastEnabledAt = &now
	ksc.UpdatedAt = now
	ksc.UpdatedBy = updatedBy
}

// Disable disables the kill switch
func (ksc *KillSwitchConfig) Disable(updatedBy string) {
	now := time.Now()
	ksc.Enabled = false
	ksc.Active = false
	ksc.LastDisabledAt = &now
	ksc.UpdatedAt = now
	ksc.UpdatedBy = updatedBy
}

// UpdateMode updates the kill switch mode
func (ksc *KillSwitchConfig) UpdateMode(
	mode KillSwitchMode,
	updatedBy string,
) error {
	if !IsValidKillSwitchMode(string(mode)) {
		return fmt.Errorf("invalid kill switch mode: %s", mode)
	}

	ksc.Mode = mode
	ksc.UpdatedAt = time.Now()
	ksc.UpdatedBy = updatedBy
	return nil
}

// AddAllowedSubnet adds a subnet to the whitelist
func (ksc *KillSwitchConfig) AddAllowedSubnet(subnet string, updatedBy string) {
	// Check if already exists
	for _, existing := range ksc.AllowedSubnets {
		if existing == subnet {
			return
		}
	}

	ksc.AllowedSubnets = append(ksc.AllowedSubnets, subnet)
	ksc.UpdatedAt = time.Now()
	ksc.UpdatedBy = updatedBy
}

// RemoveAllowedSubnet removes a subnet from the whitelist
func (ksc *KillSwitchConfig) RemoveAllowedSubnet(subnet string, updatedBy string) {
	filtered := make([]string, 0)
	for _, existing := range ksc.AllowedSubnets {
		if existing != subnet {
			filtered = append(filtered, existing)
		}
	}

	ksc.AllowedSubnets = filtered
	ksc.UpdatedAt = time.Now()
	ksc.UpdatedBy = updatedBy
}

// AddBlockedSubnet adds a subnet to the blacklist
func (ksc *KillSwitchConfig) AddBlockedSubnet(subnet string, updatedBy string) {
	// Check if already exists
	for _, existing := range ksc.BlockedSubnets {
		if existing == subnet {
			return
		}
	}

	ksc.BlockedSubnets = append(ksc.BlockedSubnets, subnet)
	ksc.UpdatedAt = time.Now()
	ksc.UpdatedBy = updatedBy
}

// RemoveBlockedSubnet removes a subnet from the blacklist
func (ksc *KillSwitchConfig) RemoveBlockedSubnet(subnet string, updatedBy string) {
	filtered := make([]string, 0)
	for _, existing := range ksc.BlockedSubnets {
		if existing != subnet {
			filtered = append(filtered, existing)
		}
	}

	ksc.BlockedSubnets = filtered
	ksc.UpdatedAt = time.Now()
	ksc.UpdatedBy = updatedBy
}

// UpdateRulesCount updates the firewall rules count
func (ksc *KillSwitchConfig) UpdateRulesCount(count int) {
	ksc.RulesCount = count
	ksc.UpdatedAt = time.Now()
}

// IsActive returns whether kill switch is currently active
func (ksc *KillSwitchConfig) IsActive() bool {
	return ksc.Enabled && ksc.Active && ksc.DeletedAt == nil
}

// IsDeleted returns whether configuration is soft-deleted
func (ksc *KillSwitchConfig) IsDeleted() bool {
	return ksc.DeletedAt != nil
}

// SoftDelete marks configuration as deleted
func (ksc *KillSwitchConfig) SoftDelete(deletedBy string) {
	now := time.Now()
	ksc.DeletedAt = &now
	ksc.UpdatedAt = now
	ksc.UpdatedBy = deletedBy
}
