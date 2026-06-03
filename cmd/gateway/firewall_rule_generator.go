package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// FirewallRuleGenerator generates iptables rules from network access grants
type FirewallRuleGenerator struct {
	networkAccessRepo *NetworkAccessRepository
	groupsRepo        *UserGroupsRepository
	peersRepo         *repository.VPNPeersRepository
	accessControlRepo *AccessControlRepository // New unified access control repository
}

// NewFirewallRuleGenerator creates a new firewall rule generator
func NewFirewallRuleGenerator(networkAccessRepo *NetworkAccessRepository, groupsRepo *UserGroupsRepository, peersRepo *repository.VPNPeersRepository, accessControlRepo *AccessControlRepository) *FirewallRuleGenerator {
	return &FirewallRuleGenerator{
		networkAccessRepo: networkAccessRepo,
		groupsRepo:        groupsRepo,
		peersRepo:         peersRepo,
		accessControlRepo: accessControlRepo,
	}
}

// FirewallRule represents a generated iptables rule
type FirewallRule struct {
	Chain           string
	SourceIP        string
	DestinationCIDR string
	Protocol        string
	DestinationPort int
	Action          string
	Comment         string
	RuleContent     string
	Priority        int
}

// GenerateRulesForUser generates all firewall rules for a specific user
func (g *FirewallRuleGenerator) GenerateRulesForUser(ctx context.Context, userID string, interfaceID int) ([]FirewallRule, error) {
	// Get user VPN IP
	vpnIP, err := g.peersRepo.GetUserVPNIP(ctx, userID, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user VPN IP: %w", err)
	}

	// Get combined network access (direct + group-based)
	accessList, err := g.groupsRepo.GetUserCombinedNetworkAccess(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get combined network access: %w", err)
	}

	if len(accessList) == 0 {
		// No access grants, return default deny rule
		return []FirewallRule{
			g.GenerateDefaultDenyRule(vpnIP, userID),
		}, nil
	}

	var rules []FirewallRule

	// Generate rules for each network access grant
	for i, access := range accessList {
		priority := 100 + i

		switch access.AccessType {
		case "full":
			rule := g.GenerateFullAccessRule(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, rule)

		case "ssh_only":
			sshRules := g.GenerateSSHOnlyRules(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, sshRules...)

		case "web_only":
			webRules := g.GenerateWebOnlyRules(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, webRules...)

		case "rdp_only":
			rdpRules := g.GenerateRDPOnlyRules(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, rdpRules...)

		case "custom":
			if len(access.AllowedProtocols) > 0 || len(access.AllowedPorts) > 0 {
				customRules := g.GenerateCustomRules(vpnIP, access.NetworkCIDR, access.AllowedProtocols, access.AllowedPorts, userID, access.NetworkName, priority)
				rules = append(rules, customRules...)
			}
		}
	}

	// Add default deny rule at the end (lowest priority)
	rules = append(rules, g.GenerateDefaultDenyRule(vpnIP, userID))

	// Optimize rules (remove duplicates, order by priority)
	rules = g.OptimizeRules(rules)

	return rules, nil
}

// GenerateFullAccessRule generates a rule for full network access
func (g *FirewallRuleGenerator) GenerateFullAccessRule(sourceIP, destCIDR, userName, networkName string, priority int) FirewallRule {
	comment := fmt.Sprintf("user:%s network:%s type:full", userName, networkName)
	ruleContent := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, comment)

	return FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "all",
		DestinationPort: 0,
		Action:          "ACCEPT",
		Comment:         comment,
		RuleContent:     ruleContent,
		Priority:        priority,
	}
}

