package main

// Additional coverage for the still-0% non-HTTP helper functions in
// ipsec_pki_api.go that the HTTP-handler tests never reach directly:
//
//   createIPSecCA              (line 717)
//   createIPSecCertificate     (line 826)
//   repointIPSecCertReferences (line 871)
//   deployIPSecCAToAgent       (line 940)
//   deployIPSecCertToAgent     (line 967)
//   getAndIncrementCASerial    (line 1014)
//
// These are exercised in isolation via sqlmock (no real DB) and, for the
// deploy helpers, via a Gateway whose agent map is driven directly (no real
// WebSocket). All inputs are chosen so NO certificate generation or key
// encryption runs: the CA/cert private keys are passed empty so
// encryptIPSecKey short-circuits before touching agentKeyManager.
//
// Reuses scaffolding from ipsec_pki_api_test.go (newIPSecPKITestGateway,
// expectGetCAByID, expectGetCertByID, caByIDColumns, pkiBodyContains,
// testCAPEM, testCAKeyPEM, testCertPEM, testClientKey). All new identifiers
// are prefixed ipki2Cov to avoid collisions.

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// nowIPKI2 returns a stable truncated timestamp for INSERT ... RETURNING rows.
func nowIPKI2() time.Time { return time.Now().Truncate(time.Second) }

// ===========================================================================
// createIPSecCA -- INSERT then re-read via getIPSecCAByID.
//
// CAKey is left empty so the AES-GCM envelope step is skipped (no
// agentKeyManager dependency). We assert the insert binds the request fields
// and the freshly-read CA is returned.
// ===========================================================================

func TestCreateIPSecCA_Success_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)

	// INSERT ... RETURNING id, created_at, updated_at
	mock.ExpectQuery(`INSERT INTO ipsec_certificate_authorities`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(31, nowIPKI2(), nowIPKI2()))
	// getIPSecCAByID re-read
	expectGetCAByID(mock, 31, "agent-a", "FreshCA", testCAPEM, "")

	req := &CreateIPSecCARequest{
		AgentID:       "agent-a",
		Name:          "FreshCA",
		CommonName:    "Fresh CA CN",
		KeyType:       "RSA",
		KeySize:       4096,
		ValidityDays:  3650,
		CACertificate: testCAPEM,
		CAKey:         "", // empty -> no envelope
	}
	ca, err := g.createIPSecCA(context.Background(), req)
	if err != nil {
		t.Fatalf("createIPSecCA error: %v", err)
	}
	if ca == nil || ca.ID != 31 || ca.Name != "FreshCA" {
		t.Fatalf("unexpected CA returned: %+v", ca)
	}
}

func TestCreateIPSecCA_InsertError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`INSERT INTO ipsec_certificate_authorities`).
		WillReturnError(sqlmock.ErrCancelled)

	req := &CreateIPSecCARequest{
		AgentID:      "agent-a",
		Name:         "CA",
		CommonName:   "CN",
		KeyType:      "RSA",
		KeySize:      4096,
		ValidityDays: 3650,
		CAKey:        "",
	}
	if _, err := g.createIPSecCA(context.Background(), req); err == nil {
		t.Fatalf("expected error from failed insert, got nil")
	}
}

// ===========================================================================
// createIPSecCertificate -- INSERT then re-read via getIPSecCertificateByID.
//
// keyPEM is left empty so the per-cert key envelope (and the ipsecAgentIDForCA
// lookup it triggers) is skipped.
// ===========================================================================

func TestCreateIPSecCertificate_Success_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)

	// INSERT ... RETURNING id, created_at
	mock.ExpectQuery(`INSERT INTO ipsec_certificates`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
			AddRow(77, nowIPKI2()))
	// getIPSecCertificateByID re-read
	expectGetCertByID(mock, 77, 5, "client-z", "client", testCertPEM, "")

	req := &CreateIPSecCertificateRequest{
		CAID:            5,
		CommonName:      "client-z",
		CertificateType: "client",
		ValidityDays:    365,
	}
	cert, err := g.createIPSecCertificate(context.Background(), req, testCertPEM, "")
	if err != nil {
		t.Fatalf("createIPSecCertificate error: %v", err)
	}
	if cert == nil || cert.ID != 77 || cert.CommonName != "client-z" {
		t.Fatalf("unexpected cert returned: %+v", cert)
	}
}

func TestCreateIPSecCertificate_InsertError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`INSERT INTO ipsec_certificates`).
		WillReturnError(sqlmock.ErrCancelled)

	req := &CreateIPSecCertificateRequest{
		CAID:            5,
		CommonName:      "client-z",
		CertificateType: "client",
		ValidityDays:    365,
	}
	if _, err := g.createIPSecCertificate(context.Background(), req, testCertPEM, ""); err == nil {
		t.Fatalf("expected error from failed insert, got nil")
	}
}

