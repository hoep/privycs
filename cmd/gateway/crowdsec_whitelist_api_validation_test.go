package main

// Coverage tests for crowdsec_whitelist_api.go input-validation
// branches that return BEFORE the repo call (Phase F-244).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// handleAddWhitelistEntry
// ---------------------------------------------------------------------------

func TestHandleAddWhitelistEntry_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleAddWhitelistEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: cidr_notation is validated by security.ValidateIPOrCIDR
// before any DB write. Garbage input -> clean 400 with "Invalid IP/CIDR".
func TestHandleAddWhitelistEntry_InvalidCIDR_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"cidr_notation":"definitely-not-an-ip","reason":"x"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleAddWhitelistEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid IP/CIDR") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// handleUpdateWhitelistEntry
// ---------------------------------------------------------------------------

func TestHandleUpdateWhitelistEntry_BadEntryID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1",
		"entry_id": "abc",
	})
	w := httptest.NewRecorder()
	g.handleUpdateWhitelistEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateWhitelistEntry_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1",
		"entry_id": "1",
	})
	w := httptest.NewRecorder()
	g.handleUpdateWhitelistEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUpdateWhitelistEntry_InvalidCIDR_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"cidr_notation":"bogus","reason":"x"}`
	req := httptest.NewRequest(http.MethodPut, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1",
		"entry_id": "1",
	})
	w := httptest.NewRecorder()
	g.handleUpdateWhitelistEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// handleDeleteWhitelistEntry
// ---------------------------------------------------------------------------

func TestHandleDeleteWhitelistEntry_BadEntryID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{
		"agent_id": "a-1",
		"entry_id": "abc",
	})
	w := httptest.NewRecorder()
	g.handleDeleteWhitelistEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
