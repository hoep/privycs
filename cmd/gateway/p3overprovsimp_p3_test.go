package main

// Coverage for cmd/gateway/overlay_providers_simplified_api.go HTTP handlers:
//   HandleSelectBestProvider, HandleGetRoutingRules, HandleSyncOverlayStatus.
//
// Only the branches reachable BEFORE or exactly AT the first DB call are
// exercised: malformed JSON body, missing/invalid query params, and the
// DB-error path via a sqlmock-backed *sql.DB with no expectations
// registered (any query against it errors out). namespaceManager,
// policyRouter and historyHandler are left nil since none of the three
// handlers under test reach them on these branches.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p3OverProvSimpNewAPI builds a *SimplifiedOverlayProviderAPI whose getDB
// returns a sqlmock database with no expectations registered, so any query
// against it errors out (exercising the handler's DB-error branch).
func p3OverProvSimpNewAPI(t *testing.T) *SimplifiedOverlayProviderAPI {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &SimplifiedOverlayProviderAPI{
		getDB: func() *sql.DB { return db },
	}
}

// --- HandleSelectBestProvider ---

func TestP3OverProvSimpHandleSelectBestProviderBadJSON(t *testing.T) {
	api := p3OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/select-provider",
		bytes.NewBufferString("not-json"))
	rec := httptest.NewRecorder()

	api.HandleSelectBestProvider(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3OverProvSimpHandleSelectBestProviderDBError(t *testing.T) {
	api := p3OverProvSimpNewAPI(t)
	body := `{"provider_interface_id":1,"policy":"lowest_latency"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/select-provider",
		bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	api.HandleSelectBestProvider(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// --- HandleGetRoutingRules ---

func TestP3OverProvSimpHandleGetRoutingRulesMissingInterfaceID(t *testing.T) {
	api := p3OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/routing-rules", nil)
	rec := httptest.NewRecorder()

	api.HandleGetRoutingRules(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3OverProvSimpHandleGetRoutingRulesInvalidInterfaceID(t *testing.T) {
	api := p3OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/routing-rules?interface_id=abc", nil)
	rec := httptest.NewRecorder()

	api.HandleGetRoutingRules(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestP3OverProvSimpHandleGetRoutingRulesDBError(t *testing.T) {
	api := p3OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/routing-rules?interface_id=1", nil)
	rec := httptest.NewRecorder()

	api.HandleGetRoutingRules(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

// --- HandleSyncOverlayStatus ---

func TestP3OverProvSimpHandleSyncOverlayStatusDBError(t *testing.T) {
	api := p3OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/sync-status", nil)
	rec := httptest.NewRecorder()

	api.HandleSyncOverlayStatus(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}
