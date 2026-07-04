package main

// Coverage tests for wireguard_peer_create.go (batch T12B).
//
// handleCreateWireGuardPeer previously had zero direct handler tests (only
// route registration was covered). These tests drive the cheap validation
// guards that return before any agent/keypair work, plus the DB-error path
// for "interface not found" using a sqlmock DB with zero expectations
// registered (Strategy 1).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestT12BWGPeerCreate_BadInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"interface_id": "abc"})
	w := httptest.NewRecorder()
	g.handleCreateWireGuardPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestT12BWGPeerCreate_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	g.handleCreateWireGuardPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestT12BWGPeerCreate_MissingPeerName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"allowed_ips":["10.0.0.5/32"]}`))
	req = mux.SetURLVars(req, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	g.handleCreateWireGuardPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestT12BWGPeerCreate_InvalidPeerNameChars_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"peer_name":"<script>","allowed_ips":["10.0.0.5/32"]}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	g.handleCreateWireGuardPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestT12BWGPeerCreate_MissingAllowedIPs_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"peer_name":"laptop"}`))
	req = mux.SetURLVars(req, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	g.handleCreateWireGuardPeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestT12BWGPeerCreate_InterfaceNotFound_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	body := `{"peer_name":"laptop","allowed_ips":["10.0.0.5/32"]}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"interface_id": "1"})
	w := httptest.NewRecorder()
	g.handleCreateWireGuardPeer(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}
