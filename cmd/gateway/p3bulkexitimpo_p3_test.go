package main

// Coverage for cmd/gateway/bulk_exit_import_retry.go:
//   bulkReactivate (pure dispatch by protocol), activateOpenVPNOverlayExitByID
//   (PURE), HandleRetryBulkExitImport (HTTP).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

func p3BulkExitImpoNewGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
}

// --- bulkReactivate ---

func TestP3BulkExitImpoBulkReactivateUnsupportedProtocol(t *testing.T) {
	g := &Gateway{}
	err := g.bulkReactivate(context.Background(), bulkJobMeta{Protocol: "carrier-pigeon"}, 1)
	if err == nil {
		t.Fatal("expected error for unsupported protocol, got nil")
	}
}

func TestP3BulkExitImpoBulkReactivateOpenVPNDBError(t *testing.T) {
	g := p3BulkExitImpoNewGateway(t)
	err := g.bulkReactivate(context.Background(), bulkJobMeta{Protocol: "openvpn"}, 42)
	if err == nil {
		t.Fatal("expected error from unmocked DB load of the OpenVPN exit, got nil")
	}
}

// --- activateOpenVPNOverlayExitByID ---

func TestP3BulkExitImpoActivateOpenVPNOverlayExitByIDDBError(t *testing.T) {
	g := p3BulkExitImpoNewGateway(t)
	err := g.activateOpenVPNOverlayExitByID(context.Background(), 42)
	if err == nil {
		t.Fatal("expected error from unmocked DB load of the exit, got nil")
	}
}

// --- HandleRetryBulkExitImport ---

func TestP3BulkExitImpoHandleRetryBulkExitImportInvalidJobID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/bulk-import/abc/retry", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleRetryBulkExitImport(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3BulkExitImpoHandleRetryBulkExitImportDBError(t *testing.T) {
	g := p3BulkExitImpoNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/bulk-import/1/retry", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleRetryBulkExitImport(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
