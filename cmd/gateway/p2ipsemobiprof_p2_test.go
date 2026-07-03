package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p2IpseMobiProfNewGateway builds a minimal Gateway sufficient to exercise
// the "invalid id" validation branch of the IPSec mobile-profile download
// handlers, which returns before any database access happens.
func p2IpseMobiProfNewGateway() *Gateway {
	return &Gateway{}
}

func TestP2IpseMobiProfDownloadIOSProfileInvalidIDReturns400(t *testing.T) {
	g := p2IpseMobiProfNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/abc/profile/ios", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecIOSProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for non-numeric connection id, got %d", w.Code)
	}
}

func TestP2IpseMobiProfDownloadAndroidProfileInvalidIDReturns400(t *testing.T) {
	g := p2IpseMobiProfNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/notanumber/profile/android", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "notanumber"})
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecAndroidProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for non-numeric connection id, got %d", w.Code)
	}
}

func TestP2IpseMobiProfDownloadLinuxProfileInvalidIDReturns400(t *testing.T) {
	g := p2IpseMobiProfNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/xyz/profile/linux", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecLinuxProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for non-numeric connection id, got %d", w.Code)
	}
}

func TestP2IpseMobiProfDownloadWindowsProfileInvalidIDReturns400(t *testing.T) {
	g := p2IpseMobiProfNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/bad-id/profile/windows", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad-id"})
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for non-numeric connection id, got %d", w.Code)
	}
}

func TestP2IpseMobiProfDownloadWindowsEAPProfileInvalidIDReturns400(t *testing.T) {
	g := p2IpseMobiProfNewGateway()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/nope/profile/windows-eap", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsEAPProfile(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400 for non-numeric interface id, got %d", w.Code)
	}
}
