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
	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/testutil"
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
// WAVE 4: both helpers now dispatch on the TRACKED path, so they touch
// g.commandTracker and persist a `commands` row BEFORE the frame leaves the
// gateway. These fixtures therefore need a real (minimal) tracker and the
// INSERT expectation -- without them every test here nil-panics in
// CommandTracker.addToCache, which would take the whole package down.
//
// The two error branches this file pins have changed shape with the migration
// and the assertions are repointed to the paths that actually exist now:
//
//   - Agent-not-connected: STILL an error (dispatchCommandToAgent returns
//     ErrAgentNotFound), but the command is persisted first -- which is the
//     point of the migration: an undeliverable credential push is now a
//     recorded, timing-out row instead of a warning in a log.
//   - The old "connected agent with a nil Conn -> SendMessage error" path is
//     GONE. The tracked dispatch hands off through broadcastToAgent, which is
//     non-blocking and never errors. The only remaining SYNCHRONOUS failure is
//     a persistence failure, so those two tests are repointed to it (and
//     renamed) rather than deleted.
// ===========================================================================

// newIPKI2TrackedGateway builds a Gateway with the minimal commandTracker the
// tracked dispatch needs, mirroring ctdGateway in command_tracked_dispatch_test.go.
// The agent's ID FIELD (not just the map key) must equal the dispatch's AgentID:
// dispatchCommandToAgent resolves the target via GetAgentByID, which matches on
// the field.
func newIPKI2TrackedGateway(t *testing.T, agentIDs ...string) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	g := &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
		agentsMutex:    sync.RWMutex{},
		commandTracker: &CommandTracker{
			db:          db,
			commands:    make(map[uuid.UUID]*Command),
			agentIndex:  make(map[string][]uuid.UUID),
			stopMonitor: make(chan struct{}),
		},
	}
	for _, id := range agentIDs {
		g.agents[id] = &AgentConnection{ID: id, commandChannel: make(chan GatewayMessage, 4)}
	}
	return g, mock
}

func TestDeployIPSecCAToAgent_NotConnected_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPKI2TrackedGateway(t)
	// Persist-then-dispatch: the row is written even though the agent is gone.
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	err := g.deployIPSecCAToAgent("missing", 1, "MyCA", testCAPEM)
	if err == nil {
		t.Fatalf("expected error for not-connected agent")
	}
	if !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("expected ErrAgentNotFound, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the CA push was not persisted before dispatch: %v", err)
	}
}

// Repointed from _SendError_: a persistence failure is now the only synchronous
// error the helper can raise for a CONNECTED agent. Nothing may be sent when the
// command could not be tracked.
func TestDeployIPSecCAToAgent_PersistError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPKI2TrackedGateway(t, "agent-a")
	mock.ExpectExec(`INSERT INTO commands`).WillReturnError(sqlmock.ErrCancelled)

	err := g.deployIPSecCAToAgent("agent-a", 7, "MyCA", testCAPEM)
	if err == nil {
		t.Fatalf("expected persist error, got nil")
	}
	if len(g.agents["agent-a"].commandChannel) != 0 {
		t.Fatal("a CA push was dispatched even though it could not be persisted: " +
			"that is the untracked send this migration exists to remove")
	}
}

func TestDeployIPSecCertToAgent_NotConnected_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPKI2TrackedGateway(t)
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	err := g.deployIPSecCertToAgent("missing", 1, "cert", testCertPEM, testClientKey)
	if err == nil {
		t.Fatalf("expected error for not-connected agent")
	}
	if !errors.Is(err, ErrAgentNotFound) {
		t.Fatalf("expected ErrAgentNotFound, got %v", err)
	}
}

// Repointed from _SendError_. Also pins the short-circuit: the cert is
// dispatched first, and if it cannot be tracked the private key must NOT be sent
// after it.
func TestDeployIPSecCertToAgent_PersistError_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPKI2TrackedGateway(t, "agent-b")
	mock.ExpectExec(`INSERT INTO commands`).WillReturnError(sqlmock.ErrCancelled)

	err := g.deployIPSecCertToAgent("agent-b", 9, "cert-x", testCertPEM, testClientKey)
	if err == nil {
		t.Fatalf("expected persist error, got nil")
	}
	if len(g.agents["agent-b"].commandChannel) != 0 {
		t.Fatal("a cert/key push was dispatched even though it could not be persisted")
	}
}

// The cert and its private key are a NON-ATOMIC PAIR sent with no ack between
// them: a loss between the two strands a leaf cert on the agent with no usable
// key and IPSec cannot authenticate. Both halves must now be persisted, and the
// key must carry the SAME sanitized name as the cert or the agent writes a key
// that matches no certificate.
func TestDeployIPSecCertToAgent_TracksBothHalvesOfThePair_ipki2Cov(t *testing.T) {
	t.Parallel()
	g, mock := newIPKI2TrackedGateway(t, "agent-c")
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO commands`).WillReturnResult(sqlmock.NewResult(1, 1))

	if err := g.deployIPSecCertToAgent("agent-c", 9, "cert x", testCertPEM, testClientKey); err != nil {
		t.Fatalf("deployIPSecCertToAgent: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("both halves of the cert/key pair must be persisted: %v", err)
	}

	tracked := g.commandTracker.commands
	if len(tracked) != 2 {
		t.Fatalf("tracked %d commands, want 2 (cert + key)", len(tracked))
	}

	byType := map[CommandType]*Command{}
	for _, cmd := range tracked {
		byType[cmd.CommandType] = cmd
	}
	certCmd, ok := byType[CommandTypeIPSecLoadCert]
	if !ok {
		t.Fatal("no ipsec.cert.load command was tracked")
	}
	keyCmd, ok := byType[CommandTypeIPSecLoadKey]
	if !ok {
		t.Fatal("no ipsec.key.load command was tracked")
	}

	// Payload keys must be exactly what ipsecLoadCertCommand/ipsecLoadKeyCommand read.
	if certCmd.Payload["type"] != "x509" {
		t.Fatalf("cert payload type = %v, want x509", certCmd.Payload["type"])
	}
	if keyCmd.Payload["type"] != "rsa" {
		t.Fatalf("key payload type = %v, want rsa", keyCmd.Payload["type"])
	}
	if certCmd.Payload["name"] != keyCmd.Payload["name"] {
		t.Fatalf("cert name %v != key name %v: the key would not match the certificate",
			certCmd.Payload["name"], keyCmd.Payload["name"])
	}
	if certCmd.Payload["data"] != testCertPEM || keyCmd.Payload["data"] != testClientKey {
		t.Fatal("PEM data did not survive into the tracked payload")
	}
}
