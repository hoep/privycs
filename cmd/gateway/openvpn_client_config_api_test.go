package main

// Coverage tests for openvpn_client_config_api.go (Phase F-221).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// bytesBuffer
// ============================================================================

// CONTRACT PIN: bytesBuffer is a minimal io.Writer implementation.
// Write appends to the internal slice and returns the byte count.
func TestBytesBuffer_WriteAndBytes(t *testing.T) {
	t.Parallel()
	b := &bytesBuffer{}
	n, err := b.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if n != 5 {
		t.Errorf("Write count: got %d want 5", n)
	}
	n, _ = b.Write([]byte(" world"))
	if n != 6 {
		t.Errorf("second Write count: got %d want 6", n)
	}
	if string(b.Bytes()) != "hello world" {
		t.Errorf("buffered bytes: got %q", string(b.Bytes()))
	}
}

func TestBytesBuffer_EmptyBytesReturnsNilOrEmpty(t *testing.T) {
	t.Parallel()
	b := &bytesBuffer{}
	got := b.Bytes()
	if len(got) != 0 {
		t.Errorf("fresh buffer should be empty, got %v", got)
	}
}

// ============================================================================
// Handler bad-ID branches
// ============================================================================

func TestHandleDownloadOpenVPNClientConfig_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDownloadOpenVPNClientConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetOpenVPNClientQRCode_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClientQRCode(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetUserOpenVPNConfig_MissingUserID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": ""})
	w := httptest.NewRecorder()
	g.HandleGetUserOpenVPNConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetOpenVPNClientConfigMetadata_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClientConfigMetadata(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandlePreviewOpenVPNClientConfig_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandlePreviewOpenVPNClientConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
