package main

// Atomicity tests for the master-key rotation in encryption_management_api.go.
//
// The rotation used to re-encrypt 3 of the 45 *_encrypted columns and report
// success, silently orphaning every other master-sealed secret. The rewrite
// makes it ALL-OR-NOTHING, and these tests pin the controls that make that true:
//
//   - verifyRotation  -- the pre-commit self-check: re-reads each rewritten row
//     FROM THE DATABASE and refuses the commit unless the stored bytes are what
//     was written AND open with the NEW key AND yield the ORIGINAL plaintext.
//   - applyRotation   -- refuses a write that matched no row (the value moved
//     underneath the plan and would be orphaned).
//   - guardAgainstOrphaning -- refuses a rotation that would discard the only key
//     that can still open data in the database.
//   - the end-to-end abort: a single corrupted row rolls the ENTIRE transaction
//     back, leaves the in-memory master key in place, and never writes secrets.env.
//
// The committed happy path is deliberately NOT driven here: it writes to
// /etc/privycs/secrets.env. Every path below aborts before that write, which is
// itself part of what is asserted.
//
// Distinct prefix: encRot* / TestEncRot* (no collision with TestEncMgmt_*).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// encRotCol is an ordinary master-sealed column used by the unit-level tests.
var encRotCol = encryptedColumn{table: "openvpn_clients", column: "private_key_encrypted"}

// encRotKM builds a deterministic key manager from a passphrase.
func encRotKM(t *testing.T, passphrase string) *AgentKeyManager {
	t.Helper()
	return keyManagerForKeyString(passphrase)
}

// encRotBeginTx opens a transaction on a mocked DB so the tx-scoped helpers
// (readColumn / applyRotation / verifyRotation) can be exercised directly.
func encRotBeginTx(t *testing.T) (*sql.Tx, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectBegin()
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	return tx, mock
}

// encRotPlanWith builds a one-row plan whose newValue is a real envelope under
// newKM, so verifyRotation's decrypt step is exercised for real.
func encRotPlanWith(t *testing.T, newKM *AgentKeyManager, plaintext string) *rotationPlan {
	t.Helper()
	newValue, err := newKM.EncryptKey(plaintext)
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}
	plan := &rotationPlan{}
	plan.updates = append(plan.updates, rotationUpdate{
		col:       encRotCol,
		id:        "7",
		oldValue:  "old-envelope",
		newValue:  newValue,
		plainHash: sha256Of(plaintext),
	})
	plan.stat(encRotCol).Resealed = 1
	return plan
}

func sha256Of(s string) [32]byte { return sha256.Sum256([]byte(s)) }

// encRotPostNewKey drives HandleChangeMasterKey with a valid-length new key.
func encRotPostNewKey(t *testing.T, g *Gateway, newKey string) *httptest.ResponseRecorder {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"new_key": newKey})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleChangeMasterKey(rr, req)
	return rr
}

// encRotRotate drives the rotation CORE with a valid-length new key.
//
// The end-to-end abort behaviour is driven here, one layer below the HTTP
// handler, against exactly the code HandleChangeMasterKey calls once the request
// passes input validation: the transaction, the plan, the self-check, the
// rollback. Driving the core directly keeps these tests off the sqlmock-hostile
// happy path (which writes secrets.env); the fault paths all abort before that.
func encRotRotate(t *testing.T, g *Gateway, newKey string) (*rotationPlan, error) {
	t.Helper()
	return g.rotateMasterKey(context.Background(), newKey, keyManagerForKeyString(newKey))
}

// encRotExpectReRead mocks the re-read the self-check issues.
func encRotExpectReRead(mock sqlmock.Sqlmock, id, stored string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "private_key_encrypted"}).AddRow(id, stored))
}

// ---------------------------------------------------------------------------
// verifyRotation: the pre-commit self-check
// ---------------------------------------------------------------------------

// A row whose stored bytes are NOT what the rotation wrote (truncation, or a
// silent transformation by the column type) must fail the self-check. This is
// the case that used to commit and destroy the secret.
func TestEncRot_Verify_StoredBytesAltered_FailsSelfCheck(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "super-secret-private-key")

	tx, mock := encRotBeginTx(t)
	// The database hands back something other than what was written.
	encRotExpectReRead(mock, "7", "truncated-or-mangled")

	err := verifyRotation(context.Background(), tx, plan, newKM)
	if err == nil {
		t.Fatal("expected the self-check to reject a row that does not hold the written bytes")
	}
	if !strings.Contains(err.Error(), "does not hold the bytes that were written") {
		t.Errorf("unexpected error: %v", err)
	}
}

