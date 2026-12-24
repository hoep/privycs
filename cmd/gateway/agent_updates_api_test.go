package main

// Coverage tests for agent_updates_api.go (Phase F-107).
//
// Targets:
//   NewAgentUpdatesAPIHandler   -- trivial constructor
//   HandleCheckAgentUpdates     -- 404 when agent not connected
//   HandleUpgradeAgent          -- 404 when agent not connected
//   InitAgentUpdatesHandler     -- sets g.agentUpdatesHandler
//   GetAgentUpdatesHandler      -- returns the set instance
//   registerUpdateListener      -- pure map mutation
//   unregisterUpdateListener    -- pure map mutation + idempotency
//   broadcastUpdateEvent        -- no-listener short-circuit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

// =========================================================================
// NewAgentUpdatesAPIHandler / Init / Get
// =========================================================================

func TestNewAgentUpdatesAPIHandler_BasicConstruction(t *testing.T) {
	t.Parallel()
	h := NewAgentUpdatesAPIHandler(&Gateway{})
	if h == nil {
		t.Fatal("constructor returned nil")
	}
}

func TestInitAndGetAgentUpdatesHandler(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	if gw.GetAgentUpdatesHandler() != nil {
		t.Fatal("expected nil before init")
	}
	gw.InitAgentUpdatesHandler()
	if gw.GetAgentUpdatesHandler() == nil {
		t.Fatal("expected non-nil after init")
	}
	// REGRESSION GUARD: InitAgentUpdatesHandler is NOT idempotent --
	// each call reinstalls a fresh handler, dropping any in-flight
	// pendingOps. Callers must not invoke it twice during runtime.
	// Pinned by asserting the pointer changes across calls so the
	// hazard is visible if someone later "fixes" Init to early-return.
	first := gw.GetAgentUpdatesHandler()
	gw.InitAgentUpdatesHandler()
	if gw.GetAgentUpdatesHandler() == first {
		t.Error("InitAgentUpdatesHandler unexpectedly idempotent now -- review callers")
	}
}

// =========================================================================
// HandleCheckAgentUpdates / HandleUpgradeAgent -- agent-not-connected
// =========================================================================

func newAgentUpdatesRouter(method, path string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestHandleCheckAgentUpdates_AgentNotConnectedReturns409(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	h := NewAgentUpdatesAPIHandler(gw)
	router := newAgentUpdatesRouter(http.MethodGet,
		"/api/v1/admin/agents/{agentId}/updates/check",
		h.HandleCheckAgentUpdates)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/admin/agents/unknown-agent/updates/check", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

func TestHandleUpgradeAgent_AgentNotConnectedReturns409(t *testing.T) {
	t.Parallel()
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	h := NewAgentUpdatesAPIHandler(gw)
	router := newAgentUpdatesRouter(http.MethodPost,
		"/api/v1/admin/agents/{agentId}/updates/upgrade",
		h.HandleUpgradeAgent)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/admin/agents/unknown-agent/updates/upgrade", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

// =========================================================================
// registerUpdateListener / unregisterUpdateListener / broadcastUpdateEvent
// =========================================================================

func TestRegisterUpdateListener_LazyInitsMaps(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	gw.registerUpdateListener("agent-A", "ws-1", nil)
	gw.updateListenersMutex.RLock()
	defer gw.updateListenersMutex.RUnlock()
	if gw.updateListeners == nil {
		t.Fatal("outer map should have been lazy-initialised")
	}
	inner, ok := gw.updateListeners["agent-A"]
	if !ok || inner == nil {
		t.Fatal("inner map for agent-A should exist")
	}
	if _, ok := inner["ws-1"]; !ok {
		t.Error("ws-1 entry should be registered")
	}
}

// REGRESSION GUARD: unregister is idempotent -- calling it on an
// already-removed wsID (or non-existent agent) MUST NOT panic. Callers
// frequently fire-and-forget on connection close.
func TestUnregisterUpdateListener_IdempotentNoPanic(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	// Unregister before any register -- must not panic.
	gw.unregisterUpdateListener("agent-A", "ws-1")
	// Register then unregister.
	gw.registerUpdateListener("agent-A", "ws-1", nil)
	gw.unregisterUpdateListener("agent-A", "ws-1")
	// Unregister again -- must still not panic.
	gw.unregisterUpdateListener("agent-A", "ws-1")
	gw.unregisterUpdateListener("agent-B", "ws-99") // non-existent agent
}

// REGRESSION GUARD: broadcastUpdateEvent short-circuits cleanly when
// no listeners are registered for the target agent -- it must not
// panic and must not block.
func TestBroadcastUpdateEvent_NoListenersIsNoOp(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	gw.broadcastUpdateEvent("agent-nobody", map[string]interface{}{
		"type": "test",
	})
}

// A page that connects late learns whether an upgrade runs or how it ended.
func TestUpgradeState(t *testing.T) {
	g := &Gateway{}
	g.InitAgentUpdatesHandler()
	h := g.GetAgentUpdatesHandler()
	check := func(when string, running, finished bool) {
		t.Helper()
		if s := h.upgradeState("site"); s["running"] != running || s["finished"] != finished {
			t.Errorf("%s: %v", when, s)
		}
	}
	check("never", false, false)
	h.HandleAgentUpdateResult("site", map[string]interface{}{"result_type": "upgrade_output", "line": "x"})
	check("running", true, false)
	h.HandleAgentUpdateResult("site", map[string]interface{}{"result_type": "upgrade_complete", "success": false, "error": "dpkg"})
	check("ended", false, true)
	if s := h.upgradeState("site"); s["error"] != "dpkg" || s["success"] != false {
		t.Errorf("result: %v", s)
	}
	h.upgrades["site"] = siteUpgrade{lastSign: time.Now().Add(-2 * upgradeSilence)}
	check("silent", false, false)
}