// ===========================================================================
// repointIPSecCertReferences -- three sequential UPDATEs. We pin both the
// all-success path and the short-circuit on the FIRST update failing.
// ===========================================================================

func TestRepointIPSecCertReferences_Success_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectExec(`UPDATE ipsec_connections SET remote_cert_id = \$1 WHERE remote_cert_id = \$2`).
		WithArgs(200, 100).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE ipsec_interfaces SET local_cert_id = \$1 WHERE local_cert_id = \$2`).
		WithArgs(200, 100).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE ipsec_interfaces SET remote_cert_id = \$1 WHERE remote_cert_id = \$2`).
		WithArgs(200, 100).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := g.repointIPSecCertReferences(context.Background(), 100, 200); err != nil {
		t.Fatalf("repointIPSecCertReferences error: %v", err)
	}
}

func TestRepointIPSecCertReferences_FirstUpdateError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	// First UPDATE fails -> the helper wraps + returns, the other two never run.
	mock.ExpectExec(`UPDATE ipsec_connections SET remote_cert_id = \$1 WHERE remote_cert_id = \$2`).
		WithArgs(200, 100).
		WillReturnError(sqlmock.ErrCancelled)

	err := g.repointIPSecCertReferences(context.Background(), 100, 200)
	if err == nil {
		t.Fatalf("expected error from first update, got nil")
	}
}

// ===========================================================================
// getAndIncrementCASerial -- UPDATE ... RETURNING ca_serial.
// ===========================================================================

func TestGetAndIncrementCASerial_Success_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`UPDATE ipsec_certificate_authorities\s+SET ca_serial = ca_serial \+ 1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"ca_serial"}).AddRow(int64(42)))

	serial, err := g.getAndIncrementCASerial(context.Background(), 9)
	if err != nil {
		t.Fatalf("getAndIncrementCASerial error: %v", err)
	}
	if serial != 42 {
		t.Fatalf("want serial 42, got %d", serial)
	}
}

func TestGetAndIncrementCASerial_Error_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPSecPKITestGateway(t)
	mock.ExpectQuery(`UPDATE ipsec_certificate_authorities\s+SET ca_serial = ca_serial \+ 1`).
		WithArgs(9).
		WillReturnError(sqlmock.ErrCancelled)

	if _, err := g.getAndIncrementCASerial(context.Background(), 9); err == nil {
		t.Fatalf("expected error, got nil")
	}
}

// ===========================================================================
// deployIPSecCAToAgent / deployIPSecCertToAgent
//
// Agent-not-connected branch: GetAgentByID returns nil -> immediate error,
// no network. "Connected" branch: an AgentConnection with a nil Conn makes
// SendMessage return ErrAgentNotFound WITHOUT touching the network, so we
// exercise the message-build + send-error path deterministically.
// ===========================================================================

func newIPKI2GatewayWithAgent(agentID string) *Gateway {
	return &Gateway{
		agents:      map[string]*AgentConnection{agentID: {ID: agentID}},
		agentsMutex: sync.RWMutex{},
	}
}

func TestDeployIPSecCAToAgent_NotConnected_ipki2Cov(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	err := g.deployIPSecCAToAgent("missing", 1, "MyCA", testCAPEM)
	if err == nil {
		t.Fatalf("expected error for not-connected agent")
	}
}

func TestDeployIPSecCAToAgent_SendError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g := newIPKI2GatewayWithAgent("agent-a")
	// Conn is nil -> SendMessage returns ErrAgentNotFound (wrapped by the helper).
	err := g.deployIPSecCAToAgent("agent-a", 7, "MyCA", testCAPEM)
	if err == nil {
		t.Fatalf("expected send error (nil Conn), got nil")
	}
	if !errors.Is(err, ErrAgentNotFound) {
		t.Logf("note: error not ErrAgentNotFound (wrapped): %v", err)
	}
}

func TestDeployIPSecCertToAgent_NotConnected_ipki2Cov(t *testing.T) {
	t.Parallel()
	g := &Gateway{agents: map[string]*AgentConnection{}, agentsMutex: sync.RWMutex{}}
	err := g.deployIPSecCertToAgent("missing", 1, "cert", testCertPEM, testClientKey)
	if err == nil {
		t.Fatalf("expected error for not-connected agent")
	}
}

func TestDeployIPSecCertToAgent_SendError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g := newIPKI2GatewayWithAgent("agent-b")
	// The cert message send fails first (nil Conn) -> helper returns before
	// the key message.
	err := g.deployIPSecCertToAgent("agent-b", 9, "cert-x", testCertPEM, testClientKey)
	if err == nil {
		t.Fatalf("expected send error (nil Conn), got nil")
	}
}
