package main

// Coverage tests for HandleGetInterfaceByID (Phase F-205).
//
// Covers the bad-ID validation branch. The happy-path SELECT chain
// across 3 protocol tables needs full DB fixturing and is exercised
// by integration tests.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleGetInterfaceByID_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleGetInterfaceByID(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid interface ID") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}
