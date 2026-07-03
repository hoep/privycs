package main

// Coverage for cmd/gateway/geoip_lookup.go
// Prefix: P1GeoiLook
//
// The private/invalid-IP short circuits are pure and covered directly.
// lookupIPAPI / lookupIPInfo / lookupFromServices normally hit real external
// services (ip-api.com / ipinfo.io) with no injection point on the URL, so we
// redirect the GeoIPLookup's own *http.Client via a custom RoundTripper onto
// a local httptest.Server -- this keeps the test hermetic (no real network)
// while still exercising the real HTTP + JSON parsing logic.

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// p1GeoiLookRoundTripFunc adapts a function to http.RoundTripper.
type p1GeoiLookRoundTripFunc func(*http.Request) (*http.Response, error)

func (f p1GeoiLookRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// P1GeoiLookNewLookupWithServer builds a *GeoIPLookup whose http.Client
// redirects every outgoing request (regardless of original scheme/host) to
// the given local test server, preserving path and query.
func P1GeoiLookNewLookupWithServer(srv *httptest.Server) *GeoIPLookup {
	su, _ := url.Parse(srv.URL)
	transport := p1GeoiLookRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		req2 := req.Clone(req.Context())
		req2.URL.Scheme = su.Scheme
		req2.URL.Host = su.Host
		req2.Host = su.Host
		return http.DefaultTransport.RoundTrip(req2)
	})
	return &GeoIPLookup{
		cache:     make(map[string]*GeoInfo),
		cacheTime: make(map[string]time.Time),
		cacheTTL:  10 * time.Minute,
		httpClient: &http.Client{
			Timeout:   5 * time.Second,
			Transport: transport,
		},
	}
}

func TestP1GeoiLookLookupFreshInvalidIP(t *testing.T) {
	g := NewGeoIPLookup()
	if info := g.LookupFresh("not-an-ip"); info != nil {
		t.Errorf("expected nil for invalid IP, got %v", info)
	}
}

func TestP1GeoiLookLookupFreshPrivateIP(t *testing.T) {
	g := NewGeoIPLookup()
	if info := g.LookupFresh("10.0.0.5"); info != nil {
		t.Errorf("expected nil for private IP, got %v", info)
	}
	if info := g.LookupFresh("192.168.1.1"); info != nil {
		t.Errorf("expected nil for private IP, got %v", info)
	}
	if info := g.LookupFresh("127.0.0.1"); info != nil {
		t.Errorf("expected nil for loopback IP, got %v", info)
	}
}

func TestP1GeoiLookLookupInvalidAndPrivate(t *testing.T) {
	g := NewGeoIPLookup()
	if info := g.Lookup("definitely-not-an-ip"); info != nil {
		t.Errorf("expected nil for invalid IP, got %v", info)
	}
	if info := g.Lookup("172.16.5.5"); info != nil {
		t.Errorf("expected nil for private IP, got %v", info)
	}
}

func TestP1GeoiLookLookupBatchSkipsPrivateAndInvalid(t *testing.T) {
	g := NewGeoIPLookup()
	results := g.LookupBatch([]string{"10.0.0.1", "not-an-ip", "192.168.0.1"})
	if len(results) != 0 {
		t.Errorf("expected no results for all-private/invalid input, got %v", results)
	}
}

// p1GeoiLookHandler serves both the ip-api.com response shape (path
// "/json/<ip>") and the ipinfo.io response shape (path "/<ip>/json").
func p1GeoiLookHandler(t *testing.T, ipapiBody string, ipapiStatus int, ipinfoBody string, ipinfoStatus int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/json/") {
			w.WriteHeader(ipapiStatus)
			_, _ = w.Write([]byte(ipapiBody))
			return
		}
		w.WriteHeader(ipinfoStatus)
		_, _ = w.Write([]byte(ipinfoBody))
	}
}

