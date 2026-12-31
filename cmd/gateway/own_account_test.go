package main

import (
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

// Without proof the second factor stays on. An account whose password lies
// with a directory is asked for a code, and its local password does not count.
func TestSecondFactorStaysOnWithoutProof(t *testing.T) {
	for name, tc := range map[string]struct {
		external bool
		body     string
	}{
		"nothing sent":            {false, ``},
		"wrong password":          {false, `{"current_password":"wrong"}`},
		"password of a directory": {true, `{"current_password":"right"}`},
	} {
		api, mock := taCovAPI(t)
		mock.ExpectQuery(`FROM users u`).WillReturnRows(
			sqlmock.NewRows([]string{"external", "password_hash"}).AddRow(tc.external, ownerTestHash(t)))
		w := httptest.NewRecorder()
		api.DisableTOTP(w, taCovReq(t, http.MethodPost, tc.body, taCovClaims()))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: got %d", name, w.Code)
		}
	}
}
