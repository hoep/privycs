package main

// sqlmock-driven coverage for AgentKeyManager's key-lifecycle + agent-key crypto
// surface (security-critical, WS3). The master key IS injectable: the
// constructor NewAgentKeyManager(getDB, masterKey) takes it directly and the
// getDB closure lets us hand the manager a sqlmock-backed *sql.DB. No real DB
// and no /etc/privycs access is involved.
//
// The pure-master-key crypto (EncryptKey/decryptKey/NewAgentKeyManager) is
// already exercised in agent_key_manager_test.go; this file targets the
// DB-touching and agent-key-backed paths:
//
//   - GetOrGenerateAgentKey / getActiveKeyForAgent / generateNewKeyForAgent
//   - DecryptWithAgentKey   (agent-key AES-GCM round-trip)
//   - EncryptWithAgentKey   (agent-key encrypt)
//   - DecryptWithAnyAgentKey (tolerant multi-key decrypt)
//   - ReEncryptForAgent     (source-key decrypt -> target-key encrypt)
//   - RotateAgentKey
//   - GetAgentKeyStats
//   - error paths (DB error, no rows, bad ciphertext, wrong key)

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// newMockKeyManager builds an AgentKeyManager whose getDB closure returns a
// sqlmock-backed *sql.DB. Returns the manager, the mock, and a cleanup.
func newMockKeyManager(t *testing.T) (*AgentKeyManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	km := NewAgentKeyManager(func() *sql.DB { return db }, "mock-master-key")
	return km, mock
}

// encryptAgentKeyForRow encrypts a hex agent key with the master key, exactly
// as generateNewKeyForAgent would, so we can stage realistic DB rows.
func encryptAgentKeyForRow(t *testing.T, km *AgentKeyManager, hexAgentKey string) string {
	t.Helper()
	enc, err := km.EncryptKey(hexAgentKey)
	if err != nil {
		t.Fatalf("EncryptKey for row: %v", err)
	}
	return enc
}

// randomHexAgentKey returns a 64-hex-char (32-byte) agent key.
func randomHexAgentKey(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("rand: %v", err)
	}
	return hex.EncodeToString(b)
}

// gcmEncryptWithHexKey encrypts plaintext with a hex agent key the same way
// EncryptWithAgentKey does (nonce-prefixed AES-256-GCM, base64-encoded).
func gcmEncryptWithHexKey(t *testing.T, hexKey, plaintext string) string {
	t.Helper()
	keyBytes, err := hex.DecodeString(hexKey)
	if err != nil {
		t.Fatalf("decode hex key: %v", err)
	}
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		t.Fatalf("cipher: %v", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatalf("gcm: %v", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		t.Fatalf("nonce: %v", err)
	}
	ct := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ct)
}

// ===== getActiveKeyForAgent / GetOrGenerateAgentKey =====

func TestGetActiveKeyForAgent_Found(t *testing.T) {
	km, mock := newMockKeyManager(t)
	hexKey := randomHexAgentKey(t)
	encKey := encryptAgentKeyForRow(t, km, hexKey)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encKey))

	got, err := km.getActiveKeyForAgent("agent-1")
	if err != nil {
		t.Fatalf("getActiveKeyForAgent: %v", err)
	}
	if got != hexKey {
		t.Errorf("decrypted key mismatch: got %q want %q", got, hexKey)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGetActiveKeyForAgent_NoRows(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("ghost").
		WillReturnError(sql.ErrNoRows)

	_, err := km.getActiveKeyForAgent("ghost")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestGetActiveKeyForAgent_DBError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-x").
		WillReturnError(errors.New("connection refused"))

	_, err := km.getActiveKeyForAgent("agent-x")
	if err == nil {
		t.Fatal("expected DB error to propagate")
	}
}

func TestGetActiveKeyForAgent_UndecryptableRow(t *testing.T) {
	km, mock := newMockKeyManager(t)
	// Row contains garbage that is valid base64 but not a real ciphertext.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-bad").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).
			AddRow(base64.StdEncoding.EncodeToString([]byte("too-short-bad"))))

	_, err := km.getActiveKeyForAgent("agent-bad")
	if err == nil {
		t.Fatal("expected decrypt failure for garbage row")
	}
}

