package main

// Coverage tests for overlay_provider_api.go validation branches
// that return BEFORE the use case Execute call (Phase F-264).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newOverlayProviderHandler() *OverlayProviderAPIHandler {
	return &OverlayProviderAPIHandler{}
}

// ---------------------------------------------------------------------------
// HandleImportProvider
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// HandleActivateProvider
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// HandleHealthCheckProvider
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// HandleDeleteProvider
// ---------------------------------------------------------------------------

// ---------------------------------------------------------------------------
// HandleSetRoutingPolicy
// ---------------------------------------------------------------------------

func TestHandleSetRoutingPolicy_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleSetRoutingPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: fallback_provider_id MUST be a valid UUID when set.
// Garbage value is rejected before the use case Execute reaches the
// repo lookup -- avoids confusing "provider not found" downstream.
func TestHandleSetRoutingPolicy_BadFallbackUUID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	body := `{"interface_id":1,"fallback_provider_id":"garbage"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.HandleSetRoutingPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetRoutingPolicy
// ---------------------------------------------------------------------------

func TestHandleGetRoutingPolicy_MissingInterfaceID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.HandleGetRoutingPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetRoutingPolicy_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodGet, "/x?interface_id=abc", nil)
	w := httptest.NewRecorder()
	h.HandleGetRoutingPolicy(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSelectBestEndpoint
// ---------------------------------------------------------------------------

func TestHandleSelectBestEndpoint_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleSelectBestEndpoint(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
