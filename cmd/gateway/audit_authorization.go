package main

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Authorization auditing.
//
// RequireRole is the gateway's single authorization gate: RequireAdmin,
// RequireSystemOrAdmin, RequireUserOrAdmin, RequireAPIAccess and RequireAnyRole
// all route through it. Until now a refusal produced a 403 and nothing else --
// the LogAuthorization category had zero callers, and no table anywhere recorded
// that an account had reached for something above its role.
//
// Two facts make this cheap to record and worth recording. RequireRole runs
// INSIDE RequireAuthentication, so a refusal always concerns an account that has
// already proved who it is -- this is not unauthenticated traffic, and it cannot
// be driven by an anonymous flood. And it is rare by nature: a working client
// does not call endpoints its role forbids. A run of these rows means either a
// misconfigured integration or someone probing, and both are things an operator
// wants to find in the trail.
//
// Only refusals are recorded. Auditing every successful authorization would
// record one row per authenticated request, which is not an audit trail but a
// second access log.

// authzAuditTimeout bounds the audit write.
const authzAuditTimeout = 5 * time.Second

// authzDenialReason distinguishes the two ways RequireRole refuses, because they
// mean different things: a missing claim is a broken request or a middleware
// ordering fault, while a disallowed role is a real authorization decision.
type authzDenialReason string

const (
	authzDenialNoClaims       authzDenialReason = "claims_unavailable"
	authzDenialRoleNotAllowed authzDenialReason = "role_not_allowed"
	authzDenialKeyScope       authzDenialReason = "api_key_scope"
)

// recordAuthorizationDenial writes one audit row for a refused request.
//
// The refusal has already been sent by the time this runs; an audit failure is
// logged and nothing more. A detached context is used so the client's disconnect
// cannot erase the record of what it tried.
func recordAuthorizationDenial(
	db *sql.DB,
	r *http.Request,
	claims *JWTClaims,
	reason authzDenialReason,
	allowedRoles []string,
) {
	if db == nil {
		return
	}

	userID, username, role := "unknown", "unknown", ""
	if claims != nil {
		userID, username, role = claims.UserID, claims.Email, claims.Role
		if username == "" {
			username = userID
		}
		if userID == "" {
			userID = "unknown"
			username = "unknown"
		}
	}

	event := NewAuditEvent(
		"authorization_denied",
		EventCategoryAuthorization,
		EventSeverityWarning,
		userID,
		username,
		false,
	).
		WithUserContext(extractClientIP(r), r.UserAgent()).
		WithResource("endpoint", r.Method, r.URL.Path).
		WithMetadata("reason", string(reason)).
		WithMetadata("required_roles", strings.Join(allowedRoles, ",")).
		WithMetadata("actual_role", role).
		WithTag("authorization")
	event.ErrorMessage = "insufficient permissions for " + r.Method + " " + r.URL.Path

	ctx, cancel := context.WithTimeout(context.Background(), authzAuditTimeout)
	defer cancel()

	if err := NewAuditLogger(db).LogAuthorization(ctx, event); err != nil {
		logger.Error("audit: failed to record authorization denial for %q on %s %s: %v",
			username, r.Method, r.URL.Path, err)
	}
}
