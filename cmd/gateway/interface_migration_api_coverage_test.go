package main

// Coverage tests for the interface-migration HTTP handlers in
// interface_migration_api.go.
//
// These tests drive the handlers via httptest + sqlmock only; no real
// database, network, agent WebSocket, or shell-out is touched. They exercise
// the early-return validation and DB-error branches that are reachable
// WITHOUT a live migrationService (handlers that immediately delegate to the
// migrationService -- Jobs/JobStatus/Rollback -- are intentionally not
// exercised because the test Gateway has a nil migrationService).
//
// Helper/test names use the unique "imc" prefix to avoid clashing with the
// shared helpers (newHandlerCovGateway, covWithClaims, newSQLMockDBManager).

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// imcNewGateway builds a Gateway whose connectionPool resolves to a mocked
// *sql.DB. migrationService is left nil on purpose; only handlers that do not
// dereference it before their reachable branch are tested.
func imcNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

func imcDecode(t *testing.T, rr *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var body map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("response body not JSON: %v (body=%q)", err, rr.Body.String())
	}
	return body
}

// ---------------------------------------------------------------------------
// HandleMigrationPreview -- invalid JSON body -> 400
// ---------------------------------------------------------------------------

func TestIMCMigrationPreviewBadBody(t *testing.T) {
	g, _ := imcNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/preview",
		bytes.NewBufferString("{not json"))
	rr := httptest.NewRecorder()

	g.HandleMigrationPreview(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	body := imcDecode(t, rr)
	if body["success"] != false {
		t.Fatalf("expected success=false, got %v", body["success"])
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationExecute -- invalid JSON body -> 400
// ---------------------------------------------------------------------------

func TestIMCMigrationExecuteBadBody(t *testing.T) {
	g, _ := imcNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/execute",
		bytes.NewBufferString("}}}"))
	rr := httptest.NewRecorder()

	g.HandleMigrationExecute(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	if imcDecode(t, rr)["success"] != false {
		t.Fatalf("expected success=false")
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationRedeploy -- completed job not found -> 404
// ---------------------------------------------------------------------------

func TestIMCMigrationRedeployJobNotFound(t *testing.T) {
	g, mock := imcNewGateway(t)
	mock.ExpectQuery(`SELECT source_agent_id, target_agent_id, protocol, target_interface_id`).
		WithArgs("job-x").
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/job-x/redeploy", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "job-x"})
	rr := httptest.NewRecorder()

	g.HandleMigrationRedeploy(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationRedeploy -- unsupported protocol -> 400 (does NOT touch service)
// ---------------------------------------------------------------------------

func TestIMCMigrationRedeployUnsupportedProtocol(t *testing.T) {
	g, mock := imcNewGateway(t)
	rows := sqlmock.NewRows([]string{"source_agent_id", "target_agent_id", "protocol", "target_interface_id"}).
		AddRow("src-agent", "tgt-agent", "ipsec", 7)
	mock.ExpectQuery(`SELECT source_agent_id, target_agent_id, protocol, target_interface_id`).
		WithArgs("job-ipsec").
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/job-ipsec/redeploy", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "job-ipsec"})
	rr := httptest.NewRecorder()

	g.HandleMigrationRedeploy(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
	body := imcDecode(t, rr)
	if msg, _ := body["message"].(string); !strings.Contains(msg, "unsupported protocol") {
		t.Fatalf("expected unsupported-protocol message, got %q", msg)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationCancel -- job not found (sql.ErrNoRows) -> 404
// ---------------------------------------------------------------------------

func TestIMCMigrationCancelNotFound(t *testing.T) {
	g, mock := imcNewGateway(t)
	mock.ExpectQuery(`SELECT status FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/migration/missing", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "missing"})
	rr := httptest.NewRecorder()

	g.HandleMigrationCancel(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationCancel -- lookup error (not ErrNoRows) -> 500
// ---------------------------------------------------------------------------

func TestIMCMigrationCancelLookupError(t *testing.T) {
	g, mock := imcNewGateway(t)
	mock.ExpectQuery(`SELECT status FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("boom").
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/migration/boom", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "boom"})
	rr := httptest.NewRecorder()

	g.HandleMigrationCancel(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on lookup error, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationCancel -- in-progress job -> 409 conflict
// ---------------------------------------------------------------------------

func TestIMCMigrationCancelInProgressConflict(t *testing.T) {
	g, mock := imcNewGateway(t)
	mock.ExpectQuery(`SELECT status FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("running-job").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("deploying"))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/migration/running-job", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "running-job"})
	rr := httptest.NewRecorder()

	g.HandleMigrationCancel(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationCancel -- deletable history record -> 200
// ---------------------------------------------------------------------------

func TestIMCMigrationCancelDeletesCompleted(t *testing.T) {
	g, mock := imcNewGateway(t)
	mock.ExpectQuery(`SELECT status FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("done-job").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("completed"))
	mock.ExpectExec(`DELETE FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("done-job").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/migration/done-job", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "done-job"})
	rr := httptest.NewRecorder()

	g.HandleMigrationCancel(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (body=%s)", rr.Code, rr.Body.String())
	}
	if imcDecode(t, rr)["success"] != true {
		t.Fatalf("expected success=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleMigrationCancel -- DELETE fails -> 500
// ---------------------------------------------------------------------------

func TestIMCMigrationCancelDeleteError(t *testing.T) {
	g, mock := imcNewGateway(t)
	mock.ExpectQuery(`SELECT status FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("bad-del").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("failed"))
	mock.ExpectExec(`DELETE FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("bad-del").
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/migration/bad-del", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad-del"})
	rr := httptest.NewRecorder()

	g.HandleMigrationCancel(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rr.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}
