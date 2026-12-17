package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// pkiChoiceCARow is the ipsec_certificate_authorities row getIPSecCAByID
// scans, for CA id on site agentID.
func pkiChoiceCARow(id int, agentID, name string) *sqlmock.Rows {
	cols := []string{
		"id", "agent_id", "name", "common_name", "organization", "organizational_unit",
		"country", "state", "locality", "key_type", "key_size", "validity_days",
		"ca_certificate", "ca_key_encrypted", "ca_serial", "crl_distribution_points",
		"issued_at", "expires_at", "created_at", "updated_at", "certificate_count",
	}
	return sqlmock.NewRows(cols).AddRow(
		int64(id), agentID, name, name, nil, nil,
		nil, nil, nil, "rsa", int64(4096), int64(3650),
		"CAPEM", "CAKEY", int64(1), "{}",
		ipifCovFixedTime, ipifCovFixedTime, ipifCovFixedTime, ipifCovFixedTime, int64(0),
	)
}

// pkiChoiceCertRow is the ipsec_certificates row getIPSecCertificateByID
// scans, for certificate id issued by CA caID.
func pkiChoiceCertRow(id, caID int, name string) *sqlmock.Rows {
	cols := []string{
		"id", "ca_id", "common_name", "certificate_type", "serial_number",
		"certificate_pem", "private_key_encrypted",
		"issued_at", "expires_at", "revoked_at", "revocation_reason",
		"created_at", "ca_name",
	}
	return sqlmock.NewRows(cols).AddRow(
		int64(id), int64(caID), name, "server", "1",
		"CERTPEM", "KEYPEM",
		ipifCovFixedTime, ipifCovFixedTime, nil, nil,
		ipifCovFixedTime, "ca",
	)
}

func expectPKIChoiceCA(mock sqlmock.Sqlmock, id int, agentID, name string) {
	mock.ExpectQuery(`SELECT ca\.id, ca\.agent_id`).WithArgs(id).WillReturnRows(pkiChoiceCARow(id, agentID, name))
}

func expectPKIChoiceCert(mock sqlmock.Sqlmock, id, caID int, name string) {
	mock.ExpectQuery(`FROM ipsec_certificates c.*WHERE c\.id = \$1`).WithArgs(id).WillReturnRows(pkiChoiceCertRow(id, caID, name))
}

func intp(v int) *int { return &v }

func wantPKIChoice400(t *testing.T, err error, contains string) {
	t.Helper()
	var choiceErr *ipsecPKIChoiceError
	if !errors.As(err, &choiceErr) || choiceErr.status != http.StatusBadRequest || !strings.Contains(choiceErr.message, contains) {
		t.Fatalf("want a 400 choice error containing %q, got %v", contains, err)
	}
}

// Nothing chosen: nothing to check, the automatic PKI takes over.
func TestValidateIPSecPKIChoice_NothingChosen(t *testing.T) {
	gw, _ := gwWithMockDB(t)
	ca, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", nil, nil)
	if err != nil || ca != nil {
		t.Fatalf("want nil, nil, got %v, %v", ca, err)
	}
}

func TestValidateIPSecPKIChoice_CAOfTheSite(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectPKIChoiceCA(mock, 2, "site-a", "Office CA")
	ca, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", intp(2), nil)
	if err != nil || ca == nil || *ca != 2 {
		t.Fatalf("want CA 2, got %v, %v", ca, err)
	}
}

// The wizard listed every site's CAs; one of another site cannot work there.
func TestValidateIPSecPKIChoice_CAOfAnotherSiteRejected(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectPKIChoiceCA(mock, 2, "site-b", "Office CA")
	_, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", intp(2), nil)
	wantPKIChoice400(t, err, "another site")
}

func TestValidateIPSecPKIChoice_MissingCARejected(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery(`SELECT ca\.id, ca\.agent_id`).WithArgs(9).WillReturnError(sql.ErrNoRows)
	_, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", intp(9), nil)
	wantPKIChoice400(t, err, "does not exist")
}

// Only a certificate chosen: its CA must be of the site, and is linked.
func TestValidateIPSecPKIChoice_CertOnlyLinksItsCA(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectPKIChoiceCert(mock, 7, 2, "vpn.office.example")
	expectPKIChoiceCA(mock, 2, "site-a", "Office CA")
	ca, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", nil, intp(7))
	if err != nil || ca == nil || *ca != 2 {
		t.Fatalf("want the certificate's CA 2, got %v, %v", ca, err)
	}
}

func TestValidateIPSecPKIChoice_CertOfAnotherSiteRejected(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectPKIChoiceCert(mock, 7, 2, "vpn.office.example")
	expectPKIChoiceCA(mock, 2, "site-b", "Office CA")
	_, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", nil, intp(7))
	wantPKIChoice400(t, err, "another site")
}

func TestValidateIPSecPKIChoice_CertNotFromChosenCARejected(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	expectPKIChoiceCA(mock, 2, "site-a", "Office CA")
	expectPKIChoiceCert(mock, 7, 3, "other-cert")
	_, err := gw.validateIPSecPKIChoice(context.Background(), "site-a", intp(2), intp(7))
	wantPKIChoice400(t, err, "not issued by the chosen CA")
}

// Choice errors answer with their status and message; anything else is a
// plain 500 without internals.
func TestRespondIPSecPKIChoiceError(t *testing.T) {
	w := httptest.NewRecorder()
	respondIPSecPKIChoiceError(w, &ipsecPKIChoiceError{http.StatusBadRequest, "the CA \"x\" belongs to another site"})
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "another site") {
		t.Fatalf("want 400 with the message, got %d %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	respondIPSecPKIChoiceError(w, errors.New("db down"))
	if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "db down") {
		t.Fatalf("want a plain 500, got %d %s", w.Code, w.Body.String())
	}
}
