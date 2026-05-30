package main

// Coverage tests for interface_twin_api.go input-validation
// branches (Phase F-254).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// HandleCreateInterfaceTwin
// ---------------------------------------------------------------------------

func TestHandleCreateInterfaceTwin_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateInterfaceTwin_MissingRequired_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "interface_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: cloning to the SAME agent is rejected -- the twin
// model is "one source, one clone, two agents". Same-agent twins
// would create immediate ip/route collisions.
func TestHandleCreateInterfaceTwin_SameSourceTarget_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_id":1,"source_agent_id":"a","target_agent_id":"a"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "must differ") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// CONTRACT PIN: protocol allow-list is exactly the 3 VPN types we
// implement. Default is wireguard if empty; unknown protocol -> 400.
func TestHandleCreateInterfaceTwin_UnknownProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_id":1,"source_agent_id":"a","target_agent_id":"b","protocol":"telepathy"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "wireguard") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleLinkInterfaceTwin
// ---------------------------------------------------------------------------

func TestHandleLinkInterfaceTwin_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleLinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleLinkInterfaceTwin_MissingIDs_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleLinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleLinkInterfaceTwin_SameSourceClone_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"source_interface_id":1,"clone_interface_id":1}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleLinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleLinkInterfaceTwin_UnknownProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"source_interface_id":1,"clone_interface_id":2,"protocol":"telepathy"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleLinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
