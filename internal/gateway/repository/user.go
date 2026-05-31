package repository

// UserRepository abstracts SQL access against the user-management tables:
// users (20 source files in cmd/gateway), user_sessions, user_groups,
// user_group_members, user_mfa_*, user_passkeys.
//
// Phase 2.6 owns this migration. The auth handler in cmd/gateway/
// websocket_auth_handler.go and the JWT issuance pipeline both run against
// these tables; PRs must verify the smoke harness's auth flow still passes
// after the move (it's the first assertion in scripts/smoke_gateway.sh).
//
// Empty in Phase 2.1; methods land per PR.
type UserRepository interface{}
