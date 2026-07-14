package main

// Coverage tests for the encryption-management HTTP handlers in
// encryption_management_api.go.
//
// Driven via httptest + sqlmock; no real database, filesystem, or agent
// WebSocket is touched. We cover:
//   - HandleGetEncryptionStatus  (200 happy path with masked key + DB counts)
//   - HandleGenerateKey          (200, pure crypto/rand)
//   - HandleChangeMasterKey      (400 bad JSON, 400 short key, 500 tx-begin error)
//   - encryptWithKey / getKeySource pure helpers
//
// The full HandleChangeMasterKey happy path and HandleReReadKeysFromAgents are
// intentionally NOT exercised: the former re-encrypts and writes to
// /etc/privycs/secrets.env, the latter dispatches to a live agent.
//
// Distinct prefix: encMgmt* / TestEncMgmt* (no collision with the
// TestEncryptKey_* round-trip tests in agent_key_manager_test.go).

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// encMgmtGateway builds a Gateway with a mocked DB and a deterministic
// agentKeyManager whose masterKey is a SHA-256 hash (valid 32-byte AES key).
func encMgmtGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	pool := &ConnectionPoolManager{currentDB: db}
	hash := sha256.Sum256([]byte("unit-test-master-key-material-xx"))
	return &Gateway{
		dbManager:       &DatabaseManager{connectionPool: pool},
		connectionPool:  pool,
		agentKeyManager: &AgentKeyManager{masterKey: hash[:]},
	}, mock
}

func encMgmtDecode(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("invalid JSON body %q: %v", string(body), err)
	}
	return m
}

// ---------------------------------------------------------------------------
// HandleGetEncryptionStatus
// ---------------------------------------------------------------------------