// GenerateSSHOnlyRules generates rules for SSH-only access
func (g *FirewallRuleGenerator) GenerateSSHOnlyRules(sourceIP, destCIDR, userName, networkName string, priority int) []FirewallRule {
	var rules []FirewallRule

	// Allow SSH (TCP port 22)
	sshComment := fmt.Sprintf("user:%s network:%s type:ssh_only allow:22", userName, networkName)
	sshRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -p tcp --dport 22 -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, sshComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "tcp",
		DestinationPort: 22,
		Action:          "ACCEPT",
		Comment:         sshComment,
		RuleContent:     sshRule,
		Priority:        priority,
	})

	// Deny all other traffic to this network
	denyComment := fmt.Sprintf("user:%s network:%s type:ssh_only deny:rest", userName, networkName)
	denyRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -j DROP -m comment --comment \"%s\"", sourceIP, destCIDR, denyComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "all",
		DestinationPort: 0,
		Action:          "DROP",
		Comment:         denyComment,
		RuleContent:     denyRule,
		Priority:        priority + 1,
	})

	return rules
}

// GenerateWebOnlyRules generates rules for web-only access (HTTP/HTTPS)
func (g *FirewallRuleGenerator) GenerateWebOnlyRules(sourceIP, destCIDR, userName, networkName string, priority int) []FirewallRule {
	var rules []FirewallRule

	// Allow HTTP (TCP port 80)
	httpComment := fmt.Sprintf("user:%s network:%s type:web_only allow:80", userName, networkName)
	httpRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -p tcp --dport 80 -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, httpComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "tcp",
		DestinationPort: 80,
		Action:          "ACCEPT",
		Comment:         httpComment,
		RuleContent:     httpRule,
		Priority:        priority,
	})

	// Allow HTTPS (TCP port 443)
	httpsComment := fmt.Sprintf("user:%s network:%s type:web_only allow:443", userName, networkName)
	httpsRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -p tcp --dport 443 -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, httpsComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "tcp",
		DestinationPort: 443,
		Action:          "ACCEPT",
		Comment:         httpsComment,
		RuleContent:     httpsRule,
		Priority:        priority,
	})

	// Deny all other traffic to this network
	denyComment := fmt.Sprintf("user:%s network:%s type:web_only deny:rest", userName, networkName)
	denyRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -j DROP -m comment --comment \"%s\"", sourceIP, destCIDR, denyComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "all",
		DestinationPort: 0,
		Action:          "DROP",
		Comment:         denyComment,
		RuleContent:     denyRule,
		Priority:        priority + 1,
	})

	return rules
}

// GenerateRDPOnlyRules generates rules for RDP-only access
func (g *FirewallRuleGenerator) GenerateRDPOnlyRules(sourceIP, destCIDR, userName, networkName string, priority int) []FirewallRule {
	var rules []FirewallRule

	// Allow RDP (TCP port 3389)
	rdpComment := fmt.Sprintf("user:%s network:%s type:rdp_only allow:3389", userName, networkName)
	rdpRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -p tcp --dport 3389 -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, rdpComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "tcp",
		DestinationPort: 3389,
		Action:          "ACCEPT",
		Comment:         rdpComment,
		RuleContent:     rdpRule,
		Priority:        priority,
	})

	// Deny all other traffic to this network
	denyComment := fmt.Sprintf("user:%s network:%s type:rdp_only deny:rest", userName, networkName)
	denyRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -j DROP -m comment --comment \"%s\"", sourceIP, destCIDR, denyComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "all",
		DestinationPort: 0,
		Action:          "DROP",
		Comment:         denyComment,
		RuleContent:     denyRule,
		Priority:        priority + 1,
	})

	return rules
}

