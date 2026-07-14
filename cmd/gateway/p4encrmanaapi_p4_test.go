package main

// Coverage for cmd/gateway/encryption_management_api.go
// Prefix: P4EncrManaApi
//
// HandleChangeMasterKey and HandleReReadKeysFromAgents: only the branches
// that return before/at the first DB call are exercised (bad JSON body,
// too-short key, and a DB that errors on every query via sqlmock with no
// expectations registered).
//
// saveMasterKeyToSecretsEnv is a pure file-write helper keyed off the
// package-level `agentSecretsFile` var. We redirect that var to a scratch
// file for the duration of the test (restored via t.Cleanup) so the real
// /etc/privycs/secrets.env is never touched.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// p4EncrManaApiGateway builds a *Gateway whose connectionPool resolves to a
// sqlmock *sql.DB with no expectations registered (so Begin()/QueryContext
// calls fail with a generic error), plus a valid agentKeyManager so the
// handlers under test do not nil-dereference before reaching the DB.
func p4EncrManaApiGateway(t *testing.T) *Gateway {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		connectionPool:  pool,
		dbManager:       &DatabaseManager{connectionPool: pool},
		agentKeyManager: &AgentKeyManager{masterKey: []byte("0123456789abcdef0123456789abcdef")},
	}
}

// These two used to assert 400. masterKeyRotationSealed now closes
// HandleChangeMasterKey before it parses the body, so the 400 branches are
// unreachable and the endpoint refuses every call with a 503. Re-pointed at the
// behaviour that survives the seal: a rotation the gateway does not perform is
// never answered with success. Restore the 400 assertions when the seal is lifted.

func TestP4EncrManaApiHandleChangeMasterKeyInvalidBody(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	gw.HandleChangeMasterKey(w, req)

	if w.Code == http.StatusOK {
		t.Fatal("a malformed rotation request must never be answered with success")
	}
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 while the rotation is sealed, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4EncrManaApiHandleChangeMasterKeyKeyTooShort(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewBufferString(`{"new_key":"short"}`))
	w := httptest.NewRecorder()

	gw.HandleChangeMasterKey(w, req)

	if w.Code == http.StatusOK {
		t.Fatal("a rotation request with an unusable key must never be answered with success")
	}
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected 503 while the rotation is sealed, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4EncrManaApiHandleChangeMasterKeyDBBeginError(t *testing.T) {
	gw := p4EncrManaApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewBufferString(`{"new_key":"0123456789abcdef0123456789abcdef"}`))
	w := httptest.NewRecorder()

	gw.HandleChangeMasterKey(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4EncrManaApiHandleReReadKeysFromAgentsDBError(t *testing.T) {
	gw := p4EncrManaApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/re-read-keys", nil)
	w := httptest.NewRecorder()

	gw.HandleReReadKeysFromAgents(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

// saveMasterKeyToSecretsEnv: file does not exist yet -> creates it with the
// PRIVYCS_MASTER_KEY= line appended.
func TestP4EncrManaApiSaveMasterKeyToSecretsEnvCreatesFile(t *testing.T) {
	origPath := agentSecretsFile
	tmpDir := t.TempDir()
	agentSecretsFile = filepath.Join(tmpDir, "secrets.env")
	t.Cleanup(func() { agentSecretsFile = origPath })

	if err := saveMasterKeyToSecretsEnv("newmasterkey1234567890"); err != nil {
		t.Fatalf("saveMasterKeyToSecretsEnv: %v", err)
	}

	content, err := os.ReadFile(agentSecretsFile)
	if err != nil {
		t.Fatalf("expected secrets file to be created: %v", err)
	}
	if !strings.Contains(string(content), "PRIVYCS_MASTER_KEY=newmasterkey1234567890") {
		t.Errorf("expected written key line in file, got: %s", string(content))
	}
}

// saveMasterKeyToSecretsEnv: existing PRIVYCS_MASTER_KEY= line is replaced
// in place, not duplicated.
func TestP4EncrManaApiSaveMasterKeyToSecretsEnvReplacesExisting(t *testing.T) {
	origPath := agentSecretsFile
	tmpDir := t.TempDir()
	agentSecretsFile = filepath.Join(tmpDir, "secrets.env")
	t.Cleanup(func() { agentSecretsFile = origPath })

	initial := "# Privycs Secrets\nPRIVYCS_MASTER_KEY=oldkey\nOTHER_VAR=keep-me\n"
	if err := os.WriteFile(agentSecretsFile, []byte(initial), 0600); err != nil {
		t.Fatalf("seed file: %v", err)
	}

	if err := saveMasterKeyToSecretsEnv("rotatedkey"); err != nil {
		t.Fatalf("saveMasterKeyToSecretsEnv: %v", err)
	}

	content, err := os.ReadFile(agentSecretsFile)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	got := string(content)
	if strings.Contains(got, "oldkey") {
		t.Errorf("expected old key to be replaced, still present: %s", got)
	}
	if !strings.Contains(got, "PRIVYCS_MASTER_KEY=rotatedkey") {
		t.Errorf("expected new key line, got: %s", got)
	}
	if !strings.Contains(got, "OTHER_VAR=keep-me") {
		t.Errorf("expected unrelated line to be preserved, got: %s", got)
	}
}
