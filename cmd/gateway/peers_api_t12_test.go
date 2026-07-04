package main

// Coverage tests for peers_api.go (batch T12B).
//
// HandleUpdatePeer's NoDB/BadID branches already have tests in
// peers_api_validation_test.go. Not yet covered: the body-decode failure and
// the "peer not found" lookup failure that both occur AFTER the
// enforceNotManagedTwinClone guard. With a sqlmock DB that has zero
// expectations registered, resolveWGPeerInterface's underlying query fails,
// GetPeerInterfaceID returns an error (ignored) and interfaceID stays 0 --
// which makes isManagedTwinClone short-circuit to false before it ever
// issues a query, so the guard always lets the request through in this
// setup. That lets us reach the JSON-decode and peer-lookup branches
// deterministically without needing real twin/peer rows.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestT12BPeersApi_HandleUpdatePeer_BadJSON_400(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	gw.HandleUpdatePeer(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestT12BPeersApi_HandleUpdatePeer_PeerNotFound_404(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{"peer_name":"x"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	gw.HandleUpdatePeer(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d: %s", w.Code, w.Body.String())
	}
}
