package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DOMAIN ROUTING SYNC (WebSocket Push to Agent)
// ============================================================================
//
// Pushes domain routing configuration to the agent via WebSocket whenever
// groups are created, updated, deleted, or toggled.
//
// The agent receives the full list of enabled groups with their domains and
// applies dnsmasq/ipset/iptables/ip-rule configuration accordingly.
// Groups not in the sync message are cleaned up on the agent side.
//
// Message type: "domain_routing_sync"
// Agent response: "domain_routing_ack"

// DomainRoutingSyncGroup represents a group in the sync payload
type DomainRoutingSyncGroup struct {
	ID                        int      `json:"id"`
	GroupName                 string   `json:"group_name"`
	ExitProtocol              string   `json:"exit_protocol"`
	ExitID                    int      `json:"exit_id"`
	Enabled                   bool     `json:"enabled"`
	Domains                   []string `json:"domains"`
	CIDRs                     []string `json:"cidrs,omitempty"`       // Static CIDR ranges (ASN/CDN) for ipset hash:net
	LearnedIPs                []string `json:"learned_ips,omitempty"` // Previously resolved IPs for instant ip rules
	Fwmark                    string   `json:"fwmark"`
	Table                     int      `json:"table"`
	DnsInterceptEnabled       bool     `json:"dns_intercept_enabled"`
	AutoResolveEnabled        bool     `json:"auto_resolve_enabled"`
	ConntrackDiscoveryEnabled bool     `json:"conntrack_discovery_enabled"`
}

// syncDomainRoutingToAgent pushes the full domain routing config to the agent
func (g *Gateway) syncDomainRoutingToAgent(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	groups, err := repo.GetEnabledGroupsForAgent(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get domain routing groups for sync: %v", err)
		return
	}

	// Build sync payload - separate domain patterns from CIDR ranges
	syncGroups := make([]DomainRoutingSyncGroup, 0, len(groups))
	for _, group := range groups {
		domains := make([]string, 0, len(group.Rules))
		cidrs := make([]string, 0)
		for _, rule := range group.Rules {
			if !rule.Enabled {
				continue
			}
			if rule.RuleType == "ip_range" {
				cidrs = append(cidrs, rule.DomainPattern)
			} else {
				domains = append(domains, rule.DomainPattern)
			}
		}

		// Skip groups with no domains AND no CIDRs
		if len(domains) == 0 && len(cidrs) == 0 {
			continue
		}

		// Load learned IPs from DB for instant ip rule creation on agent
		var learnedIPs []string
		var learnedJSON sql.NullString
		_ = repository.NewDomainRoutingSyncSQL(g.dbManager.GetDB()).
			GetLearnedIPsRow(ctx, group.ID).Scan(&learnedJSON)
		if learnedJSON.Valid && learnedJSON.String != "" && learnedJSON.String != "[]" {
			_ = json.Unmarshal([]byte(learnedJSON.String), &learnedIPs)
		}

		// fwmark = 0x1000 + group_id, table = 500 + group_id
		syncGroups = append(syncGroups, DomainRoutingSyncGroup{
			ID:                        group.ID,
			GroupName:                 group.GroupName,
			ExitProtocol:              group.ExitProtocol,
			ExitID:                    group.ExitID,
			Enabled:                   group.Enabled,
			Domains:                   domains,
			CIDRs:                     cidrs,
			LearnedIPs:                learnedIPs,
			Fwmark:                    fmt.Sprintf("0x%x", 0x1000+group.ID),
			Table:                     500 + group.ID,
			DnsInterceptEnabled:       group.DnsInterceptEnabled,
			AutoResolveEnabled:        group.AutoResolveEnabled,
			ConntrackDiscoveryEnabled: group.ConntrackDiscoveryEnabled,
		})
	}

	// Find connected agent
	g.agentsMutex.RLock()
	agent, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !connected {
		logger.Warning("Agent %s not connected, domain routing sync deferred", agentID)
		return
	}

	msg := GatewayMessage{
		Type:      "domain_routing_sync",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"groups": syncGroups,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		logger.Error("Failed to send domain routing sync to agent %s: %v", agentID, err)
		return
	}

	logger.Info("Sent domain routing sync to agent %s (%d groups, %d total domains)",
		agentID, len(syncGroups), countTotalDomains(syncGroups))
}

// countTotalDomains counts all domains across sync groups
func countTotalDomains(groups []DomainRoutingSyncGroup) int {
	total := 0
	for _, g := range groups {
		total += len(g.Domains)
	}
	return total
}
