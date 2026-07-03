package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"strconv"
	"testing"
	"time"
)

// uc10SvcHealthHostPort parses an httptest server URL into host + int port.
func uc10SvcHealthHostPort(t *testing.T, raw string) (string, int) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse url %q: %v", raw, err)
	}
	host, portStr, err := net.SplitHostPort(u.Host)
	if err != nil {
		t.Fatalf("split host port %q: %v", u.Host, err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("atoi port %q: %v", portStr, err)
	}
	return host, port
}

// --- checkTCP ------------------------------------------------------------

func TestUc10SvcHealthCheckTCPSuccess(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	if err := checkTCP(host, port, 2*time.Second); err != nil {
		t.Fatalf("checkTCP success expected nil, got %v", err)
	}
}

func TestUc10SvcHealthCheckTCPRefused(t *testing.T) {
	// Bind then close to get a very-likely-unused port on loopback.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	_ = ln.Close()

	if err := checkTCP(host, port, 500*time.Millisecond); err == nil {
		t.Fatalf("checkTCP to closed port expected error, got nil")
	}
}

// --- checkHTTP -----------------------------------------------------------

func TestUc10SvcHealthCheckHTTPSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	host, port := uc10SvcHealthHostPort(t, srv.URL)
	if err := checkHTTP("GET", host, port, "/health", "http", 3*time.Second, false); err != nil {
		t.Fatalf("checkHTTP 200 expected nil, got %v", err)
	}
}

func TestUc10SvcHealthCheckHTTPEmptyPathDefaults(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusNoContent) // 204 in-range
	}))
	defer srv.Close()

	host, port := uc10SvcHealthHostPort(t, srv.URL)
	if err := checkHTTP("HEAD", host, port, "", "http", 3*time.Second, false); err != nil {
		t.Fatalf("checkHTTP HEAD 204 expected nil, got %v", err)
	}
	if gotPath != "/" {
		t.Fatalf("empty path should default to '/', got %q", gotPath)
	}
}

func TestUc10SvcHealthCheckHTTPBadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	host, port := uc10SvcHealthHostPort(t, srv.URL)
	if err := checkHTTP("GET", host, port, "/", "http", 3*time.Second, false); err == nil {
		t.Fatalf("checkHTTP 500 expected error, got nil")
	}
}

func TestUc10SvcHealthCheckHTTPSSkipTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	host, port := uc10SvcHealthHostPort(t, srv.URL)
	// protocol=https forces scheme; skipTLSPerService=true accepts self-signed cert.
	if err := checkHTTP("GET", host, port, "/", "https", 3*time.Second, true); err != nil {
		t.Fatalf("checkHTTP https skipTLS expected nil, got %v", err)
	}
}

func TestUc10SvcHealthCheckHTTPSVerifyFails(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	host, port := uc10SvcHealthHostPort(t, srv.URL)
	// Without skipTLS, the self-signed cert must fail verification.
	if err := checkHTTP("GET", host, port, "/", "https", 3*time.Second, false); err == nil {
		t.Fatalf("checkHTTP https verify expected error, got nil")
	}
}

func TestUc10SvcHealthCheckHTTPConnRefused(t *testing.T) {
	// Grab a port then close it -> connection refused quickly.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	_ = ln.Close()

	if err := checkHTTP("GET", host, port, "/", "http", 1*time.Second, false); err == nil {
		t.Fatalf("checkHTTP to closed port expected error, got nil")
	}
}

// --- checkICMP (execCommand swap) ---------------------------------------

func TestUc10SvcHealthCheckICMPSuccess(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	if err := checkICMP("10.0.0.1", 2*time.Second); err != nil {
		t.Fatalf("checkICMP success expected nil, got %v", err)
	}
}

func TestUc10SvcHealthCheckICMPFailure(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	if err := checkICMP("10.0.0.1", 2*time.Second); err == nil {
		t.Fatalf("checkICMP failure expected error, got nil")
	}
}

