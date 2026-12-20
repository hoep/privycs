//go:build integration

package main

// Real-PostgreSQL verifier for the master-key rotation in
// encryption_management_api.go.
//
// WHY THIS EXISTS ALONGSIDE THE sqlmock SUITE
// (encryption_rotation_atomicity_test.go). sqlmock proves the CODE CONTRACT: on a
// self-check failure rotateMasterKey issues ROLLBACK and never COMMIT, and the
// in-memory master key does not move. What sqlmock CANNOT prove -- because it
// scripts the discovery result rather than running it -- is the pair of
// properties whose absence caused the original disaster (a hardcoded, and partly
// misspelled, column list that silently re-sealed 3 of 45 columns and orphaned
// ~729 of 798 secrets while reporting success):
//
//  1. catalog discovery, run against the REAL migrated schema, finds the real
//     "*_encrypted" columns and does not hard-error on any of them; and
//  2. a genuine ROLLBACK commits NOTHING against a real transaction -- every
//     row the rotation touched, including a table whose own UPDATE would have
//     succeeded, is byte-for-byte as it was before.
//
// Both are exercised here against a throwaway PostgreSQL container (the full
// migrations baseline, real *_encrypted columns, real integer PKs). The helper
// self-Skips when Docker is absent, so this file never fails a runner that
// cannot start containers. Run with:
//
//	go test -tags=integration ./cmd/gateway/ -run EncRotIntegration

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// encRotIntGateway boots a real-Postgres-backed Gateway whose agentKeyManager
// holds the OLD passphrase, and returns it with the raw *sql.DB for seeding and
// out-of-band verification queries.
func encRotIntGateway(t *testing.T, oldPassphrase string) (*Gateway, *sql.DB) {
	t.Helper()
	g, db := newIntegrationGateway(t)
	// rotateMasterKey reads the DB through g.connectionPool.GetDB(); the harness
	// only wires g.dbManager.connectionPool. Point both at the same pool.
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = keyManagerForKeyString(oldPassphrase)
	return g, db
}

