package main

// Tests for handleDNSQuery -- the only non-main function in this binary.
//
// We exercise:
//   - Method gating: POST/GET accepted, others 405.
//   - POST + Content-Type validation.
//   - GET + ?dns=<base64url> parameter validation (missing, malformed).
//   - DNS message size check (< 12 bytes rejected).
//   - Successful end-to-end against a fake UDP DNS server.

import (
	"bytes"
	"encoding/base64"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// startFakeUDPDNS spins up a local UDP listener that echoes any incoming
// packet back to the sender (with a 2-byte mutation so requestor sees a
// response). Returns the addr the listener is bound to and a cancel func.
func startFakeUDPDNS(t *testing.T) (string, func()) {
	t.Helper()
	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 2048)
		for {
			_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
			n, src, err := conn.ReadFromUDP(buf)
			select {
			case <-done:
				return
			default:
			}
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					continue
				}
				return
			}
			// Echo back unchanged.
			_, _ = conn.WriteToUDP(buf[:n], src)
		}
	}()
	cancel := func() {
		close(done)
		_ = conn.Close()
		wg.Wait()
	}
	return conn.LocalAddr().String(), cancel
}

// validDNSQuery returns a 12+ byte DNS-shaped blob (transaction ID + flags +
// section counts). Real DNS parsing would require more, but the proxy only
// checks length.
func validDNSQuery() []byte {
	return []byte{
		0x12, 0x34, // ID
		0x01, 0x00, // standard query
		0x00, 0x01, // 1 question
		0x00, 0x00, // 0 answers
		0x00, 0x00, // 0 authority
		0x00, 0x00, // 0 additional
		// Question would normally follow; the proxy doesn't parse beyond byte 12.
	}
}

func TestHandleDNSQuery_MethodNotAllowed(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodDelete, "/dns-query", nil)
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, "127.0.0.1:53")
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE -> %d, want 405", w.Code)
	}
}

func TestHandleDNSQuery_POSTWrongContentType(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodPost, "/dns-query", bytes.NewBuffer(validDNSQuery()))
	r.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, "127.0.0.1:53")
	if w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("got %d, want 415", w.Code)
	}
}

func TestHandleDNSQuery_GETMissingDNSParam(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/dns-query", nil)
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, "127.0.0.1:53")
	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", w.Code)
	}
	if !strings.Contains(w.Body.String(), "missing dns parameter") {
		t.Errorf("body = %q", w.Body.String())
	}
}

func TestHandleDNSQuery_GETInvalidBase64(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodGet, "/dns-query?dns=!!!not-base64", nil)
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, "127.0.0.1:53")
	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid base64") {
		t.Errorf("body = %q", w.Body.String())
	}
}

func TestHandleDNSQuery_TooShort(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodPost, "/dns-query", bytes.NewBuffer([]byte{0x12, 0x34}))
	r.Header.Set("Content-Type", dnsMessageContentType)
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, "127.0.0.1:53")
	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", w.Code)
	}
	if !strings.Contains(w.Body.String(), "too short") {
		t.Errorf("body = %q", w.Body.String())
	}
}

func TestHandleDNSQuery_UpstreamUnavailable(t *testing.T) {
	t.Parallel()
	// 127.0.0.1:1 is reliably refused for UDP test purposes.
	r := httptest.NewRequest(http.MethodPost, "/dns-query", bytes.NewBuffer(validDNSQuery()))
	r.Header.Set("Content-Type", dnsMessageContentType)
	w := httptest.NewRecorder()
	// Use a real address that will time out on read. We can't easily simulate
	// connection refused for UDP because UDP is connectionless; instead we
	// point at a different port and rely on the read deadline.
	handleDNSQuery(w, r, "127.0.0.1:1")
	if w.Code != http.StatusBadGateway {
		t.Errorf("got %d, want 502", w.Code)
	}
}

func TestHandleDNSQuery_POSTHappyPath(t *testing.T) {
	t.Parallel()
	addr, cancel := startFakeUDPDNS(t)
	defer cancel()

	r := httptest.NewRequest(http.MethodPost, "/dns-query", bytes.NewBuffer(validDNSQuery()))
	r.Header.Set("Content-Type", dnsMessageContentType)
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, addr)
	if w.Code != http.StatusOK {
		t.Errorf("got %d, want 200; body=%q", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != dnsMessageContentType {
		t.Errorf("content-type = %q", ct)
	}
	if !bytes.Equal(w.Body.Bytes(), validDNSQuery()) {
		t.Errorf("echo mismatch: %v vs %v", w.Body.Bytes(), validDNSQuery())
	}
}

func TestHandleDNSQuery_GETHappyPath(t *testing.T) {
	t.Parallel()
	addr, cancel := startFakeUDPDNS(t)
	defer cancel()

	param := base64.RawURLEncoding.EncodeToString(validDNSQuery())
	r := httptest.NewRequest(http.MethodGet, "/dns-query?dns="+param, nil)
	w := httptest.NewRecorder()
	handleDNSQuery(w, r, addr)
	if w.Code != http.StatusOK {
		t.Errorf("got %d, want 200; body=%q", w.Code, w.Body.String())
	}
}
