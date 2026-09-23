package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Command execution
// ---------------------------------------------------------------------------

// terminalCommand builds a command in a terminal state with a state pair.
func terminalCommand(state CommandState, success bool) *Command {
	completed := time.Now()
	ok := success
	return &Command{
		ID:                  uuid.New(),
		CommandType:         CommandType("peer.add"),
		AgentID:             "agent-privycs-us",
		State:               state,
		InitiatedByUserID:   "u-1",
		InitiatedByUsername: "admin@example.test",
		CreatedAt:           completed.Add(-250 * time.Millisecond),
		CompletedAt:         &completed,
		Success:             &ok,
		PreState:            map[string]interface{}{"peers": 3, "psk": "should-not-appear"},
		PostState:           map[string]interface{}{"peers": 4},
	}
}

// TestTerminalCommandIsAudited covers the category that had the most to record
// and no callers: the PreState/PostState pair a command already carried had
// nowhere to go.
func TestTerminalCommandIsAudited(t *testing.T) {
	for _, state := range []CommandState{
		CommandStateSuccess, CommandStateFailed, CommandStateTimedOut,
	} {
		t.Run(string(state), func(t *testing.T) {
			db, mock := gwMockDBOnly(t)
			mock.ExpectExec("INSERT INTO audit_events").
				WillReturnResult(sqlmock.NewResult(1, 1))

			recordCommandAuditIfTerminal(db, terminalCommand(state, state == CommandStateSuccess))

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("terminal state %s wrote no audit row: %v", state, err)
			}
		})
	}
}

// TestCommandAuditSurvivesNilInputs: this runs on every state write, including
// paths a test or a partially-built tracker may reach.
func TestCommandAuditSurvivesNilInputs(t *testing.T) {
	db, _ := gwMockDBOnly(t)
	recordCommandAuditIfTerminal(db, nil)
	recordCommandAuditIfTerminal(nil, terminalCommand(CommandStateSuccess, true))
}

// TestTimedOutIsAWarningNotAnError pins the deliberate severity choice: a timeout
// may mean the command ran and only its report was lost.
func TestTimedOutIsAWarningNotAnError(t *testing.T) {
	if got := commandAuditSeverity(CommandStateTimedOut); got != EventSeverityWarning {
		t.Errorf("timed_out = %s, want warning -- calling it an error asserts more "+
			"than the gateway knows", got)
	}
	if got := commandAuditSeverity(CommandStateFailed); got != EventSeverityError {
		t.Errorf("failed = %s, want error", got)
	}
	if got := commandAuditSeverity(CommandStateSuccess); got != EventSeverityInfo {
		t.Errorf("success = %s, want info", got)
	}
}

// TestCommandStatePairIsRedacted: a command payload can carry key material, and
// PreState is copied straight from it.
func TestCommandStatePairIsRedacted(t *testing.T) {
	snap := terminalCommand(CommandStateSuccess, true).auditSnapshot()
	before := redactAuditSecrets(snap.preState)

	if before["psk"] != auditRedactedValue {
		t.Errorf("psk = %v, want %q -- command state can carry key material",
			before["psk"], auditRedactedValue)
	}
	if before["peers"] != 3 {
		t.Errorf("peers = %v, want 3", before["peers"])
	}
}

// TestAuditSnapshotIsSelfConsistent: the snapshot exists so a row cannot pair one
// transition's state with another's duration.
func TestAuditSnapshotIsSelfConsistent(t *testing.T) {
	cmd := terminalCommand(CommandStateSuccess, true)
	snap := cmd.auditSnapshot()

	if snap.state != CommandStateSuccess || !snap.success {
		t.Errorf("state/success = %s/%v", snap.state, snap.success)
	}
	if snap.durationMs < 200 || snap.durationMs > 400 {
		t.Errorf("durationMs = %d, want the completed-minus-created span (~250)",
			snap.durationMs)
	}
	// The snapshot must be a copy: mutating it cannot reach the command.
	snap.preState["peers"] = 99
	if cmd.PreState["peers"] != 3 {
		t.Error("the snapshot shares its maps with the command")
	}
}

// ---------------------------------------------------------------------------
// Authentication
// ---------------------------------------------------------------------------

