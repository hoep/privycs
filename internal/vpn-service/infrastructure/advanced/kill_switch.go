package advanced

import (
	"context"
	"fmt"
)

// NewKillSwitch creates a new kill switch instance
func NewKillSwitch() *KillSwitch {
	return &KillSwitch{
		enabled:        false,
		mode:           "strict",
		allowedSubnets: make([]string, 0),
		blockedSubnets: make([]string, 0),
		allowedPorts:   make([]int, 0),
		blockedPorts:   make([]int, 0),
		dnsServers:     make([]string, 0),
		rules:          make([]FirewallRule, 0),
		backupRules:    make([]FirewallRule, 0),
		leakProtection: true,
	}
}

// Disable disables the kill switch and restores normal network connectivity
func (ks *KillSwitch) Disable(ctx context.Context) error {
	ks.mutex.Lock()
	defer ks.mutex.Unlock()

	if !ks.enabled {
		return fmt.Errorf("kill switch is not enabled")
	}

	// Stop monitoring
	ks.monitoring = false

	// Remove all firewall rules
	if err := ks.removeFirewallRules(ctx); err != nil {
		return fmt.Errorf("failed to remove firewall rules: %w", err)
	}

	// Restore original firewall rules
	if err := ks.restoreFirewallRules(ctx); err != nil {
		return fmt.Errorf("failed to restore firewall rules: %w", err)
	}

	ks.enabled = false
	ks.rules = []FirewallRule{}

	return nil
}

// GetStatus returns the current kill switch status
func (ks *KillSwitch) GetStatus() map[string]interface{} {
	ks.mutex.RLock()
	defer ks.mutex.RUnlock()

	return map[string]interface{}{
		"enabled":         ks.enabled,
		"mode":            ks.mode,
		"vpn_interface":   ks.vpnInterface,
		"vpn_connected":   ks.isVPNConnected(),
		"rules_count":     len(ks.rules),
		"leak_protection": ks.leakProtection,
		"monitoring":      ks.monitoring,
	}
}
