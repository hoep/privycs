package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// PORT FORWARD WEBSOCKET SYNC (inbound ingress)
// ============================================================================
//
// Parallel to websocket_ip_rules_sync.go but for per-agent inbound
// port-forwarding (ingress) entries. Push-on-connect and push-on-mutate, the
// same declarative shape as ip_rules_sync.
//
// Lifecycle:
//   1. Agent auths -> Gateway calls syncPortForwardsToAgent (via auth handler).
//   2. Gateway loads ENABLED forwards for the agent and ships them in one
//      "port_forward_sync" message.
//   3. Agent's port_forward_sync_handler reconciles its kernel state (add-only)
//      and replies with per-item applied/failed/skipped.
//   4. handlePortForwardSyncResponse logs the result and flags failed items.
//
// API mutations call triggerPortForwardResync[Async]() which finds the live
// agent connection (if any) and re-runs step 2.
//
// ============================================================================

// portForwardSyncItem is the exact wire shape the agent consumes. It is a
// projection of AgentPortForward onto the shared Gateway<->agent contract:
// source_cidr is always a string ("" when unset, never null) and only
// enabled=true rows are ever emitted.
type portForwardSyncItem struct {
	ID             int    `json:"id"`
	Protocol       string `json:"protocol"`
	ListenPort     int    `json:"listen_port"`
	ListenFamily   string `json:"listen_family"`
	SourceCIDR     string `json:"source_cidr"`
	DestIP         string `json:"dest_ip"`
	DestIPv6       string `json:"dest_ipv6,omitempty"`
	DestPort       int    `json:"dest_port"`
	WGInterface    string `json:"wg_interface"`
	PreserveSource bool   `json:"preserve_source"`
	Enabled        bool   `json:"enabled"`
}

