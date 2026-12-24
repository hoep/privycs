package main

// Additional coverage tests for the security-critical IPSec PKI HTTP handlers
// in ipsec_pki_api.go. These complement ipsec_pki_api_test.go /
// ipsec_pki_api_handlers_test.go by exercising the still-weakly-covered
// handlers: HandleGetIPSecCRL, HandleIssueIPSecCertificate and
// HandleRegenerateIPSecCertificate.
//
// All tests drive the handlers via httptest + sqlmock; no real DB or network
// is touched. They reuse the scaffolding already defined in
// ipsec_pki_api_test.go (newIPSecPKITestGateway, expectGetCAByID,
// expectGetCertByID, caByIDColumns, pkiBodyContains, testCAPEM, testCAKeyPEM).
// All new identifiers are prefixed ipkiCov to avoid collisions.

import (
	"bytes"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ===========================================================================
// HandleGetIPSecCRL -- GET /api/v1/ipsec/ca/{id}/crl
//
// Flow: getIPSecCAByID -> ipsecSiteCRLs -> signIPSecCRL.
// The bad-ID branch is already pinned elsewhere; here we cover the
// CA-not-found 404, the revoked-serials DB-error 500, and the happy path
// that returns the signed list and the serials in it.
// ===========================================================================

func TestHandleGetIPSecCRL_CANotFound_404_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(55).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/ca/55/crl", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "55"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCRL(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "CA not found") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleGetIPSecCRL_RevokedQueryError_500_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCAByID(mock, 6, "agent-x", "MyCA", testCAPEM, testCAKeyPEM)
	mock.ExpectQuery(`LEFT JOIN ipsec_certificates cert`).
		WithArgs("agent-x").
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/ca/6/crl", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "6"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCRL(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleGetIPSecCRL_SignedList_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	caPEM, caKey := newTestCACov(t)
	expectGetCAByID(mock, 4, "agent-x", "RevCA", caPEM, caKey)
	// The CA certificate stands in for a revoked one: only its serial counts.
	mock.ExpectQuery(`LEFT JOIN ipsec_certificates cert`).WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"agent", "ca", "key", "pem", "revoked", "at", "active", "expired"}).
			AddRow("agent-x", caPEM, caKey, caPEM, true, time.Now(), false, false).
			AddRow("agent-x", caPEM, caKey, "", false, time.Now(), false, false))

	req := mux.SetURLVars(httptest.NewRequest(http.MethodGet, "/", nil), map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCRL(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	var got struct {
		Count   int      `json:"revoked_count"`
		Serials []string `json:"revoked_serials"`
		PEM     string   `json:"crl_pem"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode([]byte(got.PEM))
	if block == nil {
		t.Fatalf("no signed list: %s", w.Body.String())
	}
	crl, err := x509.ParseRevocationList(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	ca := parseCertificatePEM(caPEM)
	if err := crl.CheckSignatureFrom(ca); err != nil {
		t.Errorf("list not signed by the CA: %v", err)
	}
	if got.Count != 1 || len(got.Serials) != 1 || got.Serials[0] != ca.SerialNumber.Text(16) ||
		len(crl.RevokedCertificateEntries) != 1 {
		t.Errorf("wrong entries: %+v", got)
	}
	if strings.Contains(w.Body.String(), "PRIVATE KEY") || pkiBodyContains(w, "ca_key") {
		t.Fatal("the CA key left the gateway")
	}
}

// ===========================================================================
// HandleIssueIPSecCertificate -- POST /api/v1/ipsec/ca/{id}/certificates
//
// Validation-heavy create. Reachable-without-crypto branches:
//   bad path ID            -> 400
//   bad JSON body          -> 400
//   missing common_name    -> 400
//   CA not found           -> 404
//   CA lookup DB error     -> 500
//   CA has no cert data     -> 412 PreconditionFailed
// ===========================================================================

func TestHandleIssueIPSecCertificate_BadID_400_ipkiCov(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "Invalid CA ID") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleIssueIPSecCertificate_BadJSON_400_ipkiCov(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca/3/certificates",
		bytes.NewBufferString("{not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "Invalid request body") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleIssueIPSecCertificate_MissingCommonName_400_ipkiCov(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca/3/certificates",
		bytes.NewBufferString(`{"certificate_type":"client"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleIssueIPSecCertificate_CANotFound_404_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca/3/certificates",
		bytes.NewBufferString(`{"common_name":"client-a","certificate_type":"client"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "CA not found") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleIssueIPSecCertificate_CALookupError_500_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(3).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca/3/certificates",
		bytes.NewBufferString(`{"common_name":"client-a","certificate_type":"client"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: a CA row whose certificate/key columns are empty cannot sign
// new certs; issuing must short-circuit to 412 PreconditionFailed BEFORE any
// serial allocation or crypto, telling the admin to regenerate the CA first.
func TestHandleIssueIPSecCertificate_CANoCertData_412_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	// CA exists but with empty cert + empty key (the "" pair below).
	expectGetCAByID(mock, 3, "agent-x", "EmptyCA", "", "")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca/3/certificates",
		bytes.NewBufferString(`{"common_name":"client-a","certificate_type":"client"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, req)

	if w.Code != http.StatusPreconditionFailed {
		t.Fatalf("want 412, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "no certificate data") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// ===========================================================================
// HandleRegenerateIPSecCertificate -- POST /api/v1/ipsec/certificates/{id}/regenerate
//
// Reachable-without-crypto branches:
//   bad path ID                 -> 400
//   existing cert not found     -> 404
//   existing cert lookup error  -> 500
//   CA (of existing cert) gone  -> 404
//   CA has no cert data         -> 412
// ===========================================================================

func TestHandleRegenerateIPSecCertificate_BadID_400_ipkiCov(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRegenerateIPSecCertificate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "Invalid certificate ID") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleRegenerateIPSecCertificate_CertNotFound_404_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificates c.*WHERE c\.id = \$1`).
		WithArgs(99).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/certificates/99/regenerate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "99"})
	w := httptest.NewRecorder()
	g.HandleRegenerateIPSecCertificate(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "Certificate not found") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

func TestHandleRegenerateIPSecCertificate_CertLookupError_500_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificates c.*WHERE c\.id = \$1`).
		WithArgs(99).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/certificates/99/regenerate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "99"})
	w := httptest.NewRecorder()
	g.HandleRegenerateIPSecCertificate(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// The existing cert is a SERVER cert (so the SAN-backfill branch, which only
// runs for client certs with no SANs, is skipped) and resolves to a CA that
// no longer exists -> the CA lookup returns 404. This drives the regen flow
// past the cert load and validity-window math without needing crypto.
func TestHandleRegenerateIPSecCertificate_CAGone_404_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	// Existing cert id=20 belongs to CA id=7; type "server" avoids SAN backfill.
	expectGetCertByID(mock, 20, 7, "server-a", "server", testCertPEM, testClientKey)
	// CA load fails with ErrNoRows -> 404.
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/certificates/20/regenerate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "20"})
	w := httptest.NewRecorder()
	g.HandleRegenerateIPSecCertificate(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "CA not found") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// CONTRACT PIN: a regenerate against a CA whose cert/key columns are empty
// short-circuits to 412 PreconditionFailed -- the regen path must not try to
// sign with a non-existent CA key.
func TestHandleRegenerateIPSecCertificate_CANoCertData_412_ipkiCov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCertByID(mock, 21, 7, "server-a", "server", testCertPEM, testClientKey)
	expectGetCAByID(mock, 7, "agent-x", "EmptyCA", "", "")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/certificates/21/regenerate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "21"})
	w := httptest.NewRecorder()
	g.HandleRegenerateIPSecCertificate(w, req)

	if w.Code != http.StatusPreconditionFailed {
		t.Fatalf("want 412, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "no certificate data") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}
