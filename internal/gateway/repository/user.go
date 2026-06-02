package repository

import (
	"context"
	"database/sql"
)

// UserRepository abstracts SQL access against the user-management tables:
// users, user_sessions, user_groups, user_group_members, user_totp_secrets,
// user_mfa_*, user_passkeys.
//
// Phase 2.6 owns this migration. The auth handler in cmd/gateway/
// websocket_auth_handler.go and the JWT issuance pipeline both run against
// these tables; PRs must verify the smoke harness's auth flow still passes
// after the move (it's the first assertion in scripts/smoke_gateway.sh).
//
// Method-set grows per PR. Transaction-scoped operations (those running
// inside an explicit BeginTx scope) are deferred to Phase 3 when the
// service layer can own the transaction lifecycle.
type UserRepository interface {
	// GetTOTPSecretByVerified returns the TOTP secret from the
	// user_totp_secrets row for the given user, filtered by verified
	// state. sql.ErrNoRows surfaces unchanged; the caller decides whether
	// to translate it to an empty string.
	GetTOTPSecretByVerified(ctx context.Context, userID string, verified bool) (string, error)

	// GetTOTPStatus returns whether TOTP and the MFA gate are enabled
	// on the users row.
	GetTOTPStatus(ctx context.Context, userID string) (totpEnabled, mfaEnabled bool, err error)

	// StoreTOTPSecret upserts a user_totp_secrets row with verified=false.
	// backupCodesArray is the literal "{a,b,c}" string the postgres array
	// driver expects; the caller is responsible for assembling it.
	StoreTOTPSecret(ctx context.Context, userID, secret, backupCodesArray string) error

	// ListTOTPBackupCodes returns the per-user backup_codes via unnest()
	// so callers receive a []string they can match individual codes
	// against.
	ListTOTPBackupCodes(ctx context.Context, userID string) ([]string, error)

	// CountUsers returns the total user count (no filter).
	CountUsers(ctx context.Context) (int, error)

	// CountActiveUsers returns the count of users where is_active = true.
	CountActiveUsers(ctx context.Context) (int, error)

	// CountMFAEnabledUsers returns the count of active users with
	// mfa_enabled = true.
	CountMFAEnabledUsers(ctx context.Context) (int, error)

	// CountRecentSuccessfulLogins returns the count of distinct user_id
	// rows in auth_audit_log where action='login' AND success=true within
	// the past 24 hours. The interval is hardcoded to match the source
	// site; parameterizing it crosses the pure-move boundary.
	CountRecentSuccessfulLogins(ctx context.Context) (int, error)

	// CountByID returns the row-count of users with the given id (0 or 1
	// in practice -- id is the primary key). Used by auth-handler and
	// user-management mutations as a cheap "does this user exist?"
	// guard. Three sites previously inlined this same SQL.
	CountByID(ctx context.Context, userID string) (int, error)

	// GetOldestAdminID returns the user_id of the oldest user with
	// role = 'admin' (ordered ASC by created_at, LIMIT 1). Used by the
	// notification-health monitor to address admin-targeted alerts to a
	// deterministic admin -- the "send to whoever was admin first" rule.
	GetOldestAdminID(ctx context.Context) (string, error)

	// --- system auth seeder (auth_seeder.go) ---

	// InsertSeededUser inserts a system-seeded user (7 values variadic). The
	// password_hash is computed in the service before storage.
	InsertSeededUser(ctx context.Context, args ...interface{}) error
	// UpdateSeededUser updates a seeded user's role/name/active WITHOUT
	// touching the password (5 values variadic).
	UpdateSeededUser(ctx context.Context, args ...interface{}) error
	// DeleteOldAuthAuditLogs prunes auth_audit_log entries older than 90
	// days; returns sql.Result for the count.
	DeleteOldAuthAuditLogs(ctx context.Context) (sql.Result, error)
	// ListUserCountsByRoleRows returns (role, count) for active users
	// grouped by role (Pattern-D).
	ListUserCountsByRoleRows(ctx context.Context) (*sql.Rows, error)
	// UnlockExpiredAccounts clears failed_attempts/locked_until for accounts
	// whose lockout has elapsed; returns sql.Result for the count.
	UnlockExpiredAccounts(ctx context.Context) (sql.Result, error)

	// ActiveUserExists reports whether an active user with the given id
	// exists -- the admin API-key target-user validation.
	ActiveUserExists(ctx context.Context, userID string) (bool, error)

	// GetPasswordHash returns the bcrypt password_hash for a user. The hash is
	// opaque to the repository -- the handler runs bcrypt comparison, never
	// the repo.
	GetPasswordHash(ctx context.Context, userID string) (string, error)
	// UpdatePasswordHash writes a new bcrypt hash and stamps
	// password_changed_at. The hash arrives already computed by the handler.
	UpdatePasswordHash(ctx context.Context, hash, userID string) error

	// GetUserProfileRow returns the profile projection (id/email/names/avatar/
	// role/flags + correlated oauth_enabled subquery + timestamps) for a user.
	// Pattern-D row-handoff.
	GetUserProfileRow(ctx context.Context, userID string) *sql.Row
	// UpdateUserProfile writes first_name/last_name/email for a user.
	UpdateUserProfile(ctx context.Context, firstName, lastName, email, userID string) error
}