// sendPortForwardSyncToAgent queries ENABLED forwards for an agent and pushes
// them over the WebSocket. Not a no-op on zero forwards -- the agent still gets
// the (empty) sync so it can reconcile away stale kernel state it owns.
func (g *Gateway) sendPortForwardSyncToAgent(agent *AgentConnection) {
	if agent == nil || agent.ID == "" {
		logger.Error("Cannot send port-forward sync -- invalid agent connection")
		return
	}
	if g.connectionPool == nil {
		logger.Warning("Cannot send port-forward sync to agent %s -- connection pool not initialised", agent.ID)
		return
	}

	repo, err := NewAgentPortForwardsRepository(g.connectionPool)
	if err != nil {
		logger.Error("Cannot send port-forward sync to agent %s -- repo init failed: %v", agent.ID, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Only enabled forwards ride the wire. The agent should never see disabled
	// rows -- disabling is the same as removal from the agent's perspective.
	forwards, err := repo.ListForAgent(ctx, agent.ID, true)
	if err != nil {
		logger.Error("Failed to query port forwards for agent %s: %v", agent.ID, err)
		return
	}

	items := make([]portForwardSyncItem, 0, len(forwards))
	for _, f := range forwards {
		src := ""
		if f.SourceCIDR != nil {
			src = *f.SourceCIDR
		}
		dst6 := ""
		if f.DestIPv6 != nil {
			dst6 = *f.DestIPv6
		}
		items = append(items, portForwardSyncItem{
			ID:             f.ID,
			Protocol:       f.Protocol,
			ListenPort:     f.ListenPort,
			ListenFamily:   f.ListenFamily,
			SourceCIDR:     src,
			DestIP:         f.DestIP,
			DestIPv6:       dst6,
			DestPort:       f.DestPort,
			WGInterface:    f.WGInterface,
			PreserveSource: f.PreserveSource,
			Enabled:        true,
		})
	}

	msg := GatewayMessage{
		Type:      MessageTypePortForwardSync,
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"forwards":  items,
			"count":     len(items),
			"sync_time": time.Now().Unix(),
		},
	}
	if err := agent.SendMessage(msg); err != nil {
		logger.Error("Failed to send port-forward sync to agent %s: %v", agent.ID, err)
		return
	}

	logger.Info("Port-forward sync sent to agent %s: %d forwards pushed", agent.ID, len(items))
}

// handlePortForwardSyncResponse processes the agent's per-item ack. Applied
// items are logged; failed items are surfaced clearly (each with its reason) so
// an operator sees exactly which forward did not take on the Relay. Skipped
// items (e.g. the agent pre-check found the port already bound) are logged too.
func (g *Gateway) handlePortForwardSyncResponse(agent *AgentConnection, msg GatewayMessage) {
	applied := coerceIntList(msg.Data["applied"])
	failed := coerceItemReasonList(msg.Data["failed"])
	skipped := coerceItemReasonList(msg.Data["skipped"])

	logger.Info("Agent %s applied port-forward sync: %d applied, %d failed, %d skipped",
		agent.ID, len(applied), len(failed), len(skipped))

	for _, f := range failed {
		logger.Error("Agent %s port-forward %d FAILED to apply: %s", agent.ID, f.ID, f.Reason)
	}
	for _, s := range skipped {
		logger.Warning("Agent %s port-forward %d skipped: %s", agent.ID, s.ID, s.Reason)
	}
}

// triggerPortForwardResync pushes the current desired-state to an agent on
// demand. Returns ErrAgentNotFound if no connection is open -- API handlers
// translate that to a 404. Other errors bubble up as 500s.
func (g *Gateway) triggerPortForwardResync(agentID string) error {
	g.agentsMutex.RLock()
	agent, ok := g.agents[agentID]
	g.agentsMutex.RUnlock()
	if !ok {
		return ErrAgentNotFound
	}
	logger.Info("Manual port-forward resync triggered for agent %s", agentID)
	go g.sendPortForwardSyncToAgent(agent)
	return nil
}

// triggerPortForwardResyncAsync fires-and-forgets a push so HTTP latency
// doesn't depend on the agent's response. nil-safe: a nil gateway pointer
// (test/CI) is silently skipped.
func triggerPortForwardResyncAsync(gw *Gateway, agentID string) {
	if gw == nil {
		return
	}
	go func() {
		if err := gw.triggerPortForwardResync(agentID); err != nil && err != ErrAgentNotFound {
			logger.Warning("[AgentPortForwardsAPI] Async resync for %s failed: %v", agentID, err)
		}
	}()
}

// syncPortForwardsToAgent is the thin on-connect wrapper wired into the
// WebSocket auth handler's push sequence. It exists so restart survival (H5) is
// a single named call alongside the other on-connect syncs. Best-effort: a
// disconnected agent simply gets nothing until its own reconnect fires this
// again.
func (g *Gateway) syncPortForwardsToAgent(agentID string) {
	if err := g.triggerPortForwardResync(agentID); err != nil && err != ErrAgentNotFound {
		logger.Warning("On-connect port-forward sync for agent %s failed: %v", agentID, err)
	}
}

// coerceIntList decodes a JSON array of numbers ([]interface{} of float64)
// into []int, tolerating the untyped map[string]interface{} the WS layer hands
// us. Non-numeric entries are skipped.
func coerceIntList(v interface{}) []int {
	raw, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]int, 0, len(raw))
	for _, e := range raw {
		if f, ok := e.(float64); ok {
			out = append(out, int(f))
		}
	}
	return out
}

// portForwardItemReason is one {id, reason} pair from the agent's failed/skipped
// arrays.
type portForwardItemReason struct {
	ID     int
	Reason string
}

// coerceItemReasonList decodes a JSON array of {"id":int,"reason":str} objects
// from the untyped WS payload.
func coerceItemReasonList(v interface{}) []portForwardItemReason {
	raw, ok := v.([]interface{})
	if !ok {
		return nil
	}
	out := make([]portForwardItemReason, 0, len(raw))
	for _, e := range raw {
		m, ok := e.(map[string]interface{})
		if !ok {
			continue
		}
		item := portForwardItemReason{}
		if f, ok := m["id"].(float64); ok {
			item.ID = int(f)
		}
		if s, ok := m["reason"].(string); ok {
			item.Reason = s
		}
		out = append(out, item)
	}
	return out
}
