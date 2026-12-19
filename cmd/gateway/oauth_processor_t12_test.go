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
	"errors"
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
	// The new account is linked to the identity it was created from.
	mock.ExpectExec(`INSERT INTO user_oauth_accounts`).WillReturnResult(sqlmock.NewResult(0, 1))

	provider := &OAuthProvider{ID: "provider-1", Name: "Test Provider", AllowRegistration: true}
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
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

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

// A provider that may not create accounts creates none.
func TestOAuthProcessAuth_NewUser_RegistrationNotAllowed(t *testing.T) {
	t.Parallel()
	g, mock := t12OAuthNewGateway(t)
	mock.ExpectQuery(`SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at`).
		WillReturnError(sql.ErrNoRows)

	provider := &OAuthProvider{ID: "p", Name: "SSO", AllowRegistration: false}
	_, _, err := g.processOAuthAuthentication(provider, &OAuthUserInfo{ID: "x", Email: "new@example.com", Verified: true}, map[string]interface{}{}, "1.2.3.4", "ua")
	if !errors.Is(err, errOAuthRegistrationNotAllowed) {
		t.Fatalf("want registration not allowed, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestOAuthProcessAuth_NewUser_UnverifiedEmailRefused(t *testing.T) {
	t.Parallel()
	g, mock := t12OAuthNewGateway(t)
	mock.ExpectQuery(`SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at`).
		WillReturnError(sql.ErrNoRows)

	provider := &OAuthProvider{ID: "p", Name: "SSO", AllowRegistration: true, RequireEmailVerification: true}
	_, _, err := g.processOAuthAuthentication(provider, &OAuthUserInfo{ID: "x", Email: "new@example.com", Verified: false}, map[string]interface{}{}, "1.2.3.4", "ua")
	if !errors.Is(err, errOAuthEmailNotVerified) {
		t.Fatalf("want email verification required, got %v", err)
	}
}

// An identity whose email matches an existing (here: admin) account is not
// signed in as that account unless the provider may auto-link.
func TestOAuthProcessAuth_ExistingUser_NotLinked_Refused(t *testing.T) {
	t.Parallel()
	g, mock := t12OAuthNewGateway(t)
	cols := []string{"id", "email", "first_name", "last_name", "role", "is_active", "created_at", "last_login_at"}
	mock.ExpectQuery(`SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow("admin-1", "admin@example.com", "A", "D", "admin", true, time.Now(), time.Now()))
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	provider := &OAuthProvider{ID: "p", Name: "SSO", AllowRegistration: true, AutoLinkAccounts: false}
	token, user, err := g.processOAuthAuthentication(provider, &OAuthUserInfo{ID: "attacker", Email: "admin@example.com", Verified: true}, map[string]interface{}{}, "1.2.3.4", "ua")
	if !errors.Is(err, errOAuthAccountNotLinked) {
		t.Fatalf("want not linked, got %v", err)
	}
	if token != "" || user != nil {
		t.Fatalf("must not sign in: token=%q user=%+v", token, user)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestOAuthProcessAuth_ExistingUser_AutoLinkNeedsVerifiedEmail(t *testing.T) {
	t.Parallel()
	g, mock := t12OAuthNewGateway(t)
	cols := []string{"id", "email", "first_name", "last_name", "role", "is_active", "created_at", "last_login_at"}
	mock.ExpectQuery(`SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at`).
		WillReturnRows(sqlmock.NewRows(cols).AddRow("u-1", "user@example.com", "U", "S", "user", true, time.Now(), time.Now()))
	mock.ExpectQuery(`SELECT EXISTS`).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	provider := &OAuthProvider{ID: "p", Name: "SSO", AutoLinkAccounts: true, RequireEmailVerification: true}
	_, _, err := g.processOAuthAuthentication(provider, &OAuthUserInfo{ID: "x", Email: "user@example.com", Verified: false}, map[string]interface{}{}, "1.2.3.4", "ua")
	if !errors.Is(err, errOAuthEmailNotVerified) {
		t.Fatalf("want email verification required, got %v", err)
	}
}

// A custom (OpenID Connect) provider that reports an unconfirmed address is
// not taken as confirmed.
func TestOAuthNormalizeUserInfo_CustomHonoursEmailVerified(t *testing.T) {
	t.Parallel()
	s := &OAuthProviderService{}
	p := &OAuthProvider{ProviderType: "custom"}
	if s.normalizeUserInfo(p, map[string]interface{}{"sub": "1", "email": "a@b.c", "email_verified": false}).Verified {
		t.Fatal("email_verified=false must not be verified")
	}
	// Owner decision 2026-12-19: only evidence counts. A provider that does
	// not report the claim does not prove the address.
	if s.normalizeUserInfo(p, map[string]interface{}{"sub": "1", "email": "a@b.c"}).Verified {
		t.Fatal("a provider that does not report email_verified must not count as verified")
	}
}
