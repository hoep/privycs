package main

// Coverage tests for the Web PKI HTTP handlers in web_pki_api.go that were at
// 0%:
//
//   HandleTrustPackageDownload  (line 66)
//   HandleWebCAStatus           (line 142)
//
// Both are driven via httptest + sqlmock; no real DB, network, or crypto-cert
// generation is touched. The trust-package happy path uses the "ca.pem"
// platform, which simply echoes the CA's already-stored PEM (no platform
// generator runs), and a CA row is pre-seeded so GetOrCreateWebCA does NOT
// fall through to ECDSA key generation.
//
// All new identifiers are prefixed wpkiCov to avoid collisions.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// newWebPKICovHandler builds a WebPKIAPIHandler over a sqlmock DB.
func newWebPKICovHandler(t *testing.T) (*WebPKIAPIHandler, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewWebPKIAPIHandler(func() *sql.DB { return db }), mock
}

// webCACols mirrors GetWebCARow's SELECT list exactly.
var webCACols = []string{
	"id", "common_name", "ca_cert_pem", "ca_key_pem", "key_type",
	"serial_counter", "created_at", "expires_at", "fingerprint_sha256",
}

// webCertCols mirrors ListWebCertsRows's SELECT list exactly.
var webCertCols = []string{
	"id", "ca_id", "domain_suffix", "cert_pem", "key_pem",
	"is_wildcard", "created_at", "expires_at",
}

const (
	wpkiCovCAPEM  = "-----BEGIN CERTIFICATE-----\nWEBCAPUBLIC\n-----END CERTIFICATE-----"
	wpkiCovCAKey  = "-----BEGIN PRIVATE KEY-----\nWEBCAPRIVATESECRET\n-----END PRIVATE KEY-----"
	wpkiCovFinger = "AA:BB:CC"
)

// expectWebCAFound queues GetWebCARow returning one CA row.
func expectWebCAFound(mock sqlmock.Sqlmock) {
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM web_pki_ca ORDER BY id DESC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows(webCACols).AddRow(
			1, "Privycs Web CA", wpkiCovCAPEM, wpkiCovCAKey, "ecdsa",
			int64(5), now, now.AddDate(10, 0, 0), wpkiCovFinger,
		))
}

func wpkiCovBodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

// ===========================================================================
// HandleWebCAStatus
// ===========================================================================

// CA lookup DB error -> 500 with success:false.
func TestHandleWebCAStatus_LookupError_500_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	mock.ExpectQuery(`FROM web_pki_ca ORDER BY id DESC LIMIT 1`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/web-ca/status", nil)
	w := httptest.NewRecorder()
	h.HandleWebCAStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !wpkiCovBodyContains(w, `"success":false`) {
		t.Errorf("expected success:false, got %s", w.Body.String())
	}
}

// No CA row -> 200 with ca_exists:false.
func TestHandleWebCAStatus_NoCA_200_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	mock.ExpectQuery(`FROM web_pki_ca ORDER BY id DESC LIMIT 1`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/web-ca/status", nil)
	w := httptest.NewRecorder()
	h.HandleWebCAStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !wpkiCovBodyContains(w, `"ca_exists":false`) {
		t.Errorf("expected ca_exists:false, got %s", w.Body.String())
	}
}