func TestEncMgmt_GetStatus_Happy(t *testing.T) {
	g, mock := encMgmtGateway(t)
	// Three COUNT(*) queries run in source order. Errors are ignored by the
	// handler, so we return rows to satisfy sqlmock expectations cleanly.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_peers WHERE preshared_key_encrypted`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_peers WHERE private_key_encrypted`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM agent_encryption_keys WHERE is_active`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/encryption/status", nil)
	rr := httptest.NewRecorder()
	g.HandleGetEncryptionStatus(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	m := encMgmtDecode(t, rr.Body.Bytes())
	if m["success"] != true {
		t.Errorf("expected success=true")
	}
	// 32-byte key -> 64 hex chars.
	if m["key_length"].(float64) != 64 {
		t.Errorf("expected key_length 64, got %v", m["key_length"])
	}
	if m["encrypted_psks"].(float64) != 5 {
		t.Errorf("expected encrypted_psks 5, got %v", m["encrypted_psks"])
	}
	if m["encrypted_keys"].(float64) != 7 {
		t.Errorf("expected encrypted_keys 7, got %v", m["encrypted_keys"])
	}
	if m["agent_keys"].(float64) != 3 {
		t.Errorf("expected agent_keys 3, got %v", m["agent_keys"])
	}
	// Masked key should preserve first 4 + last 4 hex chars.
	masked, _ := m["key_masked"].(string)
	keyHex := hex.EncodeToString(g.agentKeyManager.masterKey)
	if len(masked) != len(keyHex) || masked[:4] != keyHex[:4] {
		t.Errorf("mask malformed: %q vs key %q", masked, keyHex)
	}
}

// ---------------------------------------------------------------------------
// HandleGenerateKey  (pure crypto/rand)
// ---------------------------------------------------------------------------

func TestEncMgmt_GenerateKey_Happy(t *testing.T) {
	g, _ := encMgmtGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/generate-key", nil)
	rr := httptest.NewRecorder()
	g.HandleGenerateKey(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	m := encMgmtDecode(t, rr.Body.Bytes())
	if m["success"] != true {
		t.Errorf("expected success=true")
	}
	key, _ := m["key"].(string)
	if len(key) != 64 { // 32 random bytes -> 64 hex chars
		t.Errorf("expected 64-char hex key, got %d chars", len(key))
	}
	if _, err := hex.DecodeString(key); err != nil {
		t.Errorf("key is not valid hex: %v", err)
	}
	if m["length"].(float64) != 64 {
		t.Errorf("expected length 64, got %v", m["length"])
	}
}

// Two calls must produce different keys (no static value).
func TestEncMgmt_GenerateKey_Unique(t *testing.T) {
	g, _ := encMgmtGateway(t)
	keyOf := func() string {
		rr := httptest.NewRecorder()
		g.HandleGenerateKey(rr, httptest.NewRequest(http.MethodPost, "/k", nil))
		return encMgmtDecode(t, rr.Body.Bytes())["key"].(string)
	}
	if keyOf() == keyOf() {
		t.Error("expected distinct random keys on successive calls")
	}
}

// ---------------------------------------------------------------------------
// HandleChangeMasterKey  (early-return branches only)
// ---------------------------------------------------------------------------

// The two tests below used to assert 400 on a malformed body and on a short key.
// Those branches are currently UNREACHABLE: masterKeyRotationSealed closes the
// handler before it parses the request, so the endpoint refuses every call with a
// 503.
//
// They are re-pointed at what the handler actually does now -- refuse -- rather
// than at a status code it can no longer produce. The one property that survives
// the seal, and the only one that matters here, is that a request the gateway does
// NOT act on is never answered with success. When the seal is lifted, restore the
// 400 assertions; TestEncRot_SealedEndpoint_RefusesAndTouchesNothing fails at that
// moment to say so.

func TestEncMgmt_ChangeKey_BadJSON_Returns400(t *testing.T) {
	g, _ := encMgmtGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewReader([]byte("{broken")))
	rr := httptest.NewRecorder()
	g.HandleChangeMasterKey(rr, req)

	if rr.Code == http.StatusOK {
		t.Fatal("a malformed rotation request must never be answered with success")
	}
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 while the rotation is sealed, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestEncMgmt_ChangeKey_ShortKey_Returns400(t *testing.T) {
	g, _ := encMgmtGateway(t)
	body, _ := json.Marshal(map[string]string{"new_key": "too-short"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	g.HandleChangeMasterKey(rr, req)

	if rr.Code == http.StatusOK {
		t.Fatal("a rotation request with an unusable key must never be answered with success")
	}
	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 while the rotation is sealed, got %d (%s)", rr.Code, rr.Body.String())
	}
}

// Valid-length key but transaction begin fails -> the rotation aborts.
//
// Rotation is ALL-OR-NOTHING: every failure path inside rotateMasterKey reports
// the abort and carries the underlying cause. The property that actually matters
// is not the wording but that the in-memory master key does NOT move and no SQL
// beyond the failed BEGIN is issued -- if either happened, secrets would be sealed
// under a key the gateway no longer holds. Both are asserted below.
//
// Driven against the rotation core rather than the HTTP handler, which is closed
// by masterKeyRotationSealed and so never reaches BEGIN. The code under test is
// exactly what the handler calls once the seal is lifted.
func TestEncMgmt_ChangeKey_TxBeginError_Returns500(t *testing.T) {
	g, mock := encMgmtGateway(t)
	mock.ExpectBegin().WillReturnError(errors.New("cannot begin"))

	keyBefore := bytes.Clone(g.agentKeyManager.masterKey)

	const newKey = "this-is-a-sufficiently-long-master-key-value"
	plan, err := g.rotateMasterKey(context.Background(), newKey, keyManagerForKeyString(newKey))

	if err == nil {
		t.Fatal("a rotation whose transaction never opened must abort, not report success")
	}
	// The abort must still identify the real cause: the BEGIN that failed.
	if !strings.Contains(err.Error(), "start transaction") {
		t.Errorf("error detail should name the failed BEGIN, got %q", err.Error())
	}
	if plan != nil {
		t.Errorf("an aborted rotation must not hand back a plan, got %+v", plan)
	}
	// The master key must be untouched -- rotating it here would orphan every
	// secret still sealed under the old key.
	if !bytes.Equal(g.agentKeyManager.masterKey, keyBefore) {
		t.Error("master key was swapped despite the rotation aborting")
	}
	// Nothing beyond the failed BEGIN may have been executed.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected SQL after aborted rotation: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

func TestEncMgmt_EncryptWithKey_RoundTrip(t *testing.T) {
	const secret = "plaintext-private-key-material"
	const keyStr = "rotation-key-string-value-1234567890"
	enc, err := encryptWithKey(keyStr, secret)
	if err != nil {
		t.Fatalf("encryptWithKey failed: %v", err)
	}
	if enc == "" || enc == secret {
		t.Fatalf("ciphertext should be non-empty and differ from plaintext")
	}
	// Decrypt with a manager built from the same key hash.
	hash := sha256.Sum256([]byte(keyStr))
	km := &AgentKeyManager{masterKey: hash[:]}
	plain, err := km.decryptKey(enc)
	if err != nil {
		t.Fatalf("decryptKey failed: %v", err)
	}
	if plain != secret {
		t.Errorf("round-trip mismatch: got %q want %q", plain, secret)
	}
}

func TestEncMgmt_GetKeySource_NonEmpty(t *testing.T) {
	// In the test environment PRIVYCS_MASTER_KEY is unset, so this reports the
	// volatile auto-generated source. We only assert it returns a value.
	if getKeySource() == "" {
		t.Error("getKeySource returned empty string")
	}
}
