package main

// Tests for trustedClientIP -- the address a rate limit is charged against.
//
// Two defects it replaces, both measured on the live gateway:
//
//  1. r.RemoteAddr was used raw. It is "host:port", and the source port differs
//     per TCP connection, so every request got its own bucket. 40 of 40
//     requests passed a 30/minute limit.
//  2. X-Forwarded-For was believed from anyone. The header is written by the
//     caller, so varying it per request produced a fresh bucket each time.
//     Also 40 of 40.
//
// Only a trusted peer may now speak for someone else.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"sync"
	"testing"
)

// withTrustedProxies re-parses the trusted set for one test.
func withTrustedProxies(t *testing.T, spec string) {
	t.Helper()
	old, had := os.LookupEnv("PRIVYCS_TRUSTED_PROXIES")
	if spec == "" {
		_ = os.Unsetenv("PRIVYCS_TRUSTED_PROXIES")
	} else {
		t.Setenv("PRIVYCS_TRUSTED_PROXIES", spec)
	}
	trustedProxyNets = nil
	trustedProxyOnce = sync.Once{}
	t.Cleanup(func() {
		if had {
			_ = os.Setenv("PRIVYCS_TRUSTED_PROXIES", old)
		} else {
			_ = os.Unsetenv("PRIVYCS_TRUSTED_PROXIES")
		}
		trustedProxyNets = nil
		trustedProxyOnce = sync.Once{}
	})
}

func reqFrom(remoteAddr string, headers map[string]string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r.RemoteAddr = remoteAddr
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	return r
}

// The source port must never be part of the key. This is what silently
// disabled the limit for everything reaching the port directly.
func TestTrustedClientIP_StripsSourcePort(t *testing.T) {
	withTrustedProxies(t, "203.0.113.0/24") // peer is NOT trusted

	a := trustedClientIP(reqFrom("198.51.100.7:58038", nil))
	b := trustedClientIP(reqFrom("198.51.100.7:41999", nil))

	if a != "198.51.100.7" {
		t.Errorf("got %q, want the bare address without the port", a)
	}
	if a != b {
		t.Errorf("two connections from one host produced different keys (%q, %q) -- each would get its own rate-limit bucket", a, b)
	}
}

// IPv6 arrives bracketed; the port must come off there too.
func TestTrustedClientIP_StripsPortForIPv6(t *testing.T) {
	withTrustedProxies(t, "203.0.113.0/24")

	got := trustedClientIP(reqFrom("[2001:db8::5]:58038", nil))
	if got != "2001:db8::5" {
		t.Errorf("got %q, want 2001:db8::5", got)
	}
}

// THE bypass: an untrusted caller may not choose its own key.
func TestTrustedClientIP_UntrustedPeer_XFFIgnored(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	first := trustedClientIP(reqFrom("198.51.100.7:1000", map[string]string{"X-Forwarded-For": "203.0.113.1"}))
	second := trustedClientIP(reqFrom("198.51.100.7:1001", map[string]string{"X-Forwarded-For": "203.0.113.2"}))

	if first != "198.51.100.7" || second != "198.51.100.7" {
		t.Errorf("a spoofed X-Forwarded-For was honoured (%q, %q) -- the caller picks its own rate-limit bucket", first, second)
	}
}

// X-Real-IP is equally caller-supplied and must be ignored from an untrusted peer.
func TestTrustedClientIP_UntrustedPeer_XRealIPIgnored(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	got := trustedClientIP(reqFrom("198.51.100.7:1000", map[string]string{"X-Real-IP": "203.0.113.1"}))
	if got != "198.51.100.7" {
		t.Errorf("got %q, want the peer address", got)
	}
}

// The real deployment: nginx on loopback forwards the client address, and that
// must still be honoured -- otherwise every external user shares one bucket.
func TestTrustedClientIP_TrustedProxy_HonoursForwardedClient(t *testing.T) {
	withTrustedProxies(t, "") // default: 127.0.0.1, ::1

	got := trustedClientIP(reqFrom("127.0.0.1:44321", map[string]string{"X-Forwarded-For": "203.0.113.9"}))
	if got != "203.0.113.9" {
		t.Errorf("got %q, want the forwarded client 203.0.113.9 -- otherwise all users behind nginx share one bucket", got)
	}
}

