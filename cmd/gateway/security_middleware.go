package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// GLOBAL SECURITY MIDDLEWARE
// ============================================================================
// Provides defense-in-depth layers for all API endpoints:
// - Request body size limiting (prevents DoS via large payloads)
// - Write rate limiting (prevents resource exhaustion via state-changing requests)
// - CSRF token validation (prevents cross-site request forgery)

// maxRequestBodySize is the maximum allowed request body size (10 MB).
// Applies to all POST/PUT/PATCH requests. Individual endpoints can override.
const maxRequestBodySize = 10 * 1024 * 1024

// BodySizeLimitMiddleware limits request body size to prevent DoS via large payloads.
// Returns 413 Payload Too Large if the body exceeds maxRequestBodySize.
func BodySizeLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A database dump is larger; its handler sets a limit of its own after
		// it has checked that the caller is an administrator.
		if r.URL.Path == restoreUploadPath {
			next.ServeHTTP(w, r)
			return
		}
		if r.Body != nil && r.ContentLength > maxRequestBodySize {
			respondWithError(w, http.StatusRequestEntityTooLarge, "Request body too large", nil)
			return
		}
		// Wrap body with MaxBytesReader for streaming protection
		// (ContentLength can be spoofed or absent)
		if r.Body != nil && (r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH") {
			r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)
		}
		next.ServeHTTP(w, r)
	})
}

// ============================================================================
// WRITE RATE LIMITER - Per-IP rate limiting for state-changing operations
// ============================================================================

var writeRateBuckets sync.Map // map[string]*writeRateBucket

type writeRateBucket struct {
	count   int
	resetAt time.Time
}

const writeRateLimit = 60           // max write requests per window
const writeRateWindow = time.Minute // 1-minute window

