package main

// Coverage for cmd/gateway/agent_config_agent_api.go
// Prefix: P3AgenConfAgen
//
// sendAgentCommand/cleanupPendingCommand are exercised with a zero-value
// *AgentConnection (Conn == nil), whose SendMessage deterministically
// returns ErrAgentNotFound without touching a real network connection.
// handleRemoveActiveFirewallRule is exercised only on the branches that
// return before any agent communication: invalid JSON body, and "agent not
// connected" (empty g.agents map) -- no DB or websocket involved.

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p3agenconfagenNewGateway() *Gateway {
	return &Gateway{
		agents:          make(map[string]*AgentConnection),
		pendingCommands: make(map[string]chan *GatewayMessage),
	}
}

func TestP3AgenConfAgenSendAgentCommandConnNilErrors(t *testing.T) {
	g := p3agenconfagenNewGateway()
	agent := &AgentConnection{ID: "agent-1"}

	respCh, requestID, err := g.sendAgentCommand(agent, "get_active_firewall_rules", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected an error when the agent connection has no live websocket")
	}
	if respCh != nil {
		t.Error("expected a nil response channel on error")
	}
	if requestID != "" {
		t.Error("expected an empty request ID on error")
	}

	g.pendingCommandsMutex.RLock()
	remaining := len(g.pendingCommands)
	g.pendingCommandsMutex.RUnlock()
	if remaining != 0 {
		t.Errorf("expected the pending command entry to be cleaned up on send failure, %d remain", remaining)
	}
}

func TestP3AgenConfAgenCleanupPendingCommand(t *testing.T) {
	g := p3agenconfagenNewGateway()

	requestID := "p3agenconfagen-req-1"
	respCh := make(chan *GatewayMessage, 1)

	g.pendingCommandsMutex.Lock()
	g.pendingCommands[requestID] = respCh
	g.pendingCommandsMutex.Unlock()

	g.cleanupPendingCommand(requestID, respCh)

	g.pendingCommandsMutex.RLock()
	_, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()
	if exists {
		t.Error("expected pending command entry to be removed")
	}

	// A closed channel yields the zero value immediately without blocking.
	select {
	case v, ok := <-respCh:
		if ok {
			t.Errorf("expected channel to be closed, got value %v", v)
		}
	default:
		t.Error("expected reading from the closed channel to not block")
	}
}

func TestP3AgenConfAgenHandleRemoveActiveFirewallRuleInvalidJSON(t *testing.T) {
	g := p3agenconfagenNewGateway()

	req := httptest.NewRequest("POST", "/api/v1/agents/agent-1/firewall/remove-rule", bytes.NewBufferString("{bad"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	rec := httptest.NewRecorder()

	g.handleRemoveActiveFirewallRule(rec, req)

	if rec.Code != 400 {
		t.Fatalf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP3AgenConfAgenHandleRemoveActiveFirewallRuleAgentNotFound(t *testing.T) {
	g := p3agenconfagenNewGateway()

	req := httptest.NewRequest("POST", "/api/v1/agents/agent-missing/firewall/remove-rule",
		bytes.NewBufferString(`{"command":"delete","rule":{}}`))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-missing"})
	rec := httptest.NewRecorder()

	g.handleRemoveActiveFirewallRule(rec, req)

	if rec.Code != 503 {
		t.Fatalf("expected 503 for agent not connected, got %d", rec.Code)
	}
}
