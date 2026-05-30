package main

// Coverage tests for interface_twin_lifecycle_api.go validation
// branches (Phase F-255).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ---------------------------------------------------------------------------
// HandleGetInterfaceTwinStatus
// ---------------------------------------------------------------------------

func TestHandleGetInterfaceTwinStatus_MissingCloneID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleGetInterfaceTwinStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleUnlinkInterfaceTwin
// ---------------------------------------------------------------------------

func TestHandleUnlinkInterfaceTwin_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleUnlinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUnlinkInterfaceTwin_MissingCloneID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleUnlinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleUnlinkInterfaceTwin_UnknownProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"clone_interface_id":1,"protocol":"telepathy"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleUnlinkInterfaceTwin(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleSetInterfaceTwinAutosync
// ---------------------------------------------------------------------------

func TestHandleSetInterfaceTwinAutosync_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleSetInterfaceTwinAutosync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetInterfaceTwinAutosync_MissingCloneID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleSetInterfaceTwinAutosync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleSetInterfaceTwinAutosync_UnknownProtocol_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"clone_interface_id":1,"protocol":"telepathy"}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleSetInterfaceTwinAutosync(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
