package main

import (
	"testing"
)

func p1ServDiscSyncNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// --- syncServiceDNSToAllAgents ---

func TestP1ServDiscSyncSyncServiceDNSToAllAgents_NoAgents(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	// Empty agents map: the function should just iterate zero times and
	// return without touching the (error-returning) mock DB.
	g.syncServiceDNSToAllAgents()
}

// --- syncServiceDNSToAgent ---

func TestP1ServDiscSyncSyncServiceDNSToAgent_DBErrorReturnsEarly(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	// repo.GetAllActiveServicesForDNS fails against the mock DB before the
	// agent-connected check is even reached; the function should log and
	// return without panicking.
	g.syncServiceDNSToAgent("agent-not-connected")
}

func TestP1ServDiscSyncSyncServiceDNSToAgent_NotConnectedAfterDBError(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"}
	// Still hits the DB error path before checking agent connectivity, but
	// exercises the branch with a populated agents map.
	g.syncServiceDNSToAgent("agent-1")
}

// --- rebuildWebPKINginx ---

func TestP1ServDiscSyncRebuildWebPKINginx_DBError(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	// DeployWebPKINginx fails at the very first DB read (GetWebCA), before
	// any filesystem/sudo operations occur, so this is safe to call.
	g.rebuildWebPKINginx()
}

// --- triggerHealthChecksForAgent ---

func TestP1ServDiscSyncTriggerHealthChecksForAgent_DBError(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	g.triggerHealthChecksForAgent("agent-1")
}

func TestP1ServDiscSyncTriggerHealthChecksForAgent_NotConnected(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	g.triggerHealthChecksForAgent("agent-not-connected")
}

// --- triggerHealthCheckForService ---

func TestP1ServDiscSyncTriggerHealthCheckForService_NoAgents(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	svc := &Service{
		ID:         1,
		InternalIP: "10.0.0.5",
		Port:       443,
	}
	// No connected agents: the loop over g.agents is a no-op, no network
	// calls happen, and the function returns cleanly.
	g.triggerHealthCheckForService(svc)
}

func TestP1ServDiscSyncTriggerHealthCheckForService_DisconnectedAgent(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	// Conn is nil -> SendMessage returns ErrAgentNotFound, which is handled
	// (logged) rather than panicking.
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"}
	svc := &Service{
		ID:         1,
		InternalIP: "10.0.0.5",
		Port:       443,
	}
	g.triggerHealthCheckForService(svc)
}

// --- handleServiceHealthResult ---

func TestP1ServDiscSyncHandleServiceHealthResult_MissingResultsField(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Type:    "service_health_result",
		AgentID: "agent-1",
		Data:    map[string]interface{}{},
	}
	// Missing "results" field: function should log and return immediately.
	g.handleServiceHealthResult(agent, msg)
}

func TestP1ServDiscSyncHandleServiceHealthResult_DBErrorSkipsResult(t *testing.T) {
	g := p1ServDiscSyncNewGateway(t)
	agent := &AgentConnection{ID: "agent-1"}
	msg := GatewayMessage{
		Type:    "service_health_result",
		AgentID: "agent-1",
		Data: map[string]interface{}{
			"results": []map[string]interface{}{
				{
					"service_id": 1,
					"status":     "healthy",
					"error":      "",
				},
			},
		},
	}
	// repo.RecordHealthResult fails against the mock DB; the result is
	// skipped (continue) and broadcastResults stays empty, so no broadcast
	// to frontend clients is attempted.
	g.handleServiceHealthResult(agent, msg)
}
