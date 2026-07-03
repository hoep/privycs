package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// ============================================================================
// fetchIP
// ============================================================================

func TestAG1PublIpDeteFetchIPSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("203.0.113.7\n"))
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	ip, err := d.fetchIP(srv.URL, "tcp4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "203.0.113.7" {
		t.Errorf("expected trimmed IP, got %q", ip)
	}
}

func TestAG1PublIpDeteFetchIPHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	_, err := d.fetchIP(srv.URL, "tcp4")
	if err == nil {
		t.Error("expected error for non-200 response")
	}
}

func TestAG1PublIpDeteFetchIPInvalidURL(t *testing.T) {
	d := NewPublicIPDetector()
	_, err := d.fetchIP("://not-a-valid-url", "tcp4")
	if err == nil {
		t.Error("expected error for invalid URL")
	}
}

// ============================================================================
// detectIPv4 / detectIPv6
// ============================================================================

func TestAG1PublIpDeteDetectIPv4Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("198.51.100.23"))
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	d.ipv4Services = []string{srv.URL}
	ip, err := d.detectIPv4()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "198.51.100.23" {
		t.Errorf("unexpected ip: %q", ip)
	}
}

func TestAG1PublIpDeteDetectIPv4AllFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not-an-ip"))
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	d.ipv4Services = []string{srv.URL}
	_, err := d.detectIPv4()
	if err == nil {
		t.Error("expected error when no service returns a valid IPv4")
	}
}

func TestAG1PublIpDeteDetectIPv6Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("2001:db8::1"))
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	d.ipv6Services = []string{srv.URL}
	ip, err := d.detectIPv6()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "2001:db8::1" {
		t.Errorf("unexpected ip: %q", ip)
	}
}

func TestAG1PublIpDeteDetectIPv6AllFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("198.51.100.23")) // an IPv4, not valid as IPv6
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	d.ipv6Services = []string{srv.URL}
	_, err := d.detectIPv6()
	if err == nil {
		t.Error("expected error when no service returns a valid IPv6")
	}
}

// ============================================================================
// DetectPublicIPs
// ============================================================================

func TestAG1PublIpDeteDetectPublicIPsBothSucceed(t *testing.T) {
	v4Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("203.0.113.9"))
	}))
	defer v4Srv.Close()
	v6Srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("2001:db8::9"))
	}))
	defer v6Srv.Close()

	d := NewPublicIPDetector()
	d.ipv4Services = []string{v4Srv.URL}
	d.ipv6Services = []string{v6Srv.URL}

	ipv4, ipv6, err := d.DetectPublicIPs()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ipv4 != "203.0.113.9" || ipv6 != "2001:db8::9" {
		t.Errorf("unexpected results: ipv4=%q ipv6=%q", ipv4, ipv6)
	}
}

func TestAG1PublIpDeteDetectPublicIPsBothFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := NewPublicIPDetector()
	d.ipv4Services = []string{srv.URL}
	d.ipv6Services = []string{srv.URL}

	_, _, err := d.DetectPublicIPs()
	if err == nil {
		t.Error("expected error when both ipv4 and ipv6 detection fail")
	}
}
