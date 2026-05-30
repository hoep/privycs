package main

// Coverage tests for GzipMiddleware (Phase F-201).
//
// Pin both branches: gzip-accepting client gets compressed output;
// non-accepting client gets pass-through.

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// CONTRACT PIN: a client that DOES NOT send "Accept-Encoding: gzip"
// gets the response un-modified. Without this guard, every CLI
// (curl by default) would receive opaque gzipped bytes.
func TestGzipMiddleware_NoAcceptEncodingPassesThrough(t *testing.T) {
	t.Parallel()
	handler := GzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello world"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	// No Accept-Encoding header.
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Header().Get("Content-Encoding") != "" {
		t.Errorf("Content-Encoding must be empty for non-gzip client, got %q",
			w.Header().Get("Content-Encoding"))
	}
	if w.Body.String() != "hello world" {
		t.Errorf("body should pass through, got %q", w.Body.String())
	}
}

// CONTRACT PIN: when the client accepts gzip, the response is
// gzip-compressed, "Content-Encoding: gzip" is set, and
// Content-Length is removed (because the compressed length differs
// from the source length).
func TestGzipMiddleware_AcceptsGzipCompresses(t *testing.T) {
	t.Parallel()
	payload := bytes.Repeat([]byte("hello world "), 100) // compressible
	handler := GzipMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Note: middleware deletes Content-Length BEFORE invoking the
		// inner handler. Some inner handlers re-set it; that's a
		// downstream concern. We pin the middleware's behaviour, not
		// the inner handler's.
		_, _ = w.Write(payload)
	}))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("Content-Encoding: got %q want gzip", w.Header().Get("Content-Encoding"))
	}
	if w.Header().Get("Content-Length") != "" {
		t.Errorf("Content-Length must be removed, got %q", w.Header().Get("Content-Length"))
	}
	// Decompress and verify.
	gz, err := gzip.NewReader(w.Body)
	if err != nil {
		t.Fatalf("body must be valid gzip: %v", err)
	}
	defer gz.Close()
	decompressed, err := io.ReadAll(gz)
	if err != nil {
		t.Fatalf("gzip read: %v", err)
	}
	if !bytes.Equal(decompressed, payload) {
		t.Errorf("decompressed body mismatch (got %d bytes want %d)",
			len(decompressed), len(payload))
	}
}

// CONTRACT PIN: gzipResponseWriter.Write delegates to the wrapped
// gzip writer, NOT the underlying ResponseWriter directly. Without
// this, the response would bypass compression entirely.
func TestGzipResponseWriter_DelegatesToWriter(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	wrapped := gzipResponseWriter{
		Writer:         &buf,
		ResponseWriter: httptest.NewRecorder(),
	}
	n, err := wrapped.Write([]byte("hi"))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if n != 2 {
		t.Errorf("byte count: got %d want 2", n)
	}
	if buf.String() != "hi" {
		t.Errorf("inner writer got %q want \"hi\"", buf.String())
	}
}