func TestUc10SvcHealthCheckICMPTimeoutFloor(t *testing.T) {
	// timeout < 1s should still produce a valid ping command (floor to 1s).
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var gotArgs []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		gotArgs = args
		return exec.Command("true")
	}

	if err := checkICMP("10.0.0.1", 100*time.Millisecond); err != nil {
		t.Fatalf("checkICMP floor expected nil, got %v", err)
	}
	// args: -c 1 -W <secs> ip ; -W value should be "1".
	found := false
	for i, a := range gotArgs {
		if a == "-W" && i+1 < len(gotArgs) {
			if gotArgs[i+1] != "1" {
				t.Fatalf("expected -W 1 (floored), got %q", gotArgs[i+1])
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("expected -W arg in ping args, got %v", gotArgs)
	}
}

// --- performHealthCheck --------------------------------------------------

func TestUc10SvcHealthPerformUnsupportedType(t *testing.T) {
	res := performHealthCheck(HealthCheckRequest{ServiceID: 7, CheckType: "no_such"})
	if res.Status != "unknown" {
		t.Fatalf("expected status 'unknown', got %q", res.Status)
	}
	if res.ServiceID != 7 {
		t.Fatalf("expected ServiceID 7, got %d", res.ServiceID)
	}
	if res.Error == "" {
		t.Fatalf("expected error message for unsupported type")
	}
	if res.ResponseTimeMs != nil {
		t.Fatalf("unsupported type should not set ResponseTimeMs")
	}
}

func TestUc10SvcHealthPerformTCPHealthy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	// TimeoutSeconds 0 exercises the default-timeout branch.
	res := performHealthCheck(HealthCheckRequest{
		ServiceID:  1,
		InternalIP: host,
		Port:       port,
		CheckType:  "tcp_port",
	})
	if res.Status != "healthy" {
		t.Fatalf("expected healthy, got %q (err=%s)", res.Status, res.Error)
	}
	if res.ResponseTimeMs == nil {
		t.Fatalf("healthy result should set ResponseTimeMs")
	}
}

func TestUc10SvcHealthPerformTCPUnhealthy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	_ = ln.Close()

	res := performHealthCheck(HealthCheckRequest{
		ServiceID:      2,
		InternalIP:     host,
		Port:           port,
		CheckType:      "tcp_port",
		TimeoutSeconds: 1,
	})
	if res.Status != "unhealthy" {
		t.Fatalf("expected unhealthy, got %q", res.Status)
	}
	if res.Error == "" {
		t.Fatalf("unhealthy result should carry error")
	}
	if res.ResponseTimeMs == nil {
		t.Fatalf("unhealthy result should still set ResponseTimeMs")
	}
}

func TestUc10SvcHealthPerformHTTPHealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	host, port := uc10SvcHealthHostPort(t, srv.URL)

	for _, ct := range []string{"http_get", "http_head"} {
		res := performHealthCheck(HealthCheckRequest{
			ServiceID:      3,
			InternalIP:     host,
			Port:           port,
			CheckType:      ct,
			Protocol:       "http",
			TimeoutSeconds: 3,
		})
		if res.Status != "healthy" {
			t.Fatalf("%s: expected healthy, got %q (err=%s)", ct, res.Status, res.Error)
		}
	}
}

func TestUc10SvcHealthPerformHTTPSHealthy(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	host, port := uc10SvcHealthHostPort(t, srv.URL)

	res := performHealthCheck(HealthCheckRequest{
		ServiceID:      4,
		InternalIP:     host,
		Port:           port,
		CheckType:      "https_get",
		TimeoutSeconds: 3,
		SkipTLS:        true,
	})
	if res.Status != "healthy" {
		t.Fatalf("expected healthy, got %q (err=%s)", res.Status, res.Error)
	}
}

func TestUc10SvcHealthPerformICMPHealthy(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	res := performHealthCheck(HealthCheckRequest{
		ServiceID:      5,
		InternalIP:     "10.0.0.1",
		CheckType:      "icmp_ping",
		TimeoutSeconds: 2,
	})
	if res.Status != "healthy" {
		t.Fatalf("expected healthy, got %q (err=%s)", res.Status, res.Error)
	}
}

func TestUc10SvcHealthPerformICMPUnhealthy(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	res := performHealthCheck(HealthCheckRequest{
		ServiceID:      6,
		InternalIP:     "10.0.0.1",
		CheckType:      "icmp_ping",
		TimeoutSeconds: 2,
	})
	if res.Status != "unhealthy" {
		t.Fatalf("expected unhealthy, got %q", res.Status)
	}
}
