package main

// Unit tests for the migration-045 reverse-proxy behaviour helpers in
// web_access_proxy.go. These exercise the pure helpers (path mounting, cookie /
// Location rewriting, exploit matching, custom-location routing, IP extraction)
// and the in-memory rate limiter without standing up a full Gateway or backend.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// --- path mounting (path_mode rewrite prepend + strip) ---

func TestWebAccessProxy_JoinPath_Prepend(t *testing.T) {
	t.Parallel()
	cases := []struct{ prefix, path, want string }{
		{"/base", "/", "/base/"},
		{"/base", "", "/base/"},
		{"/base", "/css/app.css", "/base/css/app.css"},
		{"/base", "api/v1", "/base/api/v1"},
		{"", "/anything", "/anything"}, // empty prefix -> passthrough
	}
	for _, c := range cases {
		if got := joinPath(c.prefix, c.path); got != c.want {
			t.Errorf("joinPath(%q,%q) = %q, want %q", c.prefix, c.path, got, c.want)
		}
	}
}

func TestWebAccessProxy_StripPrefix(t *testing.T) {
	t.Parallel()
	cases := []struct{ path, prefix, want string }{
		{"/base/login", "/base", "/login"},
		{"/base", "/base", "/"},
		{"/other/login", "/base", "/other/login"}, // not under prefix
		{"/login", "", "/login"},                  // empty prefix passthrough
		{"/baseball", "/base", "/baseball"},       // not a segment boundary
	}
	for _, c := range cases {
		if got := stripPrefix(c.path, c.prefix); got != c.want {
			t.Errorf("stripPrefix(%q,%q) = %q, want %q", c.path, c.prefix, got, c.want)
		}
	}
}

