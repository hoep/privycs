package repository

import "context"

// ConnectRepository abstracts SQL access against the connect_*
// enrollment-flow tables: connect_enrollment_tokens and
// connect_client_credentials.
//
// Scope: cmd/gateway/connect_enrollment_db.go currently inlines two
// statements that fit this seam (a token delete and a last-used touch).
// Method-set growth policy mirrors the other repositories in this
// package -- every method lands together with its *sqlImpl body and the
// cmd/gateway call-site update in the same PR, and the three audits
// (scripts/audit_routes.sh, scripts/audit_ws_messages.sh,
// scripts/smoke_gateway.sh) must self-diff clean.
//
// Note: connect_client_credentials is also cleared during the
// peer-cleanup cascade in peer_clone_move_service.go via
// WireGuardRepository.DeleteConnectClientCredentials. That method
// stays on WireGuardRepository because it lives in the WG peer-delete
// path, not in the connect-enrollment path.
type ConnectRepository interface {
	// DeleteEnrollmentToken removes a connect_enrollment_tokens row by id.
	// Used by the admin-side token-revoke handler.
	DeleteEnrollmentToken(ctx context.Context, id int) error

	// TouchClientCredentialLastUsed bumps last_used_at to NOW() for the
	// given peer's connect-client credentials. Called from the JWT-
	// validation tail in connect_enrollment_db.go's ValidateConnectJWT.
	// Fire-and-forget at the call site -- auth still succeeds even if
	// the touch fails, mirroring the original "_, _ =" semantics.
	TouchClientCredentialLastUsed(ctx context.Context, peerID int) error
}
