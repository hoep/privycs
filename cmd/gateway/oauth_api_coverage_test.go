package main

// Handler-level coverage tests for oauth_api.go.
//
// The handlers route through g.oauthService (*OAuthProviderService), which is
// constructed directly over a sqlmock-backed *ConnectionPoolManager so that no
// real database or network is touched. Handlers gated by GetUserClaims are
// exercised both with and without claims (401/500 vs proceed). The
// network-/redirect-heavy flow handlers (StartOAuthHandler past state creation,
// OAuthCallbackHandler token exchange) are NOT driven into their outbound HTTP
// paths -- only their early-return param/lookup branches are covered.
//
// All helpers/tests are prefixed `oaCov` to avoid collision with existing
// helpers (newSQLMockDBManager, covWithClaims, newHandlerCovGateway, reqWithClaims).

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// oaCovProviderColumns mirrors the 26-column SELECT in GetProviders.
var oaCovProviderColumns = []string{
	"id", "name", "provider_type", "client_id", "auth_url", "token_url", "user_info_url",
	"scopes", "additional_params", "button_text", "button_color", "button_opacity",
	"button_text_color", "button_text_color_dark", "icon_url", "icon_dark_url",
	"display_order", "enabled", "allow_registration", "auto_link_accounts",
	"require_email_verification", "pkce_enabled", "state_verification",
	"created_at", "updated_at", "created_by",
}

// oaCovGateway builds a Gateway whose oauthService is backed by sqlmock.
func oaCovGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	svc := &OAuthProviderService{
		connectionPool: pool,
		config: &OAuthConfig{
			BaseURL: "https://app.example.test",
		},
	}
	return &Gateway{oauthService: svc, connectionPool: pool}, mock
}

// oaCovWithClaims attaches admin JWTClaims to the request context.
func oaCovWithClaims(r *http.Request) *http.Request {
	claims := &JWTClaims{UserID: "user-1", Role: "admin"}
	return r.WithContext(context.WithValue(r.Context(), ctxKeyUserClaims, claims))
}

func oaCovVars(r *http.Request, kv map[string]string) *http.Request {
	return mux.SetURLVars(r, kv)
}

// ---------------------------------------------------------------------------
// GetOAuthProvidersHandler (public)
// ---------------------------------------------------------------------------