func TestGetOrGenerateAgentKey_ReturnsExisting(t *testing.T) {
	km, mock := newMockKeyManager(t)
	hexKey := randomHexAgentKey(t)
	encKey := encryptAgentKeyForRow(t, km, hexKey)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encKey))
	// Success path also bumps last_used.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	got, err := km.GetOrGenerateAgentKey("agent-1")
	if err != nil {
		t.Fatalf("GetOrGenerateAgentKey: %v", err)
	}
	if got != hexKey {
		t.Errorf("got %q want %q", got, hexKey)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// ===== generateNewKeyForAgent (via GetOrGenerateAgentKey when none exists) =====

// expectKeyGeneration stages the DB calls generateNewKeyForAgent makes:
// deactivate old keys, insert new key, insert "created" audit row.
func expectKeyGeneration(mock sqlmock.Sqlmock, agentID string) {
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs(agentID).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_keys")).
		WithArgs(agentID, sqlmock.AnyArg(), agentID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_key_audit")).
		WithArgs(agentID, "created", 0, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
}

func TestGetOrGenerateAgentKey_GeneratesWhenMissing(t *testing.T) {
	km, mock := newMockKeyManager(t)

	// No active key -> getActiveKeyForAgent returns error -> generate.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("new-agent").
		WillReturnError(sql.ErrNoRows)
	expectKeyGeneration(mock, "new-agent")

	got, err := km.GetOrGenerateAgentKey("new-agent")
	if err != nil {
		t.Fatalf("GetOrGenerateAgentKey: %v", err)
	}
	if len(got) != 64 {
		t.Errorf("generated key should be 64 hex chars, got len %d", len(got))
	}
	if _, err := hex.DecodeString(got); err != nil {
		t.Errorf("generated key is not valid hex: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGenerateNewKeyForAgent_InsertError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	// deactivate succeeds, insert fails -> error surfaces.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-fail").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_keys")).
		WithArgs("agent-fail", sqlmock.AnyArg(), "agent-fail").
		WillReturnError(errors.New("insert failed"))

	_, err := km.generateNewKeyForAgent("agent-fail")
	if err == nil {
		t.Fatal("expected insert error to surface")
	}
}

// ===== DecryptWithAgentKey =====

func TestDecryptWithAgentKey_RoundTrip(t *testing.T) {
	km, mock := newMockKeyManager(t)
	hexKey := randomHexAgentKey(t)
	encKey := encryptAgentKeyForRow(t, km, hexKey)
	secret := "wireguard-private-key-payload"
	payload := gcmEncryptWithHexKey(t, hexKey, secret)

	// GetOrGenerateAgentKey -> getActiveKeyForAgent hit + last_used bump.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encKey))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	got, err := km.DecryptWithAgentKey("agent-1", payload)
	if err != nil {
		t.Fatalf("DecryptWithAgentKey: %v", err)
	}
	if got != secret {
		t.Errorf("round-trip mismatch: got %q want %q", got, secret)
	}
}

func TestDecryptWithAgentKey_EmptyReturnsEmpty(t *testing.T) {
	km, _ := newMockKeyManager(t)
	got, err := km.DecryptWithAgentKey("agent-1", "")
	if err != nil || got != "" {
		t.Fatalf("empty input should return empty/no-error, got %q / %v", got, err)
	}
}

func TestDecryptWithAgentKey_GetKeyError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	// No key + generation insert fails => GetOrGenerateAgentKey errors.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-z").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-z").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_keys")).
		WithArgs("agent-z", sqlmock.AnyArg(), "agent-z").
		WillReturnError(errors.New("insert boom"))

	_, err := km.DecryptWithAgentKey("agent-z", "Zm9v")
	if err == nil {
		t.Fatal("expected error when agent key cannot be obtained")
	}
}

func TestDecryptWithAgentKey_BadCiphertext(t *testing.T) {
	km, mock := newMockKeyManager(t)
	hexKey := randomHexAgentKey(t)
	encKey := encryptAgentKeyForRow(t, km, hexKey)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encKey))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Valid base64 but not real GCM ciphertext (too short for nonce).
	_, err := km.DecryptWithAgentKey("agent-1", base64.StdEncoding.EncodeToString([]byte{0x00, 0x01}))
	if err == nil {
		t.Fatal("expected decrypt error for malformed ciphertext")
	}
}

// ===== EncryptWithAgentKey =====

func TestEncryptWithAgentKey_RoundTrip(t *testing.T) {
	km, mock := newMockKeyManager(t)
	hexKey := randomHexAgentKey(t)
	encKey := encryptAgentKeyForRow(t, km, hexKey)
	plaintext := "secret-to-clone"

	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("target").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encKey))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("target").
		WillReturnResult(sqlmock.NewResult(0, 1))

	enc, err := km.EncryptWithAgentKey("target", plaintext)
	if err != nil {
		t.Fatalf("EncryptWithAgentKey: %v", err)
	}
	if enc == "" || enc == plaintext {
		t.Fatal("ciphertext should be non-empty and differ from plaintext")
	}

	// Confirm it decrypts back with the same hex key.
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	keyBytes, _ := hex.DecodeString(hexKey)
	block, _ := aes.NewCipher(keyBytes)
	gcm, _ := cipher.NewGCM(block)
	ns := gcm.NonceSize()
	dec, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		t.Fatalf("verify decrypt: %v", err)
	}
	if string(dec) != plaintext {
		t.Errorf("round-trip mismatch: got %q want %q", dec, plaintext)
	}
}

