package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// These are call-site tests. The helper tests next door prove the audit rows are
// built correctly; these prove something actually calls them. audit_events sat
// empty for the life of the table precisely because the helpers were fine and
// nobody called them, so a suite without these would repeat that mistake.
//
// Note on sqlmock: ExpectationsWereMet reports UNMET expectations, not extra
// calls. An audit write that should not have happened therefore cannot be caught
// by expecting nothing -- the write is attempted, sqlmock rejects it, and the
// audit helpers swallow that error by design. Where a test has to prove that
// NOTHING was written it captures the log instead: the rejection surfaces as the
// helper's own "failed to record" line, and its absence is the assertion.

// ---------------------------------------------------------------------------
// Command execution -- the guard is in the callee, so both directions matter
// ---------------------------------------------------------------------------

// TestNonTerminalCommandWritesNothing replaces an earlier version of this test
// that passed even with the terminal-state guard disabled.
func TestNonTerminalCommandWritesNothing(t *testing.T) {
	for _, state := range []CommandState{
		CommandStatePending, CommandStateAcknowledged, CommandStateExecuting,
	} {
		t.Run(string(state), func(t *testing.T) {
			db, _ := gwMockDBOnly(t)
			// No expectation: any write is rejected by the mock, and the helper
			// logs that rejection.
			out := captureGatewayLog(t, func() {
				recordCommandAuditIfTerminal(db, terminalCommand(state, false))
			})
			if strings.Contains(out, "failed to record command") {
				t.Errorf("state %s attempted an audit write; only terminal states may:\n%s",
					state, out)
			}
		})
	}
}

// TestTerminalCommandWriteIsAttempted is the matching positive direction, proving
// the negative test above is not vacuous.
func TestTerminalCommandWriteIsAttempted(t *testing.T) {
	db, _ := gwMockDBOnly(t)
	out := captureGatewayLog(t, func() {
		recordCommandAuditIfTerminal(db, terminalCommand(CommandStateSuccess, true))
	})
	if !strings.Contains(out, "failed to record command") {
		t.Errorf("a terminal command attempted no audit write, so the negative test "+
			"above proves nothing:\n%s", out)
	}
}

// ---------------------------------------------------------------------------
// Authentication -- the funnel every one of the 18 call sites passes through
// ---------------------------------------------------------------------------

// TestLogAuthEventAlsoWritesAuditEvents pins the mirror at its call site: without
// it, auth_audit_log is written and the unified trail stays empty.
func TestLogAuthEventAlsoWritesAuditEvents(t *testing.T) {
	as, mock := covNewAuthService(t)

	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	as.LogAuthEvent(context.Background(), "u-1", "admin@example.test", "login",
		"203.0.113.7", "privycs-test/1.0", true, "Successful login")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("LogAuthEvent did not mirror into audit_events: %v", err)
	}
}

// TestFailedLoginIsMirroredToo: the failure path is the one an investigator needs.
func TestFailedLoginIsMirroredToo(t *testing.T) {
	as, mock := covNewAuthService(t)

	mock.ExpectExec("INSERT INTO auth_audit_log").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	as.LogAuthEvent(context.Background(), "", "nobody@example.test", "failed_login",
		"203.0.113.7", "privycs-test/1.0", false, "User not found")

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a failed login was not mirrored into audit_events: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Authorization -- the single gate every Require* variant reaches
// ---------------------------------------------------------------------------

// authzTestMiddleware builds the gate over a mocked database.
func authzTestMiddleware(t *testing.T) (*AuthMiddleware, sqlmock.Sqlmock) {
	t.Helper()
	gw, mock := gwWithMockDB(t)
	return &AuthMiddleware{gateway: gw}, mock
}

// roleRequest builds an authenticated request carrying the given role.
func roleRequest(role string) *http.Request {
	r := httptest.NewRequest(http.MethodDelete, "/api/v1/users/u-9", nil)
	r.RemoteAddr = "203.0.113.7:51514"
	if role == "" {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims,
		&JWTClaims{UserID: "u-2", Email: "user@example.test", Role: role}))
}

// TestRoleDenialIsAuditedAtTheGate pins the call site inside enforceRole.
func TestRoleDenialIsAuditedAtTheGate(t *testing.T) {
	am, mock := authzTestMiddleware(t)
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	called := false
	w := httptest.NewRecorder()
	am.enforceRole(w, roleRequest("user"), []string{"admin"},
		func(http.ResponseWriter, *http.Request) { called = true })

	if called {
		t.Error("the handler ran despite the role being disallowed")
	}
	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a role denial wrote no audit row: %v", err)
	}
}

// TestMissingClaimsDenialIsAuditedAtTheGate covers the other refusal branch.
func TestMissingClaimsDenialIsAuditedAtTheGate(t *testing.T) {
	am, mock := authzTestMiddleware(t)
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	w := httptest.NewRecorder()
	am.enforceRole(w, roleRequest(""), []string{"admin"},
		func(http.ResponseWriter, *http.Request) {
			t.Error("the handler ran without claims")
		})

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a claimless denial wrote no audit row: %v", err)
	}
}

// TestAllowedRolePassesAndWritesNothing: auditing every successful authorization
// would turn the audit trail into a second access log.
func TestAllowedRolePassesAndWritesNothing(t *testing.T) {
	am, _ := authzTestMiddleware(t)

	called := false
	w := httptest.NewRecorder()
	out := captureGatewayLog(t, func() {
		am.enforceRole(w, roleRequest("admin"), []string{"admin", "system"},
			func(http.ResponseWriter, *http.Request) { called = true })
	})

	if !called {
		t.Fatal("an allowed role did not reach the handler")
	}
	if strings.Contains(out, "failed to record authorization denial") {
		t.Errorf("a permitted request attempted an audit write:\n%s", out)
	}
}
