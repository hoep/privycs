package repository

import (
	"context"
	"database/sql"
	"time"
)

// OAuthRepository abstracts SQL access for the OAuth authentication flow
// (cmd/gateway/oauth_processor.go). Its primary table is
// user_oauth_accounts; it also holds the flow's users-table touches
// (OAuth self-registration insert, login name/last-login update, the
// password-presence and email lookups) and the per-user session-timeout
// read/upsert in user_settings, because they are OAuth-flow projections
// driven entirely from this handler.
//
// Scope (Phase 2.38): the 13 inline-SQL sites in oauth_processor.go. All
// token exchange, name parsing, JWT issuance and policy (pending-approval,
// last-auth-method guard) stay in the handler; only the SQL boundary moves
// here. Tokens are stored as opaque text -- this repository never
// encrypts/decrypts.
type OAuthRepository interface {
	// GetUserByEmailRow returns the 8-col users projection for the OAuth
	// email (Pattern-D row-handoff; sql.ErrNoRows => not registered).
	GetUserByEmailRow(ctx context.Context, email string) *sql.Row
	// InsertOAuthUser creates an inactive self-registered user.
	InsertOAuthUser(ctx context.Context, id, email, firstName, lastName string) error
	// UpdateUserNameAndLogin refreshes name + last_login_at on login.
	UpdateUserNameAndLogin(ctx context.Context, id, firstName, lastName string) error

	// OAuthAccountExists reports whether a provider account is already
	// linked to the user.
	OAuthAccountExists(ctx context.Context, userID, providerID, providerUserID string) (bool, error)
	// InsertOAuthAccount links a new provider account.
	InsertOAuthAccount(ctx context.Context, id, userID, providerID, providerUserID, email, displayName, accessToken, refreshToken string, expiresAt *time.Time) error
	// UpdateOAuthAccountTokens refreshes the stored tokens for a linked
	// account.
	UpdateOAuthAccountTokens(ctx context.Context, accessToken, refreshToken string, expiresAt *time.Time, email, name, userID, providerID, providerUserID string) error

	// GetUserSessionTimeoutRow returns user_settings.session_timeout
	// (Pattern-D row-handoff; the caller distinguishes ErrNoRows / NULL).
	GetUserSessionTimeoutRow(ctx context.Context, userID string) *sql.Row
	// UpsertUserSessionTimeout creates the default session timeout when
	// absent (ON CONFLICT only fills a NULL).
	UpsertUserSessionTimeout(ctx context.Context, userID string, timeout int) error

	// ListUserOAuthAccountsRows returns the linked accounts joined to
	// oauth_providers (Pattern-D row-handoff).
	ListUserOAuthAccountsRows(ctx context.Context, userID string) (*sql.Rows, error)
	// OAuthAccountExistsByID reports whether an account id belongs to the
	// user (unlink guard).
	OAuthAccountExistsByID(ctx context.Context, accountID, userID string) (bool, error)
	// UserHasPassword reports whether the user has a password_hash set.
	UserHasPassword(ctx context.Context, userID string) (bool, error)
	// CountOtherOAuthAccounts counts the user's other linked accounts
	// (last-auth-method guard).
	CountOtherOAuthAccounts(ctx context.Context, userID, accountID string) (int, error)
	// DeleteOAuthAccount unlinks an account, returning rows affected.
	DeleteOAuthAccount(ctx context.Context, accountID, userID string) (int64, error)

	// ListBrandableProvidersRows returns (id, provider_type, icon_url,
	// button_color) for the google/github/microsoft oauth_providers rows --
	// the brand-migration backfill source (Pattern-D).
	ListBrandableProvidersRows(ctx context.Context) (*sql.Rows, error)
	// UpdateProviderBranding patches icon_url + button_color on an
	// oauth_providers row by id (3 values variadic).
	UpdateProviderBranding(ctx context.Context, args ...interface{}) error
}
