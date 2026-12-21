package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// Administrative password reset.
//
// The properties pinned here are the ones that make this endpoint safe rather
// than merely present: the policy is enforced server-side, the write clears the
// lockout AND any pending reset token, an unknown user is a 404 rather than a
// silent success, and neither the password nor a driver error reaches the
// response.

func pwTestService(t *testing.T) (*UserManagementService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	return &UserManagementService{
		db:          db,
		authManager: NewAuthManager(func() *sql.DB { return db }),
	}, mock
}

// pwRequest drives the handler through a router so mux.Vars is populated, and
// injects claims the way the auth middleware would.
func pwRequest(t *testing.T, h *UserManagementHandlers, userID, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/users/"+userID+"/password", strings.NewReader(body))
	//nolint:staticcheck // mirrors the production context key used in GetUserClaims
	req = req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "admin-1"}))

	w := httptest.NewRecorder()
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/users/{id}/password", h.SetUserPassword).Methods(http.MethodPut)
	r.ServeHTTP(w, req)
	return w
}

// pwUpdatePattern is a regexp the UPDATE must satisfy. Expressing the required
// columns as the sqlmock expectation rather than inspecting afterwards means a
// statement that stops clearing the lockout simply fails to match.
const pwUpdatePattern = `(?s)UPDATE users.*password_hash.*password_changed_at.*failed_attempts.*locked_until.*password_reset_token`

// CONTRACT PIN: the policy is enforced in the service, not only in the browser.
// The endpoint is reachable without the UI, and an administrator setting a weak
// password for somebody else is precisely what a client-side check misses.
func TestSetUserPassword_RejectsWeakPassword(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)

	w := pwRequest(t, h, "user-7", `{"password":"short"}`)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for a weak password, got %d: %s", w.Code, w.Body.String())
	}
	// The specific requirement must reach the caller; "invalid password" alone
	// leaves them guessing which of five rules failed.
	if !strings.Contains(strings.ToLower(w.Body.String()), "at least") {
		t.Errorf("response should name the failed requirement, got: %s", w.Body.String())
	}
	// Nothing may be written when the policy rejects.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no query should have run: %v", err)
	}
}

// CONTRACT PIN: the write clears the lockout and any pending reset token.
// Unlocking is the main reason this endpoint exists, and a surviving reset link
// would let whoever holds it set the password again -- including the person the
// reset was meant to lock out.
func TestSetUserPassword_ClearsLockoutAndResetToken(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)
	mock.MatchExpectationsInOrder(false)

	mock.ExpectQuery(`SELECT COALESCE\(ldap_source`).WillReturnRows(sqlmock.NewRows([]string{"ldap_source"}).AddRow(false))
	mock.ExpectExec(pwUpdatePattern).WillReturnResult(sqlmock.NewResult(0, 1))

	w := pwRequest(t, h, "user-7", `{"password":"Str0ng-Passphrase!42"}`)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: an unknown user is a 404. Reporting success for a row that was
// never written is the defect class this codebase keeps meeting.
func TestSetUserPassword_UnknownUserIs404(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)
	mock.MatchExpectationsInOrder(false)

	mock.ExpectQuery(`SELECT COALESCE\(ldap_source`).WillReturnRows(sqlmock.NewRows([]string{"ldap_source"})) // no such user

	w := pwRequest(t, h, "does-not-exist", `{"password":"Str0ng-Passphrase!42"}`)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 for an unknown user, got %d: %s", w.Code, w.Body.String())
	}
}

// CONTRACT PIN: an LDAP user's password is managed by the directory. A local
// password would be a second way in (login falls back to it when the bind
// fails), so the reset is refused and nothing is written.
func TestSetUserPassword_LDAPUserIs409(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)

	mock.ExpectQuery(`SELECT COALESCE\(ldap_source`).WillReturnRows(sqlmock.NewRows([]string{"ldap_source"}).AddRow(true))

	w := pwRequest(t, h, "ldap-user", `{"password":"Str0ng-Passphrase!42"}`)

	if w.Code != http.StatusConflict {
		t.Fatalf("want 409 for an LDAP user, got %d: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected queries: %v", err)
	}
}

