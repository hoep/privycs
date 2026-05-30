package main

// Coverage tests for ipsec_overlay_client_routing_api.go validation
// branches that return BEFORE any DB call (Phase F-250).
//
// Each handler does strconv.Atoi(id) first; non-numeric id short-
// circuits with 400 and a bare &Gateway{} never reaches the dbManager
// access on the next line.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleAssignIPSecConnectionRouting
// ---------------------------------------------------------------------------

func TestHandleAssignIPSecConnectionRouting_BadConnID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAssignIPSecConnectionRouting_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAssignIPSecConnectionRouting_MissingExitID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleAssignIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "exit_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleRemoveIPSecConnectionRouting
// ---------------------------------------------------------------------------

func TestHandleRemoveIPSecConnectionRouting_BadConnID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRemoveIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetIPSecConnectionRouting
// ---------------------------------------------------------------------------

func TestHandleGetIPSecConnectionRouting_BadConnID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecConnectionRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleListIPSecBypassNetworks
// ---------------------------------------------------------------------------

func TestHandleListIPSecBypassNetworks_BadConnID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleListIPSecBypassNetworks(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleAddIPSecBypassNetwork
// ---------------------------------------------------------------------------

func TestHandleAddIPSecBypassNetwork_BadConnID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleAddIPSecBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleDeleteIPSecBypassNetwork
// ---------------------------------------------------------------------------

func TestHandleDeleteIPSecBypassNetwork_BadConnID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"id":        "abc",
		"networkId": "1",
	})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecBypassNetwork(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
