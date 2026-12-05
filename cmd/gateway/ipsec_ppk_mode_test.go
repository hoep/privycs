package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

const ppkTestHex = "abababababababababababababababababababababababababababababababab" // 256 bit

func ppkTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager:       &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agentKeyManager: &AgentKeyManager{masterKey: []byte("0123456789abcdef0123456789abcdef"), getDB: func() *sql.DB { return db }},
	}, mock
}

const (
	ppkPolicyQuery  = `SELECT COALESCE\(pq_safe, false\), COALESCE\(ppk_required, false\), COALESCE\(is_running, false\)`
	ppkCloneQuery   = `SELECT 1 FROM interface_twins`
	ppkMissingQuery = `SELECT id FROM ipsec_connections`
	ppkSetConn      = `UPDATE ipsec_connections SET ppk_id`
	ppkListQuery    = `SELECT id, ppk_id, ppk_secret_encrypted FROM ipsec_connections`
	ppkCountQuery   = `SELECT COUNT\(\*\), COUNT\(\*\) FILTER`
	ppkSetIface     = `UPDATE ipsec_interfaces SET pq_safe`
)

func ppkTestIface(id int, agentID string) *IPSecInterface {
	return &IPSecInterface{IPSecInterfaceIdentity: IPSecInterfaceIdentity{ID: id, AgentID: agentID, InterfaceName: "ipsMobile1"}}
}

func expectPolicy(mock sqlmock.Sqlmock, id int, pqSafe, required, running bool) {
	mock.ExpectQuery(ppkPolicyQuery).WithArgs(id).WillReturnRows(
		sqlmock.NewRows([]string{"p", "r", "run"}).AddRow(pqSafe, required, running))
}

// GUARANTEE: the three modes map one-to-one onto the stored columns; any other
// value is refused.
func TestPPKModeMapping(t *testing.T) {
	for _, mode := range []string{ppkModeOff, ppkModeOptional, ppkModeRequired} {
		pq, req, err := ppkPolicyFor(mode)
		if err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
		if got := ppkModeOf(repository.IPSecPPKPolicy{PQSafe: pq, Required: req}); got != mode {
			t.Errorf("round trip %s -> %s", mode, got)
		}
	}
	if _, _, err := ppkPolicyFor("on"); err == nil {
		t.Error("unknown mode accepted")
	}
}

// GUARANTEE: only a value that opens to a 256-bit hex key is used as a PPK.
func TestOpenPPKSecret(t *testing.T) {
	g, _ := ppkTestGateway(t)
	enc, err := g.agentKeyManager.EncryptKey(ppkTestHex)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := g.openPPKSecret("agent-a", enc); err != nil || got != ppkTestHex {
		t.Fatalf("valid: %q, %v", got, err)
	}
	notHex, _ := g.agentKeyManager.EncryptKey("not-a-key")
	if _, err := g.openPPKSecret("agent-a", notHex); err == nil {
		t.Error("non-hex key accepted")
	}
}

