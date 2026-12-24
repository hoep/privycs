package main

import (
	"context"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// IP RULES WEBSOCKET SYNC (v0.9.0.12)
// ============================================================================
//
// Parallel to websocket_routing_sync.go but for per-agent `ip rule` entries.
// Push-on-connect and push-on-mutate, exactly the same shape as routing_sync.
//
// Lifecycle:
//   1. Agent auths -> Gateway calls sendIPRulesSyncToAgent (via auth handler).
//   2. Gateway loads enabled rules for the agent and ships them in one message.
//   3. Agent's ip_rules_sync_handler reconciles its kernel state and acks.
//   4. handleIPRulesSyncResponse logs the ack.
//
// API mutations call triggerIPRulesResync() which finds the live agent
// connection (if any) and re-runs step 2.
//
// ============================================================================

// sendIPRulesSyncToAgent queries enabled rules for an agent and pushes them
// over the WebSocket. Silent no-op if the agent has zero rules -- the agent
// still gets the (empty) sync so it can flush stale kernel state.
func (g *Gateway) sendIPRulesSyncToAgent(agent *AgentConnection) {
	if agent == nil || agent.ID == "" {
		logger.Error("Cannot send ip-rules sync -- invalid agent connection")
		return
	}
	if g.connectionPool == nil {
		logger.Warning("Cannot send ip-rules sync to agent %s -- connection pool not initialised", agent.ID)
		return
	}

	repo, err := NewAgentIPRulesRepository(g.connectionPool)
	if err != nil {
		logger.Error("Cannot send ip-rules sync to agent %s -- repo init failed: %v", agent.ID, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Only enabled rules ride the wire. The agent should never see disabled
	// rows -- disabling is the same as deleting from the agent's perspective.
	rules, err := repo.ListForAgent(ctx, agent.ID, true)
	if err != nil {
		logger.Error("Failed to query ip rules for agent %s: %v", agent.ID, err)
		return
	}

	msg := GatewayMessage{
		Type:      MessageTypeIPRulesSync,
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"rules":     rules,
			"count":     len(rules),
			"sync_time": time.Now().Unix(),
		},
	}
	if err := agent.SendMessage(msg); err != nil {
		logger.Error("Failed to send ip-rules sync to agent %s: %v", agent.ID, err)
		return
	}

	logger.Info("IP-rules sync sent to agent %s: %d rules pushed", agent.ID, len(rules))
}

// ipRulesSyncState is what a site last said about its IP rules.
type ipRulesSyncState struct {
	Success bool      `json:"success"`
	Error   string    `json:"error,omitempty"`
	At      time.Time `json:"at"`
}

type ipRulesSyncStates struct {
	mu    sync.Mutex
	sites map[string]ipRulesSyncState
}

func (s *ipRulesSyncStates) set(agentID string, state ipRulesSyncState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sites == nil {
		s.sites = map[string]ipRulesSyncState{}
	}
	s.sites[agentID] = state
}

// get returns nil if the site has not answered since the gateway started.
func (s *ipRulesSyncStates) get(agentID string) *ipRulesSyncState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state, ok := s.sites[agentID]; ok {
		return &state
	}
	return nil
}

// handleIPRulesSyncResponse processes the agent's ack. We log success/failure
// but don't persist a routing_sync_log-style audit table yet -- the existing
// agent log stream covers the same ground for ip rules until we see a
// concrete need for separate audit storage.
func (g *Gateway) handleIPRulesSyncResponse(agent *AgentConnection, msg GatewayMessage) {
	success, _ := msg.Data["success"].(bool)
	appliedCount, _ := msg.Data["applied_count"].(float64)
	removedCount, _ := msg.Data["removed_count"].(float64)
	errorMsg, _ := msg.Data["error"].(string)
	g.ipRulesSync.set(agent.ID, ipRulesSyncState{Success: success, Error: errorMsg, At: time.Now()})

	if success {
		logger.Info("Agent %s applied ip-rules sync: %d added, %d removed",
			agent.ID, int(appliedCount), int(removedCount))
	} else {
		logger.Error("Agent %s ip-rules sync failed: %s", agent.ID, errorMsg)
	}
}

// triggerIPRulesResync pushes the current desired-state to an agent on demand.
// Returns ErrAgentNotFound if no connection is open -- API handlers translate
// that to a 404. Other errors (pool not ready, etc.) bubble up as 500s.
func (g *Gateway) triggerIPRulesResync(agentID string) error {
	g.agentsMutex.RLock()
	agent, ok := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if !ok {
		return ErrAgentNotFound
	}
	logger.Info("Manual ip-rules resync triggered for agent %s", agentID)
	go g.sendIPRulesSyncToAgent(agent)
	return nil
}
