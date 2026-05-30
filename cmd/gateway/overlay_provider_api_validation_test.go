package main

// Coverage tests for overlay_provider_api.go validation branches
// that return BEFORE the use case Execute call (Phase F-264).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func newOverlayProviderHandler() *OverlayProviderAPIHandler {
	return &OverlayProviderAPIHandler{}
}

// ---------------------------------------------------------------------------
// HandleImportProvider
// ---------------------------------------------------------------------------

func TestHandleImportProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleImportProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleActivateProvider
// ---------------------------------------------------------------------------

func TestHandleActivateProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.HandleActivateProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleHealthCheckProvider
// ---------------------------------------------------------------------------

func TestHandleHealthCheckProvider_BadUUID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleHealthCheckProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteProvider
// ---------------------------------------------------------------------------

func TestHandleDeleteProvider_BadUUID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayProviderHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleDeleteProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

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