func TestWebAccessProxy_NormalizePrefix(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want string }{
		{"/base/", "/base"},
		{"base", "/base"},
		{"/", ""},
		{"", ""},
		{"/a/b/", "/a/b"},
	}
	for _, c := range cases {
		if got := normalizePrefix(c.in); got != c.want {
			t.Errorf("normalizePrefix(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// --- X-Forwarded-For port stripping ---

func TestWebAccessProxy_ClientIPFromRequest_StripsPort(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "203.0.113.7:54321"
	if got := clientIPFromRequest(r); got != "203.0.113.7" {
		t.Errorf("clientIPFromRequest = %q, want 203.0.113.7", got)
	}
	// IPv6 with port.
	r.RemoteAddr = "[2001:db8::1]:443"
	if got := clientIPFromRequest(r); got != "2001:db8::1" {
		t.Errorf("clientIPFromRequest ipv6 = %q, want 2001:db8::1", got)
	}
}

// --- Set-Cookie rewrite (domain/path rewrite + force Secure) ---

func TestWebAccessProxy_RewriteSetCookie(t *testing.T) {
	t.Parallel()
	got := rewriteSetCookie("session=abc; Domain=backend.local; Path=/base/app; HttpOnly", "proxy.example.com", "/base")
	wantContains := []string{"Domain=proxy.example.com", "Path=/app", "Secure", "HttpOnly", "session=abc"}
	for _, w := range wantContains {
		if !contains(got, w) {
			t.Errorf("rewriteSetCookie missing %q in %q", w, got)
		}
	}
}

func TestWebAccessProxy_RewriteSetCookie_ForcesSecureWhenAbsent(t *testing.T) {
	t.Parallel()
	got := rewriteSetCookie("session=abc; Path=/", "proxy.example.com", "")
	if !contains(got, "Secure") {
		t.Errorf("Secure not forced: %q", got)
	}
}

// --- Location rewrite (backend host/scheme -> proxy host/https, strip prefix) ---

func TestWebAccessProxy_RewriteLocation_AbsoluteBackend(t *testing.T) {
	t.Parallel()
	got := rewriteLocation("http://10.0.0.5:8080/base/dashboard", "10.0.0.5", 8080, "http", "https", "app.example.com", "/base")
	if got != "https://app.example.com/dashboard" {
		t.Errorf("rewriteLocation = %q, want https://app.example.com/dashboard", got)
	}
}

func TestWebAccessProxy_RewriteLocation_RelativeStripsPrefix(t *testing.T) {
	t.Parallel()
	got := rewriteLocation("/base/login", "10.0.0.5", 8080, "http", "https", "app.example.com", "/base")
	if got != "/login" {
		t.Errorf("rewriteLocation relative = %q, want /login", got)
	}
}

func TestWebAccessProxy_RewriteLocation_ForeignHostUntouched(t *testing.T) {
	t.Parallel()
	in := "https://accounts.google.com/oauth"
	if got := rewriteLocation(in, "10.0.0.5", 8080, "http", "https", "app.example.com", "/base"); got != in {
		t.Errorf("foreign host rewritten: %q", got)
	}
}

// --- host_mode selection (verified via the resolution rules) ---

func TestWebAccessProxy_HostMode_LegacyPreserveHostMapsToIncoming(t *testing.T) {
	t.Parallel()
	// Reproduce the resolution logic used in ServeHTTP.
	resolve := func(res *repository.WebAccessResource) string {
		hostMode := res.HostMode
		if hostMode == "" {
			if res.PreserveHost {
				hostMode = "incoming"
			} else {
				hostMode = "target"
			}
		}
		return hostMode
	}
	if got := resolve(&repository.WebAccessResource{PreserveHost: true}); got != "incoming" {
		t.Errorf("legacy preserve_host should map to incoming, got %q", got)
	}
	if got := resolve(&repository.WebAccessResource{PreserveHost: false}); got != "target" {
		t.Errorf("no host_mode + no preserve_host should map to target, got %q", got)
	}
	if got := resolve(&repository.WebAccessResource{HostMode: "custom", PreserveHost: true}); got != "custom" {
		t.Errorf("explicit host_mode must win, got %q", got)
	}
}

// --- block_common_exploits matching ---

func TestWebAccessProxy_RequestMatchesCommonExploit(t *testing.T) {
	t.Parallel()
	malicious := []string{
		"/../../etc/passwd",
		"/search?q=%3Cscript%3Ealert(1)%3C/script%3E",  // <script> percent-encoded
		"/items?id=1+union+select+password+from+users", // union+select (also decodes to "union select")
		"/app?x=%2e%2e%2f",                             // ../ percent-encoded
	}
	for _, p := range malicious {
		r := httptest.NewRequest(http.MethodGet, p, nil)
		if !requestMatchesCommonExploit(r) {
			t.Errorf("should flag malicious request: %q", p)
		}
	}
	benign := []string{"/", "/dashboard", "/api/v1/users?page=2", "/static/app.css"}
	for _, p := range benign {
		r := httptest.NewRequest(http.MethodGet, p, nil)
		if requestMatchesCommonExploit(r) {
			t.Errorf("should NOT flag benign request: %q", p)
		}
	}
}

// --- custom-location routing ---

func TestWebAccessProxy_MatchCustomLocation(t *testing.T) {
	t.Parallel()
	res := &repository.WebAccessResource{
		CustomLocations: []repository.CustomLocation{
			{PathPrefix: "/api", TargetHost: "10.0.0.50", TargetPort: 9000, TargetProtocol: "http", TargetPath: "/v1"},
			{PathPrefix: "/api/admin", TargetHost: "10.0.0.51", TargetPort: 9001, TargetProtocol: "https", TargetPath: "/"},
		},
	}
	// Longest matching prefix wins.
	if loc := matchCustomLocation(res, "/api/admin/users"); loc == nil || loc.TargetHost != "10.0.0.51" {
		t.Errorf("expected /api/admin location, got %+v", loc)
	}
	if loc := matchCustomLocation(res, "/api/things"); loc == nil || loc.TargetHost != "10.0.0.50" {
		t.Errorf("expected /api location, got %+v", loc)
	}
	// No match -> nil (falls back to main target).
	if loc := matchCustomLocation(res, "/dashboard"); loc != nil {
		t.Errorf("expected no match, got %+v", loc)
	}
	// Segment-boundary guard: /apixyz must NOT match /api.
	if loc := matchCustomLocation(res, "/apixyz"); loc != nil {
		t.Errorf("/apixyz should not match /api, got %+v", loc)
	}
}

// --- rate limiter trip ---

func TestWebAccessProxy_RateLimiter_Trips(t *testing.T) {
	// Not parallel: mutates the package-level timeNow.
	orig := timeNow
	defer func() { timeNow = orig }()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	timeNow = func() time.Time { return base }

	h := NewWebAccessProxyHandler(nil, nil)
	const rpm = 3
	for i := 0; i < rpm; i++ {
		if !h.allowRequest(1, "user-1", rpm) {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	// 4th within the same minute is denied.
	if h.allowRequest(1, "user-1", rpm) {
		t.Errorf("request beyond rpm should be denied")
	}
	// A different principal has an independent bucket.
	if !h.allowRequest(1, "user-2", rpm) {
		t.Errorf("independent principal should be allowed")
	}
	// After the window slides, the original principal is allowed again.
	timeNow = func() time.Time { return base.Add(61 * time.Second) }
	if !h.allowRequest(1, "user-1", rpm) {
		t.Errorf("after window slide the principal should be allowed again")
	}
}

// --- static-asset detection (cache_assets) ---

func TestWebAccessProxy_IsStaticAsset(t *testing.T) {
	t.Parallel()
	yes := []string{"/app.css", "/js/bundle.js", "/img/logo.png", "/f.woff2", "/x.js?v=2"}
	for _, p := range yes {
		if !isStaticAsset(p) {
			t.Errorf("%q should be a static asset", p)
		}
	}
	no := []string{"/", "/dashboard", "/api/users", "/page.html"}
	for _, p := range no {
		if isStaticAsset(p) {
			t.Errorf("%q should NOT be a static asset", p)
		}
	}
}

// --- transport construction (TLS + timeout knobs) ---

func TestWebAccessProxy_BuildProxyTransport(t *testing.T) {
	t.Parallel()
	res := &repository.WebAccessResource{
		InsecureSkipVerify:    true,
		TLSServername:         "sni.example.com",
		ConnectTimeoutSeconds: 5,
		ReadTimeoutSeconds:    30,
		IdleTimeoutSeconds:    45,
	}
	tr := buildProxyTransport(res)
	if !tr.TLSClientConfig.InsecureSkipVerify {
		t.Error("InsecureSkipVerify not honoured")
	}
	if tr.TLSClientConfig.ServerName != "sni.example.com" {
		t.Errorf("ServerName = %q", tr.TLSClientConfig.ServerName)
	}
	if tr.ResponseHeaderTimeout != 30*time.Second {
		t.Errorf("ResponseHeaderTimeout = %v", tr.ResponseHeaderTimeout)
	}
	if tr.IdleConnTimeout != 45*time.Second {
		t.Errorf("IdleConnTimeout = %v", tr.IdleConnTimeout)
	}
	// Zero timeouts fall back to sane defaults.
	def := buildProxyTransport(&repository.WebAccessResource{})
	if def.ResponseHeaderTimeout != 60*time.Second || def.IdleConnTimeout != 90*time.Second {
		t.Errorf("default timeouts wrong: read=%v idle=%v", def.ResponseHeaderTimeout, def.IdleConnTimeout)
	}
}

func contains(s, sub string) bool {
	return strings.Contains(s, sub)
}
