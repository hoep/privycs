package main

// Coverage tests for peer_clone_move_api.go validation branches
// (Phase F-272).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlePeerCloneMovePreview_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: validateCloneMoveRequest enforces the contract --
// empty body fails. The exact error wording propagates from
// validateCloneMoveRequest so we just assert the 400.
func TestHandlePeerCloneMovePreview_InvalidRequest_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMovePreview(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandlePeerCloneMoveExecute_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandlePeerCloneMoveExecute_InvalidRequest_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandlePeerCloneMoveExecute(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
