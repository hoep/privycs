package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func postJSON(h http.Handler, path string, body any, header map[string]string) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(body)
	r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	for k, v := range header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// --- passwords ---

func TestValidateAccountPassword(t *testing.T) {
	for pw, ok := range map[string]bool{
		"Correct-Horse7Battery":               true,
		"Sh0rt!pass1":                         false, // 11 characters
		"all-lower-case-7":                    false,
		"ALL-UPPER-CASE-7":                    false,
		"No-Digits-In-Here":                   false,
		"NoSymbolInHere77":                    false,
		"Aa1-" + strings.Repeat("xyzw", 17):   true,  // 72 bytes, the most bcrypt takes
		"Aa1-" + strings.Repeat("xyzw", 18):   false, // 76 bytes
		"Aa1-" + strings.Repeat("\u00e4", 35): false, // 39 characters, 74 bytes
	} {
		err := validateAccountPassword(pw)
		if (err == nil) != ok {
			t.Errorf("%d bytes, want accepted=%v, got %v", len(pw), ok, err)
		}
		if err == nil {
			if _, hashErr := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost); hashErr != nil {
				t.Errorf("accepted password cannot be stored: %v", hashErr)
			}
		}
	}
}

func TestRegisterRefusesAWeakPassword(t *testing.T) {
	ps, mock := p3PassUserService(t)
	ae := NewAuthEndpoints(ps.gateway)
	w := postJSON(http.HandlerFunc(ae.HandleRegister), "/api/v1/auth/register", map[string]string{
		"email": "new@example.com", "password": "password", "first_name": "New", "last_name": "User"}, nil)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Password does not meet requirements") {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestAuthServiceChangePasswordUsesTheSharedRule(t *testing.T) {
	svc, mock, db := setupAuthServiceTest(t)
	defer func() { _ = db.Close() }()
	hash, _ := bcrypt.GenerateFromPassword([]byte("old"), bcrypt.MinCost)
	u := createTestUser()
	mock.ExpectQuery("SELECT (.+) FROM users WHERE id").WillReturnRows(sqlmock.NewRows([]string{
		"id", "email", "password_hash", "role", "first_name", "last_name", "avatar",
		"is_active", "mfa_enabled", "totp_enabled", "passkey_enabled",
		"last_login_at", "failed_attempts", "locked_until", "password_changed_at",
		"created_at", "updated_at", "ldap_source", "ldap_dn",
	}).AddRow(u.ID, u.Email, string(hash), u.Role, u.FirstName, u.LastName, nil,
		true, false, false, false, nil, 0, nil, nil, u.CreatedAt, u.UpdatedAt, false, ""))
	// Long enough for the old check of 8 characters. The old password "old"
	// breaks every rule and must still be good enough to prove who is asking.
	err := svc.ChangePassword(context.Background(), u.ID,
		PasswordChangeRequest{CurrentPassword: "old", NewPassword: "password99"}, "192.0.2.1", "test")
	if err == nil || !strings.Contains(err.Error(), "at least 12 characters") {
		t.Fatalf("weak new password: %v", err)
	}
}

// An API key, even one with every right, must not change its owner's password.
func TestPasswordRoutesRefuseAPIKeys(t *testing.T) {
	for _, path := range []string{"/api/v1/auth/change-password", "/api/v1/user/change-password"} {
		ps, mock := p3PassUserService(t)
		mock.MatchExpectationsInOrder(false)
		router := mux.NewRouter()
		NewAuthEndpoints(ps.gateway).RegisterAuthRoutes(router)
		NewUserSettingsAPI(ps.gateway.connectionPool.GetDB, ps.gateway).RegisterUserSettingsRoutes(router)
		expectAPIKey(mock, "admin", "admin")
		w := postJSON(router, path, map[string]string{"current_password": "a", "new_password": "Correct-Horse7Battery"},
			map[string]string{"Authorization": "Bearer pvcs_test"})
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), "API key") {
			t.Errorf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
}

func expectAPIKey(mock sqlmock.Sqlmock, role string, scopes ...string) {
	mock.ExpectQuery("api_keys").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "scopes", "email", "role"}).
		AddRow("k1", "u1", pq.Array(scopes), "owner@example.com", role))
	mock.ExpectExec("api_keys").WillReturnResult(sqlmock.NewResult(0, 1))
}

// --- passkey login ---

func newPasskeyLoginAPI(t *testing.T) (*PasskeyAPI, *discoverableFixture) {
	f := newDiscoverableFixture(t)
	return &PasskeyAPI{passkeyService: f.ps, gateway: f.ps.gateway}, f
}

// answerShape is an answer without the values that are random in every one.
func answerShape(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if _, ok := body["session_id"]; ok {
		body["session_id"] = "x"
	}
	if o, ok := body["options"].(map[string]any); ok {
		o["publicKey"].(map[string]any)["challenge"] = "x"
	}
	out, _ := json.Marshal(body)
	return http.StatusText(w.Code) + " " + string(out)
}

