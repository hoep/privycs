package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Authentication auditing.
//
// Every authentication event in the gateway funnels through
// AuthService.LogAuthEvent -- eighteen call sites covering login, failed login,
// logout, MFA login, passkey login and registration, token refresh, password
// change and reset, and seeding. That function writes auth_audit_log and nothing
// else, so the unified audit trail had no authentication in it: the
// LogAuthentication category had zero callers.
//
// This mirrors each event into audit_events. auth_audit_log keeps its own,
// richer, authentication-specific shape (inet ip_address, the claimed-vs-trusted
// origin metadata) and is unchanged; audit_events gets the same facts in the
// common form, so one query answers "what did this user do" across
// authentication, authorization, configuration and command execution.
//
// Volume is not a concern: auth_audit_log held 350 rows across three months when
// this was written, about four events a day.

// authAuditTimeout bounds the audit write.
const authAuditTimeout = 5 * time.Second

// authAuditActor names the actor for an authentication event.
//
// A failed login for an address that matches no account has no user_id at all --
// that is the whole point of the event. audit_events.username is NOT NULL and
// Validate() requires user_id, so the email stands in for the id and "unknown"
// for both when even that is absent. Recording the attempt under "unknown" is
// strictly better than not recording it.
func authAuditActor(userID, email string) (string, string) {
	id, name := userID, email
	if name == "" {
		name = userID
	}
	if id == "" {
		id = email
	}
	if id == "" {
		id = "unknown"
	}
	if name == "" {
		name = id
	}
	return id, name
}

// recordAuthenticationAudit mirrors one authentication event into audit_events.
//
// Authentication has no before/after pair -- nothing about the system changed --
// so state_before and state_after are left NULL rather than filled with
// something that only looks like state.
//
// An audit failure never affects the authentication itself, which has already
// happened either way.
func recordAuthenticationAudit(
	ctx context.Context,
	db *sql.DB,
	userID, email, action, ipAddress, userAgent string,
	success bool,
	message string,
) {
	if db == nil {
		return
	}

	severity := EventSeverityInfo
	if !success {
		// A failed sign-in is not a fault in the platform; it is a fact about an
		// attempt, and the thing an investigator looks for.
		severity = EventSeverityWarning
	}

	id, username := authAuditActor(userID, email)
	event := NewAuditEvent(
		"auth_"+action,
		EventCategoryAuthentication,
		severity,
		id,
		username,
		success,
	).
		WithUserContext(ipAddress, userAgent).
		WithResource("user", userID, email).
		WithMetadata("action", action).
		WithTag("authentication")

	if !success && message != "" {
		event.ErrorMessage = message
	}

	// Detached so a client that disconnects the moment its sign-in fails cannot
	// cancel the record of the attempt.
	writeCtx, cancel := context.WithTimeout(context.Background(), authAuditTimeout)
	defer cancel()

	if err := NewAuditLogger(db).LogAuthentication(writeCtx, event); err != nil {
		logger.Error("audit: failed to record authentication event %q for %q: %v",
			action, username, err)
	}
}
