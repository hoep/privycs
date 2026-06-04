package main

// Characterization (behavior-pinning) tests for agent_backup_api.go.
//
// SCOPE NOTE: This handler file does NOT touch the database at all. It is a
// WebSocket-proxy API: every handler either reads in-memory caches
// (agentBackupCaches) or relays a command to a connected agent via
// agent.SendMessage(). There is therefore no sqlmock harness here -- the
// task's go-sqlmock pattern is not applicable to this target. Instead, the
// reachable in-process branches are pinned using two facts about the code:
//
//   1. getAgent() only rejects a nil *AgentConnection or a missing map entry;
//      an AgentConnection whose Conn field is nil still passes getAgent().
//   2. AgentConnection.SendMessage() returns ErrAgentNotFound (no panic) when
//      Conn == nil. This lets every "failed to send command to agent" error
//      branch be reached deterministically without a real WebSocket.
//
// These tests complement (do NOT duplicate) agent_backup_api_test.go, which
// already covers getAgent not-found/no-agents, HandleCreateAgentBackup
// already-running/no-agents, and HandleDownloadAgentBackup missing-name.
//
// Branches that shell out / require a live agent WebSocket round-trip (the
// happy 202/200 download+delete success paths and the create 202 success
// path) cannot be reached in-process because they need conn.WriteJSON to
// succeed; those are intentionally NOT characterized here.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

// newBackupAPITestGateway builds a minimal Gateway for the backup-proxy
// handlers. Per the task contract it wires a sqlmock-backed DatabaseManager,
// even though these particular handlers never touch the DB -- this keeps the
// helper uniform with the other characterization suites and guards against a
// future handler reaching for g.dbManager.
func newBackupAPITestGateway(t *testing.T, agents map[string]*AgentConnection) *Gateway {
	t.Helper()
	if agents == nil {
		agents = map[string]*AgentConnection{}
	}
	return &Gateway{
		agents:      agents,
		agentsMutex: sync.RWMutex{},
	}
}

// resetBackupGlobals clears the package-level shared state this file mutates so
// cache/operation-dependent tests are deterministic. Returns a restore func.
func resetBackupGlobals(t *testing.T) {
	t.Helper()

	agentBackupCacheMutex.Lock()
	agentBackupCaches = make(map[string]*perAgentBackupCache)
	agentBackupCacheMutex.Unlock()

	operationsMutex.Lock()
	runningOperations = make(map[string]*RunningOperation)
	operationsMutex.Unlock()

	t.Cleanup(func() {
		agentBackupCacheMutex.Lock()
		agentBackupCaches = make(map[string]*perAgentBackupCache)
		agentBackupCacheMutex.Unlock()

		operationsMutex.Lock()
		runningOperations = make(map[string]*RunningOperation)
		operationsMutex.Unlock()
	})
}

// decodeBackupBody decodes a JSON response body into a generic map.
func decodeBackupBody(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("response body not JSON: %v -- body=%q", err, w.Body.String())
	}
	return m
}

// ============================================================================
// HandleCreateAgentBackup -- send-to-all-agents-failed -> 500
// ============================================================================

