package advanced

import (
	"context"
	"fmt"
)

// Enable enables the kill switch with the specified configuration
func (ks *KillSwitch) Enable(ctx context.Context, config *KillSwitchConfig) error {
	if config == nil {
		return fmt.Errorf("kill switch configuration cannot be nil")
	}

	if config.VPNInterface == "" {
		return fmt.Errorf("VPN interface must be specified")
	}

	// Validate mode early to avoid unnecessary operations
	validModes := []string{"strict", "relaxed", "custom"}
	validMode := false
	for _, mode := range validModes {
		if config.Mode == mode {
			validMode = true
			break
		}
	}
	if !validMode {
		return fmt.Errorf("unsupported kill switch mode: %s", config.Mode)
	}

	ks.mutex.Lock()
	defer ks.mutex.Unlock()

	if ks.enabled {
		return fmt.Errorf("kill switch is already enabled")
	}

	// Backup current firewall rules
	if err := ks.backupFirewallRules(ctx); err != nil {
		return fmt.Errorf("failed to backup firewall rules: %w", err)
	}

	// Apply configuration
	ks.vpnInterface = config.VPNInterface
	ks.mode = config.Mode
	ks.allowedSubnets = config.AllowedSubnets
	ks.blockedSubnets = config.BlockedSubnets
	ks.allowedPorts = config.AllowedPorts
	ks.blockedPorts = config.BlockedPorts
	ks.dnsServers = config.DNSServers
	ks.leakProtection = config.LeakProtection

	// Apply firewall rules based on mode
	switch config.Mode {
	case "strict":
		if err := ks.applyStrictMode(ctx, config); err != nil {
			ks.restoreFirewallRules(ctx)
			return fmt.Errorf("failed to apply strict mode: %w", err)
		}
	case "relaxed":
		if err := ks.applyRelaxedMode(ctx, config); err != nil {
			ks.restoreFirewallRules(ctx)
			return fmt.Errorf("failed to apply relaxed mode: %w", err)
		}
	case "custom":
		if err := ks.applyCustomMode(ctx, config); err != nil {
			ks.restoreFirewallRules(ctx)
			return fmt.Errorf("failed to apply custom mode: %w", err)
		}
	default:
		return fmt.Errorf("unsupported kill switch mode: %s", config.Mode)
	}

	// Apply additional protections
	if config.IPv6Protection {
		if err := ks.blockIPv6(ctx); err != nil {
			return fmt.Errorf("failed to block IPv6: %w", err)
		}
	}

	if config.DNSLeakProtection {
		if err := ks.protectDNS(ctx, config); err != nil {
			return fmt.Errorf("failed to protect DNS: %w", err)
		}
	}

	if config.WebRTCProtection {
		if err := ks.protectWebRTC(ctx); err != nil {
			return fmt.Errorf("failed to protect WebRTC: %w", err)
		}
	}

	// Start monitoring if auto-reconnect is enabled
	if config.AutoReconnect {
		go ks.monitorConnection(ctx, config.ReconnectInterval)
	}

	ks.enabled = true
	return nil
}

