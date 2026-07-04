package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/version"
)

// ----------------------------------------------------------------------------
// update.go -- cmdUpdate
// ----------------------------------------------------------------------------
//
// cmdUpdate os.Exit()s on every error path (root check, enrollment check,
// version-check HTTP/parse errors) and returns normally on the "already up to
// date" success path. osExit is swapped for a panic/recover sentinel so these
// branches can be exercised without killing the test binary. The real
// binary-download/checksum/swap steps (Step 2 onward) are deliberately not
// exercised in depth; the one "update available" test below only drives far
// enough to observe the printed branch before the download step fails against
// a canned non-200 response, so no real download/swap code ever runs.
//
// The root check happens before every other branch in cmdUpdate, so on a
// non-root test runner only the "not root" branch is reachable; the
// enrollment and version-check branches require actually running as root and
// are skipped otherwise (mirrors the os.Geteuid() guard pattern used
// throughout this package, e.g. service_cncov_test.go).
//
// cn3Exit and cn3RunExpectExit (the shared osExit-capturing sentinel/helper)
// are defined once in daemoncmd_enrollv2_cn3_test.go and reused here.

func TestCN3UpdateNotRootExits1(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root; non-root branch not reachable")
	}

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != 1 {
		t.Fatalf("cmdUpdate exit code = %d, want 1 (not root)", got)
	}
}

func TestCN3UpdateNotEnrolledExits1(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root: cmdUpdate exits before the enrollment check otherwise")
	}
	if err := ClearState(); err != nil {
		t.Fatalf("ClearState: %v", err)
	}

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != 1 {
		t.Fatalf("cmdUpdate exit code = %d, want 1 (not enrolled)", got)
	}
}

// cn3SaveEnrolledState writes a minimal enrollment state pointing GatewayURL
// at the given (httptest) base URL, so cmdUpdate's LoadState() succeeds and
// its gatewayURL normalization resolves back to that test server.
func cn3SaveEnrolledState(t *testing.T, gatewayURL string) {
	t.Helper()
	if err := SaveState(&ConnectState{
		GatewayURL: gatewayURL,
		AgentID:    "cn3-agent",
		PeerID:     1,
		JWTToken:   "cn3-token",
	}); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	t.Cleanup(func() { _ = ClearState() })
}

func TestCN3UpdateVersionCheckConnectionRefused(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root: cmdUpdate exits before the version-check request otherwise")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := srv.URL
	srv.Close() // nothing listens here anymore -> httpGet fails

	cn3SaveEnrolledState(t, url)

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != 1 {
		t.Fatalf("cmdUpdate exit code = %d, want 1 (version-check request failed)", got)
	}
}

func TestCN3UpdateVersionCheckHTTPError(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root: cmdUpdate exits before the version-check request otherwise")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer srv.Close()

	cn3SaveEnrolledState(t, srv.URL)

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != 1 {
		t.Fatalf("cmdUpdate exit code = %d, want 1 (version-check HTTP 500)", got)
	}
}

func TestCN3UpdateVersionCheckBadJSON(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root: cmdUpdate exits before the version-check request otherwise")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()

	cn3SaveEnrolledState(t, srv.URL)

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != 1 {
		t.Fatalf("cmdUpdate exit code = %d, want 1 (bad version-check JSON)", got)
	}
}

func TestCN3UpdateAlreadyUpToDate(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root: cmdUpdate exits before the version-check request otherwise")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"update_available":false,"gateway_version":"` + version.Version + `"}`))
	}))
	defer srv.Close()

	cn3SaveEnrolledState(t, srv.URL)

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != -1 {
		t.Fatalf("cmdUpdate exit code = %d, want no exit (already up to date, plain return)", got)
	}
}

func TestCN3UpdateAvailableThenDownloadFails(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("requires root: cmdUpdate exits before the version-check request otherwise")
	}

	// The version-check response reports a different gateway version so
	// cmdUpdate takes the "update available" branch and proceeds to Step 2
	// (download). The download endpoint is made to fail with a non-200 status
	// so cmdUpdate exits there -- the real download/checksum/swap logic is
	// never reached, keeping this hermetic.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/connect/download/") {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"update_available":true,"gateway_version":"99.99.99.99"}`))
	}))
	defer srv.Close()

	cn3SaveEnrolledState(t, srv.URL)

	got := cn3RunExpectExit(t, func() { cmdUpdate(nil) })
	if got != 1 {
		t.Fatalf("cmdUpdate exit code = %d, want 1 (download failed with non-200 status)", got)
	}
}
