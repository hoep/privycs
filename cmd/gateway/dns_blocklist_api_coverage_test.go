package main

// Coverage tests for the DNS blocklist HTTP handlers in dns_blocklist_api.go.
//
// Driven via httptest + sqlmock; no real database, network, or agent WebSocket
// is touched. The handlers are DNSAPIHandler methods, constructed with a getDB
// closure over a sqlmock *sql.DB. PushDNSBlocklistConfigToAgent is exercised on
// its "agent not connected" early-return only (g.agents empty), so no live
// SendMessage occurs.
//
// Branches covered:
//   - 400 invalid agent_id (GET + PUT)
//   - 400 bad JSON body (PUT)
//   - 500 DB error (GET retrieve, PUT upsert)
//   - 200 happy path (GET defaults via ErrNoRows, GET existing row, PUT upsert)
//
// Unique names: dnsBLCov* helpers, TestDNSBLCov* tests. Distinct from the
// dnsCov* helpers in dns_api_coverage_test.go.

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// dnsBLCovHandler builds a DNSAPIHandler backed by the supplied sqlmock DB.
// NewDNSAPIHandler calls getDB() once in its constructor, so the closure must
// return a non-nil *sql.DB.
func dnsBLCovHandler(db *sql.DB) *DNSAPIHandler {
	return NewDNSAPIHandler(func() *sql.DB { return db }, nil)
}

// dnsBLCovMock returns a fresh sqlmock DB + mock with no registered
// expectations unless the test adds them.
func dnsBLCovMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// ===========================================================================
// HandleGetDNSBlocklist
// ===========================================================================

func TestDNSBLCovGet_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	h := dnsBLCovHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/x/dns/blocklist", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "bad id"}) // space is invalid
	w := httptest.NewRecorder()
	h.HandleGetDNSBlocklist(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDNSBLCovGet_DBError_500(t *testing.T) {
	db, mock := dnsBLCovMock(t)
	h := dnsBLCovHandler(db)
	mock.ExpectQuery(`FROM dns_blocklist_config`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/agent-1/dns/blocklist", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetDNSBlocklist(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDNSBLCovGet_Defaults_200(t *testing.T) {
	db, mock := dnsBLCovMock(t)
	h := dnsBLCovHandler(db)
	// No row yet -> getDNSBlocklistConfig returns defaults, handler returns 200.
	mock.ExpectQuery(`FROM dns_blocklist_config`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/agent-1/dns/blocklist", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetDNSBlocklist(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("expected success envelope, got %s", w.Body.String())
	}
}

func TestDNSBLCovGet_ExistingRow_200(t *testing.T) {
	db, mock := dnsBLCovMock(t)
	h := dnsBLCovHandler(db)
	mock.ExpectQuery(`FROM dns_blocklist_config`).
		WillReturnRows(sqlmock.NewRows([]string{"enabled", "sources", "update_frequency", "custom_sources", "allowlist_domains"}).
			AddRow(true, "stevenblack,malware", "12h", "", ""))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sites/agent-1/dns/blocklist", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleGetDNSBlocklist(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "stevenblack") {
		t.Errorf("expected sources in body, got %s", w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateDNSBlocklist
// ===========================================================================

func TestDNSBLCovUpdate_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	h := dnsBLCovHandler(nil)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/sites/x/dns/blocklist", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""}) // empty agent_id
	w := httptest.NewRecorder()
	h.HandleUpdateDNSBlocklist(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDNSBLCovUpdate_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := dnsBLCovHandler(nil)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/sites/agent-1/dns/blocklist",
		strings.NewReader("{not valid json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSBlocklist(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDNSBLCovUpdate_UpsertError_500(t *testing.T) {
	db, mock := dnsBLCovMock(t)
	h := dnsBLCovHandler(db)
	mock.ExpectExec(`INSERT INTO dns_blocklist_config`).
		WillReturnError(sqlmock.ErrCancelled)

	body := strings.NewReader(`{"enabled":true,"sources":"stevenblack","update_frequency":"1d"}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/sites/agent-1/dns/blocklist", body)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSBlocklist(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestDNSBLCovUpdate_Happy_200(t *testing.T) {
	db, mock := dnsBLCovMock(t)
	// gateway is nil -> handler skips the agent push entirely (h.gateway != nil guard).
	h := dnsBLCovHandler(db)
	mock.ExpectExec(`INSERT INTO dns_blocklist_config`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	// Empty sources/frequency -> handler applies defaults before upsert.
	body := strings.NewReader(`{"enabled":true,"sources":"","update_frequency":""}`)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/sites/agent-1/dns/blocklist", body)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	h.HandleUpdateDNSBlocklist(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("expected success envelope, got %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===========================================================================
// PushDNSBlocklistConfigToAgent -- agent-not-connected early return
// ===========================================================================

func TestDNSBLCovPush_AgentNotConnected_NoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}}
	// No agent registered: the function logs a warning and returns BEFORE
	// DispatchTrackedCommand, so it needs no commandTracker and touches no
	// database. Must not panic.
	g.PushDNSBlocklistConfigToAgent(context.Background(), "agent-1", &DNSBlocklistConfig{
		AgentID:         "agent-1",
		Enabled:         true,
		Sources:         "stevenblack",
		UpdateFrequency: "1d",
	})
}
