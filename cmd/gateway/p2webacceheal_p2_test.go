package main

// Coverage tests for cmd/gateway/web_access_health.go (Phase P2 batch).
// Prefix: P2WebAcceHeal

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p2WebAcceHealNewRepo builds a *repository.WebAccessRepository backed by a
// sqlmock *sql.DB. NewWebAccessRepository launches a background
// RefreshCache() goroutine that dereferences its db unconditionally, so a
// real (mocked) *sql.DB is required to avoid a nil-pointer panic in that
// goroutine (which would crash the whole test binary, not just fail the
// test).
func p2WebAcceHealNewRepo(t *testing.T) *repository.WebAccessRepository {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return repository.NewWebAccessRepository(db)
}

func TestP2WebAcceHeal_NewWebAccessHealthChecker_InitializesFields(t *testing.T) {
	t.Parallel()
	repo := p2WebAcceHealNewRepo(t)
	hc := NewWebAccessHealthChecker(repo, nil)
	if hc == nil {
		t.Fatal("expected non-nil health checker")
	}
	if hc.repo != repo {
		t.Error("repo field not wired correctly")
	}
	if hc.stopCh == nil {
		t.Error("stopCh should be initialized")
	}
	if hc.lastCheck == nil {
		t.Error("lastCheck map should be initialized")
	}
	if len(hc.lastCheck) != 0 {
		t.Errorf("lastCheck should start empty, got %d entries", len(hc.lastCheck))
	}
}

func TestP2WebAcceHeal_Stop_ClosesStopChannel(t *testing.T) {
	t.Parallel()
	repo := p2WebAcceHealNewRepo(t)
	hc := NewWebAccessHealthChecker(repo, nil)
	hc.Stop()

	select {
	case _, ok := <-hc.stopCh:
		if ok {
			t.Error("expected stopCh to be closed (zero value read), got a value")
		}
	default:
		t.Error("expected stopCh to be immediately readable after Stop() (closed channel)")
	}
}

func TestP2WebAcceHeal_CheckDue_EmptyCacheNoOp(t *testing.T) {
	t.Parallel()
	// A freshly constructed repository's cache is empty until the
	// background RefreshCache() goroutine (or another explicit call)
	// populates it, and the mocked DB has no query expectations
	// registered so RefreshCache logs and returns without populating
	// anything. checkDue must return immediately once it observes an
	// empty cache, without reaching hc.db (nil here).
	repo := p2WebAcceHealNewRepo(t)
	hc := NewWebAccessHealthChecker(repo, nil)

	// Must not panic even though hc.db is nil -- checkDue returns before
	// ever reaching hc.recordHealthHistory (which itself checks hc.db == nil).
	hc.checkDue()
}

func TestP2WebAcceHeal_CheckResourceHealthDetailed_HealthyServer(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	host, port := p2WebAcceHealSplitHostPort(t, server.URL)

	res := &repository.WebAccessResource{
		TargetProtocol:  "http",
		TargetHost:      host,
		TargetPort:      port,
		HealthCheckPath: "/",
	}

	status, responseMs, errMsg := checkResourceHealthDetailed(res)
	if status != "healthy" {
		t.Errorf("expected healthy, got %q (err=%q)", status, errMsg)
	}
	if responseMs < 0 {
		t.Errorf("expected non-negative response time, got %d", responseMs)
	}
	if errMsg != "" {
		t.Errorf("expected empty error message, got %q", errMsg)
	}
}

func TestP2WebAcceHeal_CheckResourceHealthDetailed_UnhealthyStatusCode(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	host, port := p2WebAcceHealSplitHostPort(t, server.URL)

	res := &repository.WebAccessResource{
		TargetProtocol:  "http",
		TargetHost:      host,
		TargetPort:      port,
		HealthCheckPath: "/",
	}

	status, _, errMsg := checkResourceHealthDetailed(res)
	if status != "unhealthy" {
		t.Errorf("expected unhealthy for HTTP 500, got %q", status)
	}
	if errMsg == "" {
		t.Error("expected a non-empty error message for a 500 response")
	}
}

func TestP2WebAcceHeal_CheckResourceHealthDetailed_ConnectionRefused(t *testing.T) {
	t.Parallel()
	// Port 1 is a privileged, virtually-never-bound port; connecting to it
	// on localhost reliably yields connection refused without any real
	// service listening.
	res := &repository.WebAccessResource{
		TargetProtocol:  "http",
		TargetHost:      "127.0.0.1",
		TargetPort:      1,
		HealthCheckPath: "/",
	}

	status, _, errMsg := checkResourceHealthDetailed(res)
	if status != "unhealthy" {
		t.Errorf("expected unhealthy for a connection failure, got %q", status)
	}
	if errMsg == "" {
		t.Error("expected a non-empty error message for a connection failure")
	}
}

// p2WebAcceHealSplitHostPort extracts host/port ints from an httptest
// server URL (e.g. "http://127.0.0.1:54321") for use in WebAccessResource
// TargetHost/TargetPort fields.
func p2WebAcceHealSplitHostPort(t *testing.T, rawURL string) (string, int) {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("failed to parse test server URL %q: %v", rawURL, err)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil {
		t.Fatalf("failed to parse port from test server URL %q: %v", rawURL, err)
	}
	return parsed.Hostname(), port
}
