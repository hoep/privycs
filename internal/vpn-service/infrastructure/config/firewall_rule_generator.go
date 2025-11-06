package config

import (
	"fmt"
	"net"
	"strings"
)

// FirewallRuleGenerator generates iptables rules for access control enforcement
// This provides Defense-in-Depth security by creating explicit DENY rules
// that work independently of WireGuard AllowedIPs calculations
type FirewallRuleGenerator struct {
	ipv4Enabled bool
	ipv6Enabled bool
}

// NewFirewallRuleGenerator creates a new firewall rule generator
func NewFirewallRuleGenerator() *FirewallRuleGenerator {
	return &FirewallRuleGenerator{
		ipv4Enabled: true,
		ipv6Enabled: true,
	}
}

// Network represents a network with CIDR notation
type Network struct {
	ID          string
	NetworkCIDR string
	Name        string
}

// PeerInfo contains peer information needed for firewall rules
type PeerInfo struct {
	ID        string
	VPNIPv4   string
	VPNIPv6   string
	UserID    string
	PublicKey string
}

// AccessRestriction defines protocol and port restrictions for a peer
type AccessRestriction struct {
	NetworkID        string
	AccessType       string   // "ssh_only", "web_only", "rdp_only", "custom", "full"
	AllowedProtocols []string // ["tcp", "udp", "icmp"]
	AllowedPorts     []int    // [22, 80, 443]
	DeniedPorts      []int    // [23, 3389]
}

// GenerateDenyRules creates iptables REJECT rules for denied networks
// These rules are inserted at high priority (position 1) to ensure they
// execute before any ACCEPT rules, providing defense-in-depth security
//
// Parameters:
//   - peer: Peer information including VPN IPs
//   - deniedNetworks: List of networks the peer is explicitly denied access to
//
// Returns:
//   - []string: List of iptables/ip6tables commands to execute
//
// Example output:
//
//	iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT --reject-with icmp-net-prohibited
//	ip6tables -I FORWARD 1 -s fd00::5 -d 2001:db8:100::/48 -j REJECT --reject-with icmp6-adm-prohibited
func (g *FirewallRuleGenerator) GenerateDenyRules(peer *PeerInfo, deniedNetworks []Network) []string {
	var rules []string

	if peer == nil || len(deniedNetworks) == 0 {
		return rules
	}

	for _, network := range deniedNetworks {
		// Parse network to determine IP version
		_, _, err := net.ParseCIDR(network.NetworkCIDR)
		if err != nil {
			// Invalid CIDR, skip
			continue
		}

		isIPv6 := strings.Contains(network.NetworkCIDR, ":")

		if isIPv6 && g.ipv6Enabled && peer.VPNIPv6 != "" {
			// Generate IPv6 REJECT rule
			rule := fmt.Sprintf("ip6tables -I FORWARD 1 -s %s -d %s -j REJECT --reject-with icmp6-adm-prohibited",
				peer.VPNIPv6,
				network.NetworkCIDR,
			)
			rules = append(rules, rule)
		} else if !isIPv6 && g.ipv4Enabled && peer.VPNIPv4 != "" {
			// Generate IPv4 REJECT rule
			rule := fmt.Sprintf("iptables -I FORWARD 1 -s %s -d %s -j REJECT --reject-with icmp-net-prohibited",
				peer.VPNIPv4,
				network.NetworkCIDR,
			)
			rules = append(rules, rule)
		}
	}

	return rules
}