// A forwarded chain names the originating client first.
func TestTrustedClientIP_TrustedProxy_TakesFirstHop(t *testing.T) {
	withTrustedProxies(t, "")

	got := trustedClientIP(reqFrom("127.0.0.1:44321", map[string]string{
		"X-Forwarded-For": "203.0.113.9, 10.0.0.5, 172.16.0.2",
	}))
	if got != "203.0.113.9" {
		t.Errorf("got %q, want the first hop", got)
	}
}

// A trusted peer that forwards nothing is charged for itself.
func TestTrustedClientIP_TrustedProxy_NoHeaders_UsesPeer(t *testing.T) {
	withTrustedProxies(t, "")

	got := trustedClientIP(reqFrom("127.0.0.1:44321", nil))
	if got != "127.0.0.1" {
		t.Errorf("got %q, want 127.0.0.1", got)
	}
}

// The default set must cover loopback in both families -- that is where nginx
// sits, and the gateway listens nowhere else.
func TestTrustedProxies_DefaultCoversLoopback(t *testing.T) {
	withTrustedProxies(t, "")

	for _, addr := range []string{"127.0.0.1", "::1"} {
		if !isTrustedProxy(addr) {
			t.Errorf("%s is not trusted by default -- nginx forwards from there", addr)
		}
	}
	for _, addr := range []string{"203.0.113.9", "10.0.0.5", "not-an-ip", ""} {
		if isTrustedProxy(addr) {
			t.Errorf("%s must not be trusted by default", addr)
		}
	}
}

// The set is configurable, so a second proxy or a container network can be
// added without a code change.
func TestTrustedProxies_ConfigurableByEnv(t *testing.T) {
	withTrustedProxies(t, "10.0.0.0/8, 192.168.1.5")

	if !isTrustedProxy("10.1.2.3") {
		t.Error("a configured CIDR is not honoured")
	}
	if !isTrustedProxy("192.168.1.5") {
		t.Error("a configured bare address is not honoured")
	}
	if isTrustedProxy("192.168.1.6") {
		t.Error("a bare address must mean exactly one host")
	}
	if isTrustedProxy("127.0.0.1") {
		t.Error("an explicit list replaces the default rather than extending it")
	}
}

// A malformed RemoteAddr must not blank the key: everything would collapse
// into one bucket and lock the endpoint for all callers.
func TestPeerIP_MalformedRemoteAddr_KeepsValue(t *testing.T) {
	if got := peerIP(reqFrom("not-host-port", nil)); got != "not-host-port" {
		t.Errorf("got %q, want the raw value kept", got)
	}
	if got := peerIP(reqFrom("", nil)); got != "" {
		t.Errorf("got %q for an empty RemoteAddr", got)
	}
}

// End-to-end through the middleware: the two bypasses must actually be closed,
// not just the helper be correct in isolation.
func TestAuthRateLimit_ClosesBothBypasses(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	call := func(remoteAddr string, hdr map[string]string) int {
		am := &AuthMiddleware{}
		w := httptest.NewRecorder()
		am.AuthRateLimitMiddleware(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})(w, reqFrom(remoteAddr, hdr))
		return w.Code
	}

	t.Run("rotating source port does not mint new buckets", func(t *testing.T) {
		rateLimitBuckets = sync.Map{}
		blocked := 0
		for i := 0; i < 40; i++ {
			// A fresh port per request, as every new TCP connection produces.
			if call("198.51.100.20:"+strconv.Itoa(40000+i), nil) == http.StatusTooManyRequests {
				blocked++
			}
		}
		if blocked == 0 {
			t.Error("40 requests from one host all passed a 30/min limit -- the source port is still part of the key")
		}
	})

	t.Run("rotating X-Forwarded-For does not mint new buckets", func(t *testing.T) {
		rateLimitBuckets = sync.Map{}
		blocked := 0
		for i := 0; i < 40; i++ {
			// An untrusted peer claiming a different origin each time.
			if call("198.51.100.21:5000", map[string]string{
				"X-Forwarded-For": "203.0.113." + strconv.Itoa(i%250+1),
			}) == http.StatusTooManyRequests {
				blocked++
			}
		}
		if blocked == 0 {
			t.Error("40 requests all passed by varying X-Forwarded-For -- the caller still picks its own bucket")
		}
	})

	t.Run("distinct clients behind the trusted proxy keep separate buckets", func(t *testing.T) {
		rateLimitBuckets = sync.Map{}
		// Two real users behind nginx must not consume each other's budget.
		for i := 0; i < 25; i++ {
			if code := call("127.0.0.1:44321", map[string]string{"X-Forwarded-For": "203.0.113.31"}); code != http.StatusOK {
				t.Fatalf("client A blocked after %d requests (code %d)", i, code)
			}
		}
		if code := call("127.0.0.1:44321", map[string]string{"X-Forwarded-For": "203.0.113.32"}); code != http.StatusOK {
			t.Errorf("client B was charged for client A's traffic (code %d)", code)
		}
	})
}