// A row that vanished mid-rotation must fail the self-check rather than be
// counted as rotated.
func TestEncRot_Verify_RowDisappeared_FailsSelfCheck(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "super-secret-private-key")

	tx, mock := encRotBeginTx(t)
	// Re-read returns no row for id=7.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text")).
		WillReturnRows(sqlmock.NewRows([]string{"id", "private_key_encrypted"}))

	err := verifyRotation(context.Background(), tx, plan, newKM)
	if err == nil || !strings.Contains(err.Error(), "disappeared during the rotation") {
		t.Fatalf("expected a disappeared-row failure, got %v", err)
	}
}

// The row holds exactly the bytes that were written, but they do not open with
// the NEW key. Caught while the OLD key is still available to undo everything.
func TestEncRot_Verify_DoesNotOpenWithNewKey_FailsSelfCheck(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := &rotationPlan{}
	// newValue is not a valid envelope under newKM at all.
	plan.updates = append(plan.updates, rotationUpdate{
		col: encRotCol, id: "7", oldValue: "old", newValue: "not-a-valid-envelope",
		plainHash: sha256Of("whatever"),
	})

	tx, mock := encRotBeginTx(t)
	// Stored bytes match exactly what was written -- only the decrypt fails.
	encRotExpectReRead(mock, "7", "not-a-valid-envelope")

	err := verifyRotation(context.Background(), tx, plan, newKM)
	if err == nil || !strings.Contains(err.Error(), "does NOT decrypt with the new master key") {
		t.Fatalf("expected a decrypt failure, got %v", err)
	}
}

// The row opens with the new key but yields DIFFERENT content than it held --
// a value crossed between rows. Must fail.
func TestEncRot_Verify_DecryptsToDifferentContent_FailsSelfCheck(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "the-original-secret")
	// Pin the hash to a DIFFERENT plaintext than the envelope actually holds.
	plan.updates[0].plainHash = sha256Of("a-different-secret")

	tx, mock := encRotBeginTx(t)
	encRotExpectReRead(mock, "7", plan.updates[0].newValue)

	err := verifyRotation(context.Background(), tx, plan, newKM)
	if err == nil || !strings.Contains(err.Error(), "decrypts to different content") {
		t.Fatalf("expected a content-mismatch failure, got %v", err)
	}
}

// The self-check cannot even re-read the rewritten rows from the database (the
// SELECT itself errors). It must treat that as a failure and refuse the commit,
// not assume the write is fine: an unverifiable rotation is an aborted rotation.
func TestEncRot_Verify_ReReadError_FailsSelfCheck(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "super-secret-private-key")

	tx, mock := encRotBeginTx(t)
	// The re-read the self-check issues fails outright.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text")).
		WillReturnError(errors.New("connection reset during self-check"))

	err := verifyRotation(context.Background(), tx, plan, newKM)
	if err == nil || !strings.Contains(err.Error(), "self-check: re-read") {
		t.Fatalf("expected a re-read failure to abort the self-check, got %v", err)
	}
}

// The honest happy path: every rewritten row re-reads, opens with the new key
// and yields the original plaintext -> all updates verified.
func TestEncRot_Verify_HappyPath_VerifiesEveryUpdate(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "super-secret-private-key")

	tx, mock := encRotBeginTx(t)
	encRotExpectReRead(mock, "7", plan.updates[0].newValue)

	if err := verifyRotation(context.Background(), tx, plan, newKM); err != nil {
		t.Fatalf("self-check should pass: %v", err)
	}
	if plan.verified != len(plan.updates) {
		t.Errorf("verified=%d, want %d", plan.verified, len(plan.updates))
	}
}

// ---------------------------------------------------------------------------
// applyRotation: a write that matches no row must abort
// ---------------------------------------------------------------------------

// The UPDATE is guarded on the old value. If the row changed underneath the
// plan, zero rows match -- and that value would be left sealed under the key we
// are about to discard. Abort rather than commit a partial rotation.
func TestEncRot_Apply_ValueChangedUnderneath_Aborts(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "super-secret-private-key")

	tx, mock := encRotBeginTx(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).WillReturnResult(sqlmock.NewResult(0, 0))

	err := applyRotation(context.Background(), tx, plan)
	if err == nil || !strings.Contains(err.Error(), "matched no row") {
		t.Fatalf("expected an abort on a stale row, got %v", err)
	}
}

