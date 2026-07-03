package main

// Coverage tests for gateway_handlers.go (APIHandlers).
//
// Strategy: drive handlers via httptest with a minimal *Gateway backed by
// the shared no-expectations sqlmock DB manager. Only branches reachable
// without a live agent connection or working DB rows are exercised.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func p2gatehandHandlers(t *testing.T) *APIHandlers {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	return NewAPIHandlers(gw)
}

// ---------------------------------------------------------------------
// HandleMetrics
// ---------------------------------------------------------------------

// ---------------------------------------------------------------------
// HandleCommand
// ---------------------------------------------------------------------

func TestP2GateHandCommand_WrongMethodReturns405(t *testing.T) {
	t.Parallel()
	h := p2gatehandHandlers(t)
	req := httptest.NewRequest(http.MethodGet, "/api/command", nil)
	w := httptest.NewRecorder()
	h.HandleCommand(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2GateHandCommand_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	h := p2gatehandHandlers(t)
	req := httptest.NewRequest(http.MethodPost, "/api/command", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.HandleCommand(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2GateHandCommand_UnknownAgentReturns400(t *testing.T) {
	t.Parallel()
	h := p2gatehandHandlers(t)
	body := `{"agent_id":"does-not-exist","command":{"type":"noop"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/command", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleCommand(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleHealth
// ---------------------------------------------------------------------

func TestP2GateHandHealth_ReturnsHealthyStatus(t *testing.T) {
	t.Parallel()
	h := p2gatehandHandlers(t)
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	w := httptest.NewRecorder()
	h.HandleHealth(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid JSON body: %v", err)
	}
	if resp["status"] != "healthy" {
		t.Errorf("expected status healthy, got %v", resp["status"])
	}
}

// ---------------------------------------------------------------------
// HandleServers / HandleInterfaces (both degrade gracefully on DB error)
// ---------------------------------------------------------------------

func TestP2GateHandServers_ReturnsOKEvenOnDBError(t *testing.T) {
	t.Parallel()
	h := p2gatehandHandlers(t)
	req := httptest.NewRequest(http.MethodGet, "/api/servers", nil)
	w := httptest.NewRecorder()
	h.HandleServers(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2GateHandInterfaces_ReturnsOKEvenOnDBError(t *testing.T) {
	t.Parallel()
	h := p2gatehandHandlers(t)
	req := httptest.NewRequest(http.MethodGet, "/api/interfaces", nil)
	w := httptest.NewRecorder()
	h.HandleInterfaces(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}
