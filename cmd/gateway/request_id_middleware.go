package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

// ============================================================================
// REQUEST-ID MIDDLEWARE
// ============================================================================
//
// Assigns a short, unique ID to every incoming HTTP request and propagates
// it via context so downstream handlers and log statements can include it.
// Also echoed back on the response as X-Request-ID so a client can quote
// the ID when reporting an issue.
//
// Addresses docs/Production_ready.md finding P2-4 sub-track
// "Request-ID-Middleware" from the Iteration 5 Mini-Hardening set.
//
// Design choices:
//   - 16 hex characters (64 bits of entropy) — enough uniqueness for an
//     operational log grep, small enough to fit comfortably in a log line.
//     Not a UUID: we don't need the 128-bit collision resistance and the
//     compact form reads better in tail -f.
//   - Honour an incoming X-Request-ID header if a client/proxy has already
//     assigned one — allows distributed-trace style correlation across
//     CDN/WAF/load-balancer layers that stamp their own ID.
//   - Zero break-risk: purely additive. No response body changes, no route
//     behaviour changes, no auth changes. If the middleware is removed
//     nothing downstream breaks — handlers that read the ID via
//     GetRequestID() gracefully fall back to empty string.

// requestIDContextKey is the context key for the request ID. Private type
// to avoid collisions with any other context key in the package.
type requestIDContextKeyType struct{}

var requestIDContextKey = requestIDContextKeyType{}

// RequestIDHeader is the HTTP header name used to accept and echo request IDs.
const RequestIDHeader = "X-Request-ID"

// requestIDLength is the number of hex characters in a generated ID
// (so 8 raw bytes -> 16 hex chars, giving 64 bits of entropy).
const requestIDLength = 16

// newHTTPRequestID produces a fresh short request ID. Uses crypto/rand so
// IDs are unpredictable; an attacker cannot guess a future ID to spoof a
// log entry. Falls back to an empty string on entropy-source failure,
// which the middleware treats as "no ID" rather than crashing.
func newHTTPRequestID() string {
	buf := make([]byte, requestIDLength/2)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return hex.EncodeToString(buf)
}

// RequestIDMiddleware extracts an incoming X-Request-ID header or
// generates a new ID, stores it in the request context, and sets the
// same ID on the response so the caller can quote it. Runs early in
// the middleware chain so every downstream handler sees the ID.
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		// Only accept incoming IDs that look sensible. Reject anything
		// longer than 128 chars or containing non-printable bytes to
		// prevent log injection via crafted X-Request-ID headers.
		if id == "" || !isSafeRequestID(id) {
			id = newHTTPRequestID()
		}

		// Echo on the response before calling downstream so even an
		// early-error reply still carries the header.
		if id != "" {
			w.Header().Set(RequestIDHeader, id)
		}

		ctx := context.WithValue(r.Context(), requestIDContextKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID returns the request ID carried in the context, or an empty
// string if the middleware did not run (test paths, direct handler calls,
// WebSocket connections that bypass the HTTP chain). Handlers that want
// to include it in structured log output call this helper.
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(requestIDContextKey).(string); ok {
		return v
	}
	return ""
}

// isSafeRequestID bounds incoming request IDs to a size and alphabet
// that is safe to write verbatim into logs and response headers.
// Accepts alphanumerics, hyphens and underscores — the common
// distributed-tracing ID shapes. Rejects whitespace, CRLF, control
// bytes, and anything long enough to be a log-inflation attack.
func isSafeRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z':
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '-' || c == '_':
		default:
			return false
		}
	}
	return true
}