// GenerateCustomRules generates rules for custom protocol/port access
func (g *FirewallRuleGenerator) GenerateCustomRules(sourceIP, destCIDR string, protocols []string, ports []int, userName, networkName string, priority int) []FirewallRule {
	var rules []FirewallRule

	// If no protocols specified, default to tcp
	if len(protocols) == 0 {
		protocols = []string{"tcp"}
	}

	// Generate rules for each protocol and port combination
	for _, protocol := range protocols {
		if len(ports) > 0 {
			for _, port := range ports {
				comment := fmt.Sprintf("user:%s network:%s type:custom proto:%s port:%d", userName, networkName, protocol, port)
				ruleContent := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -p %s --dport %d -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, protocol, port, comment)

				rules = append(rules, FirewallRule{
					Chain:           "FORWARD",
					SourceIP:        sourceIP,
					DestinationCIDR: destCIDR,
					Protocol:        protocol,
					DestinationPort: port,
					Action:          "ACCEPT",
					Comment:         comment,
					RuleContent:     ruleContent,
					Priority:        priority,
				})
			}
		} else {
			// Protocol without specific port (allow all ports for this protocol)
			comment := fmt.Sprintf("user:%s network:%s type:custom proto:%s", userName, networkName, protocol)
			ruleContent := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -p %s -j ACCEPT -m comment --comment \"%s\"", sourceIP, destCIDR, protocol, comment)

			rules = append(rules, FirewallRule{
				Chain:           "FORWARD",
				SourceIP:        sourceIP,
				DestinationCIDR: destCIDR,
				Protocol:        protocol,
				DestinationPort: 0,
				Action:          "ACCEPT",
				Comment:         comment,
				RuleContent:     ruleContent,
				Priority:        priority,
			})
		}
	}

	// Deny all other traffic to this network
	denyComment := fmt.Sprintf("user:%s network:%s type:custom deny:rest", userName, networkName)
	denyRule := fmt.Sprintf("iptables -A FORWARD -s %s -d %s -j DROP -m comment --comment \"%s\"", sourceIP, destCIDR, denyComment)

	rules = append(rules, FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: destCIDR,
		Protocol:        "all",
		DestinationPort: 0,
		Action:          "DROP",
		Comment:         denyComment,
		RuleContent:     denyRule,
		Priority:        priority + 1,
	})

	return rules
}

// GenerateDefaultDenyRule generates the default deny rule for a user
func (g *FirewallRuleGenerator) GenerateDefaultDenyRule(sourceIP, userName string) FirewallRule {
	comment := fmt.Sprintf("user:%s default:deny", userName)
	ruleContent := fmt.Sprintf("iptables -A FORWARD -s %s -j DROP -m comment --comment \"%s\"", sourceIP, comment)

	return FirewallRule{
		Chain:           "FORWARD",
		SourceIP:        sourceIP,
		DestinationCIDR: "0.0.0.0/0",
		Protocol:        "all",
		DestinationPort: 0,
		Action:          "DROP",
		Comment:         comment,
		RuleContent:     ruleContent,
		Priority:        9999, // Lowest priority (applied last)
	}
}

// OptimizeRules removes duplicate rules and orders by priority
func (g *FirewallRuleGenerator) OptimizeRules(rules []FirewallRule) []FirewallRule {
	// Use map to track unique rules
	uniqueRules := make(map[string]FirewallRule)

	for _, rule := range rules {
		// Create unique key based on rule content
		key := fmt.Sprintf("%s|%s|%s|%s|%d|%s",
			rule.Chain,
			rule.SourceIP,
			rule.DestinationCIDR,
			rule.Protocol,
			rule.DestinationPort,
			rule.Action,
		)

		// Keep rule with higher priority (lower priority number)
		if existing, exists := uniqueRules[key]; exists {
			if rule.Priority < existing.Priority {
				uniqueRules[key] = rule
			}
		} else {
			uniqueRules[key] = rule
		}
	}

	// Convert map back to slice
	optimized := make([]FirewallRule, 0, len(uniqueRules))
	for _, rule := range uniqueRules {
		optimized = append(optimized, rule)
	}

	// Sort by priority (lower number = higher priority)
	for i := 0; i < len(optimized)-1; i++ {
		for j := i + 1; j < len(optimized); j++ {
			if optimized[i].Priority > optimized[j].Priority {
				optimized[i], optimized[j] = optimized[j], optimized[i]
			}
		}
	}

	return optimized
}