// encRotIntSeed inserts one agent_encryption_keys row and one openvpn_clients
// row, each sealed under the OLD key, bypassing FK triggers with a
// transaction-scoped replica role so the two-table seed needs no interface/agent
// parents. SET LOCAL auto-resets on COMMIT, so no pooled connection is left in
// replica mode (which would suppress the fault trigger installed afterwards).
func encRotIntSeed(t *testing.T, db *sql.DB, km *AgentKeyManager, agentSecret, clientSecret string) (agentCipher, clientCipher string) {
	t.Helper()
	ctx := context.Background()

	var err error
	if agentCipher, err = km.EncryptKey(agentSecret); err != nil {
		t.Fatalf("seal agent secret: %v", err)
	}
	if clientCipher, err = km.EncryptKey(clientSecret); err != nil {
		t.Fatalf("seal client secret: %v", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("seed begin: %v", err)
	}
	// Superuser-only; the testcontainers postgres user is the superuser.
	if _, err := tx.ExecContext(ctx, "SET LOCAL session_replication_role = replica"); err != nil {
		_ = tx.Rollback()
		t.Fatalf("seed set replica role: %v", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO agent_encryption_keys (id, agent_id, encryption_key_encrypted, key_version)
		 VALUES (1, 'encrot-itest-agent', $1, 1)`, agentCipher); err != nil {
		_ = tx.Rollback()
		t.Fatalf("seed agent key: %v", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO openvpn_clients (id, interface_id, client_name, private_key_encrypted)
		 VALUES (1, 1, 'encrot-itest-client', $1)`, clientCipher); err != nil {
		_ = tx.Rollback()
		t.Fatalf("seed openvpn client: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("seed commit: %v", err)
	}
	return agentCipher, clientCipher
}

// encRotIntStored reads one *_encrypted value back on a fresh statement (outside
// any aborted transaction), so it reflects what the database actually committed.
func encRotIntStored(t *testing.T, db *sql.DB, table, col string, id int) string {
	t.Helper()
	var v string
	// #nosec G201 -- table/col are test literals, not user input.
	q := "SELECT " + col + " FROM " + table + " WHERE id = $1"
	if err := db.QueryRowContext(context.Background(), q, id).Scan(&v); err != nil {
		t.Fatalf("read %s.%s id=%d: %v", table, col, id, err)
	}
	return v
}

func encRotIntRowCount(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	// #nosec G201 -- table is a test literal.
	if err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

// TestEncRotIntegration_CorruptedRow_CommitsNothing is the honest "commits
// nothing" proof the owner requires before unsealing.
//
// A BEFORE UPDATE trigger on openvpn_clients corrupts private_key_encrypted to a
// non-envelope on write. The agent_encryption_keys row has NO trigger, so its
// UPDATE would land cleanly and COMMIT if the rotation were not all-or-nothing.
// The pre-commit self-check re-reads the corrupted openvpn_clients row, finds it
// is not what was written (and therefore does not open with the new key), and
// fails. The whole transaction must roll back -- proving that even the
// clean-updating agent-key row is reverted in lockstep.
func TestEncRotIntegration_CorruptedRow_CommitsNothing(t *testing.T) {
	const (
		oldPass      = "encrot-old-master-passphrase-000000000000"
		newPass      = "encrot-brand-new-master-passphrase-1111111"
		agentSecret  = "agent-key-material-plaintext"
		clientSecret = "openvpn-client-private-key-plaintext"
	)

	g, db := encRotIntGateway(t, oldPass)
	oldKM := g.agentKeyManager
	newKM := keyManagerForKeyString(newPass)
	ctx := context.Background()

	agentCipher, clientCipher := encRotIntSeed(t, db, oldKM, agentSecret, clientSecret)

	// Install the fault trigger AFTER seeding (outside replica mode) so it fires
	// during the rotation's UPDATE.
	if _, err := db.ExecContext(ctx, `
		CREATE OR REPLACE FUNCTION encrot_itest_corrupt() RETURNS trigger AS $$
		BEGIN
			NEW.private_key_encrypted := 'corrupted-not-a-valid-envelope';
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;`); err != nil {
		t.Fatalf("create trigger function: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		CREATE TRIGGER encrot_itest_corrupt_trg
		BEFORE UPDATE ON openvpn_clients
		FOR EACH ROW EXECUTE FUNCTION encrot_itest_corrupt();`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}

	keyBefore := append([]byte(nil), g.agentKeyManager.masterKey...)

	plan, err := g.rotateMasterKey(ctx, newPass, newKM)

	// (1) The rotation must ABORT naming the self-check, and hand back no plan.
	if err == nil {
		t.Fatal("a row the database corrupted on write must abort the rotation, not commit it")
	}
	if !strings.Contains(err.Error(), "self-check FAILED") {
		t.Fatalf("the abort should name the self-check, got %q", err.Error())
	}
	if plan != nil {
		t.Errorf("an aborted rotation must not hand back a plan, got %+v", plan)
	}

	// (2) The in-memory master key must not have moved (caller swaps only on success).
	if string(g.agentKeyManager.masterKey) != string(keyBefore) {
		t.Fatal("master key was swapped despite the rotation aborting")
	}

	// (3) BOTH rows -- on a FRESH statement outside the aborted tx -- still hold
	// their ORIGINAL old-key ciphertext byte-for-byte. This is the all-or-nothing
	// proof: the agent-key UPDATE had no trigger and would have committed, yet it
	// too was rolled back.
	gotAgent := encRotIntStored(t, db, "agent_encryption_keys", "encryption_key_encrypted", 1)
	if gotAgent != agentCipher {
		t.Errorf("agent_encryption_keys was not rolled back: stored %q, want original %q", gotAgent, agentCipher)
	}
	gotClient := encRotIntStored(t, db, "openvpn_clients", "private_key_encrypted", 1)
	if gotClient != clientCipher {
		t.Errorf("openvpn_clients was not rolled back: stored %q, want original %q", gotClient, clientCipher)
	}

	// (4) Both surviving values still open with the OLD key and NOT the new one --
	// the database still holds exactly the pre-rotation secrets.
	if pt, decErr := oldKM.decryptKey(gotAgent); decErr != nil || pt != agentSecret {
		t.Errorf("agent secret no longer opens with the old key: pt=%q err=%v", pt, decErr)
	}
	if pt, decErr := oldKM.decryptKey(gotClient); decErr != nil || pt != clientSecret {
		t.Errorf("client secret no longer opens with the old key: pt=%q err=%v", pt, decErr)
	}
	if _, decErr := newKM.decryptKey(gotAgent); decErr == nil {
		t.Error("agent secret unexpectedly opens with the NEW key -- the rotation was not rolled back")
	}
	if _, decErr := newKM.decryptKey(gotClient); decErr == nil {
		t.Error("client secret unexpectedly opens with the NEW key -- the rotation was not rolled back")
	}

	// (5) Row counts unchanged: nothing inserted or deleted by the aborted run.
	if n := encRotIntRowCount(t, db, "agent_encryption_keys"); n != 1 {
		t.Errorf("agent_encryption_keys row count changed: %d, want 1", n)
	}
	if n := encRotIntRowCount(t, db, "openvpn_clients"); n != 1 {
		t.Errorf("openvpn_clients row count changed: %d, want 1", n)
	}
}

// TestEncRotIntegration_HappyPath_CommitsAndReseals proves the flip side: with no
// fault injected, catalog discovery finds the real columns, the rotation COMMITS,
// and every seeded value now opens with the NEW key and no longer with the old
// one. Without this, "always refuses" would trivially pass the fault test while
// being useless. The new key lands in a temp secrets.env, never /etc/privycs.
func TestEncRotIntegration_HappyPath_CommitsAndReseals(t *testing.T) {
	const (
		oldPass      = "encrot-happy-old-passphrase-2222222222222"
		newPass      = "encrot-happy-new-passphrase-3333333333333"
		agentSecret  = "happy-agent-key-material"
		clientSecret = "happy-openvpn-client-private-key"
	)

	// saveMasterKeyToSecretsEnv writes agentSecretsFile on the commit path; point
	// it at a temp file so the real /etc/privycs/secrets.env is never touched.
	// Package-level var: restore it and do not run in parallel.
	origSecretsFile := agentSecretsFile
	agentSecretsFile = filepath.Join(t.TempDir(), "secrets.env")
	t.Cleanup(func() { agentSecretsFile = origSecretsFile })
	t.Setenv("PRIVYCS_MASTER_KEY", "") // a committed rotation sets it; restored after the test

	g, db := encRotIntGateway(t, oldPass)
	oldKM := g.agentKeyManager
	newKM := keyManagerForKeyString(newPass)
	ctx := context.Background()

	encRotIntSeed(t, db, oldKM, agentSecret, clientSecret)

	plan, err := g.rotateMasterKey(ctx, newPass, newKM)
	if err != nil {
		t.Fatalf("a clean rotation against the real schema must commit, got %v", err)
	}
	if plan == nil {
		t.Fatal("a committed rotation must return its plan")
	}
	if plan.verified != len(plan.updates) || len(plan.updates) < 2 {
		t.Fatalf("expected every update verified and at least the 2 seeded rows re-sealed, got verified=%d updates=%d",
			plan.verified, len(plan.updates))
	}

	// Every seeded value now opens with the NEW key and NOT the old one.
	gotAgent := encRotIntStored(t, db, "agent_encryption_keys", "encryption_key_encrypted", 1)
	gotClient := encRotIntStored(t, db, "openvpn_clients", "private_key_encrypted", 1)
	if pt, decErr := newKM.decryptKey(gotAgent); decErr != nil || pt != agentSecret {
		t.Errorf("agent secret does not open with the new key after commit: pt=%q err=%v", pt, decErr)
	}
	if pt, decErr := newKM.decryptKey(gotClient); decErr != nil || pt != clientSecret {
		t.Errorf("client secret does not open with the new key after commit: pt=%q err=%v", pt, decErr)
	}
	if _, decErr := oldKM.decryptKey(gotAgent); decErr == nil {
		t.Error("agent secret still opens with the OLD key after a committed rotation")
	}
	if _, decErr := oldKM.decryptKey(gotClient); decErr == nil {
		t.Error("client secret still opens with the OLD key after a committed rotation")
	}

	// The new key was persisted to the temp secrets.env before the commit.
	data, readErr := os.ReadFile(agentSecretsFile)
	if readErr != nil {
		t.Fatalf("read temp secrets.env: %v", readErr)
	}
	if !strings.Contains(string(data), "PRIVYCS_MASTER_KEY="+newPass) {
		t.Errorf("temp secrets.env does not carry the new master key: %s", string(data))
	}
}