// GenerateProtocolRestrictionRules creates iptables rules for protocol/port restrictions
// This supports granular access control like "SSH only", "Web only", or custom protocol/port combinations
//
// Parameters:
//   - peer: Peer information including VPN IPs
//   - restrictions: List of access restrictions for different networks
//
// Returns:
//   - []string: List of iptables commands to execute
//
// Rule priority order:
//  1. Explicit DENY ports (inserted at high priority)
//  2. Explicit ALLOW protocols/ports (appended)
//  3. Default REJECT for peer (appended last)
//
// Example output for SSH-only access:
//
//	iptables -A FORWARD -s 10.8.0.5 -d 192.168.50.0/24 -p tcp --dport 22 -j ACCEPT
//	iptables -A FORWARD -s 10.8.0.5 -d 192.168.50.0/24 -j REJECT --reject-with icmp-net-prohibited
func (g *FirewallRuleGenerator) GenerateProtocolRestrictionRules(peer *PeerInfo, restrictions []AccessRestriction, networks map[string]Network) []string {
	var rules []string

	if peer == nil || len(restrictions) == 0 {
		return rules
	}

	for _, restriction := range restrictions {
		network, exists := networks[restriction.NetworkID]
		if !exists {
			continue
		}

		// Determine if network is IPv6
		isIPv6 := strings.Contains(network.NetworkCIDR, ":")
		peerIP := peer.VPNIPv4
		if isIPv6 {
			peerIP = peer.VPNIPv6
		}

		if peerIP == "" {
			continue
		}

		iptablesCmd := "iptables"
		if isIPv6 {
			iptablesCmd = "ip6tables"
		}

		switch restriction.AccessType {
		case "ssh_only":
			// Allow SSH (port 22)
			rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -p tcp --dport 22 -j ACCEPT",
				iptablesCmd, peerIP, network.NetworkCIDR)
			rules = append(rules, rule)

			// Reject all other traffic to this network
			rule = fmt.Sprintf("%s -A FORWARD -s %s -d %s -j REJECT --reject-with %s",
				iptablesCmd, peerIP, network.NetworkCIDR, g.getRejectMessage(isIPv6))
			rules = append(rules, rule)

		case "web_only":
			// Allow HTTP (80) and HTTPS (443)
			for _, port := range []int{80, 443} {
				rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -p tcp --dport %d -j ACCEPT",
					iptablesCmd, peerIP, network.NetworkCIDR, port)
				rules = append(rules, rule)
			}

			// Reject all other traffic to this network
			rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -j REJECT --reject-with %s",
				iptablesCmd, peerIP, network.NetworkCIDR, g.getRejectMessage(isIPv6))
			rules = append(rules, rule)

		case "rdp_only":
			// Allow RDP (port 3389)
			rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -p tcp --dport 3389 -j ACCEPT",
				iptablesCmd, peerIP, network.NetworkCIDR)
			rules = append(rules, rule)

			// Reject all other traffic to this network
			rule = fmt.Sprintf("%s -A FORWARD -s %s -d %s -j REJECT --reject-with %s",
				iptablesCmd, peerIP, network.NetworkCIDR, g.getRejectMessage(isIPv6))
			rules = append(rules, rule)

		case "custom":
			// First, insert explicit DENY rules for denied ports (high priority)
			for _, port := range restriction.DeniedPorts {
				rule := fmt.Sprintf("%s -I FORWARD 1 -s %s -d %s -p tcp --dport %d -j REJECT --reject-with %s",
					iptablesCmd, peerIP, network.NetworkCIDR, port, g.getRejectMessage(isIPv6))
				rules = append(rules, rule)
			}

			// Then, add ALLOW rules for allowed protocols/ports
			if len(restriction.AllowedProtocols) > 0 && len(restriction.AllowedPorts) > 0 {
				// Specific protocol+port combinations
				for _, protocol := range restriction.AllowedProtocols {
					for _, port := range restriction.AllowedPorts {
						rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -p %s --dport %d -j ACCEPT",
							iptablesCmd, peerIP, network.NetworkCIDR, protocol, port)
						rules = append(rules, rule)
					}
				}

				// Default REJECT for this peer to this network (if not explicitly allowed)
				rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -j REJECT --reject-with %s",
					iptablesCmd, peerIP, network.NetworkCIDR, g.getRejectMessage(isIPv6))
				rules = append(rules, rule)
			} else if len(restriction.AllowedProtocols) > 0 {
				// Protocol-level restrictions without specific ports
				for _, protocol := range restriction.AllowedProtocols {
					rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -p %s -j ACCEPT",
						iptablesCmd, peerIP, network.NetworkCIDR, protocol)
					rules = append(rules, rule)
				}

				// Default REJECT for this peer to this network
				rule := fmt.Sprintf("%s -A FORWARD -s %s -d %s -j REJECT --reject-with %s",
					iptablesCmd, peerIP, network.NetworkCIDR, g.getRejectMessage(isIPv6))
				rules = append(rules, rule)
			}

		case "full":
			// No restrictions, full access
			// No rules needed - general ACCEPT rules will handle this
		}
	}

	return rules
}

