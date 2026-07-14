package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// p3EncrManaApiGateway builds a *Gateway whose connectionPool resolves to a
// sqlmock *sql.DB with no expectations registered (so Begin()/QueryContext
// calls fail with a generic error), plus a valid agentKeyManager so the
// handlers under test do not nil-dereference before reaching the DB.
//
// NOTE: saveMasterKeyToSecretsEnv (which writes to the real
// /etc/privycs/secrets.env path via the package-level agentSecretsFile var)
// is intentionally NOT exercised here -- HandleChangeMasterKey only reaches
// it after a successful tx.Commit(), which the error paths below never
// reach, so the live secrets file is never touched by these tests.
func p3EncrManaApiGateway(t *testing.T) *Gateway {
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

func TestP3EncrManaApiHandleChangeMasterKey_InvalidBody(t *testing.T) {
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

func TestP3EncrManaApiHandleChangeMasterKey_KeyTooShort(t *testing.T) {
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

func TestP3EncrManaApiHandleChangeMasterKey_DBBeginError(t *testing.T) {
	gw := p3EncrManaApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewBufferString(`{"new_key":"0123456789abcdef0123456789abcdef"}`))
	w := httptest.NewRecorder()

	gw.HandleChangeMasterKey(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3EncrManaApiHandleReReadKeysFromAgents_DBError(t *testing.T) {
	gw := p3EncrManaApiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/re-read-keys", nil)
	w := httptest.NewRecorder()

	gw.HandleReReadKeysFromAgents(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}