// GenerateIPTablesRestoreFormat generates iptables-restore format for atomic rule application
func (g *FirewallRuleGenerator) GenerateIPTablesRestoreFormat(userID string, rules []FirewallRule) string {
	var sb strings.Builder

	sb.WriteString("*filter\n")

	// Create user-specific chain
	chainName := fmt.Sprintf("PRIVYCS_USER_%s", sanitizeChainName(userID))
	sb.WriteString(fmt.Sprintf(":%s - [0:0]\n", chainName))

	// Add rules to user chain
	for _, rule := range rules {
		// Convert rule to iptables-restore format
		restoreRule := convertToRestoreFormat(rule, chainName)
		sb.WriteString(restoreRule)
		sb.WriteString("\n")
	}

	// Link user chain to FORWARD chain
	sb.WriteString(fmt.Sprintf("-A FORWARD -j %s\n", chainName))
	sb.WriteString("COMMIT\n")

	return sb.String()
}

// Helper functions

func sanitizeChainName(userID string) string {
	// Replace non-alphanumeric characters with underscores
	sanitized := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			return r
		}
		return '_'
	}, userID)

	// Truncate to 28 characters (iptables chain name limit is 29)
	if len(sanitized) > 28 {
		sanitized = sanitized[:28]
	}

	return sanitized
}

func convertToRestoreFormat(rule FirewallRule, chainName string) string {
	// Convert rule content from iptables command format to iptables-restore format
	// Replace "iptables -A FORWARD" with "-A chainName"
	restoreRule := strings.Replace(rule.RuleContent, "iptables -A FORWARD", fmt.Sprintf("-A %s", chainName), 1)
	return restoreRule
}

// ============================================================================
// ACCESS CONTROL MATRIX-BASED RULE GENERATION
// ============================================================================

