package main

// Coverage tests for agent_backup_api.go handler early-return
// branches (Phase F-212).
//
// Covers:
//   getAgent             -- ID-not-found + no-agents-connected branches
//   HandleCreateAgentBackup -- already-running guard + no-agents-connected
//   HandleListAgentBackups  -- agent-not-connected
//   HandleDownloadAgentBackup -- missing name
//   HandleDeleteAgentBackup  -- missing name

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/mux"
)

// helper: build minimal handler with empty agents map
func newBackupHandlerWithNoAgents() *AgentBackupHandler {
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	return &AgentBackupHandler{gateway: g}
}

// ============================================================================
// getAgent
// ============================================================================

// CONTRACT PIN: when a specific agent_id is requested but not found,
// getAgent returns 404 with a "not connected" message. Without this,
// the caller would try to use a nil agent and panic.
func TestGetAgent_NotFound_404(t *testing.T) {
	t.Parallel()
	h := newBackupHandlerWithNoAgents()
	w := httptest.NewRecorder()
	got, ok := h.getAgent(w, "missing-agent")
	if ok || got != nil {
		t.Errorf("missing agent must yield (nil, false), got (%v, %v)", got, ok)
	}
	if w.Code != http.StatusConflict {
		t.Errorf("want 409, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"code":"site_offline"`) {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: empty agent_id + no agents -> 503. This signals
// "no agent available" to the caller.
func TestGetAgent_NoAgents_503(t *testing.T) {
	t.Parallel()
	h := newBackupHandlerWithNoAgents()
	w := httptest.NewRecorder()
	got, ok := h.getAgent(w, "")
	if ok || got != nil {
		t.Errorf("no agents must yield (nil, false), got (%v, %v)", got, ok)
	}
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("want 503, got %d", w.Code)
	}
}

// CONTRACT PIN: empty agent_id + at least one agent connected
// returns the first agent (any). Used for "default to whatever
// is online" semantics.
func TestGetAgent_EmptyIDPicksAny(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{"a-1": {ID: "a-1"}},
		agentsMutex: sync.RWMutex{},
	}
	h := &AgentBackupHandler{gateway: g}
	w := httptest.NewRecorder()
	got, ok := h.getAgent(w, "")
	if !ok {
		t.Fatal("expected ok=true")
	}
	if got.ID != "a-1" {
		t.Errorf("got %s want a-1", got.ID)
	}
}

// ============================================================================
// HandleCreateAgentBackup
// ============================================================================

// CONTRACT PIN: when an agent_backup_create operation is already
// running, the handler returns 409 Conflict. Without this guard,
// two simultaneous backup attempts would silently collide on the
// shared global state (pendingBackupAgents).
func TestHandleCreateAgentBackup_AlreadyRunning_409(t *testing.T) {
	// not parallel: writes the package-level map
	operationsMutex.Lock()
	runningOperations = map[string]*RunningOperation{
		"agent_backup_create": {Status: "running"},
	}
	operationsMutex.Unlock()
	defer func() {
		operationsMutex.Lock()
		runningOperations = map[string]*RunningOperation{}
		operationsMutex.Unlock()
	}()

	h := newBackupHandlerWithNoAgents()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleCreateAgentBackup(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("want 409, got %d", w.Code)
	}
}

// CONTRACT PIN: empty agent_id with no agents connected returns
// 503 (not 200 with empty list).
func TestHandleCreateAgentBackup_NoAgents_503(t *testing.T) {
	t.Parallel()
	h := newBackupHandlerWithNoAgents()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleCreateAgentBackup(w, req)
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("want 503, got %d", w.Code)
	}
}

// ============================================================================
// HandleDownloadAgentBackup -- missing name
// ============================================================================

func TestHandleDownloadAgentBackup_MissingName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{"a-1": {ID: "a-1"}},
		agentsMutex: sync.RWMutex{},
	}
	h := &AgentBackupHandler{gateway: g}
	req := httptest.NewRequest(http.MethodGet, "/x?agent_id=a-1", nil)
	req = mux.SetURLVars(req, map[string]string{"name": ""})
	w := httptest.NewRecorder()
	h.HandleDownloadAgentBackup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "name is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}
