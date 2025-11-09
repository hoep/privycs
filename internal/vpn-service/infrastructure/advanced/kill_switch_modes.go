package advanced

import (
	"context"
	"fmt"
	"log"
)

// Enable enables the kill switch with the specified configuration
// NEW IMPLEMENTATION: Writes rules to .conf file as PostUp/PreDown (the CORRECT way!)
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

	// Store configuration
	ks.vpnInterface = config.VPNInterface
	ks.mode = config.Mode
	ks.allowedSubnets = config.AllowedSubnets
	ks.blockedSubnets = config.BlockedSubnets
	ks.allowedPorts = config.AllowedPorts
	ks.blockedPorts = config.BlockedPorts
	ks.dnsServers = config.DNSServers
	ks.leakProtection = config.LeakProtection

	// NEW: Write kill switch rules to .conf file and reload interface
	log.Printf("[KillSwitch] Writing rules to %s.conf and reloading interface", config.VPNInterface)
	if err := ks.writeKillSwitchToConfig(ctx, config); err != nil {
		return fmt.Errorf("failed to write kill switch to config: %w", err)
	}

	ks.enabled = true
	log.Printf("[KillSwitch] Enabled %s mode for interface %s", config.Mode, config.VPNInterface)
	return nil
}

// applyStrictMode applies strict kill switch rules (blocks all traffic except through VPN)
func (ks *KillSwitch) applyStrictMode(ctx context.Context, config *KillSwitchConfig) error {
	// CRITICAL: Allow established connections FIRST (before drop rules)
	// This prevents locking out SSH and existing connections
	establishedRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT", Priority: 1, Type: "allow"},
		{Table: "filter", Chain: "INPUT", Rule: "-m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT", Priority: 1, Type: "allow"},
		{Table: "filter", Chain: "FORWARD", Rule: "-m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT", Priority: 1, Type: "allow"},
	}
	ks.rules = append(ks.rules, establishedRules...)

	// CRITICAL: Allow Gateway WebSocket connection (Agent → Gateway communication)
	// Without this, Agent cannot connect to Gateway when Kill Switch is enabled
	gatewayRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-p tcp --dport 8090 -j ACCEPT", Priority: 2, Type: "allow"},
		{Table: "filter", Chain: "INPUT", Rule: "-p tcp --sport 8090 -j ACCEPT", Priority: 2, Type: "allow"},
	}
	ks.rules = append(ks.rules, gatewayRules...)

	// Allow loopback
	if config.AllowLoopback {
		loopbackRules := []FirewallRule{
			{Table: "filter", Chain: "OUTPUT", Rule: "-o lo -j ACCEPT", Priority: 3, Type: "allow"},
			{Table: "filter", Chain: "INPUT", Rule: "-i lo -j ACCEPT", Priority: 3, Type: "allow"},
		}
		ks.rules = append(ks.rules, loopbackRules...)
	}

	// Drop all NEW traffic by default (established already allowed above)
	defaultDropRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-j DROP", Priority: 1000, Type: "block"},
		{Table: "filter", Chain: "INPUT", Rule: "-j DROP", Priority: 1000, Type: "block"},
		{Table: "filter", Chain: "FORWARD", Rule: "-j DROP", Priority: 1000, Type: "block"},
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
