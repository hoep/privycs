package main

// Coverage tests for openvpn_overlay_template_api_handlers.go
// validation branches that return BEFORE the repo call (Phase F-259).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleGetOpenVPNOverlayExitTemplate
// ---------------------------------------------------------------------------

func TestHandleGetOpenVPNOverlayExitTemplate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleListOpenVPNOverlayExitTemplatesByProvider
// ---------------------------------------------------------------------------

func TestHandleListOpenVPNOverlayExitTemplatesByProvider_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "abc"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplatesByProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleCreateOpenVPNOverlayExitTemplate
// ---------------------------------------------------------------------------

func TestHandleCreateOpenVPNOverlayExitTemplate_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateOpenVPNOverlayExitTemplate_MissingRequired_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "provider_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// Note: HandleListOpenVPNOverlayExitTemplates dereferences
// g.dbManager.GetDB() BEFORE checking the provider_id query
// parameter; covering the bad-filter branch would require a non-nil
// DatabaseManager. Skipped here to keep the test self-contained.
