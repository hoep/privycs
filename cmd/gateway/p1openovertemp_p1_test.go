package main

// Coverage tests for openvpn_overlay_template_api_handlers.go (Phase P1
// batch).
//
// Covered HTTP handlers: HandleGetOpenVPNOverlayExitTemplate,
// HandleListOpenVPNOverlayExitTemplatesByProvider,
// HandleCreateOpenVPNOverlayExitTemplate,
// HandleUpdateOpenVPNOverlayExitTemplate,
// HandleDeleteOpenVPNOverlayExitTemplate.
//
// Bad-ID/bad-JSON/missing-field validation branches return before any DB
// access and are exercised against a zero-value *Gateway. The DB-error
// branches (repository calls against an unconfigured sqlmock DB always
// fail, and the repository's "not found" sentinel error text never
// matches a generic sqlmock error) are exercised against the shared
// newSQLMockDBManager helper.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestP1OpenOverTemp_HandleGetOpenVPNOverlayExitTemplate_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleGetOpenVPNOverlayExitTemplate_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1OpenOverTemp_HandleListOpenVPNOverlayExitTemplatesByProvider_BadProviderID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "abc"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplatesByProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleListOpenVPNOverlayExitTemplatesByProvider_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"provider_id": "1"})
	w := httptest.NewRecorder()
	g.HandleListOpenVPNOverlayExitTemplatesByProvider(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1OpenOverTemp_HandleCreateOpenVPNOverlayExitTemplate_BadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleCreateOpenVPNOverlayExitTemplate_MissingFields(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleUpdateOpenVPNOverlayExitTemplate_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleUpdateOpenVPNOverlayExitTemplate_BadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleDeleteOpenVPNOverlayExitTemplate_BadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1OpenOverTemp_HandleDeleteOpenVPNOverlayExitTemplate_DBError(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNOverlayExitTemplate(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}
