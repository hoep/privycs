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

// HandleChangeMasterKey validates its input before opening a transaction: a
// malformed body and a short key are both rejected with 400, and a rotation the
// gateway does not perform is never answered with success.

func TestP3EncrManaApiHandleChangeMasterKey_InvalidBody(t *testing.T) {
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/encryption/change-key",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	gw.HandleChangeMasterKey(w, req)

	if w.Code == http.StatusOK {
		t.Fatal("a malformed rotation request must never be answered with success")
	}
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 on malformed JSON, got %d, body=%s", w.Code, w.Body.String())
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
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 on a short key, got %d, body=%s", w.Code, w.Body.String())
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
