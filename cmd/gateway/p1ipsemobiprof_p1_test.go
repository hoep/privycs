package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p1IpseMobiProfmkGateway builds a Gateway backed by a sqlmock DB (queries
// error out) so handlers reach their DB-error branch without a real DB.
func p1IpseMobiProfmkGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p1IpseMobiProfnewReq(id string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/connections/"+id+"/profile", nil)
	return mux.SetURLVars(req, map[string]string{"id": id})
}

func TestP1IpseMobiProfHandleDownloadIPSecIOSProfileBadID(t *testing.T) {
	g := &Gateway{}
	req := p1IpseMobiProfnewReq("not-a-number")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecIOSProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecIOSProfileDBError(t *testing.T) {
	g := p1IpseMobiProfmkGateway(t)
	req := p1IpseMobiProfnewReq("1")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecIOSProfile(rec, req)
	// loadConnectionProfileData will fail against the mock DB -> 400 with the error message.
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecAndroidProfileBadID(t *testing.T) {
	g := &Gateway{}
	req := p1IpseMobiProfnewReq("abc")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecAndroidProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecAndroidProfileDBError(t *testing.T) {
	g := p1IpseMobiProfmkGateway(t)
	req := p1IpseMobiProfnewReq("2")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecAndroidProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecLinuxProfileBadID(t *testing.T) {
	g := &Gateway{}
	req := p1IpseMobiProfnewReq("xyz")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecLinuxProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecLinuxProfileDBError(t *testing.T) {
	g := p1IpseMobiProfmkGateway(t)
	req := p1IpseMobiProfnewReq("3")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecLinuxProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecPKCS12BadID(t *testing.T) {
	g := &Gateway{}
	req := p1IpseMobiProfnewReq("bad")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecPKCS12(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecPKCS12DBError(t *testing.T) {
	g := p1IpseMobiProfmkGateway(t)
	req := p1IpseMobiProfnewReq("4")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecPKCS12(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecWindowsProfileBadID(t *testing.T) {
	g := &Gateway{}
	req := p1IpseMobiProfnewReq("not-a-number")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecWindowsProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecWindowsProfileDBError(t *testing.T) {
	g := p1IpseMobiProfmkGateway(t)
	req := p1IpseMobiProfnewReq("5")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecWindowsProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecWindowsEAPProfileBadID(t *testing.T) {
	g := &Gateway{}
	req := p1IpseMobiProfnewReq("not-a-number")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecWindowsEAPProfile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfHandleDownloadIPSecWindowsEAPProfileInterfaceNotFound(t *testing.T) {
	g := p1IpseMobiProfmkGateway(t)
	req := p1IpseMobiProfnewReq("6")
	rec := httptest.NewRecorder()
	g.HandleDownloadIPSecWindowsEAPProfile(rec, req)
	// getIPSecInterfaceByID fails against the mock DB -> handler responds 404.
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestP1IpseMobiProfMergeUniqueCIDRs(t *testing.T) {
	result := mergeUniqueCIDRs(
		[]string{"10.0.0.0/24", "192.168.1.0/24", ""},
		[]string{"192.168.1.0/24", "172.16.0.0/16"},
	)
	if len(result) != 3 {
		t.Fatalf("expected 3 unique CIDRs, got %d: %+v", len(result), result)
	}
	expected := []string{"10.0.0.0/24", "192.168.1.0/24", "172.16.0.0/16"}
	for i, v := range expected {
		if result[i] != v {
			t.Errorf("index %d: expected %q, got %q", i, v, result[i])
		}
	}
}

func TestP1IpseMobiProfMergeUniqueCIDRsEmptyInputs(t *testing.T) {
	result := mergeUniqueCIDRs(nil, nil)
	if len(result) != 0 {
		t.Errorf("expected empty result, got %+v", result)
	}
}
