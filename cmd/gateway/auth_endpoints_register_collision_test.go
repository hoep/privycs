package main

// Behavioural tests for the user-ID collision loop in HandleRegister.
//
// The loop asks CountByID whether a candidate ID is taken. Its error branch
// used to share a condition with the "free" branch:
//
//	if err != nil || count == 0 { break }
//
// so a database error let the loop fall through carrying the COLLIDING id,
// which then hit the INSERT and failed on the primary key. The caller saw
// "Registration failed" for a reason two steps upstream, and in the worst case
// the duplicate check was simply skipped.
//
// These drive the handler through sqlmock rather than asserting on source
// text, so they pin what the endpoint actually answers.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// newRegisterTestEndpoint wires an AuthEndpoints whose DB is sqlmock and whose
// auth manager can hash a password.
func newRegisterTestEndpoint(t *testing.T) (*AuthEndpoints, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	am := NewAuthManager(func() *sql.DB { return db })
	gw := &Gateway{
		authManager:    am,
		connectionPool: &ConnectionPoolManager{currentDB: db},
	}
	return &AuthEndpoints{gateway: gw}, mock
}

func registerRequest(t *testing.T, ae *AuthEndpoints, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	ae.HandleRegister(w, r)
	return w
}

const registerBody = `{"email":"alice@example.com","password":"Str0ng-Passw0rd!","first_name":"Alice","last_name":"Example"}`

// A query error while checking ID availability must fail the request, not be
// read as "the ID is free".
func TestHandleRegister_IDCheckDBError_Returns500_DoesNotInsert(t *testing.T) {
	ae, mock := newRegisterTestEndpoint(t)

	// email is free
	mock.ExpectQuery(`(?s)FROM users`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// ID availability check fails
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
		WithArgs("alice_example").
		WillReturnError(errors.New("connection reset"))
	// The INSERT is allowed to SUCCEED on purpose. That is what makes this test
	// discriminating: with the old "err != nil || count == 0 -> break" the loop
	// falls through, the INSERT runs, and the caller gets 201. Only a handler
	// that treats the query error as an error stops before it and answers 500.
	// Without this expectation both versions return 500 -- one by returning
	// early, the other because the unexpected INSERT itself errors -- and the
	// test proves nothing.
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := registerRequest(t, ae, registerBody)
	if w.Code == http.StatusCreated {
		t.Fatal("registration succeeded although the ID availability check failed -- the colliding ID was inserted")
	}
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on a DB error, got %d -- body=%q", w.Code, w.Body.String())
	}
	// The INSERT must NOT have run, so its expectation stays unfulfilled.
	if err := mock.ExpectationsWereMet(); err == nil {
		t.Error("the INSERT ran despite the failed availability check")
	}
}

// The happy path: the base ID is free, so it is used unchanged.
func TestHandleRegister_FreeID_UsesBaseID(t *testing.T) {
	ae, mock := newRegisterTestEndpoint(t)

	mock.ExpectQuery(`(?s)FROM users`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
		WithArgs("alice_example").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := registerRequest(t, ae, registerBody)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d -- body=%q", w.Code, w.Body.String())
	}
}

// A taken base ID must produce a DIGIT suffix -- "_2", never a control
// character. This is the runtime counterpart to the strconv.Itoa fix.
func TestHandleRegister_CollidingID_AppendsDigitSuffix(t *testing.T) {
	ae, mock := newRegisterTestEndpoint(t)

	mock.ExpectQuery(`(?s)FROM users`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// base taken
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
		WithArgs("alice_example").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	// "alice_example_2" is the exact argument the fix must produce. With the old
	// string(rune(2)) this expectation would see "alice_example_\x02" and fail.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
		WithArgs("alice_example_2").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := registerRequest(t, ae, registerBody)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d -- body=%q", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("suffix is not the digit form: %v", err)
	}
}

// Several collisions in a row must walk _2, _3, _4 -- all digits, in order.
func TestHandleRegister_RepeatedCollisions_WalkDigitsInOrder(t *testing.T) {
	ae, mock := newRegisterTestEndpoint(t)

	mock.ExpectQuery(`(?s)FROM users`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	for _, id := range []string{"alice_example", "alice_example_2", "alice_example_3"} {
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
			WithArgs(id).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	}
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
		WithArgs("alice_example_4").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := registerRequest(t, ae, registerBody)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d -- body=%q", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("suffix sequence wrong: %v", err)
	}
}

// The search is bounded: an endpoint anyone can call must not spin against the
// database without end.
func TestHandleRegister_SuffixesExhausted_Returns500(t *testing.T) {
	ae, mock := newRegisterTestEndpoint(t)

	mock.ExpectQuery(`(?s)FROM users`).
		WithArgs("alice@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	// Every candidate is taken. sqlmock replays the last expectation, so this
	// covers the whole walk up to the ceiling.
	q := mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	for i := 0; i < 120; i++ {
		q = mock.ExpectQuery(`SELECT COUNT\(\*\) FROM users WHERE id = \$1`).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	}
	_ = q

	w := registerRequest(t, ae, registerBody)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 once suffixes are exhausted, got %d -- body=%q", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "\x02") {
		t.Error("response carries a control character")
	}
}
