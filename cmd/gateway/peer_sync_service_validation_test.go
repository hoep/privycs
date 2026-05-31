package main

// Coverage tests for peer_sync_service.go validation branches
// (Phase F-310).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlePeerSync_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandlePeerSync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: base_peer_id and target_peer_id MUST differ.
// Syncing a peer to itself is a no-op operator mistake; reject up
// front rather than silently no-op'ing.
func TestHandlePeerSync_SameSourceTarget_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"base_peer_id":1,"target_peer_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandlePeerSync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "must differ") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandlePeerSync_MissingIDs_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandlePeerSync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
