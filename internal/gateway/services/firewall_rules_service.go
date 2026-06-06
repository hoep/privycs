package services

import (
	"fmt"
	"strings"
)

// Firewall (iptables) rule construction, extracted from cmd/gateway's
// firewall_rule_generator.go. Pure functions: they build FirewallRule values
// from primitive grant parameters and render iptables-restore / command forms.
// The DB-backed grant lookups (GenerateRulesForUser / GenerateRulesFromAccessMatrix)
// stay in cmd/gateway and call into these.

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

// GenerateFullAccessRule generates a rule for full network access
func GenerateFullAccessRule(sourceIP, destCIDR, userName, networkName string, priority int) FirewallRule {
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
func GenerateSSHOnlyRules(sourceIP, destCIDR, userName, networkName string, priority int) []FirewallRule {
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
func GenerateWebOnlyRules(sourceIP, destCIDR, userName, networkName string, priority int) []FirewallRule {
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
func GenerateRDPOnlyRules(sourceIP, destCIDR, userName, networkName string, priority int) []FirewallRule {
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
func GenerateCustomRules(sourceIP, destCIDR string, protocols []string, ports []int, userName, networkName string, priority int) []FirewallRule {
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
func GenerateDefaultDenyRule(sourceIP, userName string) FirewallRule {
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
func OptimizeRules(rules []FirewallRule) []FirewallRule {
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
func GenerateIPTablesRestoreFormat(userID string, rules []FirewallRule) string {
	var sb strings.Builder

	sb.WriteString("*filter\n")

	// Create user-specific chain
	chainName := fmt.Sprintf("PRIVYCS_USER_%s", SanitizeChainName(userID))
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

// sanitizeChainName moved to internal/gateway/SanitizeChainName

func convertToRestoreFormat(rule FirewallRule, chainName string) string {
	// Convert rule content from iptables command format to iptables-restore format
	// Replace "iptables -A FORWARD" with "-A chainName"
	restoreRule := strings.Replace(rule.RuleContent, "iptables -A FORWARD", fmt.Sprintf("-A %s", chainName), 1)
	return restoreRule
}

// ConvertRulesToIptablesCommands converts FirewallRule structs to iptables command strings
func ConvertRulesToIptablesCommands(rules []FirewallRule) []string {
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
