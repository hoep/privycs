package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// p2OverProvSimpNewAPI builds a SimplifiedOverlayProviderAPI backed by a
// sqlmock DatabaseManager with no expectations registered, so downstream
// repository queries fail and exercise the handlers' documented error paths.
func p2OverProvSimpNewAPI(t *testing.T) *SimplifiedOverlayProviderAPI {
	t.Helper()
	gw := &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
	return NewSimplifiedOverlayProviderAPI(gw)
}

func TestP2OverProvSimpNewSimplifiedOverlayProviderAPI(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	if api == nil {
		t.Fatal("expected non-nil API")
	}
	if api.getDB == nil {
		t.Error("expected getDB closure to be set")
	}
	if api.namespaceManager == nil {
		t.Error("expected namespaceManager to be set")
	}
	if api.policyRouter == nil {
		t.Error("expected policyRouter to be set")
	}
	if api.historyHandler == nil {
		t.Error("expected historyHandler to be set")
	}
	if api.getDB() == nil {
		t.Error("expected getDB() to return a non-nil *sql.DB")
	}
}

func TestP2OverProvSimpSelectBestProviderBadJSON(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("{bad"))
	rec := httptest.NewRecorder()
	api.HandleSelectBestProvider(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for invalid JSON, got %d", rec.Code)
	}
}

func TestP2OverProvSimpSelectBestProviderDBError(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	body := `{"provider_interface_id":1,"policy":"lowest_latency"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	api.HandleSelectBestProvider(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on query failure, got %d", rec.Code)
	}
}

func TestP2OverProvSimpGetRoutingRulesMissingInterfaceID(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	api.HandleGetRoutingRules(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for missing interface_id, got %d", rec.Code)
	}
}

func TestP2OverProvSimpGetRoutingRulesInvalidInterfaceID(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/x?interface_id=abc", nil)
	rec := httptest.NewRecorder()
	api.HandleGetRoutingRules(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400 for non-numeric interface_id, got %d", rec.Code)
	}
}

func TestP2OverProvSimpGetRoutingRulesDBError(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodGet, "/x?interface_id=5", nil)
	rec := httptest.NewRecorder()
	api.HandleGetRoutingRules(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on query failure, got %d", rec.Code)
	}
}

func TestP2OverProvSimpSyncOverlayStatusDBError(t *testing.T) {
	api := p2OverProvSimpNewAPI(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	rec := httptest.NewRecorder()
	api.HandleSyncOverlayStatus(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on query failure, got %d", rec.Code)
	}
}
