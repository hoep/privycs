package main

// Coverage for cmd/gateway/interface_migration_api.go HTTP handlers:
//   HandleMigrationPreview, HandleMigrationExecute, HandleMigrationRollback.
//
// Preview/Execute's malformed-JSON branch returns before g.migrationService
// is ever touched, so a zero-value *Gateway is safe. Rollback needs a
// *MigrationService wired to a real (mocked) DB so its query fails and the
// handler's 400 error-JSON branch is exercised without a live database.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// --- HandleMigrationPreview ---

func TestP3InteMigrApiHandleMigrationPreviewBadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/preview", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	g.HandleMigrationPreview(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// --- HandleMigrationExecute ---

func TestP3InteMigrApiHandleMigrationExecuteBadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/execute", bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	g.HandleMigrationExecute(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

// --- HandleMigrationRollback ---

func TestP3InteMigrApiHandleMigrationRollbackDBError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	g := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}
	g.migrationService = &MigrationService{gateway: g}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/migration/x/rollback", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "job-1"})
	rec := httptest.NewRecorder()

	g.HandleMigrationRollback(rec, req)

	// The unmocked query inside Rollback() errors ("job not found: ..."),
	// which the handler renders as a 400 with a success:false JSON body.
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
