package main

// Coverage tests for domain_routing_test_api.go (batch P2).
//
// HandleTestDomainRoutingGroup is exercised on its early-return branches:
// invalid group id (before any DB call) and DB error (repo.GetGroup fails
// against a sqlmock DB with no expectations registered). The full
// success/agent-not-connected paths need a live agent WebSocket round trip
// and are left to integration tests.
//
// handleDomainRoutingTestPlan / handleDomainRoutingTestProgress are pure
// broadcast fan-outs; with an empty/nil browserClients set,
// BroadcastToFrontendClients has zero clients to range over, so no
// goroutines are spawned.
//
// handleDomainRoutingTestResponse mirrors handleAgentCommandResponse's
// pending-channel delivery pattern and is tested the same way.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestP2DomaRoutTestHandleTestDomainRoutingGroup_InvalidGroupID(t *testing.T) {
	g := &Gateway{}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/groups/abc/test", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	rec := httptest.NewRecorder()

	g.HandleTestDomainRoutingGroup(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-numeric group id, got %d", rec.Code)
	}
}

func TestP2DomaRoutTestHandleTestDomainRoutingGroup_DBErrorOnGetGroup(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/groups/1/test", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleTestDomainRoutingGroup(rec, req)

	if rec.Code != http.StatusInternalServerError && rec.Code != http.StatusNotFound {
		t.Errorf("expected 500 or 404 when GetGroup fails against an unmocked DB, got %d", rec.Code)
	}
}

func TestP2DomaRoutTestHandleDomainRoutingTestPlan_NoClientsNoOp(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}

	g.handleDomainRoutingTestPlan(agent, GatewayMessage{
		Data: map[string]interface{}{"step": "start"},
	})
}

func TestP2DomaRoutTestHandleDomainRoutingTestProgress_NoClientsNoOp(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}

	g.handleDomainRoutingTestProgress(agent, GatewayMessage{
		Data: map[string]interface{}{"progress": 50},
	})
}

func TestP2DomaRoutTestHandleDomainRoutingTestResponse_MissingRequestID(t *testing.T) {
	g := &Gateway{}
	agent := &AgentConnection{ID: "agent-1"}

	g.handleDomainRoutingTestResponse(agent, GatewayMessage{
		Data: map[string]interface{}{},
	})
}

func TestP2DomaRoutTestHandleDomainRoutingTestResponse_UnknownRequestID(t *testing.T) {
	g := &Gateway{pendingCommands: map[string]chan *GatewayMessage{}}
	agent := &AgentConnection{ID: "agent-1"}

	g.handleDomainRoutingTestResponse(agent, GatewayMessage{
		Data: map[string]interface{}{"request_id": "does-not-exist"},
	})
}

func TestP2DomaRoutTestHandleDomainRoutingTestResponse_DeliversToPendingChannel(t *testing.T) {
	respChan := make(chan *GatewayMessage, 1)
	g := &Gateway{pendingCommands: map[string]chan *GatewayMessage{
		"req-abc": respChan,
	}}
	agent := &AgentConnection{ID: "agent-1"}

	msg := GatewayMessage{Data: map[string]interface{}{"request_id": "req-abc", "result": "ok"}}
	g.handleDomainRoutingTestResponse(agent, msg)

	select {
	case got := <-respChan:
		if reqID, _ := got.Data["request_id"].(string); reqID != "req-abc" {
			t.Errorf("expected delivered message request_id=req-abc, got %q", reqID)
		}
	default:
		t.Fatal("expected response to be delivered to pending channel")
	}
}