// TestFailedLoginForUnknownEmailIsStillRecorded is the case that would otherwise
// be dropped: there is no user_id, and audit_events requires one.
func TestFailedLoginForUnknownEmailIsStillRecorded(t *testing.T) {
	id, name := authAuditActor("", "nobody@example.test")
	if id != "nobody@example.test" || name != "nobody@example.test" {
		t.Errorf("actor = %q/%q, want the email standing in for the id", id, name)
	}

	id, name = authAuditActor("", "")
	if id != "unknown" || name != "unknown" {
		t.Errorf("actor = %q/%q, want unknown -- recording the attempt beats "+
			"dropping it", id, name)
	}

	id, name = authAuditActor("u-7", "")
	if id != "u-7" || name != "u-7" {
		t.Errorf("actor = %q/%q, want the id in both", id, name)
	}
}

// TestAuthenticationEventIsAudited covers the mirror into audit_events.
func TestAuthenticationEventIsAudited(t *testing.T) {
	for _, tc := range []struct {
		name    string
		action  string
		success bool
	}{
		{"login", "login", true},
		{"failed login", "failed_login", false},
		{"logout", "logout", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := gwMockDBOnly(t)
			mock.ExpectExec("INSERT INTO audit_events").
				WillReturnResult(sqlmock.NewResult(1, 1))

			recordAuthenticationAudit(t.Context(), db, "u-1", "admin@example.test",
				tc.action, "203.0.113.7", "privycs-test/1.0", tc.success, "reason")

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("%s wrote no audit row: %v", tc.action, err)
			}
		})
	}
}

// TestAuthenticationAuditHasNoStatePair: nothing about the system changed, so the
// columns stay NULL rather than carrying something that merely looks like state.
func TestAuthenticationAuditHasNoStatePair(t *testing.T) {
	event := NewAuditEvent("auth_login", EventCategoryAuthentication,
		EventSeverityInfo, "u-1", "admin@example.test", true)
	if event.StateBefore != nil || event.StateAfter != nil {
		t.Error("an authentication event must not invent a before/after pair")
	}
	if err := event.Validate(); err != nil {
		t.Errorf("the event the auth funnel builds does not validate: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Authorization
// ---------------------------------------------------------------------------

// TestAuthorizationDenialIsAudited covers the outcome no table recorded: an
// authenticated account reaching for something above its role.
func TestAuthorizationDenialIsAudited(t *testing.T) {
	db, mock := gwMockDBOnly(t)
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/users/u-9", nil)
	r.RemoteAddr = "203.0.113.7:51514"
	recordAuthorizationDenial(db, r,
		&JWTClaims{UserID: "u-2", Email: "user@example.test", Role: "user"},
		authzDenialRoleNotAllowed, []string{"admin"})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a denial wrote no audit row: %v", err)
	}
}

// TestAuthorizationDenialWithoutClaims: the middleware-ordering case must record
// something rather than panic on a nil claims pointer.
func TestAuthorizationDenialWithoutClaims(t *testing.T) {
	db, mock := gwMockDBOnly(t)
	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	r := httptest.NewRequest(http.MethodGet, "/api/v1/server/settings", nil)
	r.RemoteAddr = "203.0.113.7:51514"
	recordAuthorizationDenial(db, r, nil, authzDenialNoClaims, []string{"admin"})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("a claimless denial wrote no audit row: %v", err)
	}
}

// TestAuthorizationDenialEventShape: LogAuthorization rejects any other category,
// and the reason has to survive into the row.
func TestAuthorizationDenialEventShape(t *testing.T) {
	event := NewAuditEvent("authorization_denied", EventCategoryAuthorization,
		EventSeverityWarning, "u-2", "user@example.test", false).
		WithResource("endpoint", http.MethodDelete, "/api/v1/users/u-9").
		WithMetadata("reason", string(authzDenialRoleNotAllowed)).
		WithMetadata("required_roles", "admin").
		WithMetadata("actual_role", "user")

	if err := event.Validate(); err != nil {
		t.Fatalf("denial event does not validate: %v", err)
	}
	if event.Success {
		t.Error("a denial is not a success")
	}
	if event.Metadata["reason"] != string(authzDenialRoleNotAllowed) ||
		event.Metadata["actual_role"] != "user" ||
		event.Metadata["required_roles"] != "admin" {
		t.Errorf("the denial loses why it happened: %v", event.Metadata)
	}
	if authzDenialNoClaims == authzDenialRoleNotAllowed {
		t.Error("the two refusal reasons must stay distinguishable: a missing claim " +
			"is a broken request, a disallowed role is a real decision")
	}
}
