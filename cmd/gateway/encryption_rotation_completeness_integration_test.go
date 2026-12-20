//go:build integration

package main

// Real-PostgreSQL verifier for the COMPLETENESS proof added to the master-key
// rotation in encryption_management_api.go (verifyNoOldKeyValuesRemain).
//
// The rotation was already all-or-nothing SAFE. The remaining gap was
// COMPLETENESS: a master-sealed column that discovery misses -- one not named
// "*_encrypted" and not in misnamedMasterSealedColumns -- is never read by
// planColumn, so its value stays sealed under the OLD master key and becomes
// permanently unreadable the moment the caller discards that key after COMMIT.
//
// The sqlmock suite (encryption_rotation_completeness_test.go) proves the CODE
// CONTROL FLOW: the enumerate+scan loop trips on an old-key value and does not
// trip on an agent-key envelope. What sqlmock cannot prove -- because it scripts
// the enumeration rather than running it -- is that against the REAL migrated
// schema:
//
//  1. a value sealed under the old key in an UNDISCOVERED text column actually
//     aborts the rotation and commits NOTHING (the discovered column still holds
//     its old-key ciphertext, the master key is unchanged); and
//  2. an AGENT-KEY envelope present in a text column does NOT trip the sweep, so
//     the rotation still completes (no false positive); and
//  3. with no stray old-key value, the rotation completes.
//
// Reuses the harness helpers in encryption_rotation_atomicity_integration_test.go
// (encRotIntGateway / encRotIntSeed / encRotIntStored / encRotIntRowCount). Runs
// against a throwaway PostgreSQL container; self-Skips when Docker is absent. Run
// with:
//
//	go test -tags=integration ./cmd/gateway/ -run EncRotCompl

import (
	"context"
	"crypto/rand"
	"path/filepath"
	"strings"
	"testing"
)

