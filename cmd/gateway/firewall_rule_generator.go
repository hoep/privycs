package main

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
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

// services.FirewallRule moved to internal/gateway/services.services.FirewallRule

// GenerateRulesForUser generates all firewall rules for a specific user
func (g *FirewallRuleGenerator) GenerateRulesForUser(ctx context.Context, userID string, interfaceID int) ([]services.FirewallRule, error) {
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
		return []services.FirewallRule{
			services.GenerateDefaultDenyRule(vpnIP, userID),
		}, nil
	}

	var rules []services.FirewallRule

	// Generate rules for each network access grant
	for i, access := range accessList {
		priority := 100 + i

		switch access.AccessType {
		case "full":
			rule := services.GenerateFullAccessRule(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, rule)

		case "ssh_only":
			sshRules := services.GenerateSSHOnlyRules(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, sshRules...)

		case "web_only":
			webRules := services.GenerateWebOnlyRules(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, webRules...)

		case "rdp_only":
			rdpRules := services.GenerateRDPOnlyRules(vpnIP, access.NetworkCIDR, userID, access.NetworkName, priority)
			rules = append(rules, rdpRules...)

		case "custom":
			if len(access.AllowedProtocols) > 0 || len(access.AllowedPorts) > 0 {
				customRules := services.GenerateCustomRules(vpnIP, access.NetworkCIDR, access.AllowedProtocols, access.AllowedPorts, userID, access.NetworkName, priority)
				rules = append(rules, customRules...)
			}
		}
	}

	// Add default deny rule at the end (lowest priority)
	rules = append(rules, services.GenerateDefaultDenyRule(vpnIP, userID))

	// Optimize rules (remove duplicates, order by priority)
	rules = services.OptimizeRules(rules)

	return rules, nil
}

// services.FirewallRule builders + convertToRestoreFormat moved to internal/gateway/services (firewall_rules_service.go)

// ============================================================================
// ACCESS CONTROL MATRIX-BASED RULE GENERATION
// ============================================================================

// GenerateRulesFromAccessMatrix generates iptables rules using the new unified access control matrix
// This replaces the old separate user_network_access and group_network_access logic
func (g *FirewallRuleGenerator) GenerateRulesFromAccessMatrix(ctx context.Context, userID string, userVPNIP string) ([]services.FirewallRule, error) {
	var rules []services.FirewallRule

	// Get all access grants from the unified matrix
	grants, err := g.accessControlRepo.ListAllAccessGrants(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list access grants: %w", err)
	}

	// Filter grants applicable to this user (direct user grants, user group grants, or all_users grants)
	for _, grant := range grants {
		// Check if grant applies to this user
		appliesToUser := false

		switch {
		case grant.UserID != nil && *grant.UserID == userID:
			appliesToUser = true
		case grant.UserGroupID != nil:
			// Check if user is member of this group
			isMember, err := g.groupsRepo.IsUserInGroup(ctx, userID, *grant.UserGroupID)
			if err == nil && isMember {
				appliesToUser = true
			}
		case grant.AppliesToAllUsers:
			appliesToUser = true
		}

		if !appliesToUser {
			continue
		}

		// Resolve the network(s) this grant applies to
		var networkCIDRs []string
		var networkNames []string

		switch {
		case grant.NetworkID != nil:
			// Single network grant
			networkCIDRs = append(networkCIDRs, grant.NetworkCIDR)
			networkNames = append(networkNames, grant.NetworkName)
		case grant.NetworkGroupID != nil:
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
		case grant.AppliesToAllNetworks:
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
				rules = append(rules, services.FirewallRule{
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
								rules = append(rules, services.FirewallRule{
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
							rules = append(rules, services.FirewallRule{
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
					rules = append(rules, services.FirewallRule{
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
				rules = append(rules, services.FirewallRule{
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

// ConvertRulesToIptablesCommands moved to internal/gateway/services (firewall_rules_service.go)
