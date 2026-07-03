package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Coverage tests for cmd/gateway/passkey_user.go DB-backed functions.
// Strategy: sqlmock-backed *sql.DB with NO expectations registered, so the
// first query errors and we exercise the error-handling path deterministically.

func d1PassUserNewService(t *testing.T) *PasskeyService {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &PasskeyService{
		gateway: &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}
}

func TestD1PassUser_ListUserPasskeys_DBError(t *testing.T) {
	ps := d1PassUserNewService(t)
	ctx := context.Background()

	passkeys, err := ps.ListUserPasskeys(ctx, "user-1")
	if err == nil {
		t.Error("expected error on DB failure")
	}
	if passkeys != nil {
		t.Error("expected nil passkeys on error")
	}
}

func TestD1PassUser_DeletePasskey_DBError(t *testing.T) {
	ps := d1PassUserNewService(t)
	ctx := context.Background()

	err := ps.DeletePasskey(ctx, "user-1", "passkey-1")
	if err == nil {
		t.Error("expected error on DB failure")
	}
}

func TestD1PassUser_updateUserPasskeyEnabled_DBError(t *testing.T) {
	ps := d1PassUserNewService(t)
	ctx := context.Background()

	err := ps.updateUserPasskeyEnabled(ctx, "user-1", false)
	if err == nil {
		t.Error("expected error on DB failure")
	}
}