// GenerateTimeBasedRules creates rules for time-based access control
// This is a placeholder for future implementation when time-based grants are supported
func (g *FirewallRuleGenerator) GenerateTimeBasedRules(peer *PeerInfo, accessGrants []interface{}) []string {
	// TODO: Implement time-based rules when access_control_matrix supports starts_at/expires_at
	return []string{}
}

// IntegrateWithPostUp integrates firewall rules into PostUp commands
// This ensures proper rule ordering: DENY rules first (high priority), then ACCEPT rules, then NAT
//
// Parameters:
//   - basePostUp: Base PostUp commands (IP forwarding, base NAT, etc.)
//   - denyRules: DENY rules that must execute first
//   - protocolRules: Protocol restriction rules
//
// Returns:
//   - []string: Complete PostUp command sequence with proper ordering
//
// Command sequence:
//  1. IP forwarding enablement
//  2. DENY rules (inserted at position 1 for high priority)
//  3. Protocol restriction rules
//  4. General FORWARD rules
//  5. NAT rules (last)
func (g *FirewallRuleGenerator) IntegrateWithPostUp(basePostUp, denyRules, protocolRules []string) []string {
	var integratedCommands []string

	// Separate base commands into categories
	var sysctl []string
	var generalForward []string
	var natRules []string

	for _, cmd := range basePostUp {
		if strings.Contains(cmd, "sysctl") {
			sysctl = append(sysctl, cmd)
		} else if strings.Contains(cmd, "POSTROUTING") || strings.Contains(cmd, "MASQUERADE") || strings.Contains(cmd, "-t nat") {
			natRules = append(natRules, cmd)
		} else if strings.Contains(cmd, "FORWARD") {
			generalForward = append(generalForward, cmd)
		} else {
			// Other commands (e.g., route additions)
			integratedCommands = append(integratedCommands, cmd)
		}
	}

	// Build properly ordered command sequence
	// 1. System configuration (IP forwarding)
	integratedCommands = append(integratedCommands, sysctl...)

	// 2. DENY rules (highest priority - use -I to insert at position 1)
	integratedCommands = append(integratedCommands, denyRules...)

	// 3. Protocol restriction rules (ACCEPT + conditional REJECT)
	integratedCommands = append(integratedCommands, protocolRules...)

	// 4. General FORWARD rules (broader ACCEPT rules)
	integratedCommands = append(integratedCommands, generalForward...)

	// 5. NAT rules (last - happens after filtering)
	integratedCommands = append(integratedCommands, natRules...)

	return integratedCommands
}

// getRejectMessage returns the appropriate REJECT message for iptables
func (g *FirewallRuleGenerator) getRejectMessage(isIPv6 bool) string {
	if isIPv6 {
		return "icmp6-adm-prohibited"
	}
	return "icmp-net-prohibited"
}

