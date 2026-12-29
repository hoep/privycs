package main

// Coverage tests for ipsec_pki_api.go (Phase F-171).
//
// Covers handler-level validation branches that don't require
// full DB / agent / cert generation:
//   HandleCreateIPSecCA   -- bad JSON, missing fields, agent-not-connected
//   HandleDeleteIPSecCA   -- bad path ID
//
// Happy paths involve cert generation + agent deployment; covered
// by integration tests.

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/testutil"
)

// ============================================================================
// sqlmock scaffolding for the security-critical PKI handlers
// (revocation, certificate download, listing). These exercise the real
// SQL each handler issues and assert REAL security properties.
// ============================================================================

func newIPSecPKITestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return &Gateway{
		dbManager:   &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}, mock
}

func pkiBodyContains(w *httptest.ResponseRecorder, substr string) bool {
	return bytes.Contains(w.Body.Bytes(), []byte(substr))
}

// certByIDColumns mirrors GetCertificateByIDRow's SELECT list exactly.
var certByIDColumns = []string{
	"id", "ca_id", "common_name", "certificate_type", "serial_number",
	"certificate_pem", "private_key_encrypted",
	"issued_at", "expires_at", "revoked_at", "revocation_reason",
	"created_at", "ca_name",
}

// caByIDColumns mirrors GetCertificateAuthorityByIDRow's SELECT list exactly.
var caByIDColumns = []string{
	"id", "agent_id", "name", "common_name", "organization", "organizational_unit",
	"country", "state", "locality", "key_type", "key_size", "validity_days",
	"ca_certificate", "ca_key_encrypted", "ca_serial",
	"crl_distribution_points",
	"issued_at", "expires_at", "created_at", "updated_at",
	"certificate_count",
}

// expectGetCertByID queues the GetCertificateByIDRow query returning one cert.
// privKey is the stored private_key_encrypted value (a PEM string passes
// through decryptKeyMaterial unchanged).
func expectGetCertByID(mock sqlmock.Sqlmock, id, caID int, cn, certType, certPEM, privKey string) {
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_certificates c\s+JOIN ipsec_certificate_authorities ca.*WHERE c\.id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(certByIDColumns).AddRow(
			id, caID, cn, certType, "SERIAL-1",
			certPEM, privKey,
			now, now.AddDate(1, 0, 0), nil, nil,
			now, "Test CA",
		))
}

// expectGetCAByID queues the GetCertificateAuthorityByIDRow query.
func expectGetCAByID(mock sqlmock.Sqlmock, id int, agentID, name, caCertPEM, caKeyEnc string) {
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(caByIDColumns).AddRow(
			id, agentID, name, "CA CN", nil, nil,
			nil, nil, nil, "RSA", 4096, 3650,
			caCertPEM, caKeyEnc, 1,
			"{}",
			now, now.AddDate(10, 0, 0), now, now,
			0,
		))
}

const (
	testCertPEM   = "-----BEGIN CERTIFICATE-----\nMIICLEAF\n-----END CERTIFICATE-----"
	testCAPEM     = "-----BEGIN CERTIFICATE-----\nMIICAUTHORITY\n-----END CERTIFICATE-----"
	testClientKey = "-----BEGIN PRIVATE KEY-----\nCLIENTPRIVATEKEY\n-----END PRIVATE KEY-----"
	testCAKeyPEM  = "-----BEGIN PRIVATE KEY-----\nCAPRIVATEKEYSECRET\n-----END PRIVATE KEY-----"
)

// ============================================================================
// HandleCreateIPSecCA -- validation gates
// ============================================================================