func TestEncryptWithAgentKey_EmptyReturnsEmpty(t *testing.T) {
	km, _ := newMockKeyManager(t)
	got, err := km.EncryptWithAgentKey("a", "")
	if err != nil || got != "" {
		t.Fatalf("empty plaintext should return empty/no-error, got %q / %v", got, err)
	}
}

func TestEncryptWithAgentKey_GetKeyError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("agent-q").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-q").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_keys")).
		WithArgs("agent-q", sqlmock.AnyArg(), "agent-q").
		WillReturnError(errors.New("insert boom"))

	_, err := km.EncryptWithAgentKey("agent-q", "data")
	if err == nil {
		t.Fatal("expected error when agent key cannot be obtained")
	}
}

// ===== DecryptWithAnyAgentKey =====

func TestDecryptWithAnyAgentKey_SecondKeyMatches(t *testing.T) {
	km, mock := newMockKeyManager(t)
	keyA := randomHexAgentKey(t)
	keyB := randomHexAgentKey(t)
	encA := encryptAgentKeyForRow(t, km, keyA)
	encB := encryptAgentKeyForRow(t, km, keyB)
	secret := "migration-payload"
	// Encrypt with key B; key A is listed first and must be skipped.
	payload := gcmEncryptWithHexKey(t, keyB, secret)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")).
		WithArgs("src").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).
			AddRow(encA).
			AddRow(encB))

	got, err := km.DecryptWithAnyAgentKey("src", payload)
	if err != nil {
		t.Fatalf("DecryptWithAnyAgentKey: %v", err)
	}
	if got != secret {
		t.Errorf("got %q want %q", got, secret)
	}
}

func TestDecryptWithAnyAgentKey_EmptyReturnsEmpty(t *testing.T) {
	km, _ := newMockKeyManager(t)
	got, err := km.DecryptWithAnyAgentKey("src", "")
	if err != nil || got != "" {
		t.Fatalf("empty input should return empty/no-error, got %q / %v", got, err)
	}
}

