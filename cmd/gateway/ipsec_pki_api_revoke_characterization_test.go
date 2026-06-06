package main

// Characterization tests for HandleRevokeIPSecCertificate's DB-backed branches.
// The revoke route is DELETE /api/v1/ipsec/certificates/{id} (a documented
// past-incident: it is DELETE, NOT POST /revoke). The existing validation test
// covers only the non-numeric-ID 400; these pin the two DB branches reached
// after a valid ID, via a single sqlmock'd certificate-lookup query:
//   - lookup returns no rows      -> 404 "Certificate not found"
//   - lookup returns a real error -> 500 "Failed to retrieve certificate"
// Behavior-pinning only; no production change.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// newRevokeCertTestGateway builds a Gateway backed by sqlmock, returning the
// mock handle so a test can stub the certificate-lookup query. Uniquely named to
// avoid collisions with other package-main test helpers.
func newRevokeCertTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

func revokeReq(t *testing.T, id string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/certificates/"+id, nil)
	return mux.SetURLVars(req, map[string]string{"id": id})
}

func TestHandleRevokeIPSecCertificate_NotFound_404(t *testing.T) {
	g, mock := newRevokeCertTestGateway(t)
	// getIPSecCertificateByID does a QueryRow().Scan(); no rows -> sql.ErrNoRows.
	mock.ExpectQuery("FROM ipsec_certificates").WillReturnError(sql.ErrNoRows)

	w := httptest.NewRecorder()
	g.HandleRevokeIPSecCertificate(w, revokeReq(t, "5"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Certificate not found")) {
		t.Errorf("expected body 'Certificate not found', got %s", w.Body.String())
	}
}

func TestHandleRevokeIPSecCertificate_DBError_500(t *testing.T) {
	g, mock := newRevokeCertTestGateway(t)
	mock.ExpectQuery("FROM ipsec_certificates").WillReturnError(errors.New("boom"))

	w := httptest.NewRecorder()
	g.HandleRevokeIPSecCertificate(w, revokeReq(t, "5"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Failed to retrieve certificate")) {
		t.Errorf("expected body 'Failed to retrieve certificate', got %s", w.Body.String())
	}
}

// HandleIssueIPSecCertificate: after validation passes (common_name set) the
// handler loads the CA via getIPSecCAByID; these pin the two DB branches reached
// for a valid request through a single sqlmock'd CA-lookup query:
//   - CA lookup no rows      -> 404 "CA not found"
//   - CA lookup real error   -> 500 "Failed to retrieve CA"
func issueReq(t *testing.T, caID string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/ca/"+caID+"/certificates",
		bytes.NewReader([]byte(`{"common_name":"smoke-client"}`)))
	return mux.SetURLVars(req, map[string]string{"id": caID})
}

func TestHandleIssueIPSecCertificate_CANotFound_404(t *testing.T) {
	g, mock := newRevokeCertTestGateway(t)
	mock.ExpectQuery("FROM ipsec_certificate_authorities").WillReturnError(sql.ErrNoRows)

	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, issueReq(t, "9"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("CA not found")) {
		t.Errorf("expected body 'CA not found', got %s", w.Body.String())
	}
}

func TestHandleIssueIPSecCertificate_CADBError_500(t *testing.T) {
	g, mock := newRevokeCertTestGateway(t)
	mock.ExpectQuery("FROM ipsec_certificate_authorities").WillReturnError(errors.New("boom"))

	w := httptest.NewRecorder()
	g.HandleIssueIPSecCertificate(w, issueReq(t, "9"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Failed to retrieve CA")) {
		t.Errorf("expected body 'Failed to retrieve CA', got %s", w.Body.String())
	}
}