func TestEncRot_Apply_WritesEveryPlannedUpdate(t *testing.T) {
	newKM := encRotKM(t, "new-master-key-for-rotation-testing-1234")
	plan := encRotPlanWith(t, newKM, "super-secret-private-key")

	tx, mock := encRotBeginTx(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := applyRotation(context.Background(), tx, plan); err != nil {
		t.Fatalf("apply should succeed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("not every planned update was written: %v", err)
	}
}

// ---------------------------------------------------------------------------
// guardAgainstOrphaning: refuse rotations that would discard a needed key
// ---------------------------------------------------------------------------

// agent_encryption_keys is master-sealed by construction. A row there that will
// not open means the running key does not match this database -- rotating would
// orphan every agent-key-sealed secret hanging off it.
func TestEncRot_Guard_UnopenableAgentKey_Refuses(t *testing.T) {
	p := &rotationPlan{scanned: 6}
	st := p.stat(agentKeyColumn)
	st.Scanned, st.Skipped = 6, 1
	p.updates = append(p.updates, rotationUpdate{col: encRotCol, id: "1"})

	err := p.guardAgainstOrphaning()
	if err == nil || !strings.Contains(err.Error(), "permanently orphan") {
		t.Fatalf("a skipped agent key must refuse the rotation, got %v", err)
	}
}

// Nothing opens at all, yet secrets are stored: the running key does not belong
// to this database. Rotating would overwrite the only key that might open them.
func TestEncRot_Guard_NothingOpens_Refuses(t *testing.T) {
	p := &rotationPlan{scanned: 12}
	err := p.guardAgainstOrphaning()
	if err == nil || !strings.Contains(err.Error(), "opens none of the") {
		t.Fatalf("expected a refusal when nothing opens, got %v", err)
	}
}

// A healthy plan -- agent keys all open, some values to reseal -- is allowed.
// Skipped values on ordinary columns (agent-key envelopes, legacy plaintext)
// are NOT errors.
func TestEncRot_Guard_HealthyPlan_Allowed(t *testing.T) {
	p := &rotationPlan{scanned: 10, skipped: 4}
	ak := p.stat(agentKeyColumn)
	ak.Scanned, ak.Skipped = 6, 0
	other := p.stat(encRotCol)
	other.Scanned, other.Skipped = 4, 4 // foreign envelopes, left alone
	p.updates = append(p.updates, rotationUpdate{col: agentKeyColumn, id: "1"})

	if err := p.guardAgainstOrphaning(); err != nil {
		t.Fatalf("healthy plan must be allowed: %v", err)
	}
}

// ---------------------------------------------------------------------------
// End-to-end: one corrupted row rolls the WHOLE rotation back
// ---------------------------------------------------------------------------

// This is the property the whole rewrite exists for. The rotation re-encrypts,
// writes, then re-reads -- and the database hands back a row that is not what
// was written. Everything must be rolled back:
//
//   - the transaction is ROLLED BACK and never committed;
//   - the in-memory master key still opens the old envelopes;
//   - secrets.env is never written (the save happens only after the self-check,
//     so reaching it here would be a real filesystem write in a unit test);
//   - the admin gets a 500 that says nothing was changed.
func TestEncRot_CorruptedRow_RollsBackEntireRotation(t *testing.T) {
	g, mock := encMgmtGateway(t)
	keyBefore := append([]byte(nil), g.agentKeyManager.masterKey...)

	// One master-sealed value that the CURRENT key genuinely opens.
	sealed, err := g.agentKeyManager.EncryptKey("agent-key-material")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}

	mock.ExpectBegin()
	// discoverEncryptedColumns
	mock.ExpectQuery("information_schema").WillReturnRows(
		sqlmock.NewRows([]string{"table_name", "column_name", "data_type", "has_id"}).
			AddRow(agentKeyColumn.table, agentKeyColumn.column, "text", true))
	// lockEncryptedTables
	mock.ExpectExec(regexp.QuoteMeta("SET LOCAL lock_timeout")).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta("LOCK TABLE")).WillReturnResult(sqlmock.NewResult(0, 0))
	// planColumn -> readColumn
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text")).WillReturnRows(
		sqlmock.NewRows([]string{"id", agentKeyColumn.column}).AddRow("1", sealed))
	// applyRotation
	mock.ExpectExec(regexp.QuoteMeta("UPDATE")).WillReturnResult(sqlmock.NewResult(0, 1))
	// verifyRotation re-reads -- and the row is NOT what was written.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id::text")).WillReturnRows(
		sqlmock.NewRows([]string{"id", agentKeyColumn.column}).AddRow("1", "corrupted-by-the-database"))
	// The whole thing must be rolled back. No ExpectCommit is registered, so a
	// COMMIT here would itself fail the test.
	mock.ExpectRollback()

	plan, err := encRotRotate(t, g, "a-brand-new-sufficiently-long-master-key")

	if err == nil {
		t.Fatal("a row that came back corrupted must abort the rotation, not commit it")
	}
	if !strings.Contains(err.Error(), "self-check FAILED") {
		t.Errorf("the abort should name the self-check, got %q", err.Error())
	}
	if plan != nil {
		t.Errorf("an aborted rotation must not hand back a plan, got %+v", plan)
	}

	// The master key must NOT have moved: the caller swaps it only on success, so
	// the old envelopes are still the only thing in the database and only the old
	// key opens them.
	if string(g.agentKeyManager.masterKey) != string(keyBefore) {
		t.Fatal("master key was swapped despite the rotation aborting -- every stored secret is now orphaned")
	}
	if _, err := g.agentKeyManager.decryptKey(sealed); err != nil {
		t.Errorf("the surviving key must still open the untouched envelope: %v", err)
	}

	// ROLLBACK issued, COMMIT never.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("rotation did not roll back cleanly: %v", err)
	}
}

