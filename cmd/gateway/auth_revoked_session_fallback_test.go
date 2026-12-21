package main

import (
	"context"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/golang-jwt/jwt/v4"
)

const fallbackTestSecret = "test-secret-key-32-characters-long!!"

// fallbackGateway wires an AuthService (sqlmock) and a JWTManager with the
// same secret, as in production.
func fallbackGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	as, mock := newAuthServiceForDBTest(t)
	am := &AuthManager{authService: as}
	return &Gateway{authManager: am, jwtManager: NewJWTManager(fallbackTestSecret, time.Hour)}, mock
}

func signedSessionToken(t *testing.T, sessionID string) string {
	t.Helper()
	claims := &JWTClaims{UserID: "u-1", Email: "u@example.test", Role: "admin", SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(fallbackTestSecret))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return tok
}

func expectUserRow(mock sqlmock.Sqlmock, role string, active bool) {
	now := time.Now()
	mock.ExpectQuery(`FROM users\s+WHERE id = \$1`).WillReturnRows(sqlmock.NewRows(authUserColumns).AddRow(
		"u-1", "u@example.test", "", role, "U", "One", nil, active,
		false, false, false, nil, 0, nil, nil, now, now, false, ""))
}

// The bug: a logged-out (revoked) login token failed the session check and
// was then accepted by the JWTManager fallback, which checks only the
// signature. Logout, deactivation and role changes did not end a session.
func TestValidateAuthToken_RevokedSessionNotRescuedByFallback(t *testing.T) {
	g, mock := fallbackGateway(t)
	tok := signedSessionToken(t, "sess-1")
	mock.ExpectQuery(`FROM user_sessions`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM user_sessions WHERE session_token`).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	if claims, err := g.ValidateAuthToken(context.Background(), tok); err == nil {
		t.Fatalf("revoked session accepted: %+v", claims)
	}
}

// An OAuth token has no session row; the fallback accepts it, with the live
// role from the database.
func TestValidateAuthToken_OAuthTokenUsesLiveRole(t *testing.T) {
	g, mock := fallbackGateway(t)
	tok := signedSessionToken(t, "oauth-sess")
	mock.ExpectQuery(`FROM user_sessions`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM user_sessions WHERE session_token`).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	expectUserRow(mock, "user", true)

	claims, err := g.ValidateAuthToken(context.Background(), tok)
	if err != nil {
		t.Fatalf("OAuth token refused: %v", err)
	}
	if claims.Role != "user" {
		t.Fatalf("role = %q, want the live role user (token said admin)", claims.Role)
	}
}

// A deactivated OAuth user is refused although the token is still valid.
func TestValidateAuthToken_OAuthTokenOfDeactivatedUserRefused(t *testing.T) {
	g, mock := fallbackGateway(t)
	tok := signedSessionToken(t, "oauth-sess")
	mock.ExpectQuery(`FROM user_sessions`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM user_sessions WHERE session_token`).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	expectUserRow(mock, "admin", false)

	if claims, err := g.ValidateAuthToken(context.Background(), tok); err == nil {
		t.Fatalf("deactivated user's OAuth token accepted: %+v", claims)
	}
}
