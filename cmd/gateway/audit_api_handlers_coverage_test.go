package main

// Coverage tests for the audit API HTTP handlers in audit_api_handlers.go.
//
// All tests drive the handlers via httptest + sqlmock; no real database,
// network, exec or live agent is touched. Each handler is exercised on its
// happy path plus its reachable error branches (400 bad param, 404 not found,
// 500 DB error). Authenticated context is attached so logAuditQuery proceeds.
//
// Unique prefix for all helpers/tests in this file: auditCov*.

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// auditCovHandlers builds an AuditAPIHandlers whose logger is backed by a
// mocked *sql.DB. The authMiddle is nil because the tests invoke the handler
// methods directly (the middleware chain is exercised separately by the route
// registration test).
func auditCovHandlers(t *testing.T) (*AuditAPIHandlers, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	logger := NewAuditLogger(db)
	return NewAuditAPIHandlers(logger, nil), mock, db
}

// auditCovReqWithClaims attaches a minimal authenticated JWTClaims so that
// logAuditQuery (called by the handlers) does not short-circuit.
func auditCovReqWithClaims(r *http.Request) *http.Request {
	claims := &JWTClaims{UserID: "u-1", Email: "admin@test.local", Role: "admin"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

// auditCovEventColumns mirrors the 24-column SELECT in GetEventByID/QueryEvents.
var auditCovEventColumns = []string{
	"id", "command_id", "event_type", "event_category", "severity",
	"user_id", "username", "user_ip", "user_agent",
	"agent_id", "resource_type", "resource_id", "resource_name",
	"state_before", "state_after",
	"success", "error_message", "duration_ms",
	"metadata", "tags",
	"created_at", "retention_until", "archived_at", "deleted_at",
}

// auditCovTime is a fixed timestamp used for created_at / retention_until.
var auditCovTime = time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

// auditCovAddRow appends a single fully-populated audit_events row for the
// 24-column scan. tags is emitted as a postgres array literal.
func auditCovAddRow(rows *sqlmock.Rows, id uuid.UUID) *sqlmock.Rows {
	return rows.AddRow(
		id.String(), nil, "agent.connected", "security_event", "info",
		"u-9", "ops", nil, nil,
		nil, nil, nil, nil,
		nil, nil,
		true, nil, nil,
		nil, "{}",
		auditCovTime, auditCovTime, nil, nil,
	)
}

// ---------------------------------------------------------------------------
// HandleListEvents
// ---------------------------------------------------------------------------

func TestAuditCovHandleListEvents_OK(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	id := uuid.New()

	mock.ExpectQuery(`FROM audit_events`).
		WillReturnRows(auditCovAddRow(sqlmock.NewRows(auditCovEventColumns), id))
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM audit_events`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events?limit=10", nil))
	rec := httptest.NewRecorder()
	h.HandleListEvents(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp["success"] != true {
		t.Fatalf("expected success true, got %v", resp["success"])
	}
}

func TestAuditCovHandleListEvents_BadFilter(t *testing.T) {
	h, _, _ := auditCovHandlers(t)
	// limit out of range -> parseAuditFilter returns error -> 400
	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events?limit=99999", nil))
	rec := httptest.NewRecorder()
	h.HandleListEvents(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleListEvents_QueryError(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	mock.ExpectQuery(`FROM audit_events`).WillReturnError(sql.ErrConnDone)

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events", nil))
	rec := httptest.NewRecorder()
	h.HandleListEvents(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleListEvents_CountError(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM audit_events`).
		WillReturnRows(auditCovAddRow(sqlmock.NewRows(auditCovEventColumns), id))
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM audit_events`).WillReturnError(sql.ErrConnDone)

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events", nil))
	rec := httptest.NewRecorder()
	h.HandleListEvents(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetEvent
// ---------------------------------------------------------------------------

func TestAuditCovHandleGetEvent_OK(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM audit_events`).
		WithArgs(id).
		WillReturnRows(auditCovAddRow(sqlmock.NewRows(auditCovEventColumns), id))

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events/"+id.String(), nil))
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	rec := httptest.NewRecorder()
	h.HandleGetEvent(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleGetEvent_BadID(t *testing.T) {
	h, _, _ := auditCovHandlers(t)
	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events/not-a-uuid", nil))
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	rec := httptest.NewRecorder()
	h.HandleGetEvent(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleGetEvent_NotFound(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM audit_events`).WithArgs(id).WillReturnError(sql.ErrNoRows)

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/events/"+id.String(), nil))
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	rec := httptest.NewRecorder()
	h.HandleGetEvent(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetStatistics
// ---------------------------------------------------------------------------

func TestAuditCovHandleGetStatistics_OK(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	// calculateStatistics issues many COUNT(*) queries; match them all.
	mock.MatchExpectationsInOrder(false)
	for i := 0; i < 40; i++ {
		mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM audit_events`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(i))
	}

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/stats", nil))
	rec := httptest.NewRecorder()
	h.HandleGetStatistics(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleGetStatistics_Error(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	// First COUNT (total) errors -> 500.
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM audit_events`).WillReturnError(sql.ErrConnDone)

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/stats?start=2024-01-01T00:00:00Z&end=2024-01-02T00:00:00Z", nil))
	rec := httptest.NewRecorder()
	h.HandleGetStatistics(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleExportEvents
// ---------------------------------------------------------------------------

func TestAuditCovHandleExportEvents_JSON(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM audit_events`).
		WillReturnRows(auditCovAddRow(sqlmock.NewRows(auditCovEventColumns), id))

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/export?format=json", nil))
	rec := httptest.NewRecorder()
	h.HandleExportEvents(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected application/json, got %q", ct)
	}
}

func TestAuditCovHandleExportEvents_CSV(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM audit_events`).
		WillReturnRows(auditCovAddRow(sqlmock.NewRows(auditCovEventColumns), id))

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/export?format=csv", nil))
	rec := httptest.NewRecorder()
	h.HandleExportEvents(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/csv" {
		t.Fatalf("expected text/csv, got %q", ct)
	}
}

func TestAuditCovHandleExportEvents_InvalidFormat(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	mock.ExpectQuery(`FROM audit_events`).
		WillReturnRows(sqlmock.NewRows(auditCovEventColumns))

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/export?format=xml", nil))
	rec := httptest.NewRecorder()
	h.HandleExportEvents(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleExportEvents_BadFilter(t *testing.T) {
	h, _, _ := auditCovHandlers(t)
	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/export?command_id=not-a-uuid", nil))
	rec := httptest.NewRecorder()
	h.HandleExportEvents(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleExportEvents_QueryError(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	mock.ExpectQuery(`FROM audit_events`).WillReturnError(sql.ErrConnDone)

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodGet, "/api/v1/audit/export", nil))
	rec := httptest.NewRecorder()
	h.HandleExportEvents(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleCleanupExpired
// ---------------------------------------------------------------------------

func TestAuditCovHandleCleanupExpired_OK(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	mock.ExpectQuery(`cleanup_expired_audit_events`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodPost, "/api/v1/audit/cleanup", nil))
	rec := httptest.NewRecorder()
	h.HandleCleanupExpired(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestAuditCovHandleCleanupExpired_Error(t *testing.T) {
	h, mock, _ := auditCovHandlers(t)
	mock.ExpectQuery(`cleanup_expired_audit_events`).WillReturnError(sql.ErrConnDone)

	req := auditCovReqWithClaims(httptest.NewRequest(http.MethodPost, "/api/v1/audit/cleanup", nil))
	rec := httptest.NewRecorder()
	h.HandleCleanupExpired(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// RegisterRoutes (smoke) + parseTimeRange
// ---------------------------------------------------------------------------

func TestAuditCovRegisterRoutes(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	am := &AuthMiddleware{}
	h := NewAuditAPIHandlers(NewAuditLogger(db), am)
	r := mux.NewRouter()
	h.RegisterRoutes(r) // must not panic
}
