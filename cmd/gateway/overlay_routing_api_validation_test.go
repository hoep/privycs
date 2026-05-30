package main

// Coverage tests for overlay_routing_api.go validation branches
// (Phase F-267).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func newOverlayRoutingHandler() *OverlayRoutingAPIHandler {
	return &OverlayRoutingAPIHandler{}
}

// ---------------------------------------------------------------------------
// HandleLinkRoutingInterfaces
// ---------------------------------------------------------------------------

func TestHandleLinkRoutingInterfaces_BadID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleLinkRoutingInterfaces_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: routing_interface_ids parser rejects non-UUID
// elements before any DB lookup. Bad UUID -> 400 with parser error.
func TestHandleLinkRoutingInterfaces_BadProviderID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	body := `{"routing_interface_ids":["garbage"]}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleLinkRoutingInterfaces_BadCurrentProviderID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	body := `{"current_provider_id":"garbage"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleLinkRoutingInterfaces(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUnlinkRoutingInterface
// ---------------------------------------------------------------------------

func TestHandleUnlinkRoutingInterface_BadID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"id":          "abc",
		"provider_id": "11111111-1111-1111-1111-111111111111",
	})
	w := httptest.NewRecorder()
	h.HandleUnlinkRoutingInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUnlinkRoutingInterface_BadProviderUUID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"id":          "1",
		"provider_id": "not-a-uuid",
	})
	w := httptest.NewRecorder()
	h.HandleUnlinkRoutingInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleConfigureGeoRules
// ---------------------------------------------------------------------------

func TestHandleConfigureGeoRules_BadID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleConfigureGeoRules(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleConfigureGeoRules_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleConfigureGeoRules(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleListGeoRules
// ---------------------------------------------------------------------------

func TestHandleListGeoRules_BadID_400(t *testing.T) {
	t.Parallel()
	h := newOverlayRoutingHandler()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleListGeoRules(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
