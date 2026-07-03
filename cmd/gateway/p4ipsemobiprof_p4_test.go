package main

// Coverage for cmd/gateway/ipsec_mobile_profiles_handlers.go focused on the
// branches that return before/at the first DB call:
//   - invalid path-param ID -> 400
//   - valid ID but DB load fails (mocked, no-expectation DB) -> 400 (iOS /
//     Android / Linux / Windows profile handlers) or 404 (Windows EAP,
//     which maps interface-load failure to "Interface not found").
//
// Uses the shared newSQLMockDBManager(t) helper (no expectations => every
// query errors => the documented error path is taken). No live agent
// WebSocket, no goroutines.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p4IpseMobiProfGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

func p4IpseMobiProfReqWithID(method, target, id string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ---------------------------------------------------------------------------
// HandleDownloadIPSecIOSProfile
// ---------------------------------------------------------------------------

func TestP4IpseMobiProfIOS_InvalidIDReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/abc/profile/ios", "abc")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecIOSProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseMobiProfIOS_DBErrorReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/5/profile/ios", "5")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecIOSProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDownloadIPSecAndroidProfile
// ---------------------------------------------------------------------------

func TestP4IpseMobiProfAndroid_InvalidIDReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/abc/profile/android", "abc")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecAndroidProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseMobiProfAndroid_DBErrorReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/5/profile/android", "5")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecAndroidProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDownloadIPSecLinuxProfile
// ---------------------------------------------------------------------------

func TestP4IpseMobiProfLinux_InvalidIDReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/abc/profile/linux", "abc")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecLinuxProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseMobiProfLinux_DBErrorReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/5/profile/linux", "5")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecLinuxProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDownloadIPSecWindowsProfile
// ---------------------------------------------------------------------------

func TestP4IpseMobiProfWindows_InvalidIDReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/abc/profile/windows", "abc")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseMobiProfWindows_DBErrorReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/connections/5/profile/windows", "5")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on connection-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleDownloadIPSecWindowsEAPProfile (operates on interface ID, not
// connection ID; interface-load failure maps to 404 "Interface not found").
// ---------------------------------------------------------------------------

func TestP4IpseMobiProfWindowsEAP_InvalidIDReturns400(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/interfaces/abc/profile/windows-eap", "abc")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsEAPProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP4IpseMobiProfWindowsEAP_DBErrorReturns404(t *testing.T) {
	g := p4IpseMobiProfGateway(t)
	req := p4IpseMobiProfReqWithID(http.MethodGet, "/api/v1/ipsec/interfaces/5/profile/windows-eap", "5")
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsEAPProfile(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 on interface-load DB error, got %d body=%s", w.Code, w.Body.String())
	}
}