// GenerateRulesFromAccessMatrix generates iptables rules using the new unified access control matrix
// This replaces the old separate user_network_access and group_network_access logic
func (g *FirewallRuleGenerator) GenerateRulesFromAccessMatrix(ctx context.Context, userID string, userVPNIP string) ([]FirewallRule, error) {
	var rules []FirewallRule

	// Get all access grants from the unified matrix
	grants, err := g.accessControlRepo.ListAllAccessGrants(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list access grants: %w", err)
	}

	// Filter grants applicable to this user (direct user grants, user group grants, or all_users grants)
	for _, grant := range grants {
		// Check if grant applies to this user
		appliesToUser := false

		if grant.UserID != nil && *grant.UserID == userID {
			appliesToUser = true
		} else if grant.UserGroupID != nil {
			// Check if user is member of this group
			isMember, err := g.groupsRepo.IsUserInGroup(ctx, userID, *grant.UserGroupID)
			if err == nil && isMember {
				appliesToUser = true
			}
		} else if grant.AppliesToAllUsers {
			appliesToUser = true
		}

		if !appliesToUser {
			continue
		}

		// Resolve the network(s) this grant applies to
		var networkCIDRs []string
		var networkNames []string

		if grant.NetworkID != nil {
			// Single network grant
			networkCIDRs = append(networkCIDRs, grant.NetworkCIDR)
			networkNames = append(networkNames, grant.NetworkName)
		} else if grant.NetworkGroupID != nil {
			// Network group grant - get all networks in group
			networks, err := g.accessControlRepo.GetNetworkGroupMembers(ctx, *grant.NetworkGroupID)
			if err != nil {
				continue
			}
			for _, net := range networks {
				if cidr, ok := net["cidr"].(string); ok {
					networkCIDRs = append(networkCIDRs, cidr)
					if name, ok := net["name"].(string); ok {
						networkNames = append(networkNames, name)
					}
				}
			}
		} else if grant.AppliesToAllNetworks {
			// All networks grant - get all active networks
			networks, err := g.accessControlRepo.ListNetworks(ctx)
			if err != nil {
				continue
			}
			for _, net := range networks {
				if cidr, ok := net["network_cidr"].(string); ok {
					networkCIDRs = append(networkCIDRs, cidr)
					if name, ok := net["network_name"].(string); ok {
						networkNames = append(networkNames, name)
					}
				}
			}
		}

		// Generate rules for each network
		for i, networkCIDR := range networkCIDRs {
			networkName := ""
			if i < len(networkNames) {
				networkName = networkNames[i]
			}

			// Determine action based on access type
			action := "ACCEPT"
			if grant.AccessType == "deny" {
				action = "DROP"
			}

			// Generate rules based on access type
			switch grant.AccessType {
			case "full":
				// Full access - allow all protocols
				rules = append(rules, FirewallRule{
					Chain:           "FORWARD",
					SourceIP:        userVPNIP,
					DestinationCIDR: networkCIDR,
					Protocol:        "all",
					Action:          action,
					Comment:         fmt.Sprintf("Full access to %s", networkName),
					Priority:        grant.Priority,
				})

			case "restricted":
				// Restricted access - apply protocol and port filters
				if len(grant.AllowedProtocols) > 0 {
					for _, protocol := range grant.AllowedProtocols {
						if len(grant.AllowedPorts) > 0 {
							// Generate rule for each allowed port
							for _, port := range grant.AllowedPorts {
								rules = append(rules, FirewallRule{
									Chain:           "FORWARD",
									SourceIP:        userVPNIP,
									DestinationCIDR: networkCIDR,
									Protocol:        protocol,
									DestinationPort: port,
									Action:          "ACCEPT",
									Comment:         fmt.Sprintf("Restricted access to %s port %d/%s", networkName, port, protocol),
									Priority:        grant.Priority,
								})
							}
						} else {
							// Allow protocol without port restriction
							rules = append(rules, FirewallRule{
								Chain:           "FORWARD",
								SourceIP:        userVPNIP,
								DestinationCIDR: networkCIDR,
								Protocol:        protocol,
								Action:          "ACCEPT",
								Comment:         fmt.Sprintf("Restricted access to %s protocol %s", networkName, protocol),
								Priority:        grant.Priority,
							})
						}
					}
				}

				// Generate explicit deny rules for denied ports
				for _, port := range grant.DeniedPorts {
					rules = append(rules, FirewallRule{
						Chain:           "FORWARD",
						SourceIP:        userVPNIP,
						DestinationCIDR: networkCIDR,
						Protocol:        "tcp",
						DestinationPort: port,
						Action:          "DROP",
						Comment:         fmt.Sprintf("Deny port %d to %s", port, networkName),
						Priority:        grant.Priority + 100, // Higher priority for deny
					})
				}

			case "deny":
				// Explicit deny - drop all traffic
				rules = append(rules, FirewallRule{
					Chain:           "FORWARD",
					SourceIP:        userVPNIP,
					DestinationCIDR: networkCIDR,
					Protocol:        "all",
					Action:          "DROP",
					Comment:         fmt.Sprintf("Explicit deny to %s", networkName),
					Priority:        grant.Priority + 100, // Higher priority for deny
				})
			}
		}
	}

	return rules, nil
}

// ConvertRulesToIptablesCommands converts FirewallRule structs to iptables command strings
func (g *FirewallRuleGenerator) ConvertRulesToIptablesCommands(rules []FirewallRule) []string {
	var commands []string

	for _, rule := range rules {
		cmd := fmt.Sprintf("iptables -A %s", rule.Chain)

		// Source IP
		if rule.SourceIP != "" {
			cmd += fmt.Sprintf(" -s %s", rule.SourceIP)
		}

		// Destination CIDR
		if rule.DestinationCIDR != "" {
			cmd += fmt.Sprintf(" -d %s", rule.DestinationCIDR)
		}

		// Protocol
		if rule.Protocol != "" && rule.Protocol != "all" {
			cmd += fmt.Sprintf(" -p %s", rule.Protocol)
		}

		// Destination port
		if rule.DestinationPort > 0 {
			cmd += fmt.Sprintf(" --dport %d", rule.DestinationPort)
		}

		// Comment
		if rule.Comment != "" {
			cmd += fmt.Sprintf(" -m comment --comment \"%s\"", rule.Comment)
		}

		// Action
		cmd += fmt.Sprintf(" -j %s", rule.Action)

		commands = append(commands, cmd)
	}

	return commands
}