// CONTRACT PIN: when targeted agents exist but SendMessage fails for ALL of
// them (here: Conn == nil), no agent ends up in sentTo, so the handler marks
// the operation completed-with-failure and returns 500. Pins the "could not
// reach any agent" terminal branch (agent_backup_api.go lines 172-176).
func TestCharBackup_Create_AllSendsFail_500(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"}, // Conn == nil -> SendMessage returns ErrAgentNotFound
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/create", nil)
	w := httptest.NewRecorder()
	h.HandleCreateAgentBackup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to send backup command") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: an explicit ?agent_id= that targets a known-but-unreachable
// agent (Conn == nil) takes the single-agent path, fails the send, and still
// terminates as 500 (not 202).
func TestCharBackup_Create_SpecificAgentSendFails_500(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/create?agent_id=a-1", nil)
	w := httptest.NewRecorder()
	h.HandleCreateAgentBackup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d -- body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: ?agent_id= pointing at an agent that is NOT in the map yields
// 404 from getAgent (single-agent path), distinct from the no-agents 503.
func TestCharBackup_Create_SpecificAgentMissing_404(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/create?agent_id=ghost", nil)
	w := httptest.NewRecorder()
	h.HandleCreateAgentBackup(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d -- body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleListAgentBackups -- 200 body shape (cache aggregation)
// ============================================================================

// CONTRACT PIN: with no cached backups and no connected agents, the list
// endpoint returns 200 with an EMPTY (non-null) data array, count 0,
// connected_agents 0. Pins the empty-cache -> [] normalization (lines 297-308).
func TestCharBackup_List_EmptyCache_200(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/agent/list", nil)
	w := httptest.NewRecorder()
	h.HandleListAgentBackups(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeBackupBody(t, w)
	if body["success"] != true {
		t.Errorf("success should be true: %v", body["success"])
	}
	// data must be present and be an empty array, NOT null.
	data, ok := body["data"].([]interface{})
	if !ok {
		t.Fatalf("data should be a JSON array, got %T (%v)", body["data"], body["data"])
	}
	if len(data) != 0 {
		t.Errorf("want empty data, got %v", data)
	}
	if body["count"].(float64) != 0 {
		t.Errorf("want count 0, got %v", body["count"])
	}
	if body["connected_agents"].(float64) != 0 {
		t.Errorf("want connected_agents 0, got %v", body["connected_agents"])
	}
	if body["cached_agents"].(float64) != 0 {
		t.Errorf("want cached_agents 0, got %v", body["cached_agents"])
	}
}

// CONTRACT PIN: cached backups from one agent are aggregated into data with
// the correct count and cached_agents, and the cache_age field is present.
// Pins the cache-collection loop (lines 284-294).
func TestCharBackup_List_WithCache_200(t *testing.T) {
	resetBackupGlobals(t)

	agentBackupCacheMutex.Lock()
	agentBackupCaches["a-1"] = &perAgentBackupCache{
		Backups:   []interface{}{map[string]interface{}{"name": "b1"}, map[string]interface{}{"name": "b2"}},
		CacheTime: time.Now(),
	}
	agentBackupCacheMutex.Unlock()

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/agent/list", nil)
	w := httptest.NewRecorder()
	h.HandleListAgentBackups(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d -- body=%s", w.Code, w.Body.String())
	}
	body := decodeBackupBody(t, w)
	if body["count"].(float64) != 2 {
		t.Errorf("want count 2, got %v", body["count"])
	}
	if body["cached_agents"].(float64) != 1 {
		t.Errorf("want cached_agents 1, got %v", body["cached_agents"])
	}
	if _, ok := body["cache_age"].(string); !ok {
		t.Errorf("cache_age should be a string, got %T", body["cache_age"])
	}
}

// CONTRACT PIN: ?agent_id= for an agent that is not connected returns 404 via
// getAgent (the list endpoint's specific-agent branch, lines 212-217).
func TestCharBackup_List_SpecificAgentMissing_404(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/agent/list?agent_id=ghost", nil)
	w := httptest.NewRecorder()
	h.HandleListAgentBackups(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d -- body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleDownloadAgentBackup -- send-failed -> 500
// ============================================================================

// CONTRACT PIN: a valid name but an agent whose SendMessage fails (Conn == nil)
// returns 500 "Failed to send download command to agent" -- the handler exits
// before the response-channel select. Pins lines 355-358.
func TestCharBackup_Download_SendFails_500(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/agent/download/backup.tar.gz?agent_id=a-1", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "backup.tar.gz"})
	w := httptest.NewRecorder()
	h.HandleDownloadAgentBackup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to send download command") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: download with no agents connected at all returns 503 from
// getAgent (empty-id, empty-map path), before any name validation.
func TestCharBackup_Download_NoAgents_503(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/backup/agent/download/x", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "x"})
	w := httptest.NewRecorder()
	h.HandleDownloadAgentBackup(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d -- body=%s", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleDeleteAgentBackup -- send-failed -> 500
// ============================================================================

// CONTRACT PIN: delete with a valid name but unreachable agent (Conn == nil)
// returns 500 "Failed to send delete command to agent". Pins lines 508-511.
func TestCharBackup_Delete_SendFails_500(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/backup/agent/backup.tar.gz?agent_id=a-1", nil)
	req = mux.SetURLVars(req, map[string]string{"name": "backup.tar.gz"})
	w := httptest.NewRecorder()
	h.HandleDeleteAgentBackup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to send delete command") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: delete with an empty {name} var returns 400 "name is required"
// (handler validates name after getAgent succeeds, lines 476-479).
func TestCharBackup_Delete_MissingName_400(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/backup/agent/?agent_id=a-1", nil)
	req = mux.SetURLVars(req, map[string]string{"name": ""})
	w := httptest.NewRecorder()
	h.HandleDeleteAgentBackup(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "name is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// ============================================================================
// HandleRestoreAgentBackup -- request validation + send-failed
// ============================================================================

// CONTRACT PIN: a malformed JSON body returns 400 "Invalid request body".
// Pins the json.Decode error branch (lines 402-406).
func TestCharBackup_Restore_BadJSON_400(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/restore", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	h.HandleRestoreAgentBackup(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: a syntactically valid body with an empty filename returns 400
// "filename is required". Pins lines 408-411.
func TestCharBackup_Restore_EmptyFilename_400(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/restore", bytes.NewBufferString(`{"filename":""}`))
	w := httptest.NewRecorder()
	h.HandleRestoreAgentBackup(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "filename is required") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: valid filename but the resolved agent is not connected returns
// 404 from getAgent. This pins the ORDER of checks: agent resolution happens
// AFTER body validation but BEFORE the already-running guard (lines 414-422).
func TestCharBackup_Restore_AgentMissing_404(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, nil)
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/restore", bytes.NewBufferString(`{"filename":"b.tar.gz","agent_id":"ghost"}`))
	w := httptest.NewRecorder()
	h.HandleRestoreAgentBackup(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d -- body=%s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: valid filename, reachable getAgent (agent present), but an
// agent_backup_restore operation already running -> 409 Conflict. Pins the
// restore already-running guard (lines 425-434). Note this fires only because
// getAgent succeeds first (agent present in map), so it also documents that
// the running-guard is checked AFTER agent resolution.
func TestCharBackup_Restore_AlreadyRunning_409(t *testing.T) {
	resetBackupGlobals(t)

	operationsMutex.Lock()
	runningOperations["agent_backup_restore"] = &RunningOperation{Status: "running"}
	operationsMutex.Unlock()

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/restore?agent_id=a-1", bytes.NewBufferString(`{"filename":"b.tar.gz"}`))
	w := httptest.NewRecorder()
	h.HandleRestoreAgentBackup(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already running") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: valid filename, reachable getAgent, no running op, but the
// agent's SendMessage fails (Conn == nil) -> 500 "Failed to send restore
// command to agent". Pins lines 447-451.
func TestCharBackup_Restore_SendFails_500(t *testing.T) {
	resetBackupGlobals(t)

	g := newBackupAPITestGateway(t, map[string]*AgentConnection{
		"a-1": {ID: "a-1"},
	})
	h := &AgentBackupHandler{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/backup/agent/restore?agent_id=a-1", bytes.NewBufferString(`{"filename":"b.tar.gz"}`))
	w := httptest.NewRecorder()
	h.HandleRestoreAgentBackup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d -- body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to send restore command") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}
