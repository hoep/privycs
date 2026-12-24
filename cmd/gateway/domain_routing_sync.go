package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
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
	RulesKey                  string   `json:"rules_key"` // see repository.DomainRulesKey
	DnsInterceptEnabled       bool     `json:"dns_intercept_enabled"`
	AutoResolveEnabled        bool     `json:"auto_resolve_enabled"`
	ConntrackDiscoveryEnabled bool     `json:"conntrack_discovery_enabled"`
}

// domainRoutingState is what a site last said about a rule.
type domainRoutingState struct {
	Success bool      `json:"success"`
	Error   string    `json:"error,omitempty"`
	At      time.Time `json:"at"`
}

// domainRoutingStates holds the state per site and rule. It is kept in memory:
// every site reports again when it connects.
type domainRoutingStates struct {
	mu      sync.Mutex
	sites   map[string]map[int]domainRoutingState
	pushing map[string]*sync.Mutex
}

// pushLock returns the lock that lets one sync of a site at a time through.
func (s *domainRoutingStates) pushLock(agentID string) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pushing == nil {
		s.pushing = map[string]*sync.Mutex{}
	}
	if s.pushing[agentID] == nil {
		s.pushing[agentID] = &sync.Mutex{}
	}
	return s.pushing[agentID]
}

func (s *domainRoutingStates) set(agentID string, states map[int]domainRoutingState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sites == nil {
		s.sites = map[string]map[int]domainRoutingState{}
	}
	s.sites[agentID] = states
}

// get returns nil as long as the site has not answered.
func (s *domainRoutingStates) get(agentID string, groupID int) *domainRoutingState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state, ok := s.sites[agentID][groupID]; ok {
		return &state
	}
	return nil
}

// handleDomainRoutingAck keeps what the site made of its rules. A site also
// sends it on its own when that changes, such as when an exit goes down.
func (g *Gateway) handleDomainRoutingAck(agent *AgentConnection, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	message, _ := msg.Data["error"].(string)
	states := map[int]domainRoutingState{}
	results, _ := msg.Data["results"].([]interface{})
	for _, raw := range results {
		result, _ := raw.(map[string]interface{})
		groupID, ok := result["group_id"].(float64)
		if !ok {
			continue
		}
		state := domainRoutingState{At: time.Now()}
		state.Success, _ = result["success"].(bool)
		state.Error, _ = result["error"].(string)
		states[int(groupID)] = state
	}
	g.domainRouting.set(agent.ID, states)
	if success {
		logger.Debug("Domain routing sync acknowledged by agent %s", agent.ID)
	} else {
		logger.Warning("Domain routing on agent %s: %s", agent.ID, message)
	}
}

// domainRoutingGroupView is a rule with what its site made of it.
type domainRoutingGroupView struct {
	repository.DomainRoutingGroup
	// ApplyState is null until the site has answered, and for a rule that is off.
	ApplyState *domainRoutingState `json:"apply_state"`
}

func (g *Gateway) domainRoutingGroupViews(groups []repository.DomainRoutingGroup) []domainRoutingGroupView {
	views := make([]domainRoutingGroupView, 0, len(groups))
	for _, group := range groups {
		view := domainRoutingGroupView{DomainRoutingGroup: group}
		if group.Enabled {
			view.ApplyState = g.domainRouting.get(group.AgentID, group.ID)
		}
		views = append(views, view)
	}
	return views
}

// pushDomainRouting sends the rules to a site in the background. It returns
// false if the site is offline; it gets them when it connects.
func (g *Gateway) pushDomainRouting(agentID string) bool {
	g.agentsMutex.RLock()
	_, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if connected {
		go func() { _ = g.syncDomainRoutingToAgent(agentID) }()
	}
	return connected
}

// syncDomainRoutingToAgent pushes the full domain routing config to the agent
func (g *Gateway) syncDomainRoutingToAgent(agentID string) error {
	// The rules are read and numbered one sync after the other, so the site can
	// tell which of two messages is the newer one.
	lock := g.domainRouting.pushLock(agentID)
	lock.Lock()
	defer lock.Unlock()
	revision := time.Now().UnixMicro()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	groups, err := repo.GetEnabledGroupsForAgent(ctx, agentID)
	if err != nil {
		logger.Error("Failed to get domain routing groups for sync: %v", err)
		return fmt.Errorf("the rules could not be read")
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
		if err := repository.NewDomainRoutingSyncSQL(g.dbManager.GetDB()).
			GetLearnedIPsRow(ctx, group.ID).Scan(&learnedJSON); err != nil {
			logger.Error("Failed to get the learned addresses of domain routing group %d: %v", group.ID, err)
			return fmt.Errorf("the learned addresses could not be read")
		}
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
			RulesKey:                  repository.DomainRulesKey(group.Rules),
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
		return errors.New(siteOfflineMessage)
	}

	msg := GatewayMessage{
		Type:      "domain_routing_sync",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"groups":   syncGroups,
			"revision": revision,
		},
	}

	g.domainRouting.set(agentID, nil) // until the site answers
	if err := agent.SendMessage(msg); err != nil {
		logger.Error("Failed to send domain routing sync to agent %s: %v", agentID, err)
		return err
	}

	logger.Info("Sent domain routing sync to agent %s (%d groups, %d total domains)",
		agentID, len(syncGroups), countTotalDomains(syncGroups))
	return nil
}

// countTotalDomains counts all domains across sync groups
func countTotalDomains(groups []DomainRoutingSyncGroup) int {
	total := 0
	for _, g := range groups {
		total += len(g.Domains)
	}
	return total
}