// TestEncRotCompl_UndiscoveredOldKeyColumn_Aborts is the completeness proof: a
// master-sealed value in a column discovery never sees must abort the rotation
// and commit nothing, even though every DISCOVERED column would rotate cleanly.
func TestEncRotCompl_UndiscoveredOldKeyColumn_Aborts(t *testing.T) {
	const (
		oldPass      = "encrotcompl-old-master-passphrase-00000000"
		newPass      = "encrotcompl-new-master-passphrase-11111111"
		agentSecret  = "compl-agent-key-material-plaintext"
		clientSecret = "compl-openvpn-client-private-key"
		straySecret  = "compl-stray-master-sealed-secret"
	)

	g, db := encRotIntGateway(t, oldPass)
	oldKM := g.agentKeyManager
	newKM := keyManagerForKeyString(newPass)
	ctx := context.Background()

	// Seed the normally-discovered *_encrypted columns under the old key.
	agentCipher, clientCipher := encRotIntSeed(t, db, oldKM, agentSecret, clientSecret)

	// A table with a text column NOT named "*_encrypted" and NOT in
	// misnamedMasterSealedColumns -- the undiscovered surface the sweep exists to
	// cover. It has no id column either, to prove the sweep reads it anyway.
	if _, err := db.ExecContext(ctx, `CREATE TABLE encrotcompl_stray (label text, secret_blob text)`); err != nil {
		t.Fatalf("create stray table: %v", err)
	}
	strayCipher, err := oldKM.EncryptKey(straySecret)
	if err != nil {
		t.Fatalf("seal stray secret under old key: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO encrotcompl_stray (label, secret_blob) VALUES ('orphan', $1)`, strayCipher); err != nil {
		t.Fatalf("seed stray value: %v", err)
	}

	keyBefore := append([]byte(nil), g.agentKeyManager.masterKey...)

	plan, err := g.rotateMasterKey(ctx, newPass, newKM)

	// (1) The rotation must ABORT naming the completeness check, and hand back no plan.
	if err == nil {
		t.Fatal("a master-sealed value in an undiscovered column must abort the rotation, not commit it")
	}
	if !strings.Contains(err.Error(), "completeness check FAILED") {
		t.Fatalf("the abort should name the completeness check, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "encrotcompl_stray.secret_blob") {
		t.Fatalf("the abort should name the offending table.column, got %q", err.Error())
	}
	if plan != nil {
		t.Errorf("an aborted rotation must not hand back a plan, got %+v", plan)
	}

	// (2) The in-memory master key must not have moved.
	if string(g.agentKeyManager.masterKey) != string(keyBefore) {
		t.Fatal("master key was swapped despite the rotation aborting")
	}

	// (3) Commits NOTHING: the DISCOVERED columns still hold their ORIGINAL old-key
	// ciphertext byte-for-byte on a fresh statement outside the aborted tx. Their
	// UPDATEs would have committed cleanly were the rotation not all-or-nothing.
	gotAgent := encRotIntStored(t, db, "agent_encryption_keys", "encryption_key_encrypted", 1)
	if gotAgent != agentCipher {
		t.Errorf("agent_encryption_keys was not rolled back: stored %q, want original %q", gotAgent, agentCipher)
	}
	gotClient := encRotIntStored(t, db, "openvpn_clients", "private_key_encrypted", 1)
	if gotClient != clientCipher {
		t.Errorf("openvpn_clients was not rolled back: stored %q, want original %q", gotClient, clientCipher)
	}

	// (4) The discovered values still open with the OLD key and NOT the new one --
	// the database still holds exactly the pre-rotation secrets.
	if pt, decErr := oldKM.decryptKey(gotAgent); decErr != nil || pt != agentSecret {
		t.Errorf("agent secret no longer opens with the old key: pt=%q err=%v", pt, decErr)
	}
	if _, decErr := newKM.decryptKey(gotClient); decErr == nil {
		t.Error("client secret unexpectedly opens with the NEW key -- the rotation was not rolled back")
	}

	// (5) The stray value is untouched and still under the old key.
	var strayAfter string
	if err := db.QueryRowContext(ctx, `SELECT secret_blob FROM encrotcompl_stray WHERE label = 'orphan'`).Scan(&strayAfter); err != nil {
		t.Fatalf("re-read stray value: %v", err)
	}
	if strayAfter != strayCipher {
		t.Errorf("stray value changed: stored %q, want original %q", strayAfter, strayCipher)
	}
}

// TestEncRotCompl_AgentKeyEnvelope_NoFalsePositive proves the flip side against
// the real schema: an AGENT-KEY envelope living in a text column does NOT trip
// the completeness sweep (the master-only decryptKey fails on it), and with no
// stray old-key value the rotation COMMITS. Without this, "always aborts" would
// trivially pass the abort test while being useless. The new key lands in a temp
// secrets.env, never /etc/privycs.
func TestEncRotCompl_AgentKeyEnvelope_NoFalsePositive(t *testing.T) {
	const (
		oldPass      = "encrotcompl-fp-old-passphrase-2222222222"
		newPass      = "encrotcompl-fp-new-passphrase-3333333333"
		agentSecret  = "fp-agent-key-material"
		clientSecret = "fp-openvpn-client-private-key"
	)

	// Keep the real /etc/privycs/secrets.env untouched on the commit path.
	origSecretsFile := agentSecretsFile
	agentSecretsFile = filepath.Join(t.TempDir(), "secrets.env")
	t.Cleanup(func() { agentSecretsFile = origSecretsFile })
	t.Setenv("PRIVYCS_MASTER_KEY", "") // a committed rotation sets it; restored after the test

	g, db := encRotIntGateway(t, oldPass)
	oldKM := g.agentKeyManager
	newKM := keyManagerForKeyString(newPass)
	ctx := context.Background()

	encRotIntSeed(t, db, oldKM, agentSecret, clientSecret)

	// A genuine agent-key envelope: AES-256-GCM sealed with a random 32-byte agent
	// key (byte-identical to what EncryptWithAgentKey produces). It opens with
	// NEITHER master key, so the master-only sweep must leave it alone.
	agentRaw := make([]byte, 32)
	if _, err := rand.Read(agentRaw); err != nil {
		t.Fatalf("gen agent key: %v", err)
	}
	agentKM := &AgentKeyManager{masterKey: agentRaw}
	agentEnv, err := agentKM.EncryptKey("wireguard-preshared-key-plaintext")
	if err != nil {
		t.Fatalf("seal agent-key envelope: %v", err)
	}
	// Store the agent-key envelope in an ordinary text column the sweep will scan.
	if _, err := db.ExecContext(ctx, `CREATE TABLE encrotcompl_agentenv (note text)`); err != nil {
		t.Fatalf("create agentenv table: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO encrotcompl_agentenv (note) VALUES ($1)`, agentEnv); err != nil {
		t.Fatalf("seed agent-key envelope: %v", err)
	}

	plan, err := g.rotateMasterKey(ctx, newPass, newKM)
	if err != nil {
		t.Fatalf("an agent-key envelope must not abort the rotation, got %v", err)
	}
	if plan == nil {
		t.Fatal("a committed rotation must return its plan")
	}
	if plan.verified != len(plan.updates) || len(plan.updates) < 2 {
		t.Fatalf("expected every update verified and at least the 2 seeded rows re-sealed, got verified=%d updates=%d",
			plan.verified, len(plan.updates))
	}

	// The discovered values now open with the NEW key and no longer with the old.
	gotAgent := encRotIntStored(t, db, "agent_encryption_keys", "encryption_key_encrypted", 1)
	if pt, decErr := newKM.decryptKey(gotAgent); decErr != nil || pt != agentSecret {
		t.Errorf("agent secret does not open with the new key after commit: pt=%q err=%v", pt, decErr)
	}
	if _, decErr := oldKM.decryptKey(gotAgent); decErr == nil {
		t.Error("agent secret still opens with the OLD key after a committed rotation")
	}

	// The agent-key envelope is left byte-for-byte alone -- it was never a master
	// envelope, so the sweep neither flagged it nor the rotation rewrote it.
	var envAfter string
	if err := db.QueryRowContext(ctx, `SELECT note FROM encrotcompl_agentenv`).Scan(&envAfter); err != nil {
		t.Fatalf("re-read agent-key envelope: %v", err)
	}
	if envAfter != agentEnv {
		t.Errorf("agent-key envelope was altered: stored %q, want original %q", envAfter, agentEnv)
	}
	if pt, decErr := agentKM.decryptKey(envAfter); decErr != nil || pt != "wireguard-preshared-key-plaintext" {
		t.Errorf("agent-key envelope no longer opens with its own key: pt=%q err=%v", pt, decErr)
	}
}
