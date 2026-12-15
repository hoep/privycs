package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

func rateLimitTestMiddleware(t *testing.T) (*AuthMiddleware, *AuthService) {
	t.Helper()
	as, _ := newAuthServiceForDBTest(t)
	return &AuthMiddleware{gateway: &Gateway{authManager: &AuthManager{authService: as, initialized: true}}}, as
}

func signedTestToken(t *testing.T, secret, userID string, exp time.Time) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, &JWTClaims{
		UserID:           userID,
		RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(exp)},
	})
	s, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func rlRequest(ip, bearer string) *http.Request {
	r := httptest.NewRequest("GET", "/api/v1/x", nil)
	r.RemoteAddr = ip
	if bearer != "" {
		r.Header.Set("Authorization", "Bearer "+bearer)
	}
	return r
}

func countPassed(h http.HandlerFunc, n int, req func() *http.Request) int {
	ok := 0
	for i := 0; i < n; i++ {
		w := httptest.NewRecorder()
		h(w, req())
		if w.Code == http.StatusOK {
			ok++
		}
	}
	return ok
}

// Two signed-in users behind one address each get their own budget; the
// address alone would have been exhausted after 100 requests.
func TestRateLimit_SignedInUsersBehindOneAddressHaveOwnBudgets(t *testing.T) {
	am, as := rateLimitTestMiddleware(t)
	secret := as.config.JWTSecret
	exp := time.Now().Add(time.Hour)
	tokA := signedTestToken(t, secret, "rl-user-a", exp)
	tokB := signedTestToken(t, secret, "rl-user-b", exp)
	h := am.RateLimitMiddleware(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	const office = "198.51.100.70:1000"

	if got := countPassed(h, 150, func() *http.Request { return rlRequest(office, tokA) }); got != 150 {
		t.Fatalf("user A: %d of 150 passed, want all", got)
	}
	if got := countPassed(h, 150, func() *http.Request { return rlRequest(office, tokB) }); got != 150 {
		t.Fatalf("user B: %d of 150 passed, want all (own budget)", got)
	}
	if got := countPassed(h, userRateLimitPerMinute, func() *http.Request { return rlRequest(office, tokA) }); got != userRateLimitPerMinute-150 {
		t.Fatalf("user A budget: %d passed, want %d", got, userRateLimitPerMinute-150)
	}
}

// A token that fails the signature check gets no bucket of its own.
func TestRateLimit_ForgedTokenUsesAddressBudget(t *testing.T) {
	am, _ := rateLimitTestMiddleware(t)
	forged := signedTestToken(t, "not-the-secret-but-32-characters!!", "rl-user-x", time.Now().Add(time.Hour))
	h := am.RateLimitMiddleware(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	if got := countPassed(h, 130, func() *http.Request { return rlRequest("198.51.100.71:1000", forged) }); got != 100 {
		t.Fatalf("forged token: %d passed, want the per-address 100", got)
	}
}

func TestRateLimit_ExpiredTokenUsesAddressBudget(t *testing.T) {
	am, as := rateLimitTestMiddleware(t)
	old := signedTestToken(t, as.config.JWTSecret, "rl-user-old", time.Now().Add(-time.Minute))
	if am.rateLimitSubject(rlRequest("198.51.100.72:1000", old)) != "" {
		t.Fatal("expired token must not give a user bucket")
	}
}

// The login/refresh budget stays per address even with a valid token.
func TestRateLimit_AuthBudgetStaysPerAddress(t *testing.T) {
	am, as := rateLimitTestMiddleware(t)
	tok := signedTestToken(t, as.config.JWTSecret, "rl-user-auth", time.Now().Add(time.Hour))
	h := am.AuthRateLimitMiddleware(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	if got := countPassed(h, 40, func() *http.Request { return rlRequest("198.51.100.73:1000", tok) }); got != authRateLimitPerMinute {
		t.Fatalf("auth endpoint: %d passed, want %d", got, authRateLimitPerMinute)
	}
}

func TestRateLimit_APIKeyUsesAddressBudget(t *testing.T) {
	am, _ := rateLimitTestMiddleware(t)
	if am.rateLimitSubject(rlRequest("198.51.100.74:1000", "pvcs_abc")) != "" {
		t.Fatal("API keys keep the per-address budget")
	}
}