func TestDecryptWithAnyAgentKey_NoKeyMatches(t *testing.T) {
	km, mock := newMockKeyManager(t)
	keyA := randomHexAgentKey(t)
	encA := encryptAgentKeyForRow(t, km, keyA)
	// Payload encrypted with an unrelated key not present in the DB rows.
	payload := gcmEncryptWithHexKey(t, randomHexAgentKey(t), "secret")

	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")).
		WithArgs("src").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(encA))

	_, err := km.DecryptWithAnyAgentKey("src", payload)
	if err == nil {
		t.Fatal("expected failure when no key decrypts the payload")
	}
}

func TestDecryptWithAnyAgentKey_QueryError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")).
		WithArgs("src").
		WillReturnError(errors.New("db down"))

	_, err := km.DecryptWithAnyAgentKey("src", "Zm9v")
	if err == nil {
		t.Fatal("expected query error to propagate")
	}
}

// ===== ReEncryptForAgent =====

func TestReEncryptForAgent_RoundTrip(t *testing.T) {
	km, mock := newMockKeyManager(t)
	srcKey := randomHexAgentKey(t)
	tgtKey := randomHexAgentKey(t)
	srcEnc := encryptAgentKeyForRow(t, km, srcKey)
	tgtEnc := encryptAgentKeyForRow(t, km, tgtKey)
	secret := "cross-agent-secret"
	payload := gcmEncryptWithHexKey(t, srcKey, secret)

	// Step 1: DecryptWithAnyAgentKey(source) lists source keys.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")).
		WithArgs("src").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(srcEnc))
	// Step 2: EncryptWithAgentKey(target) -> GetOrGenerateAgentKey -> active select + last_used.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("tgt").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(tgtEnc))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("tgt").
		WillReturnResult(sqlmock.NewResult(0, 1))

	reEnc, err := km.ReEncryptForAgent("src", "tgt", payload)
	if err != nil {
		t.Fatalf("ReEncryptForAgent: %v", err)
	}
	if reEnc == "" || reEnc == payload {
		t.Fatal("re-encrypted value should be non-empty and differ from source payload")
	}

	// Verify the result decrypts to the original secret under the target key.
	raw, _ := base64.StdEncoding.DecodeString(reEnc)
	keyBytes, _ := hex.DecodeString(tgtKey)
	block, _ := aes.NewCipher(keyBytes)
	gcm, _ := cipher.NewGCM(block)
	ns := gcm.NonceSize()
	dec, err := gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		t.Fatalf("verify decrypt: %v", err)
	}
	if string(dec) != secret {
		t.Errorf("re-encrypt round-trip mismatch: got %q want %q", dec, secret)
	}
}

func TestReEncryptForAgent_EmptyReturnsEmpty(t *testing.T) {
	km, _ := newMockKeyManager(t)
	got, err := km.ReEncryptForAgent("src", "tgt", "")
	if err != nil || got != "" {
		t.Fatalf("empty input should return empty/no-error, got %q / %v", got, err)
	}
}

func TestReEncryptForAgent_MasterKeyFallback(t *testing.T) {
	km, mock := newMockKeyManager(t)
	tgtKey := randomHexAgentKey(t)
	tgtEnc := encryptAgentKeyForRow(t, km, tgtKey)
	secret := "master-key-encrypted-blob"
	// Payload encrypted directly with the master key (decryptKey fallback path).
	payload, err := km.EncryptKey(secret)
	if err != nil {
		t.Fatalf("EncryptKey: %v", err)
	}

	// Source has no keys that decrypt the payload -> DecryptWithAnyAgentKey fails
	// -> falls back to master-key decryptKey, which succeeds.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")).
		WithArgs("src").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"})) // empty set
	// Then encrypt for target.
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted")).
		WithArgs("tgt").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow(tgtEnc))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("tgt").
		WillReturnResult(sqlmock.NewResult(0, 1))

	reEnc, err := km.ReEncryptForAgent("src", "tgt", payload)
	if err != nil {
		t.Fatalf("ReEncryptForAgent (master fallback): %v", err)
	}
	if reEnc == "" {
		t.Fatal("expected non-empty re-encrypted output")
	}
}

