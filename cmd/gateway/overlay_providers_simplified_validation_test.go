package main

// Coverage tests for overlay_providers_simplified_api.go validation
// branches that return BEFORE any DB call (Phase F-236).
//
// A bare &SimplifiedOverlayProviderAPI{} is sufficient because the
// asserted branches all return before getDB() is dereferenced.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func newSimpProviderAPI() *SimplifiedOverlayProviderAPI {
	return &SimplifiedOverlayProviderAPI{}
}

// ---------------------------------------------------------------------------
// HandleGetProviderPeer
// ---------------------------------------------------------------------------

func TestHandleGetProviderPeer_BadPeerID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	w := httptest.NewRecorder()
	api.HandleGetProviderPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleActivateProviderPeer
// ---------------------------------------------------------------------------

func TestHandleActivateProviderPeer_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	api.HandleActivateProviderPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeactivateProviderPeer
// ---------------------------------------------------------------------------

func TestHandleDeactivateProviderPeer_BadPeerID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	w := httptest.NewRecorder()
	api.HandleDeactivateProviderPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUpdateProviderPeer
// ---------------------------------------------------------------------------

func TestHandleUpdateProviderPeer_BadPeerID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	w := httptest.NewRecorder()
	api.HandleUpdateProviderPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateProviderPeer_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"peer_id": "1"})
	w := httptest.NewRecorder()
	api.HandleUpdateProviderPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSelectBestProvider
// ---------------------------------------------------------------------------

func TestHandleSelectBestProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	api.HandleSelectBestProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSetRoutingRule
// ---------------------------------------------------------------------------

func TestHandleSetRoutingRule_BadJSON_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	api.HandleSetRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: exactly one of peer_id / peer_country_code MUST be
// set. Both empty -> 400 (no target). Both set -> 400 (ambiguous).
func TestHandleSetRoutingRule_NeitherSet_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	api.HandleSetRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exactly one") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleSetRoutingRule_BothSet_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	body := `{"peer_id": 1, "peer_country_code": "AT"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	api.HandleSetRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetRoutingRules
// ---------------------------------------------------------------------------

func TestHandleGetRoutingRules_MissingInterfaceID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	api.HandleGetRoutingRules(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetRoutingRules_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodGet,
		"/x?interface_id=abc", nil)
	w := httptest.NewRecorder()
	api.HandleGetRoutingRules(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteRoutingRule
// ---------------------------------------------------------------------------

func TestHandleDeleteRoutingRule_BadRuleID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"rule_id": "abc"})
	w := httptest.NewRecorder()
	api.HandleDeleteRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleHealthCheckProviderPeer
// ---------------------------------------------------------------------------

func TestHandleHealthCheckProviderPeer_BadPeerID_400(t *testing.T) {
	t.Parallel()
	api := newSimpProviderAPI()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"peer_id": "abc"})
	w := httptest.NewRecorder()
	api.HandleHealthCheckProviderPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
