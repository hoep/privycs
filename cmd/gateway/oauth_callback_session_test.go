package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// A successful sign-in hands the session to the browser only as an HttpOnly
// cookie: it is neither in the address the browser is sent to (access logs,
// history, Referer) nor in the gateway's log.
func TestOAuthCallbackSuccess_SessionOnlyInCookie(t *testing.T) {
	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			_, _ = w.Write([]byte(`{"access_token":"provider-access"}`))
			return
		}
		_, _ = w.Write([]byte(`{"sub":"ext-1","email":"user@example.com","email_verified":true,"name":"Test User"}`))
	}))
	defer idp.Close()

	g, mock := oauthAPITestGateway(t)
	g.connectionPool = g.oauthService.connectionPool
	g.dbManager = &DatabaseManager{connectionPool: g.connectionPool}
	g.jwtManager = NewJWTManager("test-secret-test-secret-test-secret", time.Minute)
	g.oauthService.config.CallbackTimeout = 5 * time.Second
	mock.MatchExpectationsInOrder(false)

	now := time.Now()
	mock.ExpectQuery(`FROM oauth_states\s+WHERE state_token = \$1`).WillReturnRows(sqlmock.NewRows([]string{
		"id", "state_token", "provider_id", "code_verifier", "code_challenge",
		"code_challenge_method", "original_url", "user_agent", "ip_address",
		"created_at", "expires_at", "used_at",
	}).AddRow("st-1", "good-token", "p1", "", "", "", "/peers?tab=all&page=2",
		"ua", "1.2.3.4", now.Add(-time.Minute), now.Add(time.Minute), nil))
	mock.ExpectExec(`UPDATE oauth_states SET used_at`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(providerSelectRe).WithArgs("p1").WillReturnRows(sqlmock.NewRows(providerSelectColumns()).AddRow(
		"p1", "Test", "custom", "client-p1", "the-real-secret", "default-key",
		idp.URL+"/authorize", idp.URL+"/token", idp.URL+"/userinfo", `["openid","email"]`, "",
		"Sign in", "#000000", 100, nil, nil, nil, nil, 0, true, true, true, true, false, true, now, now, "admin"))
	mock.ExpectQuery(`FROM users WHERE email = \$1`).WillReturnRows(sqlmock.NewRows([]string{
		"id", "email", "first_name", "last_name", "role", "is_active", "created_at", "last_login_at",
	}).AddRow("user-1", "user@example.com", "Test", "User", "admin", true, now, now))
	for range 2 {
		mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM user_oauth_accounts`).WillReturnRows(sqlmock.NewRows([]string{"e"}).AddRow(true))
	}
	mock.ExpectExec(`UPDATE users SET first_name`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE user_oauth_accounts`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT us.session_timeout`).WillReturnRows(sqlmock.NewRows([]string{"t"}).AddRow(30))

	rr := httptest.NewRecorder()
	logged := captureGatewayLog(t, func() {
		g.OAuthCallbackHandler(rr, newCallbackRequest(t, "p1", url.Values{"code": {"c"}, "state": {"good-token"}}))
	})

	location := rr.Header().Get("Location")
	var session *http.Cookie
	for _, c := range rr.Result().Cookies() {
		if c.Name == "auth-token" {
			session = c
		}
	}
	if session == nil || session.Value == "" || !session.HttpOnly || !session.Secure {
		t.Fatalf("no HttpOnly session cookie; redirected to %q", location)
	}
	if strings.Contains(location, session.Value) {
		t.Error("the redirect address contains the session")
	}
	if strings.Contains(logged, session.Value) {
		t.Error("the gateway log contains the session")
	}
	target, err := url.Parse(location)
	if err != nil {
		t.Fatal(err)
	}
	if target.Path != "/oauth/callback" || target.Query().Has("token") {
		t.Errorf("redirected to path %q, query keys %v", target.Path, target.Query())
	}
	if got := target.Query().Get("redirect"); got != "/peers?tab=all&page=2" {
		t.Errorf("the page to return to arrived as %q", got)
	}
}