func TestReEncryptForAgent_CannotDecryptSource(t *testing.T) {
	km, mock := newMockKeyManager(t)
	// Source decrypt fails AND master-key decrypt fails (garbage payload).
	mock.ExpectQuery(regexp.QuoteMeta("SELECT encryption_key_encrypted FROM agent_encryption_keys")).
		WithArgs("src").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"})) // empty

	_, err := km.ReEncryptForAgent("src", "tgt", "!!!not-base64!!!")
	if err == nil {
		t.Fatal("expected error when source payload cannot be decrypted")
	}
}

// ===== RotateAgentKey =====

func TestRotateAgentKey_Success(t *testing.T) {
	km, mock := newMockKeyManager(t)
	// generateNewKeyForAgent: deactivate, insert key, audit "created".
	expectKeyGeneration(mock, "agent-rot")
	// RotateAgentKey then logs an additional "rotated" audit row.
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_key_audit")).
		WithArgs("agent-rot", "rotated", 0, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))

	newKey, err := km.RotateAgentKey("agent-rot")
	if err != nil {
		t.Fatalf("RotateAgentKey: %v", err)
	}
	if len(newKey) != 64 {
		t.Errorf("rotated key should be 64 hex chars, got %d", len(newKey))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestRotateAgentKey_GenerateFails(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectExec(regexp.QuoteMeta("UPDATE agent_encryption_keys")).
		WithArgs("agent-rot").
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO agent_encryption_keys")).
		WithArgs("agent-rot", sqlmock.AnyArg(), "agent-rot").
		WillReturnError(errors.New("store failed"))

	_, err := km.RotateAgentKey("agent-rot")
	if err == nil {
		t.Fatal("expected rotate to fail when key generation fails")
	}
}

// ===== GetAgentKeyStats =====

func TestGetAgentKeyStats_Success(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(DISTINCT agent_id) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM agent_encryption_keys WHERE DATE(created_at) = CURRENT_DATE")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	stats, err := km.GetAgentKeyStats()
	if err != nil {
		t.Fatalf("GetAgentKeyStats: %v", err)
	}
	if stats["total_active_keys"] != 7 {
		t.Errorf("total_active_keys = %v, want 7", stats["total_active_keys"])
	}
	if stats["total_agents_with_keys"] != 3 {
		t.Errorf("total_agents_with_keys = %v, want 3", stats["total_agents_with_keys"])
	}
	if stats["keys_created_today"] != 2 {
		t.Errorf("keys_created_today = %v, want 2", stats["keys_created_today"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestGetAgentKeyStats_ActiveCountError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnError(errors.New("db error"))

	_, err := km.GetAgentKeyStats()
	if err == nil {
		t.Fatal("expected error when active-count query fails")
	}
}

func TestGetAgentKeyStats_AgentsCountError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(DISTINCT agent_id) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnError(errors.New("db error"))

	_, err := km.GetAgentKeyStats()
	if err == nil {
		t.Fatal("expected error when distinct-agents query fails")
	}
}

func TestGetAgentKeyStats_TodayCountError(t *testing.T) {
	km, mock := newMockKeyManager(t)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(DISTINCT agent_id) FROM agent_encryption_keys WHERE is_active = true")).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM agent_encryption_keys WHERE DATE(created_at) = CURRENT_DATE")).
		WillReturnError(errors.New("db error"))

	_, err := km.GetAgentKeyStats()
	if err == nil {
		t.Fatal("expected error when today-count query fails")
	}
}
