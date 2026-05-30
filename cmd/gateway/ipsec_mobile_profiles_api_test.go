package main

// Coverage tests for ipsec_mobile_profiles_api.go (Phase F-112).
//
// Targets:
//   effectiveServerNetworks                   -- pure helper (precedence rule)
//   HandleDownloadIPSecIOSProfile             -- bad connection id
//   HandleDownloadIPSecAndroidProfile         -- bad connection id
//   HandleDownloadIPSecLinuxProfile           -- bad connection id
//   HandleDownloadIPSecPKCS12                 -- bad connection id
//   HandleDownloadIPSecWindowsProfile         -- bad connection id
//   HandleDownloadIPSecWindowsEAPProfile      -- bad connection id

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// effectiveServerNetworks -- precedence rule
// =========================================================================

// REGRESSION GUARD: ServerNetworks takes precedence over PushRoutes.
// Pinned because the iOS / Android profile generators rely on
// "explicit server_networks > fallback push_routes" so an operator
// override always wins. Reordering this would silently push the wrong
// split-tunnel list to mobile clients.
func TestEffectiveServerNetworks_ServerNetworksWinOverPushRoutes(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{
		ServerNetworks: []string{"10.0.0.0/8"},
		PushRoutes:     []string{"192.168.0.0/16"},
	}
	got := d.effectiveServerNetworks()
	if len(got) != 1 || got[0] != "10.0.0.0/8" {
		t.Errorf("expected [10.0.0.0/8], got %v", got)
	}
}

func TestEffectiveServerNetworks_FallsBackToPushRoutes(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{
		PushRoutes: []string{"192.168.0.0/16", "172.16.0.0/12"},
	}
	got := d.effectiveServerNetworks()
	if len(got) != 2 {
		t.Errorf("expected 2 push_routes, got %v", got)
	}
}

func TestEffectiveServerNetworks_BothEmptyReturnsEmpty(t *testing.T) {
	t.Parallel()
	d := &connectionProfileData{}
	got := d.effectiveServerNetworks()
	if len(got) != 0 {
		t.Errorf("expected empty, got %v", got)
	}
}

// =========================================================================
// HandleDownloadIPSec*Profile -- bad connection id
// =========================================================================

func newMobileProfileRouter(method, path string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestHandleDownloadIPSecIOSProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/mobileconfig/ios",
		gw.HandleDownloadIPSecIOSProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/mobileconfig/ios", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid connection ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleDownloadIPSecAndroidProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/android",
		gw.HandleDownloadIPSecAndroidProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/android", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecLinuxProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/linux",
		gw.HandleDownloadIPSecLinuxProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/linux", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecPKCS12_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/pkcs12",
		gw.HandleDownloadIPSecPKCS12)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/pkcs12", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecWindowsProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/windows",
		gw.HandleDownloadIPSecWindowsProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/windows", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecWindowsEAPProfile_BadIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newMobileProfileRouter(http.MethodGet,
		"/api/v1/ipsec/connections/{id}/profile/windows-eap",
		gw.HandleDownloadIPSecWindowsEAPProfile)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/connections/not-a-number/profile/windows-eap", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
