package advanced

import (
	"context"
	"fmt"
	"log"
	"os"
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

	// NEW: Remove kill switch rules from .conf and reload interface
	log.Printf("[KillSwitch] Removing rules from %s.conf and reloading interface", ks.vpnInterface)
	if err := ks.removeKillSwitchFromConfig(ctx); err != nil {
		return fmt.Errorf("failed to remove kill switch from config: %w", err)
	}

	ks.enabled = false
	ks.rules = []FirewallRule{}
	log.Printf("[KillSwitch] Disabled for interface %s", ks.vpnInterface)

	return nil
}

// removeKillSwitchFromConfig removes kill switch rules from config file and reloads interface
func (ks *KillSwitch) removeKillSwitchFromConfig(ctx context.Context) error {
	configPath := fmt.Sprintf("/etc/wireguard/%s.conf", ks.vpnInterface)

	// Read current config
	content, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	// Remove kill switch rules
	cleanedContent := removeKillSwitchRules(string(content))

	// Write back to file
	if err := ks.writeConfigFile(ctx, configPath, cleanedContent); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	// Reload interface
	if err := ks.reloadInterface(ctx, ks.vpnInterface); err != nil {
		return fmt.Errorf("failed to reload interface: %w", err)
	}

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