// WriteRateLimitMiddleware limits state-changing requests (POST/PUT/DELETE) to
// 60 per minute per IP. GET/OPTIONS/HEAD are not rate-limited by this middleware.
func WriteRateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only rate-limit state-changing methods
		if r.Method == "GET" || r.Method == "OPTIONS" || r.Method == "HEAD" {
			next.ServeHTTP(w, r)
			return
		}

		// "*/batch-lookup" endpoints (geolocation, threat-intel) are POST
		// only to carry a batch request body — they perform read-only
		// lookups and must not consume the write-rate budget.
		if strings.HasSuffix(r.URL.Path, "/batch-lookup") {
			next.ServeHTTP(w, r)
			return
		}

		// trustedClientIP, not extractClientIP: this is a rate-limit decision,
		// and extractClientIP believes X-Forwarded-For from anyone. Measured on
		// the running gateway: 70 POSTs passed a 60/minute limit simply by
		// varying the header, while 70 with a fixed one were cut off at 60.
		ip := trustedClientIP(r)
		now := time.Now()

		val, _ := writeRateBuckets.LoadOrStore(ip, &writeRateBucket{count: 0, resetAt: now.Add(writeRateWindow)})
		bucket := val.(*writeRateBucket)

		if now.After(bucket.resetAt) {
			bucket.count = 0
			bucket.resetAt = now.Add(writeRateWindow)
		}

		bucket.count++
		if bucket.count > writeRateLimit {
			retryAfter := int(bucket.resetAt.Sub(now).Seconds())
			w.Header().Set("Retry-After", strings.TrimSpace(strings.Repeat(" ", 0)+string(rune('0'+retryAfter/10))+string(rune('0'+retryAfter%10))))
			w.Header().Set("Retry-After", formatInt(retryAfter))
			logger.Info("SECURITY: Write rate limit exceeded for IP %s (%d/%d)", ip, bucket.count, writeRateLimit)
			respondWithError(w, http.StatusTooManyRequests, "Write rate limit exceeded", nil)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func formatInt(n int) string {
	if n < 0 {
		n = 0
	}
	s := ""
	if n == 0 {
		return "0"
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// ============================================================================
// CSRF TOKEN PROTECTION
// ============================================================================
// Double-submit cookie pattern: gateway sets a CSRF token cookie, frontend
// reads it and sends it back in the X-CSRF-Token header. Server validates
// that cookie == header. This works because an attacker site cannot read
// the cookie value (SameSite + HttpOnly=false for JS readability).

// csrfWebAccessRepo is set during gateway bootstrap (registerServiceRoutes).
// The CSRF middleware uses it to detect requests targeting web-access
// reverse-proxy subdomains so they can be exempted - their backends are
// third-party apps with their own CSRF protection, our double-submit
// scheme does not apply.
var csrfWebAccessRepo *repository.WebAccessRepository

// SetCSRFWebAccessRepo lets bootstrap code wire the repository into the
// package-level middleware without making CSRFMiddleware itself a method.
func SetCSRFWebAccessRepo(r *repository.WebAccessRepository) {
	csrfWebAccessRepo = r
}

// csrfIsWebAccessHost returns true if the Host header maps to a known
// web-access resource. Host with port is normalised by trimming after
// the last colon (browsers sometimes include :443 on HTTPS redirects).
func csrfIsWebAccessHost(r *http.Request) bool {
	if csrfWebAccessRepo == nil {
		return false
	}
	host := r.Host
	if idx := strings.LastIndex(host, ":"); idx != -1 {
		host = host[:idx]
	}
	return csrfWebAccessRepo.GetResourceByHost(host) != nil
}

// csrfExemptPrefixes lists URL path prefixes exempt from CSRF validation.
// These are either public endpoints (login, enrollment) or non-browser endpoints.
var csrfExemptPrefixes = []string{
	"/api/v1/auth/",           // Login, register, OAuth — no CSRF cookie yet
	"/api/v1/enrollment",      // Agent enrollment — not browser-based
	"/api/v1/connect/",        // Connect client enrollment — not browser-based
	"/api/v1/tv/device/start", // TV device-code enrollment start — native TV client, no browser
	"/api/v1/tv/device/poll",  // TV device-code enrollment poll — native TV client, no browser
	"/ws",                     // WebSocket connections
	"/health",                 // Health check
	"/downloads/",             // Binary downloads
	"/install.sh",             // Install script
}

// CSRFMiddleware validates CSRF tokens on state-changing requests.
// Exempt: requests with Authorization: Bearer (API clients/agents use tokens, not cookies).
// Exempt: WebSocket upgrade requests.
// Exempt: GET, OPTIONS, HEAD methods.
// Exempt: Auth/enrollment endpoints (no CSRF cookie on first visit).
func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always set CSRF cookie on responses so frontend can read it
		setCSRFCookie(w, r)

		// Only validate on state-changing methods
		if r.Method == "GET" || r.Method == "OPTIONS" || r.Method == "HEAD" {
			next.ServeHTTP(w, r)
			return
		}

		// Exempt Bearer token requests (API clients, agents — not browser-based)
		authHeader := r.Header.Get("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			next.ServeHTTP(w, r)
			return
		}

		// Exempt WebSocket upgrades
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			next.ServeHTTP(w, r)
			return
		}

		// Exempt specific paths (auth, enrollment, non-browser endpoints)
		path := r.URL.Path
		for _, prefix := range csrfExemptPrefixes {
			if strings.HasPrefix(path, prefix) {
				next.ServeHTTP(w, r)
				return
			}
		}

		// Exempt web-access reverse-proxy traffic. Requests whose Host
		// header matches a configured web_access_resources subdomain do
		// not target our own API surface; they are forwarded to a
		// third-party app (n8n, Grafana, Symcon ...) that ships its own
		// CSRF protection. Applying our double-submit scheme here breaks
		// every non-GET method in the proxied app because the external
		// frontend has no way to know about our csrf-token cookie.
		// Host is checked against the in-memory repository.WebAccessRepository
		// cache; a nil cache (gateway bootstrapping) falls through to
		// the normal CSRF path so mis-route traffic still gets protected.
		if csrfIsWebAccessHost(r) {
			next.ServeHTTP(w, r)
			return
		}

		// Validate: cookie token must match header token
		cookie, err := r.Cookie("csrf-token")
		if err != nil || cookie.Value == "" {
			respondWithError(w, http.StatusForbidden, "CSRF token missing", nil)
			return
		}

		headerToken := r.Header.Get("X-CSRF-Token")
		if headerToken == "" || headerToken != cookie.Value {
			respondWithError(w, http.StatusForbidden, "CSRF token mismatch", nil)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// setCSRFCookie sets a CSRF token cookie if not already present.
func setCSRFCookie(w http.ResponseWriter, r *http.Request) {
	// Check if cookie already exists
	if _, err := r.Cookie("csrf-token"); err == nil {
		return // Cookie already set
	}

	// Generate a new CSRF token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return // Silently fail — next request will retry
	}
	token := hex.EncodeToString(tokenBytes)

	http.SetCookie(w, &http.Cookie{
		Name:     "csrf-token",
		Value:    token,
		Path:     "/",
		MaxAge:   86400, // 24 hours
		HttpOnly: false, // Frontend JS must be able to read it
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

// extractClientIP extracts the real client IP from request headers.
func extractClientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		return strings.TrimSpace(strings.Split(fwd, ",")[0])
	}
	if real := r.Header.Get("X-Real-IP"); real != "" {
		return strings.TrimSpace(real)
	}
	// Fall back to RemoteAddr (strip port)
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx]
	}
	return addr
}