// ClientIPInfo must keep the two views apart and say when the claimed one is
// worthless. An audit trail that silently records an unverifiable address as
// fact is worse than one that admits it could not check.
func TestClientIPInfo_UntrustedPeerWithHeader_IsFlagged(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	info := clientIPInfo(reqFrom("198.51.100.7:1234", map[string]string{"X-Forwarded-For": "203.0.113.9"}))

	if info.Peer != "198.51.100.7" {
		t.Errorf("peer = %q, want the address the packets came from", info.Peer)
	}
	if info.Claimed != "203.0.113.9" {
		t.Errorf("claimed = %q, want the asserted origin preserved", info.Claimed)
	}
	if info.Trusted != "198.51.100.7" {
		t.Errorf("trusted = %q, want the peer -- the claim is not believable here", info.Trusted)
	}
	if !info.Unverified {
		t.Error("Unverified is false although an untrusted peer claimed another origin")
	}
}

// Behind a trusted proxy the claim IS the answer, and nothing is flagged --
// otherwise every real login would be marked suspicious.
func TestClientIPInfo_TrustedProxy_NotFlagged(t *testing.T) {
	withTrustedProxies(t, "")

	info := clientIPInfo(reqFrom("127.0.0.1:44321", map[string]string{"X-Forwarded-For": "203.0.113.9"}))

	if info.Trusted != "203.0.113.9" {
		t.Errorf("trusted = %q, want the forwarded client", info.Trusted)
	}
	if info.Peer != "127.0.0.1" {
		t.Errorf("peer = %q, want the proxy", info.Peer)
	}
	if info.Unverified {
		t.Error("a legitimate forwarded request was flagged as unverified -- every login would look suspicious")
	}
}

// No headers at all: nothing was claimed, so nothing is in doubt.
func TestClientIPInfo_NoHeaders_NotFlagged(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	info := clientIPInfo(reqFrom("198.51.100.7:1234", nil))
	if info.Claimed != "" {
		t.Errorf("claimed = %q, want empty", info.Claimed)
	}
	if info.Unverified {
		t.Error("flagged although nothing was claimed")
	}
	if info.Trusted != info.Peer {
		t.Errorf("trusted %q should equal peer %q", info.Trusted, info.Peer)
	}
}

// A peer that merely restates its own address claims nothing.
func TestClientIPInfo_HeaderEqualsPeer_NotFlagged(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	info := clientIPInfo(reqFrom("198.51.100.7:1234", map[string]string{"X-Forwarded-For": "198.51.100.7"}))
	if info.Unverified {
		t.Error("flagged although the header repeats the peer address")
	}
}

// The middleware must put the information on every request context, so audit
// logging does not depend on each handler remembering to pass it along.
func TestClientIPContextMiddleware_PopulatesContext(t *testing.T) {
	withTrustedProxies(t, "127.0.0.1/32")

	var got ClientIPInfo
	var ok bool
	h := ClientIPContextMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = clientIPFromContext(r.Context())
	}))
	h.ServeHTTP(httptest.NewRecorder(), reqFrom("198.51.100.7:1234", map[string]string{"X-Forwarded-For": "203.0.113.9"}))

	if !ok {
		t.Fatal("no ClientIPInfo in the request context")
	}
	if got.Peer != "198.51.100.7" || got.Claimed != "203.0.113.9" || !got.Unverified {
		t.Errorf("context carries %+v, want peer/claimed/flagged", got)
	}
}

// Background work carries no request. The reader must say so instead of
// returning a zero value that reads like a real address.
func TestClientIPFromContext_NoRequest_ReportsAbsence(t *testing.T) {
	if _, ok := clientIPFromContext(context.Background()); ok {
		t.Error("reported IP information for a context that never saw a request")
	}
	//nolint:staticcheck // a nil context is exactly what this guards against
	if _, ok := clientIPFromContext(nil); ok {
		t.Error("reported IP information for a nil context")
	}
}
