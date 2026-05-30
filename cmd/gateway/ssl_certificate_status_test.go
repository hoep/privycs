package main

// Coverage tests for ssl_certificate_status.go (Phase F-141).
//
// Covers:
//   SSLAPIHandler.GetCertificateStatus -- mostly the "not found"
//                                         branch (no real cert file
//                                         in CI sandbox).
//
// The "valid cert" branch needs an actual PEM on disk under
// /etc/letsencrypt/live/<domain>/cert.pem; that's an integration
// concern. The not-found branch is the only one CI can exercise
// without filesystem fixtures.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// CONTRACT PIN: when the certificate file isn't present (every test
// runner case), the handler MUST return 200 with the JSON envelope
//
//	{"exists":false, "valid":false, "daysLeft":0, "error":"Certificate not found: ..."}.
//
// The frontend keys off `exists` for the "configure SSL" button vs.
// "show current cert" view; renaming or omitting the field breaks
// the SSL config page on a fresh install.
func TestSSLAPIHandler_GetCertificateStatus_NotFoundEnvelope(t *testing.T) {
	t.Parallel()
	h := &SSLAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ssl/domains/example.test/status", nil)
	req = mux.SetURLVars(req, map[string]string{"domain": "example.test"})
	w := httptest.NewRecorder()
	h.GetCertificateStatus(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("want 200 with not-found envelope, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if resp["exists"] != false {
		t.Errorf("exists must be false, got %v", resp["exists"])
	}
	if resp["valid"] != false {
		t.Errorf("valid must be false, got %v", resp["valid"])
	}
	if resp["daysLeft"].(float64) != 0 {
		t.Errorf("daysLeft must be 0, got %v", resp["daysLeft"])
	}
	if resp["error"] == nil {
		t.Error("error field must surface the not-found reason")
	}
}
