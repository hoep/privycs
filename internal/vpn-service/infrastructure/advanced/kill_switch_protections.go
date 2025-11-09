package advanced

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// blockIPv6 blocks all IPv6 traffic
func (ks *KillSwitch) blockIPv6(ctx context.Context) error {
	ipv6Rules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-j DROP", Priority: 100, Type: "block"},
		{Table: "filter", Chain: "INPUT", Rule: "-j DROP", Priority: 100, Type: "block"},
		{Table: "filter", Chain: "FORWARD", Rule: "-j DROP", Priority: 100, Type: "block"},
	}

	// Use ip6tables with sudo for IPv6 (drops all IPv6 traffic)
	for _, rule := range ipv6Rules {
		args := append([]string{"-t", rule.Table, "-A", rule.Chain}, strings.Split(rule.Rule, " ")...)
		sudoArgs := append([]string{"ip6tables"}, args...)
		cmd := exec.CommandContext(ctx, "sudo", sudoArgs...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to block IPv6: %w", err)
		}
	}

	ks.rules = append(ks.rules, ipv6Rules...)
	return nil
}

// protectDNS prevents DNS leaks
func (ks *KillSwitch) protectDNS(ctx context.Context, config *KillSwitchConfig) error {
	// Block all DNS except through VPN
	dnsRules := []FirewallRule{
		{Table: "filter", Chain: "OUTPUT", Rule: "-p udp --dport 53 -j DROP", Priority: 200, Type: "block"},
		{Table: "filter", Chain: "OUTPUT", Rule: "-p tcp --dport 53 -j DROP", Priority: 200, Type: "block"},
	}

	// Allow specified DNS servers
	for _, dns := range config.DNSServers {
		allowDNS := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-d %s -p udp --dport 53 -j ACCEPT", dns),
			Priority: 190,
			Type:     "allow",
		}
		ks.rules = append(ks.rules, allowDNS)
	}

	// Allow DNS through VPN interface
	vpnDNS := FirewallRule{
		Table:    "filter",
		Chain:    "OUTPUT",
		Rule:     fmt.Sprintf("-o %s -p udp --dport 53 -j ACCEPT", config.VPNInterface),
		Priority: 180,
		Type:     "allow",
	}
	ks.rules = append(ks.rules, vpnDNS)

	ks.rules = append(ks.rules, dnsRules...)
	return ks.applyFirewallRules(ctx)
}

// protectWebRTC prevents WebRTC leaks
func (ks *KillSwitch) protectWebRTC(ctx context.Context) error {
	// Block STUN/TURN protocols commonly used by WebRTC
	webrtcPorts := []int{3478, 3479, 5349, 5350} // Common STUN/TURN ports

	for _, port := range webrtcPorts {
		blockRule := FirewallRule{
			Table:    "filter",
			Chain:    "OUTPUT",
			Rule:     fmt.Sprintf("-p udp --dport %d -j DROP", port),
			Priority: 300,
			Type:     "block",
		}
		ks.rules = append(ks.rules, blockRule)
	}

	return ks.applyFirewallRules(ctx)
}
