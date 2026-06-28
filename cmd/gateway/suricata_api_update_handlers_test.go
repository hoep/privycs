package main

// Tests for suricata_api_update_handlers.go -- the four thin HTTP handlers
// that forward Suricata update commands to a connected agent over the
// WebSocket hub.
//
// These tests drive the reachable branches without a real agent socket:
//   - missing agent_id      -> 400 VALIDATION_ERROR
//   - invalid JSON body     -> 400 (POST handlers)
//   - agent not connected   -> 404 AGENT_OFFLINE
//   - agent present, nil WS -> 500 WEBSOCKET_ERROR (SendMessage on nil Conn)
//
// The 200 happy path needs a live *websocket.Conn write and is out of
// scope for a unit test.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// suricataUpdGateway returns a Gateway with an empty (but non-nil) agents
// map so the connected-agent lookup is exercisable.
func suricataUpdGateway() *Gateway {
	return &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
}

// ---------------------------------------------------------------------------
// GET handlers (agent_id from query string): HandleCheckUpdate /
// HandleCheckRulesetUpdate
// ---------------------------------------------------------------------------

func TestHandleCheckUpdate_MissingAgentID_400(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/check-update", nil)
	rr := httptest.NewRecorder()
	g.HandleCheckUpdate(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "VALIDATION_ERROR")
}

func TestHandleCheckUpdate_AgentOffline_404(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/check-update?agent_id=ghost", nil)
	rr := httptest.NewRecorder()
	g.HandleCheckUpdate(rr, req)
	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "AGENT_OFFLINE")
}

// Agent present but its Conn is nil -> SendMessage returns an error ->
// 500 WEBSOCKET_ERROR.
func TestHandleCheckUpdate_SendFailure_500(t *testing.T) {
	g := suricataUpdGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1"} // nil Conn
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/check-update?agent_id=a-1", nil)
	rr := httptest.NewRecorder()
	g.HandleCheckUpdate(rr, req)
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), "WEBSOCKET_ERROR")
}

func TestHandleCheckRulesetUpdate_MissingAgentID_400(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/check-ruleset-update", nil)
	rr := httptest.NewRecorder()
	g.HandleCheckRulesetUpdate(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "VALIDATION_ERROR")
}

func TestHandleCheckRulesetUpdate_AgentOffline_404(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/check-ruleset-update?agent_id=ghost", nil)
	rr := httptest.NewRecorder()
	g.HandleCheckRulesetUpdate(rr, req)
	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "AGENT_OFFLINE")
}

func TestHandleCheckRulesetUpdate_SendFailure_500(t *testing.T) {
	g := suricataUpdGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1"}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/suricata/check-ruleset-update?agent_id=a-1", nil)
	rr := httptest.NewRecorder()
	g.HandleCheckRulesetUpdate(rr, req)
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), "WEBSOCKET_ERROR")
}

// ---------------------------------------------------------------------------
// POST handlers (agent_id from JSON body): HandlePerformUpdate /
// HandleUpdateRules
// ---------------------------------------------------------------------------

func TestHandlePerformUpdate_BadJSON_400(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update", strings.NewReader("{not-json"))
	rr := httptest.NewRecorder()
	g.HandlePerformUpdate(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
	assert.Contains(t, rr.Body.String(), "VALIDATION_ERROR")
}

func TestHandlePerformUpdate_MissingAgentID_400(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update", strings.NewReader(`{"agent_id":""}`))
	rr := httptest.NewRecorder()
	g.HandlePerformUpdate(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestHandlePerformUpdate_AgentOffline_404(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update", strings.NewReader(`{"agent_id":"ghost"}`))
	rr := httptest.NewRecorder()
	g.HandlePerformUpdate(rr, req)
	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "AGENT_OFFLINE")
}

func TestHandlePerformUpdate_SendFailure_500(t *testing.T) {
	g := suricataUpdGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1"}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update", strings.NewReader(`{"agent_id":"a-1"}`))
	rr := httptest.NewRecorder()
	g.HandlePerformUpdate(rr, req)
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), "WEBSOCKET_ERROR")
}

func TestHandleUpdateRules_BadJSON_400(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update-rules", strings.NewReader("{not-json"))
	rr := httptest.NewRecorder()
	g.HandleUpdateRules(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestHandleUpdateRules_MissingAgentID_400(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update-rules", strings.NewReader(`{"agent_id":""}`))
	rr := httptest.NewRecorder()
	g.HandleUpdateRules(rr, req)
	assert.Equal(t, http.StatusBadRequest, rr.Code)
}

func TestHandleUpdateRules_AgentOffline_404(t *testing.T) {
	g := suricataUpdGateway()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update-rules", strings.NewReader(`{"agent_id":"ghost"}`))
	rr := httptest.NewRecorder()
	g.HandleUpdateRules(rr, req)
	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Contains(t, rr.Body.String(), "AGENT_OFFLINE")
}

func TestHandleUpdateRules_SendFailure_500(t *testing.T) {
	g := suricataUpdGateway()
	g.agents["a-1"] = &AgentConnection{ID: "a-1"}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/suricata/update-rules", strings.NewReader(`{"agent_id":"a-1"}`))
	rr := httptest.NewRecorder()
	g.HandleUpdateRules(rr, req)
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
	assert.Contains(t, rr.Body.String(), "WEBSOCKET_ERROR")
}