func TestSetUserPassword_RejectsEmptyAndMalformedBody(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"empty password", `{"password":""}`},
		{"missing field", `{}`},
		{"not json", `nonsense`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := pwTestService(t)
			w := pwRequest(t, NewUserManagementHandlers(svc), "user-7", tc.body)
			if w.Code != http.StatusBadRequest {
				t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
			}
		})
	}
}

// The database error path must not echo the driver message: this endpoint
// handles credentials and the detail belongs in the log, not the response.
func TestSetUserPassword_DatabaseErrorIsNotEchoed(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)
	mock.MatchExpectationsInOrder(false)

	mock.ExpectExec(pwUpdatePattern).WillReturnError(sql.ErrConnDone)

	w := pwRequest(t, h, "user-7", `{"password":"Str0ng-Passphrase!42"}`)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), sql.ErrConnDone.Error()) {
		t.Errorf("driver error leaked into the response: %s", w.Body.String())
	}
}

// The password must never appear in the response body.
func TestSetUserPassword_DoesNotLeakThePassword(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)
	mock.MatchExpectationsInOrder(false)
	const secret = "Str0ng-Passphrase!42"

	mock.ExpectExec(pwUpdatePattern).WillReturnResult(sqlmock.NewResult(0, 1))

	w := pwRequest(t, h, "user-7", `{"password":"`+secret+`"}`)

	if strings.Contains(w.Body.String(), secret) {
		t.Errorf("the password appears in the response: %s", w.Body.String())
	}
}

// CONTRACT PIN: creating an account enforces the SAME policy as changing a
// password.
//
// Until 0.9.5.87 CreateUser checked only that the field was not empty, so
// POST /api/v1/users accepted a one-character password. The browser form asked
// for eight characters, but a form is not a check -- curl skips it. The
// asymmetry was the worst part: the same administrator could not CHANGE a
// password to anything weak, yet could CREATE an account with one, and a new
// account is where a weak password is most likely and lasts longest.
func TestCreateUser_RejectsWeakPassword(t *testing.T) {
	svc, mock := pwTestService(t)
	h := NewUserManagementHandlers(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users",
		strings.NewReader(`{"email":"a@b.test","password":"pw","first_name":"A","last_name":"B","role":"user"}`))
	w := httptest.NewRecorder()
	h.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for a weak password, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(strings.ToLower(w.Body.String()), "at least") {
		t.Errorf("response should name the failed requirement, got: %s", w.Body.String())
	}
	// The policy check runs BEFORE the database is touched: an obviously invalid
	// request should not cost a round trip, and the duplicate-email lookup in
	// particular should not run for a request that cannot succeed.
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("no query should have run for a rejected password: %v", err)
	}
}

// The service-level policy check is exercised directly too, so a future handler
// refactor cannot quietly drop it.
func TestServiceCreateUser_PolicyErrorCarriesMessages(t *testing.T) {
	svc, _ := pwTestService(t)

	_, err := svc.CreateUser(context.Background(), UserCreateRequest{
		Email: "a@b.test", Password: "pw", FirstName: "A", LastName: "B", Role: "user",
	})
	if err == nil {
		t.Fatal("expected a policy error for a weak password")
	}
	var policy *passwordPolicyError
	if !errors.As(err, &policy) {
		t.Fatalf("expected a passwordPolicyError, got %T: %v", err, err)
	}
	if len(policy.PolicyMessages()) == 0 {
		t.Error("the policy error carries no requirement messages")
	}
}

// The service-level policy check is exercised directly too, so a future handler
// refactor cannot quietly drop it.
func TestServiceSetUserPassword_PolicyErrorCarriesMessages(t *testing.T) {
	svc, _ := pwTestService(t)

	err := svc.SetUserPassword(context.Background(), "user-7", "weak", "admin-1")
	if err == nil {
		t.Fatal("expected a policy error for a weak password")
	}
	var policy *passwordPolicyError
	if !errors.As(err, &policy) {
		t.Fatalf("expected a passwordPolicyError, got %T: %v", err, err)
	}
	if len(policy.PolicyMessages()) == 0 {
		t.Error("the policy error carries no requirement messages")
	}
}
