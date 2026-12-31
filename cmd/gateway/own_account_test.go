package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"golang.org/x/crypto/bcrypt"
)

// ownerTestHash is the stored hash of the password "right".
func ownerTestHash(t *testing.T) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte("right"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(h)
}

func TestOwnPasswordIsAskedAndGuessingEnds(t *testing.T) {
	hash := ownerTestHash(t)
	var input *profileInputError
	if err := checkOwnPassword("own-1", hash, ""); !errors.As(err, &input) {
		t.Fatalf("no password: %v", err)
	}
	if err := checkOwnPassword("own-1", "", "right"); err == nil {
		t.Fatal("an account without a password accepted one")
	}
	if err := checkOwnPassword("own-1", hash, "right"); err != nil {
		t.Fatalf("right password: %v", err)
	}
	for i := 0; i < maxWrongCodes; i++ {
		_ = checkOwnPassword("own-1", hash, "wrong")
	}
	if err := checkOwnPassword("own-1", hash, "right"); err == nil {
		t.Fatal("still open after too many wrong passwords")
	}
	ownerChecks.clear("own-1")
}

func ownerRow(t *testing.T, external, hasCodes bool) *sqlmock.Rows {
	return sqlmock.NewRows([]string{"external", "totp_enabled", "password_hash"}).AddRow(external, hasCodes, ownerTestHash(t))
}

// Without proof the second factor stays on, the backup codes stay hidden and no
// passkey is added. An account whose password lies with a directory is asked
// for a code, and its local password does not count.
func TestNothingHappensWithoutProof(t *testing.T) {
	for name, tc := range map[string]struct {
		external bool
		body     string
	}{
		"nothing sent":            {false, ``},
		"wrong password":          {false, `{"current_password":"wrong"}`},
		"password of a directory": {true, `{"current_password":"right"}`},
	} {
		api, mock := taCovAPI(t)
		passkeys := NewPasskeyAPI(&Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: api.getDB()}}}, nil)
		for action, handler := range map[string]http.HandlerFunc{
			"disable TOTP": api.DisableTOTP,
			"backup codes": api.GetBackupCodes,
			"add passkey":  passkeys.BeginPasskeyRegistration,
		} {
			ownerChecks.clear("user-123")
			mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, tc.external, true))
			w := httptest.NewRecorder()
			handler(w, taCovReq(t, http.MethodPost, tc.body, taCovClaims()))
			if w.Code != http.StatusBadRequest {
				t.Errorf("%s, %s: got %d", action, name, w.Code)
			}
		}
	}
	ownerChecks.clear("user-123")
}

// A directory account without an authenticator app has nothing to prove itself
// with. It may add its first passkey, but nothing that needs a code.
func TestDirectoryAccountWithoutCodes(t *testing.T) {
	api, mock := taCovAPI(t)
	for _, codeRequired := range []bool{false, true} {
		mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, true, false))
		err := checkOwner(context.Background(), api.totpService, "user-123", "", "", codeRequired)
		if (err != nil) != codeRequired {
			t.Errorf("code required %v: %v", codeRequired, err)
		}
	}
	// An account with a password here is asked for it either way.
	mock.ExpectQuery(`FROM users u`).WillReturnRows(ownerRow(t, false, false))
	if err := checkOwner(context.Background(), api.totpService, "user-123", "", "", false); err == nil {
		t.Error("no password was asked for")
	}
}