// CA exists -> 200 with ca_exists:true + the cert listing. SECURITY: the CA
// private key must never appear in the status response.
func TestHandleWebCAStatus_Exists_200_NoKeyLeak_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	expectWebCAFound(mock)

	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM web_pki_certificates ORDER BY domain_suffix`).
		WillReturnRows(sqlmock.NewRows(webCertCols).
			AddRow(1, 1, "privycs.internal", "CERTPEM", "KEYPEM",
				true, now, now.AddDate(1, 0, 0)))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/web-ca/status", nil)
	w := httptest.NewRecorder()
	h.HandleWebCAStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not JSON: %v (%s)", err, w.Body.String())
	}
	if resp["ca_exists"] != true {
		t.Errorf("expected ca_exists:true, got %v", resp["ca_exists"])
	}
	if !wpkiCovBodyContains(w, "privycs.internal") {
		t.Errorf("expected cert domain_suffix echoed, got %s", w.Body.String())
	}
	// SECURITY: the CA private key (and the per-cert key) must never serialize.
	if wpkiCovBodyContains(w, "WEBCAPRIVATESECRET") {
		t.Fatalf("SECURITY LEAK: CA private key in status response: %s", w.Body.String())
	}
	if wpkiCovBodyContains(w, "ca_key") {
		t.Fatalf("SECURITY LEAK: ca_key field in status response: %s", w.Body.String())
	}
}

// CA exists but the cert listing query errors -> handler tolerates it
// (certs=nil) and still returns 200 ca_exists:true with an empty cert list.
func TestHandleWebCAStatus_CertListError_StillOK_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	expectWebCAFound(mock)
	mock.ExpectQuery(`FROM web_pki_certificates ORDER BY domain_suffix`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/web-ca/status", nil)
	w := httptest.NewRecorder()
	h.HandleWebCAStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !wpkiCovBodyContains(w, `"ca_exists":true`) {
		t.Errorf("expected ca_exists:true, got %s", w.Body.String())
	}
}

// ===========================================================================
// HandleTrustPackageDownload
// ===========================================================================

// GetOrCreateWebCA error -> 500. (The GetWebCA lookup fails with a non-NoRows
// error, which propagates out of GetOrCreateWebCA.)
func TestHandleTrustPackageDownload_CAError_500_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	mock.ExpectQuery(`FROM web_pki_ca ORDER BY id DESC LIMIT 1`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/trust-package/ca.pem", nil)
	w := httptest.NewRecorder()
	h.HandleTrustPackageDownload(w, req, "ca.pem")

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// Happy path for the "ca.pem" platform: CA pre-exists (no crypto generation),
// DNS settings resolve, and the response is the CA PUBLIC PEM with the right
// download headers. SECURITY: the CA private key must never be served.
func TestHandleTrustPackageDownload_CAPem_Success_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	// GetOrCreateWebCA -> GetWebCA returns existing CA (no insert / no gen).
	expectWebCAFound(mock)
	// GetGlobalDNSSettings: row missing -> defaults (avoids JSONB scan setup).
	mock.ExpectQuery(`FROM global_dns_settings\s+WHERE id = 1`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/trust-package/ca.pem", nil)
	w := httptest.NewRecorder()
	h.HandleTrustPackageDownload(w, req, "ca.pem")

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/x-pem-file" {
		t.Errorf("want pem content-type, got %q", ct)
	}
	if cd := w.Header().Get("Content-Disposition"); cd == "" {
		t.Errorf("expected Content-Disposition attachment header")
	}
	if w.Body.String() != wpkiCovCAPEM {
		t.Errorf("expected CA public PEM body, got %q", w.Body.String())
	}
	// SECURITY: the CA private key must never be in the downloaded bytes.
	if wpkiCovBodyContains(w, "WEBCAPRIVATESECRET") {
		t.Fatalf("SECURITY LEAK: CA private key in trust package: %s", w.Body.String())
	}
}

// Unknown platform -> 400 (after the CA + DNS settings resolve).
func TestHandleTrustPackageDownload_UnknownPlatform_400_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	expectWebCAFound(mock)
	mock.ExpectQuery(`FROM global_dns_settings\s+WHERE id = 1`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/trust-package/bogus", nil)
	w := httptest.NewRecorder()
	h.HandleTrustPackageDownload(w, req, "bogus")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !wpkiCovBodyContains(w, "Unknown platform") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// DNS settings lookup error (non-NoRows) -> 500, BEFORE platform switch.
func TestHandleTrustPackageDownload_DNSSettingsError_500_wpkiCov(t *testing.T) {
	t.Parallel()
	h, mock := newWebPKICovHandler(t)
	expectWebCAFound(mock)
	mock.ExpectQuery(`FROM global_dns_settings\s+WHERE id = 1`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/settings/dns/trust-package/ca.pem", nil)
	w := httptest.NewRecorder()
	h.HandleTrustPackageDownload(w, req, "ca.pem")

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}