// applyStrictMode applies strict kill switch rules (blocks all traffic except through VPN)
func (ks *KillSwitch) applyStrictMode(ctx context.Context, config *KillSwitchConfig) error {
	// Drop all traffic by default
	defaultDropRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-j DROP", Priority: 1000, Type: "block"},
		{Table: "filter", Chain: "INPUT", Rule: "-j DROP", Priority: 1000, Type: "block"},
		{Table: "filter", Chain: "FORWARD", Rule: "-j DROP", Priority: 1000, Type: "block"},
	}

	// Allow loopback
	if config.AllowLoopback {
		loopbackRules := []FirewallRule{
			{Table: "filter", Chain: "OUTPUT", Rule: "-o lo -j ACCEPT", Priority: 1, Type: "allow"},
			{Table: "filter", Chain: "INPUT", Rule: "-i lo -j ACCEPT", Priority: 1, Type: "allow"},
		}
		ks.rules = append(ks.rules, loopbackRules...)
	}

	// Allow VPN interface
	vpnRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-o %s -j ACCEPT", config.VPNInterface), Priority: 10, Type: "allow"},
		{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-i %s -j ACCEPT", config.VPNInterface), Priority: 10, Type: "allow"},
	}
	ks.rules = append(ks.rules, vpnRules...)

	// Allow VPN connection establishment (usually UDP/1194 or TCP/443)
	for _, port := range config.AllowedPorts {
		portRules := []FirewallRule{
			{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-p udp --dport %d -j ACCEPT", port), Priority: 20, Type: "allow"},
			{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-p udp --sport %d -j ACCEPT", port), Priority: 20, Type: "allow"},
		}
		ks.rules = append(ks.rules, portRules...)
	}

	// Allow LAN if configured
	if config.AllowLAN {
		lanSubnets := GetPrivateSubnets()
		for _, subnet := range lanSubnets {
			lanRules := []FirewallRule{
				{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-d %s -j ACCEPT", subnet), Priority: 30, Type: "allow"},
				{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-s %s -j ACCEPT", subnet), Priority: 30, Type: "allow"},
			}
			ks.rules = append(ks.rules, lanRules...)
		}
	}

	// Add default drop rules at the end
	ks.rules = append(ks.rules, defaultDropRules...)

	// Apply all rules
	return ks.applyFirewallRules(ctx)
}

// applyRelaxedMode applies relaxed kill switch rules (allows some traffic)
func (ks *KillSwitch) applyRelaxedMode(ctx context.Context, config *KillSwitchConfig) error {
	// Allow all LAN traffic
	var lanRules []FirewallRule
	for _, subnet := range GetPrivateSubnets() {
		lanRules = append(lanRules, FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j ACCEPT", subnet),
			Priority: 10,
			Type:     "allow",
		})
	}
	ks.rules = append(ks.rules, lanRules...)

	// Block only specified subnets
	for _, subnet := range config.BlockedSubnets {
		blockRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j DROP", subnet),
			Priority: 50,
			Type:     "block",
		}
		ks.rules = append(ks.rules, blockRule)
	}

	// Allow VPN traffic
	vpnRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: fmt.Sprintf("-o %s -j ACCEPT", config.VPNInterface), Priority: 1, Type: "allow"},
		{Table: "filter", Chain: "INPUT", Rule: fmt.Sprintf("-i %s -j ACCEPT", config.VPNInterface), Priority: 1, Type: "allow"},
	}
	ks.rules = append(ks.rules, vpnRules...)

	return ks.applyFirewallRules(ctx)
}

// applyCustomMode applies custom kill switch rules
func (ks *KillSwitch) applyCustomMode(ctx context.Context, config *KillSwitchConfig) error {
	// Allow specified subnets
	for _, subnet := range config.AllowedSubnets {
		allowRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j ACCEPT", subnet),
			Priority: 10,
			Type:     "allow",
		}
		ks.rules = append(ks.rules, allowRule)
	}

	// Block specified subnets
	for _, subnet := range config.BlockedSubnets {
		blockRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -j DROP", subnet),
			Priority: 20,
			Type:     "block",
		}
		ks.rules = append(ks.rules, blockRule)
	}

	// Allow specified ports
	for _, port := range config.AllowedPorts {
		portRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-p tcp --dport %d -j ACCEPT", port),
			Priority: 30,
			Type:     "allow",
		}
		ks.rules = append(ks.rules, portRule)
	}

	// Block specified ports
	for _, port := range config.BlockedPorts {
		portRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-p tcp --dport %d -j DROP", port),
			Priority: 40,
			Type:     "block",
		}
		ks.rules = append(ks.rules, portRule)
	}

	return ks.applyFirewallRules(ctx)
}
