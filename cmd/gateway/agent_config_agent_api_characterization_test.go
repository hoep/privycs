package main

// Characterization tests pinning the DB-touching behaviour of the
// agent-facing config handlers in agent_config_agent_api.go. The existing
// tests only cover bad-JSON guards + pure helper functions; these add the
// happy / not-found / db-error branches as a refactor safety net (current
// behaviour, not aspirational).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func newConfigAgentTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

// --- handleGetDesiredState ---

func TestCharGetDesiredState_Happy_200(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	rows := sqlmock.NewRows([]string{
		"id", "agent_id", "module_name", "module_version",
		"desired_state", "status", "auto_apply", "created_at", "updated_at",
	}).AddRow(1, "a1", "wireguard", 3, []byte(`{"k":"v"}`), "active", true, time.Now(), time.Now())
	mock.ExpectQuery("FROM agent_config_modules").WithArgs("a1", "wireguard").WillReturnRows(rows)
	mock.ExpectExec("UPDATE agent_configurations SET last_seen").WithArgs("a1").WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()
	g.handleGetDesiredState(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte(`"module_name":"wireguard"`)) {
		t.Errorf("module not echoed: %s", w.Body.String())
	}
}

func TestCharGetDesiredState_NotFound_404(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	mock.ExpectQuery("FROM agent_config_modules").WithArgs("a1", "wireguard").WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()
	g.handleGetDesiredState(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", w.Code)
	}
}

func TestCharGetDesiredState_DBError_500(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	mock.ExpectQuery("FROM agent_config_modules").WithArgs("a1", "wireguard").WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()
	g.handleGetDesiredState(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- handleReportActualState ---

func TestCharReportActualState_Happy_200(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	mock.ExpectExec("UPDATE agent_config_modules").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO agent_apply_actions").WillReturnResult(sqlmock.NewResult(1, 1))

	body, _ := json.Marshal(ReportActualStateRequest{
		ModuleName: "wireguard", ApplyStatus: "success", ActualState: json.RawMessage(`{}`),
	})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()
	g.handleReportActualState(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestCharReportActualState_UpdateError_500(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	// UPDATE fails -> 500, and the apply-action INSERT is never reached.
	mock.ExpectExec("UPDATE agent_config_modules").WillReturnError(errors.New("boom"))

	body, _ := json.Marshal(ReportActualStateRequest{
		ModuleName: "wireguard", ApplyStatus: "success", ActualState: json.RawMessage(`{}`),
	})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1", "module": "wireguard"})
	w := httptest.NewRecorder()
	g.handleReportActualState(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d", w.Code)
	}
}

// --- handleReportDrift ---

func TestCharReportDrift_Happy_200(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	mock.ExpectExec("INSERT INTO agent_config_drift").WillReturnResult(sqlmock.NewResult(1, 1))
	// len(DriftItems) > 0 -> module status is flagged drift_detected.
	mock.ExpectExec("UPDATE agent_config_modules").WillReturnResult(sqlmock.NewResult(0, 1))

	body, _ := json.Marshal(ReportDriftRequest{
		ModuleName: "wireguard",
		DriftItems: []DriftItem{{
			DriftType: "modified", ResourceType: "file", ResourcePath: "/etc/x",
			ExpectedValue: json.RawMessage(`"a"`), ActualValue: json.RawMessage(`"b"`),
		}},
		DetectedAt: time.Now(),
	})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()
	g.handleReportDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte(`"drift_count":1`)) {
		t.Errorf("drift_count not 1: %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// A drift-item INSERT error is only logged; the handler still returns 200
// (lenient agent-report contract -- pinned as current behaviour).
func TestCharReportDrift_InsertError_Still200(t *testing.T) {
	g, mock := newConfigAgentTestGateway(t)
	mock.ExpectExec("INSERT INTO agent_config_drift").WillReturnError(errors.New("boom"))
	mock.ExpectExec("UPDATE agent_config_modules").WillReturnResult(sqlmock.NewResult(0, 1))

	body, _ := json.Marshal(ReportDriftRequest{
		ModuleName: "wireguard",
		DriftItems: []DriftItem{{DriftType: "modified", ResourceType: "file", ResourcePath: "/etc/x"}},
		DetectedAt: time.Now(),
	})
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a1"})
	w := httptest.NewRecorder()
	g.handleReportDrift(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("drift insert error should still be 200, got %d", w.Code)
	}
}
