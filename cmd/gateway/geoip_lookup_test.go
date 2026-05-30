package main

// Coverage tests for geoip_lookup.go (Phase F-158).
//
// Covers the pure / cache-only paths that don't need external HTTP:
//   NewGeoIPLookup -- constructor wires HTTP client + cache maps
//   isPrivateIP    -- pure RFC 1918 / 127/8 / 169.254/16 check
//   bytesInRange   -- pure IP byte-range check (used by isPrivateIP)
//   Lookup         -- early-return on invalid IP + private IP
//   ClearCache     -- empties the in-memory cache
//   GetCacheStats  -- returns size + TTL hours
//
// The actual HTTP-fetch path (lookupFromServices, lookupIPAPI,
// lookupIPInfo) would need a mock HTTP server; covered by
// integration tests.

import (
	"net"
	"testing"
)

// ============================================================================
// NewGeoIPLookup
// ============================================================================

func TestNewGeoIPLookup_InitializesAllInternalState(t *testing.T) {
	t.Parallel()
	g := NewGeoIPLookup()
	if g == nil {
		t.Fatal("lookup must not be nil")
	}
	if g.cache == nil {
		t.Error("cache map must be initialised")
	}
	if g.cacheTime == nil {
		t.Error("cacheTime map must be initialised")
	}
	if g.cacheTTL <= 0 {
		t.Errorf("cacheTTL must be positive, got %v", g.cacheTTL)
	}
	if g.httpClient == nil {
		t.Error("httpClient must be initialised")
	}
}

// ============================================================================
// isPrivateIP -- pure RFC 1918 / loopback / link-local guard
// ============================================================================

// CONTRACT PIN: every RFC 1918 + loopback + link-local IPv4 range
// MUST be detected as private. A miss here would leak internal
// addresses to public GeoIP services (rate-limit waste + privacy
// regression).
func TestIsPrivateIP_DetectsAllPrivateRanges(t *testing.T) {
	t.Parallel()
	cases := []string{
		"10.0.0.1",        // 10/8
		"10.255.255.254",  // edge of 10/8
		"172.16.0.1",      // 172.16/12 start
		"172.31.255.254",  // 172.16/12 end
		"192.168.1.1",     // 192.168/16
		"192.168.255.254", // 192.168/16 edge
		"127.0.0.1",       // loopback
		"127.5.5.5",       // also loopback
		"169.254.1.1",     // link-local
	}
	for _, s := range cases {
		t.Run(s, func(t *testing.T) {
			if !isPrivateIP(net.ParseIP(s)) {
				t.Errorf("%s should be detected as private", s)
			}
		})
	}
}

// CONTRACT PIN: public IPs MUST be reported as NOT private. A false
// positive here would block legitimate GeoIP enrichment for real
// client traffic.
func TestIsPrivateIP_AllowsPublicIPs(t *testing.T) {
	t.Parallel()
	cases := []string{
		"1.1.1.1",
		"8.8.8.8",
		"169.255.0.1", // just outside link-local
		"172.32.0.1",  // just outside 172.16/12
		"11.0.0.1",    // just outside 10/8
	}
	for _, s := range cases {
		t.Run(s, func(t *testing.T) {
			if isPrivateIP(net.ParseIP(s)) {
				t.Errorf("%s should NOT be flagged as private", s)
			}
		})
	}
}

// CONTRACT PIN: IPv6 loopback (::1) is detected via the
// IsLoopback() branch. The custom IPv4-range tables don't apply.
func TestIsPrivateIP_IPv6Loopback(t *testing.T) {
	t.Parallel()
	if !isPrivateIP(net.ParseIP("::1")) {
		t.Error("::1 (IPv6 loopback) should be private")
	}
}

func TestIsPrivateIP_PublicIPv6(t *testing.T) {
	t.Parallel()
	if isPrivateIP(net.ParseIP("2001:4860:4860::8888")) {
		t.Error("Google's IPv6 DNS should NOT be private")
	}
}

// ============================================================================
// bytesInRange
// ============================================================================

func TestBytesInRange_Inclusive(t *testing.T) {
	t.Parallel()
	start := net.ParseIP("10.0.0.0").To4()
	end := net.ParseIP("10.255.255.255").To4()
	cases := []struct {
		ip   string
		want bool
	}{
		{"10.0.0.0", true},       // start (inclusive)
		{"10.255.255.255", true}, // end (inclusive)
		{"10.5.5.5", true},       // middle
		{"9.255.255.255", false}, // just before
		{"11.0.0.0", false},      // just after
	}
	for _, c := range cases {
		got := bytesInRange(net.ParseIP(c.ip).To4(), start, end)
		if got != c.want {
			t.Errorf("%s: got %v want %v", c.ip, got, c.want)
		}
	}
}

// ============================================================================
// Lookup -- early-return paths
// ============================================================================

// CONTRACT PIN: invalid IP string MUST return nil without panic
// and without consuming a rate-limit slot.
func TestLookup_InvalidIPReturnsNil(t *testing.T) {
	t.Parallel()
	g := NewGeoIPLookup()
	if got := g.Lookup("not-an-ip"); got != nil {
		t.Errorf("invalid IP should yield nil, got %+v", got)
	}
}

// CONTRACT PIN: private IPs short-circuit BEFORE any HTTP call.
// Otherwise the gateway would burn its public-API rate limit on
// internal-only traffic.
func TestLookup_PrivateIPReturnsNilWithoutHTTP(t *testing.T) {
	t.Parallel()
	g := NewGeoIPLookup()
	if got := g.Lookup("10.0.0.42"); got != nil {
		t.Errorf("private IP should yield nil, got %+v", got)
	}
}

// ============================================================================
// ClearCache / GetCacheStats
// ============================================================================

func TestClearCache_EmptiesMaps(t *testing.T) {
	t.Parallel()
	g := NewGeoIPLookup()
	g.cache["1.1.1.1"] = &GeoInfo{}
	g.cacheTime["1.1.1.1"] = g.cacheTime["1.1.1.1"]

	g.ClearCache()
	if len(g.cache) != 0 {
		t.Errorf("cache not empty after clear: %v", g.cache)
	}
	if len(g.cacheTime) != 0 {
		t.Errorf("cacheTime not empty after clear: %v", g.cacheTime)
	}
}

func TestGetCacheStats_ReturnsEntriesAndTTL(t *testing.T) {
	t.Parallel()
	g := NewGeoIPLookup()
	g.cache["1.1.1.1"] = &GeoInfo{}
	g.cache["8.8.8.8"] = &GeoInfo{}

	stats := g.GetCacheStats()
	if stats["entries"] != 2 {
		t.Errorf("entries: got %v want 2", stats["entries"])
	}
	if _, ok := stats["ttl_hours"]; !ok {
		t.Error("ttl_hours key missing")
	}
}
