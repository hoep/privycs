package main

// COMPLETENESS unit tests for the master-key rotation in
// encryption_management_api.go.
//
// verifyNoOldKeyValuesRemain is the post-rotation sweep that closes the last
// COMPLETENESS gap: a master-sealed column discovery misses (not named
// "*_encrypted" and not in misnamedMasterSealedColumns) would be left under the
// old key and become unreadable the instant the key is discarded. The sweep
// enumerates EVERY text column and aborts the rotation if any value still opens
// with the OLD master key.
//
// These sqlmock tests pin the enumerate+scan control flow WITHOUT a real
// database: the trip case (an undiscovered master envelope aborts) and the
// no-false-positive case (an agent-key envelope and legacy plaintext are left
// alone). The real-Postgres end-to-end proof lives in
// encryption_rotation_completeness_integration_test.go.
//
// Distinct prefix: TestEncRotCompl_* (no collision with TestEncRot_* atomicity
// or TestEncMgmt_* handler tests).

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// TestEncRotCompl_Sweep_OldKeyValueTrips proves the sweep aborts when a text
// column discovery never touched still holds a value that opens with the OLD
// master key -- an orphan-in-waiting. This is the exact gap the completeness
// proof closes: planColumn never scans a non-"*_encrypted" column, so only this
// full text-column sweep catches it.
func TestEncRotCompl_Sweep_OldKeyValueTrips(t *testing.T) {
	g, _ := encMgmtGateway(t)

	// A value sealed under the CURRENT (old) master key, sitting in a column the
	// rotation never discovered (arbitrary name, not "*_encrypted").
	sealed, err := g.agentKeyManager.EncryptKey("orphaned-secret-plaintext")
	if err != nil {
		t.Fatalf("seal under old master key: %v", err)
	}

	tx, mock := encRotBeginTx(t)
	// sweepTextColumns: one text column, arbitrarily named.
	mock.ExpectQuery("information_schema").WillReturnRows(
		sqlmock.NewRows([]string{"table_name", "column_name"}).AddRow("stray_secrets", "blob"))
	// readColumnValues: the stray value that still opens with the old key.
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "blob" FROM "stray_secrets"`)).WillReturnRows(
		sqlmock.NewRows([]string{"blob"}).AddRow(sealed))

	err = g.verifyNoOldKeyValuesRemain(context.Background(), tx)
	if err == nil {
		t.Fatal("a value still sealed under the old key must abort the rotation")
	}
	if !strings.Contains(err.Error(), "completeness check FAILED") {
		t.Errorf("the abort should name the completeness check, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "stray_secrets.blob") {
		t.Errorf("the abort should name the offending table.column, got %q", err.Error())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sweep did not run the expected queries: %v", err)
	}
}

// TestEncRotCompl_Sweep_NoOldKeyValue_Passes proves the sweep does NOT fire on an
// agent-key envelope or legacy plaintext -- the no-false-positive guarantee. The
// agent-key envelope is sealed with a key that is NOT the master key, so the
// master-only decryptKey returns an error and the value is left alone; without
// this guarantee every agent-key envelope in the DB would falsely abort every
// rotation.
func TestEncRotCompl_Sweep_NoOldKeyValue_Passes(t *testing.T) {
	g, _ := encMgmtGateway(t)

	// A genuine agent-key envelope: AES-256-GCM sealed with a 32-byte key that is
	// NOT the master key (exactly what EncryptWithAgentKey produces). It opens with
	// neither master key.
	agentKM := &AgentKeyManager{masterKey: bytes.Repeat([]byte{0x5a}, 32)}
	if bytes.Equal(agentKM.masterKey, g.agentKeyManager.masterKey) {
		t.Fatal("test setup: the stand-in agent key must differ from the master key")
	}
	agentEnv, err := agentKM.EncryptKey("wireguard-preshared-key")
	if err != nil {
		t.Fatalf("seal agent-key envelope: %v", err)
	}

	tx, mock := encRotBeginTx(t)
	// sweepTextColumns: two text columns, scanned in returned order.
	mock.ExpectQuery("information_schema").WillReturnRows(
		sqlmock.NewRows([]string{"table_name", "column_name"}).
			AddRow("wireguard_peers", "preshared_key_encrypted").
			AddRow("users", "username"))
	// An agent-key envelope in an *_encrypted column: opens with no master key.
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "preshared_key_encrypted" FROM "wireguard_peers"`)).WillReturnRows(
		sqlmock.NewRows([]string{"preshared_key_encrypted"}).AddRow(agentEnv))
	// Legacy plaintext in an ordinary text column: not an envelope at all.
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT "username" FROM "users"`)).WillReturnRows(
		sqlmock.NewRows([]string{"username"}).AddRow("just-a-plaintext-name"))

	if err := g.verifyNoOldKeyValuesRemain(context.Background(), tx); err != nil {
		t.Fatalf("an agent-key envelope and legacy plaintext must not trip the sweep: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("sweep did not scan every enumerated column: %v", err)
	}
}
