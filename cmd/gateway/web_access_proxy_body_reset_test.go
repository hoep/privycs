package main

// REGRESSION: a backend that ends an EOF-delimited response with a RST instead of
// a clean FIN must not cost the client the whole response.
//
// Measured against the live ProCon.IP pool controller behind
// pool.vpn1.example.com: it answers every 404 with HTTP/1.0, Content-Type
// text/html, NO Content-Length, a 32-byte body ("File open fault/gui/login.html")
// and then resets the connection. io.ReadAll hands back those 32 bytes TOGETHER
// with "read: connection reset by peer".
//
// The old code dropped both, logged, and let the proxy carry on with a consumed
// body. httputil then failed the body copy and panicked with ErrAbortHandler,
// which net/http suppresses by design -- so the client got an empty reply (curl:
// HTTP 000, nginx: 502 "upstream prematurely closed connection") and gateway.log
// showed no error at all. 7 of 8 requests aborted this way.
//
// Two rules are pinned here:
//   1. bytes arrived -> keep them (what curl and every browser do)
//   2. nothing arrived -> fail loudly, so ErrorHandler renders a real 502

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// wabrResetReader yields payload once, then fails the way a RST does. This is the
// shape io.ReadAll turns into (data, err) -- the exact case the old code discarded.
type wabrResetReader struct {
	payload []byte
	done    bool
}

func (r *wabrResetReader) Read(p []byte) (int, error) {
	if !r.done {
		r.done = true
		n := copy(p, r.payload)
		return n, nil
	}
	return 0, errors.New("read tcp 10.100.111.254:51540->10.10.20.4:80: read: connection reset by peer")
}

func (r *wabrResetReader) Close() error { return nil }

func wabrResponse(body io.ReadCloser) *http.Response {
	return &http.Response{
		StatusCode: http.StatusNotFound,
		Header:     http.Header{"Content-Type": []string{"text/html"}},
		Body:       body,
	}
}

// THE regression: the reset must not swallow a body that already arrived.
func TestWabrKeepsBodyDeliveredBeforeReset(t *testing.T) {
	const payload = "File open fault/gui/login.html"
	resp := wabrResponse(&wabrResetReader{payload: []byte(payload)})

	if err := rewriteResponseBody(resp, "10.10.20.4", 80, "http", "https", "pool.vpn1.example.com"); err != nil {
		t.Fatalf("a reset AFTER the body arrived must not fail the response -- that is the "+
			"silent abort that cost the client every 404: %v", err)
	}

	got, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("rewritten body must be readable: %v", err)
	}
	if string(got) != payload {
		t.Errorf("body must survive the reset intact: want %q, got %q", payload, got)
	}
	// Without a correct Content-Length the client would hang or truncate.
	if want := strconv.Itoa(len(payload)); resp.Header.Get("Content-Length") != want {
		t.Errorf("Content-Length must describe the kept body: want %q, got %q",
			want, resp.Header.Get("Content-Length"))
	}
	if resp.ContentLength != int64(len(payload)) {
		t.Errorf("resp.ContentLength = %d, want %d", resp.ContentLength, len(payload))
	}
}

// The other half: a failure with NOTHING to show must stay an error, so the
// caller returns it and ErrorHandler renders a real 502 instead of aborting.
func TestWabrFailsLoudlyWhenNothingArrived(t *testing.T) {
	resp := wabrResponse(&wabrResetReader{payload: nil, done: true})

	err := rewriteResponseBody(resp, "10.10.20.4", 80, "http", "https", "pool.vpn1.example.com")
	if err == nil {
		t.Fatal("a read error with an empty body must be reported, not passed off as a valid " +
			"empty response -- the operator needs a 502, not a silent blank page")
	}
	if !strings.Contains(err.Error(), "connection reset by peer") {
		t.Errorf("the underlying cause must survive for the log: %v", err)
	}
}

// The ordinary path must keep working: absolute backend URLs get rewritten to the
// proxy host, both with and without the explicit port.
func TestWabrRewritesBackendURLsOnCleanBody(t *testing.T) {
	body := `<a href="http://10.10.20.4:80/gui/">x</a><img src="http://10.10.20.4/logo.png">`
	resp := wabrResponse(io.NopCloser(strings.NewReader(body)))

	if err := rewriteResponseBody(resp, "10.10.20.4", 80, "http", "https", "pool.vpn1.example.com"); err != nil {
		t.Fatalf("clean body must rewrite without error: %v", err)
	}

	got, _ := io.ReadAll(resp.Body)
	if strings.Contains(string(got), "10.10.20.4") {
		t.Errorf("backend host must not leak to the client: %s", got)
	}
	if n := strings.Count(string(got), "https://pool.vpn1.example.com"); n != 2 {
		t.Errorf("both absolute URLs must be rewritten, got %d: %s", n, got)
	}
}
