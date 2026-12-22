package main

import (
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// TestWAValidateJWTReturningID_BindsTokenClaim is the regression guard for the
// cross-agent impersonation fix in handleAgentAuth. The connection identity MUST
// be bound to the agent_id cryptographically proven by the token (its claim),
// never to the attacker-controllable message field msg.Data["agent_id"]. This
// pins that validateAgentJWTReturningID returns the TOKEN's own claim, which
// handleAgentAuth then binds (and rejects a divergent message agent_id).
//
// (Helpers newWAGatewayWithMockDB / mintAgentJWT / waCredColumns live in
// websocket_auth_handler_test.go, same package.)
func TestWAValidateJWTReturningID_BindsTokenClaim(t *testing.T) {
	g, mock := newWAGatewayWithMockDB(t)
	const tokenAgentID = "agent-real-A"
	const secret = "per-agent-secret-A"
	tok := mintAgentJWT(t, tokenAgentID, "berlin", secret)

	mock.ExpectQuery(`SELECT jwt_secret, is_revoked FROM agent_credentials WHERE agent_id = \$1`).
		WithArgs(tokenAgentID).
		WillReturnRows(sqlmock.NewRows(waCredColumns).AddRow(waSealed(t, g, secret), false))
	mock.ExpectExec(`UPDATE agent_credentials SET last_used_at = NOW\(\) WHERE agent_id = \$1`).
		WithArgs(tokenAgentID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	gotID, ok := g.validateAgentJWTReturningID(tok)
	if !ok {
		t.Fatal("a valid per-agent JWT was rejected")
	}
	// SECURITY: the returned identity must be the TOKEN's own claim. handleAgentAuth
	// binds agent.ID to this value (not to msg.Data["agent_id"]) and rejects a
	// message agent_id that differs -- closing cross-agent impersonation.
	if gotID != tokenAgentID {
		t.Errorf("verified id = %q, want the token's own claim %q (identity must be bound from the token, never a message field)", gotID, tokenAgentID)
	}
}

// TestWAValidateJWTReturningID_GarbageHasNoIdentity confirms an unverifiable
// token yields no bindable identity.
func TestWAValidateJWTReturningID_GarbageHasNoIdentity(t *testing.T) {
	g, _ := newWAGatewayWithMockDB(t)
	if id, ok := g.validateAgentJWTReturningID("not-a-jwt"); ok || id != "" {
		t.Errorf("garbage token returned (%q, %v), want (\"\", false)", id, ok)
	}
	if id, ok := g.validateAgentJWTReturningID(""); ok || id != "" {
		t.Errorf("empty token returned (%q, %v), want (\"\", false)", id, ok)
	}
}
