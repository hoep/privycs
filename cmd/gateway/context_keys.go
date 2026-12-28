package main

// contextKey is a private string-backed type used for context value keys.
// Using a named type (instead of a bare built-in string) prevents accidental
// key collisions between packages and satisfies staticcheck SA1029.
//
// The underlying string values are intentionally identical to the previously
// used string-literal keys so behavior (including any value stored/retrieved
// via context) is preserved across this migration.
type contextKey string

const (
	ctxKeyUserClaims   contextKey = "user_claims"
	ctxKeyUserEmail    contextKey = "user_email"
	ctxKeyUserID       contextKey = "user_id"
	ctxKeyUser         contextKey = "user"
	ctxKeyUsername     contextKey = "username"
	ctxKeyAPIKeyScopes contextKey = "api_key_scopes" // #nosec G101 -- context key name, not a credential
)