func TestP1GeoiLookLookupIPAPISuccess(t *testing.T) {
	body := `{"status":"success","country":"Germany","countryCode":"DE","region":"BE","city":"Berlin","lat":52.52,"lon":13.405,"isp":"Test ISP","timezone":"Europe/Berlin"}`
	srv := httptest.NewServer(p1GeoiLookHandler(t, body, http.StatusOK, "", http.StatusOK))
	defer srv.Close()

	g := P1GeoiLookNewLookupWithServer(srv)
	info := g.lookupIPAPI("8.8.8.8")
	if info == nil {
		t.Fatal("expected non-nil GeoInfo")
	}
	if info.CountryCode != "DE" || info.City != "Berlin" || info.ISP != "Test ISP" {
		t.Errorf("unexpected GeoInfo: %+v", info)
	}
}

func TestP1GeoiLookLookupIPAPIFailureStatus(t *testing.T) {
	body := `{"status":"fail","message":"private range"}`
	srv := httptest.NewServer(p1GeoiLookHandler(t, body, http.StatusOK, "", http.StatusOK))
	defer srv.Close()

	g := P1GeoiLookNewLookupWithServer(srv)
	if info := g.lookupIPAPI("8.8.8.8"); info != nil {
		t.Errorf("expected nil for status=fail response, got %v", info)
	}
}

func TestP1GeoiLookLookupIPAPINon200(t *testing.T) {
	srv := httptest.NewServer(p1GeoiLookHandler(t, "", http.StatusInternalServerError, "", http.StatusOK))
	defer srv.Close()

	g := P1GeoiLookNewLookupWithServer(srv)
	if info := g.lookupIPAPI("8.8.8.8"); info != nil {
		t.Errorf("expected nil for non-200 response, got %v", info)
	}
}

func TestP1GeoiLookLookupIPInfoSuccess(t *testing.T) {
	body := `{"ip":"8.8.8.8","city":"Mountain View","region":"California","country":"US","loc":"37.386,-122.0838","org":"Google LLC","timezone":"America/Los_Angeles"}`
	srv := httptest.NewServer(p1GeoiLookHandler(t, "", http.StatusOK, body, http.StatusOK))
	defer srv.Close()

	g := P1GeoiLookNewLookupWithServer(srv)
	info := g.lookupIPInfo("8.8.8.8")
	if info == nil {
		t.Fatal("expected non-nil GeoInfo")
	}
	if info.City != "Mountain View" || info.ISP != "Google LLC" {
		t.Errorf("unexpected GeoInfo: %+v", info)
	}
	if info.Latitude == 0 || info.Longitude == 0 {
		t.Errorf("expected parsed lat/lon, got %+v", info)
	}
}

func TestP1GeoiLookLookupFromServicesFallsBackToIPInfo(t *testing.T) {
	ipinfoBody := `{"ip":"8.8.8.8","city":"Mountain View","region":"California","country":"US","loc":"37.386,-122.0838","org":"Google LLC","timezone":"America/Los_Angeles"}`
	srv := httptest.NewServer(p1GeoiLookHandler(t, "", http.StatusInternalServerError, ipinfoBody, http.StatusOK))
	defer srv.Close()

	g := P1GeoiLookNewLookupWithServer(srv)
	info := g.lookupFromServices("8.8.8.8")
	if info == nil {
		t.Fatal("expected fallback to ipinfo.io to succeed")
	}
	if info.City != "Mountain View" {
		t.Errorf("unexpected GeoInfo: %+v", info)
	}
}

func TestP1GeoiLookLookupCachesResult(t *testing.T) {
	var callCount int
	var mu sync.Mutex
	body := `{"status":"success","country":"Germany","countryCode":"DE","region":"BE","city":"Berlin","lat":52.52,"lon":13.405,"isp":"Test ISP","timezone":"Europe/Berlin"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		callCount++
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprint(w, body)
	}))
	defer srv.Close()

	g := P1GeoiLookNewLookupWithServer(srv)
	first := g.Lookup("8.8.4.4")
	if first == nil {
		t.Fatal("expected non-nil GeoInfo on first lookup")
	}
	second := g.Lookup("8.8.4.4")
	if second == nil {
		t.Fatal("expected non-nil GeoInfo on cached lookup")
	}
	mu.Lock()
	n := callCount
	mu.Unlock()
	if n != 1 {
		t.Errorf("expected exactly 1 upstream call due to caching, got %d", n)
	}
}
