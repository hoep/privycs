package main

// Coverage tests for security_middleware.go.
//
// Strategy: BodySizeLimitMiddleware and WriteRateLimitMiddleware are pure
// http.Handler wrappers -- exercised directly via httptest, no DB/Gateway
// needed. SetCSRFWebAccessRepo / csrfIsWebAccessHost mutate package-level
// state, so we only exercise the nil-repo path to avoid spinning up a
// repository.WebAccessRepository (whose constructor starts a background
// cache-refresh goroutine).

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func p2secumiddOKHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

// ---------------------------------------------------------------------
// BodySizeLimitMiddleware
// ---------------------------------------------------------------------

func TestP2SecuMiddBodySizeLimit_OversizedContentLengthReturns413(t *testing.T) {
	t.Parallel()
	handler := BodySizeLimitMiddleware(p2secumiddOKHandler())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/whatever", nil)
	req.ContentLength = maxRequestBodySize + 1
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2SecuMiddBodySizeLimit_NormalRequestPassesThrough(t *testing.T) {
	t.Parallel()
	handler := BodySizeLimitMiddleware(p2secumiddOKHandler())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/whatever", nil)
	req.ContentLength = 100
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// WriteRateLimitMiddleware
// ---------------------------------------------------------------------

func TestP2SecuMiddWriteRateLimit_GETNotRateLimited(t *testing.T) {
	t.Parallel()
	handler := WriteRateLimitMiddleware(p2secumiddOKHandler())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/whatever", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.220")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2SecuMiddWriteRateLimit_BatchLookupExemptFromRateLimit(t *testing.T) {
	t.Parallel()
	handler := WriteRateLimitMiddleware(p2secumiddOKHandler())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/geo/batch-lookup", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.221")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2SecuMiddWriteRateLimit_ExceedingLimitReturns429(t *testing.T) {
	t.Parallel()
	handler := WriteRateLimitMiddleware(p2secumiddOKHandler())
	// Use a dedicated fake IP so this test's bucket doesn't collide with
	// any other test/package state sharing the global writeRateBuckets map.
	ip := "203.0.113.222"
	var lastCode int
	for i := 0; i < writeRateLimit+1; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/whatever", nil)
		req.Header.Set("X-Forwarded-For", ip)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		lastCode = w.Code
	}
	if lastCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after exceeding limit, got %d", lastCode)
	}
}

// ---------------------------------------------------------------------
// SetCSRFWebAccessRepo / csrfIsWebAccessHost
// ---------------------------------------------------------------------

func TestP2SecuMiddSetCSRFWebAccessRepo_NilRepoMeansNotWebAccessHost(t *testing.T) {
	// Not parallel: mutates package-level csrfWebAccessRepo state.
	SetCSRFWebAccessRepo(nil)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Host = "some-app.example.com"
	if csrfIsWebAccessHost(req) {
		t.Error("expected csrfIsWebAccessHost to be false with nil repo")
	}
}
