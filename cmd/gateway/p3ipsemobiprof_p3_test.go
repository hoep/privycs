package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p3ipsemobiprofmkGateway builds a *Gateway backed by a sqlmock DB so DB-backed
// handlers exercise their (early) error path instead of dereferencing a nil pool.
func p3ipsemobiprofmkGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p3ipsemobiprofReqWithID(method, path, idKey, idVal string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	req = mux.SetURLVars(req, map[string]string{idKey: idVal})
	return req
}

func TestP3IpseMobiProf_HandleDownloadIPSecIOSProfile_BadID(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/abc/profile/ios", "id", "abc")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecIOSProfile(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecIOSProfile_DBError(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/1/profile/ios", "id", "1")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecIOSProfile(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected an error status when DB has no data, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecAndroidProfile_BadID(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/xyz/profile/android", "id", "xyz")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecAndroidProfile(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecAndroidProfile_DBError(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/1/profile/android", "id", "1")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecAndroidProfile(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected an error status when DB has no data, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecLinuxProfile_BadID(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/nope/profile/linux", "id", "nope")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecLinuxProfile(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecLinuxProfile_DBError(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/1/profile/linux", "id", "1")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecLinuxProfile(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected an error status when DB has no data, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecWindowsProfile_BadID(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/bad/profile/windows", "id", "bad")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsProfile(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecWindowsProfile_DBError(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/connections/1/profile/windows", "id", "1")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsProfile(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected an error status when DB has no data, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecWindowsEAPProfile_BadID(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/interfaces/notanumber/profile/windows-eap", "id", "notanumber")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsEAPProfile(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-numeric id, got %d", rec.Code)
	}
}

func TestP3IpseMobiProf_HandleDownloadIPSecWindowsEAPProfile_DBError(t *testing.T) {
	g := p3ipsemobiprofmkGateway(t)
	req := p3ipsemobiprofReqWithID("GET", "/api/v1/ipsec/interfaces/1/profile/windows-eap", "id", "1")
	rec := httptest.NewRecorder()

	g.HandleDownloadIPSecWindowsEAPProfile(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected an error status when interface lookup fails, got %d", rec.Code)
	}
}