// GeneratePostDownCleanup generates PostDown commands to cleanup firewall rules
// This ensures rules are removed when the interface goes down
func (g *FirewallRuleGenerator) GeneratePostDownCleanup(peer *PeerInfo, deniedNetworks []Network, restrictions []AccessRestriction, networks map[string]Network) []string {
	var rules []string

	// Generate cleanup rules for DENY rules
	// Note: PostDown rules use -D (delete) instead of -I (insert)
	for _, network := range deniedNetworks {
		_, _, err := net.ParseCIDR(network.NetworkCIDR)
		if err != nil {
			continue
		}

		isIPv6 := strings.Contains(network.NetworkCIDR, ":")

		if isIPv6 && g.ipv6Enabled && peer.VPNIPv6 != "" {
			rule := fmt.Sprintf("ip6tables -D FORWARD -s %s -d %s -j REJECT --reject-with icmp6-adm-prohibited 2>/dev/null || true",
				peer.VPNIPv6,
				network.NetworkCIDR,
			)
			rules = append(rules, rule)
		} else if !isIPv6 && g.ipv4Enabled && peer.VPNIPv4 != "" {
			rule := fmt.Sprintf("iptables -D FORWARD -s %s -d %s -j REJECT --reject-with icmp-net-prohibited 2>/dev/null || true",
				peer.VPNIPv4,
				network.NetworkCIDR,
			)
			rules = append(rules, rule)
		}
	}

	// Generate cleanup rules for protocol restrictions
	// This mirrors the GenerateProtocolRestrictionRules logic but with -D instead of -A/-I
	for _, restriction := range restrictions {
		network, exists := networks[restriction.NetworkID]
		if !exists {
			continue
		}

		isIPv6 := strings.Contains(network.NetworkCIDR, ":")
		peerIP := peer.VPNIPv4
		if isIPv6 {
			peerIP = peer.VPNIPv6
		}

		if peerIP == "" {
			continue
		}

		iptablesCmd := "iptables"
		if isIPv6 {
			iptablesCmd = "ip6tables"
		}

		// Add error suppression (2>/dev/null || true) to avoid failures if rules don't exist
		switch restriction.AccessType {
		case "ssh_only", "web_only", "rdp_only", "custom":
			// Remove the final REJECT rule
			rule := fmt.Sprintf("%s -D FORWARD -s %s -d %s -j REJECT --reject-with %s 2>/dev/null || true",
				iptablesCmd, peerIP, network.NetworkCIDR, g.getRejectMessage(isIPv6))
			rules = append(rules, rule)

			// Remove specific ACCEPT rules based on type
			if restriction.AccessType == "ssh_only" {
				rule = fmt.Sprintf("%s -D FORWARD -s %s -d %s -p tcp --dport 22 -j ACCEPT 2>/dev/null || true",
					iptablesCmd, peerIP, network.NetworkCIDR)
				rules = append(rules, rule)
			} else if restriction.AccessType == "web_only" {
				for _, port := range []int{80, 443} {
					rule = fmt.Sprintf("%s -D FORWARD -s %s -d %s -p tcp --dport %d -j ACCEPT 2>/dev/null || true",
						iptablesCmd, peerIP, network.NetworkCIDR, port)
					rules = append(rules, rule)
				}
			} else if restriction.AccessType == "rdp_only" {
				rule = fmt.Sprintf("%s -D FORWARD -s %s -d %s -p tcp --dport 3389 -j ACCEPT 2>/dev/null || true",
					iptablesCmd, peerIP, network.NetworkCIDR)
				rules = append(rules, rule)
			} else if restriction.AccessType == "custom" {
				// Remove custom protocol/port rules
				for _, port := range restriction.DeniedPorts {
					rule = fmt.Sprintf("%s -D FORWARD -s %s -d %s -p tcp --dport %d -j REJECT --reject-with %s 2>/dev/null || true",
						iptablesCmd, peerIP, network.NetworkCIDR, port, g.getRejectMessage(isIPv6))
					rules = append(rules, rule)
				}

				if len(restriction.AllowedProtocols) > 0 && len(restriction.AllowedPorts) > 0 {
					for _, protocol := range restriction.AllowedProtocols {
						for _, port := range restriction.AllowedPorts {
							rule = fmt.Sprintf("%s -D FORWARD -s %s -d %s -p %s --dport %d -j ACCEPT 2>/dev/null || true",
								iptablesCmd, peerIP, network.NetworkCIDR, protocol, port)
							rules = append(rules, rule)
						}
					}
				}
			}
		}
	}

	return rules
}

// ValidateFirewallRules performs basic validation on generated firewall rules
// Returns any validation errors found
func (g *FirewallRuleGenerator) ValidateFirewallRules(rules []string) []error {
	var errors []error

	for i, rule := range rules {
		// Check for empty rules
		if strings.TrimSpace(rule) == "" {
			errors = append(errors, fmt.Errorf("rule %d is empty", i))
			continue
		}

		// Check for basic iptables command structure
		if !strings.Contains(rule, "iptables") && !strings.Contains(rule, "ip6tables") && !strings.Contains(rule, "sysctl") {
			errors = append(errors, fmt.Errorf("rule %d does not contain iptables/ip6tables/sysctl: %s", i, rule))
		}

		// Check for dangerous patterns
		if strings.Contains(rule, "DROP") && !strings.Contains(rule, "FORWARD") {
			// Warn if DROP is used outside FORWARD chain
			errors = append(errors, fmt.Errorf("rule %d uses DROP outside FORWARD chain (potential connectivity loss): %s", i, rule))
		}
	}

	return errors
}