// A rotation that cannot even discover the encrypted columns must abort before
// taking a single lock or writing anything.
func TestEncRot_DiscoveryFailure_AbortsBeforeAnyWrite(t *testing.T) {
	g, mock := encMgmtGateway(t)
	keyBefore := append([]byte(nil), g.agentKeyManager.masterKey...)

	mock.ExpectBegin()
	mock.ExpectQuery("information_schema").WillReturnError(errors.New("catalog unavailable"))
	mock.ExpectRollback()

	// No ExpectExec is registered: a rotation that cannot even see the column list
	// must not take a lock or write a single row, so any write here fails the test.
	if _, err := encRotRotate(t, g, "a-brand-new-sufficiently-long-master-key"); err == nil {
		t.Fatal("a rotation that cannot discover the encrypted columns must abort, not proceed blind")
	}
	if string(g.agentKeyManager.masterKey) != string(keyBefore) {
		t.Fatal("master key was swapped after a failed rotation")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expected a clean rollback with no writes: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleChangeMasterKey input validation (the unsealed entry point)
// ---------------------------------------------------------------------------

// The rotation endpoint was unsealed on 2026-07-15 once the atomicity suite above
// and the real-Postgres verifier in encryption_rotation_atomicity_integration_test.go
// proved the rewrite is all-or-nothing. These two tests pin the input-validation
// guards the handler now enforces BEFORE it opens a transaction: a malformed body
// and an unusably short key are both rejected with 400, and neither touches the
// master key or the database (the mocked DB has NO expectations registered, so any
// query would fail the test).

func TestEncRot_Handler_BadJSON_Returns400(t *testing.T) {
	g, mock := encMgmtGateway(t)
	keyBefore := append([]byte(nil), g.agentKeyManager.masterKey...)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewReader([]byte("{broken")))
	rr := httptest.NewRecorder()
	g.HandleChangeMasterKey(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on malformed JSON, got %d (%s)", rr.Code, rr.Body.String())
	}
	if string(g.agentKeyManager.masterKey) != string(keyBefore) {
		t.Fatal("a rejected request must not touch the master key")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a rejected request must not touch the database: %v", err)
	}
}

func TestEncRot_Handler_ShortKey_Returns400(t *testing.T) {
	g, mock := encMgmtGateway(t)
	keyBefore := append([]byte(nil), g.agentKeyManager.masterKey...)

	rr := encRotPostNewKey(t, g, "too-short")

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on a short key, got %d (%s)", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), "32 characters") {
		t.Errorf("the rejection must name the 32-character minimum, got %q", rr.Body.String())
	}
	if string(g.agentKeyManager.masterKey) != string(keyBefore) {
		t.Fatal("a rejected request must not touch the master key")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a rejected request must not touch the database: %v", err)
	}
}
