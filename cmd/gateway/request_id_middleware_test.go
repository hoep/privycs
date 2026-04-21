package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRequestIDMiddleware_GeneratesWhenMissing verifies the common case:
// a client that does not send X-Request-ID receives a freshly generated
// ID on the response and the handler sees it in the context.
func TestRequestIDMiddleware_GeneratesWhenMissing(t *testing.T) {
	var captured string
	handler := RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = GetRequestID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if captured == "" {
		t.Fatal("handler saw empty request ID; middleware failed to generate one")
	}
	if len(captured) != requestIDLength {
		t.Errorf("generated ID has length %d, expected %d", len(captured), requestIDLength)
	}

	echoed := rr.Header().Get(RequestIDHeader)
	if echoed != captured {
		t.Errorf("response header = %q, handler saw %q — they should match", echoed, captured)
	}

	// The generated ID should be valid hex (so the regenerator path works
	// even if the safety check gets stricter later).
	if !isSafeRequestID(captured) {
		t.Errorf("generated ID %q is not safe by our own check", captured)
	}
}

// TestRequestIDMiddleware_HonoursIncomingHeader verifies that a caller
// that already stamped an ID (CDN, WAF, load-balancer) gets that same
// ID propagated rather than overwritten.
func TestRequestIDMiddleware_HonoursIncomingHeader(t *testing.T) {
	const incoming = "edge-proxy-abcdef123456"

	var captured string
	handler := RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = GetRequestID(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set(RequestIDHeader, incoming)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if captured != incoming {
		t.Errorf("handler saw %q, expected incoming %q", captured, incoming)
	}
	if rr.Header().Get(RequestIDHeader) != incoming {
		t.Errorf("response header = %q, expected incoming %q", rr.Header().Get(RequestIDHeader), incoming)
	}
}

// TestRequestIDMiddleware_RejectsUnsafeIncoming verifies that a malicious
// or malformed incoming X-Request-ID header is replaced by a freshly
// generated safe ID instead of being echoed back verbatim. This prevents
// log injection via crafted headers.
func TestRequestIDMiddleware_RejectsUnsafeIncoming(t *testing.T) {
	unsafe := []string{
		"",                       // empty — fall to generate
		"id with space",          // whitespace
		"id\nnewline",            // log-injection attempt
		"id\rcarriage",           // log-injection attempt
		"id;drop-table",          // not in alphabet
		"id<script>",             // XSS shape
		strings.Repeat("a", 129), // too long
		"id/slash",               // not in alphabet
	}

	for _, incoming := range unsafe {
		var captured string
		handler := RequestIDMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			captured = GetRequestID(r.Context())
			w.WriteHeader(http.StatusNoContent)
		}))

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set(RequestIDHeader, incoming)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if captured == incoming {
			t.Errorf("unsafe incoming %q was echoed verbatim; expected regeneration", incoming)
		}
		if captured == "" {
			t.Errorf("unsafe incoming %q caused empty context ID; expected regeneration", incoming)
		}
		if !isSafeRequestID(captured) {
			t.Errorf("regeneration after unsafe %q produced an unsafe ID: %q", incoming, captured)
		}
	}
}

// TestGetRequestID_FallsBackCleanly covers the code paths where the
// helper is called without the middleware having run: test fixtures,
// direct handler invocation, and nil contexts. Must never panic.
func TestGetRequestID_FallsBackCleanly(t *testing.T) {
	if got := GetRequestID(context.Background()); got != "" {
		t.Errorf("empty context: got %q, want empty string", got)
	}
	// A context with a different key must not match.
	ctx := context.WithValue(context.Background(), struct{ Name string }{"other"}, "some-value")
	if got := GetRequestID(ctx); got != "" {
		t.Errorf("unrelated context key: got %q, want empty string", got)
	}
	// nil context — must not panic.
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("GetRequestID(nil) panicked: %v", r)
		}
	}()
	_ = GetRequestID(nil) //nolint:staticcheck // intentional nil test
}

// TestIsSafeRequestID_AlphabetBoundary pins the accept/reject decisions
// for representative characters. If any of these flip, callers that
// relied on the old behaviour may misclassify legitimate IDs.
func TestIsSafeRequestID_AlphabetBoundary(t *testing.T) {
	accept := []string{
		"abc",
		"ABC",
		"0123456789",
		"mixed-CASE_123",
		"a",
		strings.Repeat("x", 128), // exactly the upper bound
	}
	reject := []string{
		"",
		strings.Repeat("x", 129),
		"has space",
		"has\ttab",
		"has\nnewline",
		"has.dot",
		"has/slash",
		"has:colon",
		"has;semicolon",
	}
	for _, s := range accept {
		if !isSafeRequestID(s) {
			t.Errorf("isSafeRequestID(%q) = false, want true", s)
		}
	}
	for _, s := range reject {
		if isSafeRequestID(s) {
			t.Errorf("isSafeRequestID(%q) = true, want false", s)
		}
	}
}