// The database has no expectation set, so the test fails as soon as the first
// step asks it about the account: then the answer, or the time it takes, would
// depend on whether the account exists.
func TestPasskeyBeginDoesNotLookTheAccountUp(t *testing.T) {
	api, f := newPasskeyLoginAPI(t)
	h := http.HandlerFunc(api.BeginPasskeyLogin)
	want := ""
	for _, body := range []map[string]any{
		{"email": "owner@example.test"}, {"email": "nobody@example.test"},
		{"user_id": f.userID}, {"user_id": "nobody"},
	} {
		w := postJSON(h, "/api/v1/auth/passkey/login/begin", body, nil)
		got := answerShape(t, w)
		if want == "" {
			want = got
		}
		if w.Code != http.StatusOK || got != want {
			t.Errorf("%v: %s\nwant %s", body, got, want)
		}
		if strings.Contains(w.Body.String(), "allowCredentials") {
			t.Errorf("%v: names the passkeys of the account", body)
		}
	}
	if err := f.mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestPasskeyFinishAnswersTheSameForEveryFailure(t *testing.T) {
	want := ""
	for name, c := range map[string]struct {
		email   string
		forge   bool
		session string
	}{
		"wrong passkey":                  {email: "owner@example.test", forge: true},
		"unknown email":                  {email: "nobody@example.test", forge: true},
		"passkey of a different account": {email: "nobody@example.test"},
		"unknown session":                {email: "nobody@example.test", session: "gone"},
		"unknown session, real account":  {email: "owner@example.test", session: "gone"},
	} {
		api, f := newPasskeyLoginAPI(t)
		f.mock.MatchExpectationsInOrder(false)
		opts, sessionID, err := f.ps.BeginDiscoverableLogin()
		if err != nil {
			t.Fatal(err)
		}
		if c.session != "" {
			sessionID = c.session
		} else {
			f.expectCredentialLookup(t)
			f.mock.ExpectExec(`UPDATE user_passkeys SET sign_count`).WillReturnResult(sqlmock.NewResult(0, 1))
			f.mock.ExpectExec(`UPDATE user_passkeys SET last_used`).WillReturnResult(sqlmock.NewResult(0, 1))
		}
		w := postJSON(http.HandlerFunc(api.FinishPasskeyLogin), "/api/v1/auth/passkey/login/finish", map[string]any{
			"email": c.email, "session_id": sessionID,
			"credential": f.assertion(t, opts.Response.Challenge.String(), c.forge)}, nil)
		got := answerShape(t, w)
		if want == "" {
			want = got
		}
		if w.Code != http.StatusUnauthorized || got != want {
			t.Errorf("%s: %d %s\nwant %s", name, w.Code, got, want)
		}
	}
}

// begin and finish share the budget of the password login, per address.
func TestPasskeyLoginIsRateLimited(t *testing.T) {
	for _, step := range []string{"begin", "finish"} {
		rateLimitBuckets.Range(func(k, _ any) bool { rateLimitBuckets.Delete(k); return true })
		api, _ := newPasskeyLoginAPI(t)
		router := mux.NewRouter()
		api.RegisterPasskeyEndpoints(router, NewAuthMiddleware(api.gateway))
		path := "/api/v1/auth/passkey/login/" + step
		for i := 0; i < authRateLimitPerMinute; i++ {
			if w := postJSON(router, path, map[string]any{}, nil); w.Code != http.StatusBadRequest {
				t.Fatalf("%s request %d: %d", step, i+1, w.Code)
			}
		}
		w := postJSON(router, path, map[string]any{}, nil)
		if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
			t.Errorf("%s after %d requests: %d", step, authRateLimitPerMinute, w.Code)
		}
	}
	rateLimitBuckets.Range(func(k, _ any) bool { rateLimitBuckets.Delete(k); return true })
}

// --- /metrics ---

func TestMetricsAccess(t *testing.T) {
	proxied := map[string]string{"X-Forwarded-For": "198.51.100.7"}
	key := func(h map[string]string) map[string]string {
		out := map[string]string{"Authorization": "Bearer pvcs_test"}
		for k, v := range h {
			out[k] = v
		}
		return out
	}
	for name, c := range map[string]struct {
		from   string
		header map[string]string
		role   string // owner of the API key, if one is sent
		want   int
	}{
		"Prometheus on this host":       {from: "127.0.0.1:4711", want: 200},
		"Prometheus on this host, IPv6": {from: "[::1]:4711", want: 200},
		"through nginx":                 {from: "127.0.0.1:4711", header: proxied, want: 401},
		"claims to be local":            {from: "127.0.0.1:4711", header: map[string]string{"X-Forwarded-For": "127.0.0.1"}, want: 401},
		"only X-Real-IP":                {from: "127.0.0.1:4711", header: map[string]string{"X-Real-IP": "198.51.100.7"}, want: 401},
		"direct from another host":      {from: "198.51.100.7:4711", want: 401},
		"read key of an administrator":  {from: "127.0.0.1:4711", header: key(proxied), role: "admin", want: 200},
		"key of an ordinary user":       {from: "127.0.0.1:4711", header: key(proxied), role: "user", want: 403},
	} {
		ps, mock := p3PassUserService(t)
		am := NewAuthMiddleware(ps.gateway)
		if c.role != "" {
			expectAPIKey(mock, c.role, "read")
		}
		r := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		r.RemoteAddr = c.from
		for k, v := range c.header {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		am.LocalOrAPIAccess(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("privycs_up 1")) })(w, r)
		if w.Code != c.want || (c.want != 200 && strings.Contains(w.Body.String(), "privycs_up")) {
			t.Errorf("%s: %d, want %d", name, w.Code, c.want)
		}
	}
}

// The route itself must use the check.
func TestMetricsRouteIsClosedFromOutside(t *testing.T) {
	ps, _ := p3PassUserService(t)
	router := mux.NewRouter()
	ps.gateway.registerPublicRoutes(router, NewAuthMiddleware(ps.gateway))
	r := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	r.RemoteAddr = "127.0.0.1:4711"
	r.Header.Set("X-Forwarded-For", "198.51.100.7")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", w.Code)
	}
}