func TestOaCovGetProviders_Empty_200(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("FROM oauth_providers").
		WillReturnRows(sqlmock.NewRows(oaCovProviderColumns))

	rec := httptest.NewRecorder()
	g.GetOAuthProvidersHandler(rec, httptest.NewRequest(http.MethodGet, "/providers", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	var m map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &m)
	if m["success"] != true {
		t.Fatalf("expected success=true, got %v", m["success"])
	}
}

func TestOaCovGetProviders_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("FROM oauth_providers").WillReturnError(sql.ErrConnDone)

	rec := httptest.NewRecorder()
	g.GetOAuthProvidersHandler(rec, httptest.NewRequest(http.MethodGet, "/providers", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GetOAuthProviderConfigHandler (admin)
// ---------------------------------------------------------------------------

func TestOaCovGetProviderConfig_Empty_200(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("FROM oauth_providers").
		WillReturnRows(sqlmock.NewRows(oaCovProviderColumns))

	rec := httptest.NewRecorder()
	g.GetOAuthProviderConfigHandler(rec, httptest.NewRequest(http.MethodGet, "/config", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
}

func TestOaCovGetProviderConfig_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("FROM oauth_providers").WillReturnError(sql.ErrConnDone)

	rec := httptest.NewRecorder()
	g.GetOAuthProviderConfigHandler(rec, httptest.NewRequest(http.MethodGet, "/config", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GetOAuthProviderHandler (admin, by id)
// ---------------------------------------------------------------------------

func TestOaCovGetProvider_NotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	// GetProvider uses QueryRow; ErrNoRows -> "OAuth provider not found" -> 404.
	mock.ExpectQuery("FROM oauth_providers").
		WithArgs("missing").
		WillReturnError(sql.ErrNoRows)

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodGet, "/providers/missing", nil), map[string]string{"id": "missing"})
	g.GetOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestOaCovGetProvider_DBError_500(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("FROM oauth_providers").
		WithArgs("p1").
		WillReturnError(sql.ErrConnDone)

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodGet, "/providers/p1", nil), map[string]string{"id": "p1"})
	g.GetOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// CreateOAuthProviderHandler (admin)
// ---------------------------------------------------------------------------

func TestOaCovCreateProvider_NoClaims_500(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	// No claims in context -> GetUserClaims fails -> 500.
	g.CreateOAuthProviderHandler(rec, httptest.NewRequest(http.MethodPost, "/providers", bytes.NewBufferString("{}")))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("no claims: want 500, got %d", rec.Code)
	}
}

func TestOaCovCreateProvider_InvalidJSON_400(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovWithClaims(httptest.NewRequest(http.MethodPost, "/providers", bytes.NewBufferString("{bad")))
	g.CreateOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json: want 400, got %d", rec.Code)
	}
}

func TestOaCovCreateProvider_MissingName_400(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovWithClaims(httptest.NewRequest(http.MethodPost, "/providers", bytes.NewBufferString(`{"provider_type":"oidc"}`)))
	g.CreateOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing name: want 400, got %d", rec.Code)
	}
}

func TestOaCovCreateProvider_Valid_201(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectExec("INSERT INTO oauth_providers").
		WillReturnResult(sqlmock.NewResult(1, 1))

	body := `{
		"name":"Example",
		"provider_type":"oidc",
		"client_id":"cid",
		"client_secret":"secret",
		"auth_url":"https://auth.example.test/authorize",
		"token_url":"https://auth.example.test/token",
		"user_info_url":"https://auth.example.test/userinfo"
	}`
	rec := httptest.NewRecorder()
	r := oaCovWithClaims(httptest.NewRequest(http.MethodPost, "/providers", bytes.NewBufferString(body)))
	g.CreateOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusCreated {
		t.Fatalf("valid create: want 201, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// UpdateOAuthProviderHandler (admin)
// ---------------------------------------------------------------------------

func TestOaCovUpdateProvider_NoClaims_500(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodPut, "/providers/p1", bytes.NewBufferString("{}")), map[string]string{"id": "p1"})
	g.UpdateOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("no claims: want 500, got %d", rec.Code)
	}
}

func TestOaCovUpdateProvider_InvalidJSON_400(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovWithClaims(oaCovVars(httptest.NewRequest(http.MethodPut, "/providers/p1", bytes.NewBufferString("{bad")), map[string]string{"id": "p1"}))
	g.UpdateOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid json: want 400, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// DeleteOAuthProviderHandler (admin)
// ---------------------------------------------------------------------------

func TestOaCovDeleteProvider_NotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	// COUNT returns 0 -> DELETE rowsAffected 0 -> "OAuth provider not found" -> 404.
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("p1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("DELETE FROM oauth_providers").
		WithArgs("p1").
		WillReturnResult(sqlmock.NewResult(0, 0))

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodDelete, "/providers/p1", nil), map[string]string{"id": "p1"})
	g.DeleteOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// A provider with linked accounts is refused with 409 and the number, not 500.
func TestOaCovDeleteProvider_InUse_409(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("p1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodDelete, "/providers/p1", nil), map[string]string{"id": "p1"})
	g.DeleteOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusConflict {
		t.Fatalf("want 409, got %d (%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "2 user account(s) are linked") {
		t.Fatalf("message must name the linked accounts: %s", rec.Body.String())
	}
}

func TestOaCovDeleteProvider_Success_200(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("SELECT COUNT").
		WithArgs("p1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectExec("DELETE FROM oauth_providers").
		WithArgs("p1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodDelete, "/providers/p1", nil), map[string]string{"id": "p1"})
	g.DeleteOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// TestOAuthProviderHandler (admin)
// ---------------------------------------------------------------------------

func TestOaCovTestProvider_LookupFails_400(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	// GetProvider fails -> TestProvider returns error -> handler 400 branch.
	mock.ExpectQuery("FROM oauth_providers").
		WithArgs("p1").
		WillReturnError(sql.ErrNoRows)

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodPost, "/providers/p1/test", nil), map[string]string{"id": "p1"})
	g.TestOAuthProviderHandler(rec, r)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// StartOAuthHandler (public) -- provider lookup branches
// ---------------------------------------------------------------------------

func TestOaCovStartOAuth_ProviderNotFound_404(t *testing.T) {
	t.Parallel()
	g, mock := oaCovGateway(t)
	mock.ExpectQuery("FROM oauth_providers").
		WithArgs("ghost").
		WillReturnError(sql.ErrNoRows)

	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodGet, "/oauth/ghost", nil), map[string]string{"provider": "ghost"})
	g.StartOAuthHandler(rec, r)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", rec.Code, rec.Body.String())
	}
}

// ---------------------------------------------------------------------------
// OAuthCallbackHandler (public) -- early param branches (redirects)
// ---------------------------------------------------------------------------

func TestOaCovCallback_ProviderError_Redirect(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodGet, "/callback?error=access_denied", nil), map[string]string{"provider": "p1"})
	g.OAuthCallbackHandler(rec, r)
	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("oauth error param: want 307 redirect, got %d", rec.Code)
	}
}

func TestOaCovCallback_MissingCode_Redirect(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodGet, "/callback", nil), map[string]string{"provider": "p1"})
	g.OAuthCallbackHandler(rec, r)
	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("missing code: want 307 redirect, got %d", rec.Code)
	}
}

// ---------------------------------------------------------------------------
// GetUserOAuthAccountsHandler / UnlinkOAuthAccountHandler (authenticated)
// ---------------------------------------------------------------------------

func TestOaCovGetUserAccounts_NoClaims_500(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	g.GetUserOAuthAccountsHandler(rec, httptest.NewRequest(http.MethodGet, "/self/oauth", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("no claims: want 500, got %d", rec.Code)
	}
}

func TestOaCovUnlinkAccount_NoClaims_500(t *testing.T) {
	t.Parallel()
	g, _ := oaCovGateway(t)
	rec := httptest.NewRecorder()
	r := oaCovVars(httptest.NewRequest(http.MethodDelete, "/self/oauth/a1", nil), map[string]string{"account_id": "a1"})
	g.UnlinkOAuthAccountHandler(rec, r)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("no claims: want 500, got %d", rec.Code)
	}
}
