package main

// Additional coverage tests for oauth_processor.go, complementing the
// existing DBError-only coverage in d1oautproc_d1_test.go / d2oautproc_d2_test.go.
// Prefix: TestT12OAuth.
//
// Focus: validateJWTFromRequest branches beyond the "no header, no cookie"
// case (Bearer token present, non-Bearer header falling back to cookie,
// empty Bearer token falling back to cookie, cookie present), plus two
// processOAuthAuthentication branches that return before ever touching
// jwtManager: new-user self-registration ("pending approval") and
// existing-but-inactive-user ("pending approval").

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func t12OAuthNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}, mock
}

// ===========================================================================
// validateJWTFromRequest
// ===========================================================================

func TestT12OAuthValidateJWT_NoHeaderNoCookie_Error(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)

	claims, err := g.validateJWTFromRequest(req)
	if err == nil {
		t.Fatal("expected error with no header and no cookie")
	}
	if claims != nil {
		t.Errorf("expected nil claims, got %+v", claims)
	}
	if !strings.Contains(err.Error(), "no valid authentication token found") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestT12OAuthValidateJWT_BearerToken_PropagatesValidationError(t *testing.T) {
	t.Parallel()
	// Bare Gateway (nil authManager/jwtManager) -> ValidateAuthToken fails
	// fast with "invalid authentication token", no DB/crypto needed.
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer sometoken")

	_, err := g.validateJWTFromRequest(req)
	if err == nil {
		t.Fatal("expected validation error to propagate")
	}
}

func TestT12OAuthValidateJWT_NonBearerHeader_FallsBackAndErrors(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")

	_, err := g.validateJWTFromRequest(req)
	if err == nil {
		t.Fatal("expected error: non-Bearer header ignored, no cookie present")
	}
	if !strings.Contains(err.Error(), "no valid authentication token found") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestT12OAuthValidateJWT_EmptyBearerToken_FallsBackToCookie(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer ")
	req.AddCookie(&http.Cookie{Name: "auth-token", Value: "cookie-token"})

	// Empty Bearer token skips the header branch; the cookie branch then
	// calls ValidateAuthToken("cookie-token"), which fails fast on a bare
	// Gateway.
	_, err := g.validateJWTFromRequest(req)
	if err == nil {
		t.Fatal("expected validation error from cookie-token path")
	}
}

func TestT12OAuthValidateJWT_CookieFallback_PropagatesValidationError(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(&http.Cookie{Name: "auth-token", Value: "cookie-token"})

	_, err := g.validateJWTFromRequest(req)
	if err == nil {
		t.Fatal("expected validation error from cookie-token path")
	}
}

func TestT12OAuthValidateJWT_EmptyCookieValue_FinalError(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(&http.Cookie{Name: "auth-token", Value: ""})

	_, err := g.validateJWTFromRequest(req)
	if err == nil {
		t.Fatal("expected final 'no valid authentication token found' error")
	}
	if !strings.Contains(err.Error(), "no valid authentication token found") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// ===========================================================================
// processOAuthAuthentication -- branches that return before jwtManager use
// ===========================================================================

func TestT12OAuthProcessAuth_NewUser_PendingApproval(t *testing.T) {
	t.Parallel()
	g, mock := t12OAuthNewGateway(t)

	mock.ExpectQuery(`SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at`).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO users`).WillReturnResult(sqlmock.NewResult(0, 1))

	provider := &OAuthProvider{ID: "provider-1", Name: "Test Provider"}
	userInfo := &OAuthUserInfo{ID: "ext-1", Email: "newuser@example.com", Name: "New User"}

	token, user, err := g.processOAuthAuthentication(provider, userInfo, map[string]interface{}{}, "1.2.3.4", "test-agent")
	if err == nil {
		t.Fatal("expected 'pending approval' error for new self-registered user")
	}
	if !strings.Contains(err.Error(), "pending approval") {
		t.Errorf("unexpected error: %v", err)
	}
	if token != "" || user != nil {
		t.Errorf("expected empty token/nil user, got token=%q user=%+v", token, user)
	}
}

func TestT12OAuthProcessAuth_ExistingInactiveUser_PendingApproval(t *testing.T) {
	t.Parallel()
	g, mock := t12OAuthNewGateway(t)

	cols := []string{"id", "email", "first_name", "last_name", "role", "is_active", "created_at", "last_login_at"}
	rows := sqlmock.NewRows(cols).AddRow(
		"user-1", "inactive@example.com", "In", "Active", "user", false, time.Now(), time.Now(),
	)
	mock.ExpectQuery(`SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at`).
		WillReturnRows(rows)

	provider := &OAuthProvider{ID: "provider-1", Name: "Test Provider"}
	userInfo := &OAuthUserInfo{ID: "ext-1", Email: "inactive@example.com", Name: "In Active"}

	token, user, err := g.processOAuthAuthentication(provider, userInfo, map[string]interface{}{}, "1.2.3.4", "test-agent")
	if err == nil {
		t.Fatal("expected 'pending approval' error for inactive existing user")
	}
	if !strings.Contains(err.Error(), "pending approval") {
		t.Errorf("unexpected error: %v", err)
	}
	if token != "" || user != nil {
		t.Errorf("expected empty token/nil user, got token=%q user=%+v", token, user)
	}
}