func TestHandleCreateIPSecCA_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: agent_id AND name are both required up-front. The
// error message lists both fields so the UI can highlight either.
func TestHandleCreateIPSecCA_MissingAgentIDOrName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	cases := []map[string]interface{}{
		{"agent_id": "", "name": ""},
		{"agent_id": "a", "name": ""},
		{"agent_id": "", "name": "n"},
	}
	for _, c := range cases {
		body, _ := json.Marshal(c)
		req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewReader(body))
		w := httptest.NewRecorder()
		g.HandleCreateIPSecCA(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%v: want 400, got %d", c, w.Code)
		}
		if !strings.Contains(w.Body.String(), "agent_id and name are required") {
			t.Errorf("%v: wording missing, got %s", c, w.Body.String())
		}
	}
}

func TestHandleCreateIPSecCA_MissingCommonName_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{},
		agentsMutex: sync.RWMutex{},
	}
	body := `{"agent_id":"a","name":"n","common_name":""}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "common_name is required") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// CONTRACT PIN: a request that names a non-connected agent MUST
// return 404 BEFORE attempting cert generation (which takes
// seconds for RSA-4096). Otherwise the UI would spin and then
// 500.
func TestHandleCreateIPSecCA_AgentNotConnected_404(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents:      map[string]*AgentConnection{}, // no agents
		agentsMutex: sync.RWMutex{},
	}
	body := `{"agent_id":"missing","name":"n","common_name":"CA"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("want 409, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"code":"site_offline"`) {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleDeleteIPSecCA -- bad ID
// ============================================================================

func TestHandleDeleteIPSecCA_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid CA ID") {
		t.Errorf("wording missing, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleRevokeIPSecCertificate -- revocation is the most security-critical
// path. Verb is DELETE /api/v1/ipsec/certificates/{id}. Must:
//   - mark the cert revoked scoped to the EXACT id (UPDATE ... WHERE id = $1)
//   - 404 (not 500/200) on a missing cert
//   - 400 on a non-numeric id
// ============================================================================

func TestHandleRevokeIPSecCertificate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleRevokeIPSecCertificate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// SECURITY PIN: the revoke UPDATE must be SCOPED to the exact cert id and the
// reason captured from the ?reason= query param. We assert the UPDATE binds
// (id, reason) -- a revoke that hit a different id, or hit every row, would
// be a critical authz/integrity bug. The cert-by-id lookup is matched first.
func TestHandleRevokeIPSecCertificate_Success_ScopedToID(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCertByID(mock, 42, 7, "client-a", "client", testCertPEM, testClientKey)
	// RevokeCertificate: "UPDATE ipsec_certificates SET revoked = true,
	// revoked_at = NOW(), revocation_reason = $2 WHERE id = $1" -- args (id, reason)
	mock.ExpectExec(`UPDATE ipsec_certificates SET revoked = true.*WHERE id = \$1`).
		WithArgs(42, "compromised").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/certificates/42?reason=compromised", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	w := httptest.NewRecorder()
	g.HandleRevokeIPSecCertificate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !pkiBodyContains(w, "\"success\":true") {
		t.Errorf("expected success body, got %s", w.Body.String())
	}
	if !pkiBodyContains(w, "compromised") {
		t.Errorf("expected reason echoed, got %s", w.Body.String())
	}
	// The twin-propagation goroutine fires async with its own background
	// context, so it does not touch this mock; sqlmock ordered expectations
	// only cover the synchronous lookup + UPDATE.
}

// CONTRACT PIN: an empty ?reason= defaults to "unspecified" and is bound into
// the UPDATE -- the revocation reason column is never left NULL/empty.
func TestHandleRevokeIPSecCertificate_DefaultReason(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCertByID(mock, 5, 1, "c", "client", testCertPEM, testClientKey)
	mock.ExpectExec(`UPDATE ipsec_certificates SET revoked = true.*WHERE id = \$1`).
		WithArgs(5, "unspecified").
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/certificates/5", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	g.HandleRevokeIPSecCertificate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleDownloadIPSecCertificate -- GET /api/v1/ipsec/certificates/{id}/download
// The bundle returns the cert's OWN material plus the CA's PUBLIC cert. It
// must NOT leak the CA private key, and the private_key it returns must be
// THIS cert's key only.
// ============================================================================

func TestHandleDownloadIPSecCertificate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDownloadIPSecCertificate(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleDownloadIPSecCertificate_NotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificates c.*WHERE c\.id = \$1`).
		WithArgs(123).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/certificates/123/download", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "123"})
	w := httptest.NewRecorder()
	g.HandleDownloadIPSecCertificate(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 for missing cert, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// SECURITY PIN: the download bundle for cert N must contain
//   - cert N's own certificate PEM and its own decrypted private key
//   - the CA's PUBLIC certificate (ca_certificate)
//
// and must NEVER contain the CA's PRIVATE key (ca_key_encrypted). A leak of
// the CA private key would let any downloader mint arbitrary client certs.
func TestHandleDownloadIPSecCertificate_NoCAKeyLeak(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	// cert id=10 belongs to CA id=3 on agent "agent-x"
	expectGetCertByID(mock, 10, 3, "client-x", "client", testCertPEM, testClientKey)
	expectGetCAByID(mock, 3, "agent-x", "Test CA", testCAPEM, testCAKeyPEM)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/certificates/10/download", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "10"})
	w := httptest.NewRecorder()
	g.HandleDownloadIPSecCertificate(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}

	var bundle map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &bundle); err != nil {
		t.Fatalf("response not JSON: %v (%s)", err, w.Body.String())
	}

	// Owner gets their OWN cert + decrypted private key.
	if bundle["certificate"] != testCertPEM {
		t.Errorf("expected own cert PEM, got %v", bundle["certificate"])
	}
	if bundle["private_key"] != testClientKey {
		t.Errorf("expected own decrypted private key, got %v", bundle["private_key"])
	}
	// CA PUBLIC cert is intentionally included for the trust chain.
	if bundle["ca_certificate"] != testCAPEM {
		t.Errorf("expected CA public cert, got %v", bundle["ca_certificate"])
	}

	// SECURITY: CA PRIVATE key must never appear anywhere in the response.
	if pkiBodyContains(w, "CAPRIVATEKEYSECRET") {
		t.Fatalf("SECURITY LEAK: CA private key serialized in download bundle: %s", w.Body.String())
	}
	if pkiBodyContains(w, "ca_key") {
		t.Fatalf("SECURITY LEAK: ca_key field present in download bundle: %s", w.Body.String())
	}
}

// CONTRACT PIN: a cert row with empty certificate PEM -> 412 PreconditionFailed,
// not a 200 with a half-empty bundle.
func TestHandleDownloadIPSecCertificate_NoPEM_412(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCertByID(mock, 11, 3, "client-x", "client", "", testClientKey)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/certificates/11/download", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "11"})
	w := httptest.NewRecorder()
	g.HandleDownloadIPSecCertificate(w, req)

	if w.Code != http.StatusPreconditionFailed {
		t.Fatalf("want 412, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// ============================================================================
// HandleGetIPSecCertificates (list) -- GET /api/v1/ipsec/ca/{id}/certificates
// SECURITY PIN: the list response serializes IPSecCertificateResponse, which
// has NO Certificate / PrivateKey field. Even when the DB rows carry private
// key material, the JSON must not expose it.
// ============================================================================

func TestHandleGetIPSecCertificates_BadCAID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCertificates(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleGetIPSecCertificates_NoKeyLeak(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	now := time.Now().Truncate(time.Second)

	// Count query first.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_certificates WHERE ca_id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	// List query: rows DO carry certificate_pem + private_key_encrypted (the
	// secret), but the response type must drop both.
	listCols := []string{
		"id", "ca_id", "common_name", "certificate_type", "serial_number",
		"certificate_pem", "private_key_encrypted",
		"issued_at", "expires_at", "revoked_at", "revocation_reason",
		"created_at", "ca_name",
	}
	mock.ExpectQuery(`FROM ipsec_certificates c\s+JOIN ipsec_certificate_authorities ca.*WHERE c\.ca_id = \$1`).
		WithArgs(7, 100, 0).
		WillReturnRows(sqlmock.NewRows(listCols).
			AddRow(1, 7, "client-a", "client", "S1",
				"CERTPEM-A", "PRIVKEYLEAK-A",
				now, now.AddDate(1, 0, 0), nil, nil, now, "CA").
			AddRow(2, 7, "server-b", "server", "S2",
				"CERTPEM-B", "PRIVKEYLEAK-B",
				now, now.AddDate(1, 0, 0), nil, nil, now, "CA"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/ca/7/certificates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCertificates(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	// SECURITY: neither the private key envelope nor the cert PEM may be
	// serialized in the LIST response.
	if pkiBodyContains(w, "PRIVKEYLEAK-A") || pkiBodyContains(w, "PRIVKEYLEAK-B") {
		t.Fatalf("SECURITY LEAK: private key material serialized in cert list: %s", w.Body.String())
	}
	if pkiBodyContains(w, "CERTPEM-A") || pkiBodyContains(w, "CERTPEM-B") {
		t.Fatalf("SECURITY LEAK: certificate PEM serialized in cert list: %s", w.Body.String())
	}
	// Sanity: the public metadata IS present.
	if !pkiBodyContains(w, "client-a") || !pkiBodyContains(w, "server-b") {
		t.Errorf("expected cert common names in list, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleGetIPSecCA -- single CA GET. The response type (IPSecCAResponse) has
// no CAKeyEncrypted field; pin that the CA private key never leaks here either.
// ============================================================================

func TestHandleGetIPSecCA_NotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(404).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/ca/404", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "404"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCA(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestHandleGetIPSecCA_NoCAKeyLeak(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCAByID(mock, 9, "agent-x", "MyCA", testCAPEM, testCAKeyPEM)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/ca/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecCA(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if pkiBodyContains(w, "CAPRIVATEKEYSECRET") || pkiBodyContains(w, "ca_key") {
		t.Fatalf("SECURITY LEAK: CA private key serialized in single-CA GET: %s", w.Body.String())
	}
	if !pkiBodyContains(w, "MyCA") {
		t.Errorf("expected CA name in response, got %s", w.Body.String())
	}
}

// ============================================================================
// HandleDeleteIPSecCA -- not-found path (lookup fails -> 404 before delete).
// ============================================================================

func TestHandleDeleteIPSecCA_NotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca\s+WHERE ca\.id = \$1`).
		WithArgs(77).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/ca/77", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "77"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecCA(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// HandleDeleteIPSecCA happy path: lookup succeeds, nothing uses the CA, it is
// deleted. Pins the 204 No Content contract.
func TestHandleDeleteIPSecCA_Success_204(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCAByID(mock, 8, "agent-x", "CA", testCAPEM, testCAKeyPEM)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).WithArgs(8).WillReturnRows(sqlmock.NewRows([]string{"user"}))
	mock.ExpectQuery(`FROM ipsec_certificates cert`).WithArgs("agent-x").
		WillReturnRows(sqlmock.NewRows([]string{"id", "is_ca", "name"}).AddRow(8, true, "CA"))
	mock.ExpectExec(`DELETE FROM ipsec_certificate_authorities WHERE id = \$1`).
		WithArgs(8).
		WillReturnResult(sqlmock.NewResult(0, 1))

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/ca/8", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecCA(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d (body=%s)", w.Code, w.Body.String())
	}
}

// A CA somebody uses stays, with its certificates.
func TestHandleDeleteIPSecCA_InUse_409(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	expectGetCAByID(mock, 8, "agent-x", "CA", testCAPEM, testCAKeyPEM)
	mock.ExpectQuery(`FROM ipsec_interfaces i`).WithArgs(8).
		WillReturnRows(sqlmock.NewRows([]string{"user"}).AddRow("interface ike0"))

	req := mux.SetURLVars(httptest.NewRequest(http.MethodDelete, "/", nil), map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecCA(w, req)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "interface ike0") {
		t.Fatalf("want 409 naming the interface, got %d %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