// GUARANTEE: on the source interface a client without a PPK gets one before
// the payload is built; every key that opens is sent, one that does not is
// left out (never forwarded raw).
func TestClientPPKPayload_SourceGeneratesAndFiltersKeys(t *testing.T) {
	g, mock := ppkTestGateway(t)
	enc, _ := g.agentKeyManager.EncryptKey(ppkTestHex)
	expectPolicy(mock, 7, true, true, true)
	mock.ExpectQuery(ppkCloneQuery).WithArgs("ipsec", 7).WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(ppkMissingQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	mock.ExpectExec(ppkSetConn).WithArgs(42, sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(ppkListQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id", "p", "s"}).
		AddRow(41, "ppk-aaaaaaaaaaaaaaaaaaaaaaaa", enc).
		AddRow(42, "ppk-bbbbbbbbbbbbbbbbbbbbbbbb", "unopenable"))
	// The unopenable value falls back to the agent keys; there are none.
	mock.ExpectQuery(`SELECT encryption_key_encrypted FROM agent_encryption_keys`).WithArgs("agent-a").
		WillReturnRows(sqlmock.NewRows([]string{"k"}))

	required, ppks, err := g.clientPPKPayload(context.Background(), ppkTestIface(7, "agent-a"))
	if err != nil {
		t.Fatal(err)
	}
	if !required || len(ppks) != 1 || ppks[0]["id"] != "ppk-aaaaaaaaaaaaaaaaaaaaaaaa" || ppks[0]["secret"] != ppkTestHex {
		t.Fatalf("required=%v ppks=%v", required, ppks)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: a managed twin clone never generates its own keys; it carries
// the source's keys (copied by twin sync), or the client's profile would not
// match the clone.
func TestClientPPKPayload_CloneDoesNotGenerate(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 8, true, false, true)
	mock.ExpectQuery(ppkCloneQuery).WithArgs("ipsec", 8).WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	mock.ExpectQuery(ppkListQuery).WithArgs(8).WillReturnRows(sqlmock.NewRows([]string{"id", "p", "s"}))

	if _, _, err := g.clientPPKPayload(context.Background(), ppkTestIface(8, "agent-b")); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: with PPKs off nothing is generated or sent.
func TestClientPPKPayload_Off(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 9, false, false, true)
	required, ppks, err := g.clientPPKPayload(context.Background(), ppkTestIface(9, "agent-c"))
	if err != nil || required || ppks != nil {
		t.Fatalf("required=%v ppks=%v err=%v", required, ppks, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: switching to "required" gives every client a key BEFORE the
// mode is stored, so a required interface is never live without keys. A
// stopped interface is not deployed (that would start it).
func TestSetIPSecPPKMode_KeysBeforeMode(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 7, false, false, false)
	mock.ExpectQuery(ppkMissingQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
	mock.ExpectExec(ppkSetConn).WithArgs(1, sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(ppkSetConn).WithArgs(2, sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(ppkSetIface).WithArgs(7, true, true).WillReturnResult(sqlmock.NewResult(0, 1))
	expectPolicy(mock, 7, true, true, false)
	mock.ExpectQuery(ppkCountQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"t", "w"}).AddRow(2, 2))

	status, err := g.setIPSecPPKMode(context.Background(), 7, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if status.Mode != ppkModeRequired || status.ClientsWithPPK != 2 || status.Applied {
		t.Fatalf("status = %+v", status)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: a failed key generation leaves the mode unchanged.
func TestSetIPSecPPKMode_KeyFailureKeepsMode(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 7, false, false, true)
	mock.ExpectQuery(ppkMissingQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectExec(ppkSetConn).WithArgs(1, sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 0))

	if _, err := g.setIPSecPPKMode(context.Background(), 7, true, true); err == nil {
		t.Fatal("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err) // no UPDATE ipsec_interfaces was issued
	}
}

// GUARANTEE: a client key cannot be rotated while PPKs are off.
func TestRotateConnectionPPK_OffRefused(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 7, false, false, true)
	if _, err := g.rotateConnectionPPK(context.Background(), 7, 3); err != errPPKOff {
		t.Fatalf("err = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: rotation replaces exactly that client's key.
func TestRotateConnectionPPK_ReplacesKey(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 7, true, false, false)
	mock.ExpectExec(ppkSetConn).WithArgs(3, sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	expectPolicy(mock, 7, true, false, false)
	mock.ExpectQuery(ppkCountQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"t", "w"}).AddRow(1, 1))

	status, err := g.rotateConnectionPPK(context.Background(), 7, 3)
	if err != nil || status.Mode != ppkModeOptional {
		t.Fatalf("status=%+v err=%v", status, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: an unknown mode is refused before anything is read or written.
func TestHandleSetIPSecInterfacePPK_InvalidMode(t *testing.T) {
	g, mock := ppkTestGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/7/ppk", strings.NewReader(`{"mode":"on"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	rec := httptest.NewRecorder()
	g.HandleSetIPSecInterfacePPK(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: when the PPK data cannot be read, the payload fails closed
// (ppk_required without keys) instead of silently starting classical-only.
func TestApplyClientPPKs_FailsClosed(t *testing.T) {
	g, mock := ppkTestGateway(t)
	mock.ExpectQuery(ppkPolicyQuery).WithArgs(7).WillReturnError(sql.ErrConnDone)
	data := map[string]interface{}{}
	g.applyClientPPKs(context.Background(), data, ppkTestIface(7, "agent-a"))
	if data["ppk_required"] != true || data["ppks"] != nil {
		t.Fatalf("payload = %v", data)
	}
}

// GUARANTEE: a profile download on a PPK interface first gives clients
// without a key one; a managed twin clone does not generate.
func TestEnsureClientPPKForProfile(t *testing.T) {
	g, mock := ppkTestGateway(t)
	expectPolicy(mock, 7, true, false, true)
	mock.ExpectQuery(ppkCloneQuery).WithArgs("ipsec", 7).WillReturnRows(sqlmock.NewRows([]string{"one"}))
	mock.ExpectQuery(ppkMissingQuery).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))
	mock.ExpectExec(ppkSetConn).WithArgs(5, sqlmock.AnyArg(), sqlmock.AnyArg()).WillReturnResult(sqlmock.NewResult(0, 1))
	g.ensureClientPPKForProfile(context.Background(), 7)

	expectPolicy(mock, 8, true, false, true)
	mock.ExpectQuery(ppkCloneQuery).WithArgs("ipsec", 8).WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	g.ensureClientPPKForProfile(context.Background(), 8)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
