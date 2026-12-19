package main

// Coverage tests for system_updates_api.go (package-manager dispatch, APT/Pacman/
// DNF/YUM/Zypper/APK parsers, upgrade-command builder, stream helpers, the
// HandleCheckUpdates/HandleUpgrade handlers) and overlay_policy_routing.go
// (PolicyRoutingManager: routing-table/rule creation, deletion, listing, and
// the DB-backed UpdateRoutingPolicyForInterface).
//
// All subprocess execution goes through the execCommand / execCommandContext
// DI seams (exec_helper.go), swapped here to run only "true"/"false"/"sh -c
// exit N"/"printf" -- never real apt/pacman/dnf/yum/zypper/apk/ip/sudo. All DB
// access goes through sqlmock with no expectations registered, so the first
// query fails fast and the caller's documented error path is exercised.
//
// t.Parallel() is deliberately never used: execCommand/execCommandContext and
// sqlmock state are process-global per existing project convention.

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// shared exec-mock helpers
// ---------------------------------------------------------------------------

// gwcovStep describes one mocked subprocess invocation outcome.
type gwcovStep struct {
	stdout  string // if non-empty, command prints this to stdout via `printf`
	useExit bool   // if true, command exits with `exit` (ignored if stdout set)
	exit    int
}

func gwcovRaw(ctx context.Context, name string, args ...string) *exec.Cmd {
	if ctx != nil {
		return exec.CommandContext(ctx, name, args...)
	}
	return exec.Command(name, args...)
}

func gwcovStepCmd(ctx context.Context, s gwcovStep) *exec.Cmd {
	switch {
	case s.stdout != "":
		return gwcovRaw(ctx, "printf", "%s", s.stdout)
	case s.useExit:
		return gwcovRaw(ctx, "sh", "-c", fmt.Sprintf("exit %d", s.exit))
	default:
		return gwcovRaw(ctx, "true")
	}
}

// gwcovExecSeq returns an execCommand replacement that yields the given steps
// in order (extra calls beyond len(steps) default to success/"true").
func gwcovExecSeq(steps ...gwcovStep) func(name string, arg ...string) *exec.Cmd {
	idx := 0
	return func(name string, arg ...string) *exec.Cmd {
		var s gwcovStep
		if idx < len(steps) {
			s = steps[idx]
		}
		idx++
		return gwcovStepCmd(nil, s)
	}
}

// gwcovExecCtxSeq is the execCommandContext analogue of gwcovExecSeq.
func gwcovExecCtxSeq(steps ...gwcovStep) func(ctx context.Context, name string, arg ...string) *exec.Cmd {
	idx := 0
	return func(ctx context.Context, name string, arg ...string) *exec.Cmd {
		var s gwcovStep
		if idx < len(steps) {
			s = steps[idx]
		}
		idx++
		return gwcovStepCmd(ctx, s)
	}
}

func gwcovSwapExecCommand(t *testing.T, f func(name string, arg ...string) *exec.Cmd) {
	t.Helper()
	old := execCommand
	execCommand = f
	t.Cleanup(func() { execCommand = old })
}

func gwcovSwapExecCommandContext(t *testing.T, f func(ctx context.Context, name string, arg ...string) *exec.Cmd) {
	t.Helper()
	old := execCommandContext
	execCommandContext = f
	t.Cleanup(func() { execCommandContext = old })
}

// gwcovForcePATHEmpty makes exec.LookPath fail for every package manager name
// (apt, pacman, dnf, yum, zypper, apk) so detectGatewayPackageManager()
// deterministically returns GatewayPMUnknown, regardless of what is actually
// installed on the host running the test.
func gwcovForcePATHEmpty(t *testing.T) {
	t.Helper()
	old, hadOld := os.LookupEnv("PATH")
	_ = os.Setenv("PATH", t.TempDir())
	t.Cleanup(func() {
		if hadOld {
			_ = os.Setenv("PATH", old)
		} else {
			_ = os.Unsetenv("PATH")
		}
	})
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- pure helpers
// ---------------------------------------------------------------------------

func TestGwcovClassifyOutputLine(t *testing.T) {
	cases := map[string]string{
		"an ERROR occurred":     "error",
		"operation failed here": "error",
		"a WARNING was raised":  "warning",
		"warn: low disk":        "warning",
		"Done.":                 "success",
		"Setting up curl":       "success",
		"Unpacking libfoo":      "success",
		"upgrade complete":      "success",
		"just some plain text":  "info",
	}
	for line, want := range cases {
		if got := classifyOutputLine(line); got != want {
			t.Errorf("classifyOutputLine(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestGwcovGetOSInfo(t *testing.T) {
	// Real /etc/os-release read (no exec, no network); just assert it
	// returns a non-empty string on any of its three code paths.
	if got := getOSInfo(); got == "" {
		t.Error("getOSInfo() returned empty string")
	}
}

func TestGwcovDetectGatewayPackageManager_Unknown(t *testing.T) {
	gwcovForcePATHEmpty(t)
	if got := detectGatewayPackageManager(); got != GatewayPMUnknown {
		t.Errorf("detectGatewayPackageManager() = %q, want unknown", got)
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- updateGatewayPackageDatabase
// ---------------------------------------------------------------------------

func TestGwcovUpdateGatewayPackageDatabase_AllManagers(t *testing.T) {
	pms := []GatewayPackageManager{
		GatewayPMAPT, GatewayPMPacman, GatewayPMDNF, GatewayPMYUM, GatewayPMZypper, GatewayPMAPK,
	}
	for _, pm := range pms {
		gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{}))
		if err := updateGatewayPackageDatabase(pm); err != nil {
			t.Errorf("updateGatewayPackageDatabase(%s) success case: unexpected error: %v", pm, err)
		}
		gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}))
		if err := updateGatewayPackageDatabase(pm); err == nil {
			t.Errorf("updateGatewayPackageDatabase(%s) failure case: expected error", pm)
		}
	}
}

func TestGwcovUpdateGatewayPackageDatabase_Unknown(t *testing.T) {
	if err := updateGatewayPackageDatabase(GatewayPMUnknown); err == nil {
		t.Error("expected error for unknown package manager")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- getGatewayUpgradablePackages dispatcher
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayUpgradablePackages_UnknownPM(t *testing.T) {
	if _, err := getGatewayUpgradablePackages(GatewayPMUnknown); err == nil {
		t.Error("expected error for unknown package manager")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- getGatewayUpgradeCommand
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayUpgradeCommand_AllManagers(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq())
	pms := []GatewayPackageManager{
		GatewayPMAPT, GatewayPMPacman, GatewayPMDNF, GatewayPMYUM, GatewayPMZypper, GatewayPMAPK,
	}
	for _, pm := range pms {
		cmd, err := getGatewayUpgradeCommand(pm)
		if err != nil {
			t.Errorf("getGatewayUpgradeCommand(%s): unexpected error: %v", pm, err)
		}
		if cmd == nil {
			t.Errorf("getGatewayUpgradeCommand(%s): nil command", pm)
		}
	}
}

func TestGwcovGetGatewayUpgradeCommand_Unknown(t *testing.T) {
	cmd, err := getGatewayUpgradeCommand(GatewayPMUnknown)
	if err == nil {
		t.Error("expected error for unknown package manager")
	}
	if cmd != nil {
		t.Error("expected nil command for unknown package manager")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- APT parser
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayAPTPackages_Success(t *testing.T) {
	out := "Listing...\n" +
		"curl/stable 7.88.0 amd64 [upgradable from: 7.87.0]\n" +
		"\n" +
		"not-a-matching-line\n"
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{stdout: out}))
	pkgs, err := getGatewayAPTPackages()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("expected 1 package, got %d (%+v)", len(pkgs), pkgs)
	}
	p := pkgs[0]
	if p.Name != "curl" || p.Source != "stable" || p.NewVersion != "7.88.0" || p.Arch != "amd64" || p.CurrentVersion != "7.87.0" {
		t.Errorf("unexpected package fields: %+v", p)
	}
}

func TestGwcovGetGatewayAPTPackages_Error(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}))
	if _, err := getGatewayAPTPackages(); err == nil {
		t.Error("expected error")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- Pacman parser
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayPacmanPackages_Success(t *testing.T) {
	out := "curl 7.87.0 -> 7.88.0\n\n"
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{stdout: out}))
	pkgs, err := getGatewayPacmanPackages()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Name != "curl" || pkgs[0].CurrentVersion != "7.87.0" || pkgs[0].NewVersion != "7.88.0" {
		t.Errorf("unexpected packages: %+v", pkgs)
	}
}

func TestGwcovGetGatewayPacmanPackages_NoUpdatesExitCode1(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}))
	pkgs, err := getGatewayPacmanPackages()
	if err != nil {
		t.Fatalf("expected nil error for exit code 1 (no updates), got %v", err)
	}
	if len(pkgs) != 0 {
		t.Errorf("expected empty package list, got %+v", pkgs)
	}
}

func TestGwcovGetGatewayPacmanPackages_OtherError(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 2}))
	if _, err := getGatewayPacmanPackages(); err == nil {
		t.Error("expected error for non-1 exit code")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- DNF parser
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayDNFPackages_SuccessParsing(t *testing.T) {
	// A normal (exit-0) invocation never enters the `if err != nil` branch at
	// all; it falls straight through to line-parsing, so this exercises the
	// regexp/parsing logic directly.
	out := "Last metadata expiration check\n" +
		"curl.x86_64 7.88.0 updates\n\n"
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{stdout: out}))
	pkgs, err := getGatewayDNFPackages()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Name != "curl" || pkgs[0].Arch != "x86_64" {
		t.Errorf("unexpected packages: %+v", pkgs)
	}
}

func TestGwcovGetGatewayDNFPackages_ExitCode100(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 100}))
	pkgs, err := getGatewayDNFPackages()
	if err != nil {
		t.Fatalf("unexpected error for exit 100: %v", err)
	}
	_ = pkgs // no stdout captured from `sh -c exit 100`, empty is fine
}

func TestGwcovGetGatewayDNFPackages_ExitCode0(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 0}))
	pkgs, err := getGatewayDNFPackages()
	if err != nil {
		t.Fatalf("unexpected error for exit 0: %v", err)
	}
	if len(pkgs) != 0 {
		t.Errorf("expected empty package list, got %+v", pkgs)
	}
}

func TestGwcovGetGatewayDNFPackages_OtherError(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 2}))
	if _, err := getGatewayDNFPackages(); err == nil {
		t.Error("expected error for non-100/0 exit code")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- YUM parser
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayYUMPackages_ExitCode100(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 100}))
	if _, err := getGatewayYUMPackages(); err != nil {
		t.Fatalf("unexpected error for exit 100: %v", err)
	}
}

func TestGwcovGetGatewayYUMPackages_OtherError(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 2}))
	if _, err := getGatewayYUMPackages(); err == nil {
		t.Error("expected error for non-100 exit code")
	}
}

func TestGwcovGetGatewayYUMPackages_Success(t *testing.T) {
	out := "curl.x86_64 7.88.0 updates\n"
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{stdout: out}))
	pkgs, err := getGatewayYUMPackages()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Name != "curl" || pkgs[0].Arch != "x86_64" {
		t.Errorf("unexpected packages: %+v", pkgs)
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- Zypper parser
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayZypperPackages_Success(t *testing.T) {
	out := "S | Repository | Name | Current | Available | Arch\n" +
		"v | repo-main | curl | 7.87.0 | 7.88.0 | x86_64\n"
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{stdout: out}))
	pkgs, err := getGatewayZypperPackages()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Name != "curl" || pkgs[0].Source != "repo-main" {
		t.Errorf("unexpected packages: %+v", pkgs)
	}
}

func TestGwcovGetGatewayZypperPackages_Error(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}))
	if _, err := getGatewayZypperPackages(); err == nil {
		t.Error("expected error")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- APK parser
// ---------------------------------------------------------------------------

func TestGwcovGetGatewayAPKPackages_Error(t *testing.T) {
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}))
	if _, err := getGatewayAPKPackages(); err == nil {
		t.Error("expected error")
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- HandleCheckUpdates handler
// ---------------------------------------------------------------------------

func TestGwcovHandleCheckUpdates_UnknownPM_500(t *testing.T) {
	gwcovForcePATHEmpty(t)
	h := NewSystemUpdatesAPIHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/check", nil)
	w := httptest.NewRecorder()
	h.HandleCheckUpdates(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}

func TestGwcovHandleCheckUpdates_PackagesError_500(t *testing.T) {
	// PATH left intact so apt is genuinely detected; both the (ignored)
	// database-update call and the package listing call fail.
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}, gwcovStep{useExit: true, exit: 1}))
	h := NewSystemUpdatesAPIHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/check", nil)
	w := httptest.NewRecorder()
	h.HandleCheckUpdates(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500, body=%s", w.Code, w.Body.String())
	}
}

func TestGwcovHandleCheckUpdates_Success(t *testing.T) {
	out := "curl/stable 7.88.0 amd64 [upgradable from: 7.87.0]\n"
	gwcovSwapExecCommand(t, gwcovExecSeq(gwcovStep{useExit: true, exit: 1}, gwcovStep{stdout: out}))
	h := NewSystemUpdatesAPIHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/check", nil)
	w := httptest.NewRecorder()
	h.HandleCheckUpdates(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200, body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "curl") {
		t.Errorf("body missing package name: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- HandleUpgrade handler
// ---------------------------------------------------------------------------

// gwcovNoFlushWriter implements http.ResponseWriter but NOT http.Flusher, to
// exercise the "Streaming not supported" branch of HandleUpgrade.
type gwcovNoFlushWriter struct {
	header http.Header
	body   strings.Builder
	code   int
}

func (w *gwcovNoFlushWriter) Header() http.Header { return w.header }
func (w *gwcovNoFlushWriter) Write(b []byte) (int, error) {
	return w.body.Write(b)
}
func (w *gwcovNoFlushWriter) WriteHeader(code int) { w.code = code }

func TestGwcovHandleUpgrade_StreamingNotSupported(t *testing.T) {
	h := NewSystemUpdatesAPIHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/upgrade", nil)
	w := &gwcovNoFlushWriter{header: http.Header{}}
	h.HandleUpgrade(w, req)
	if w.code != http.StatusInternalServerError {
		t.Errorf("code = %d, want 500", w.code)
	}
}

func TestGwcovHandleUpgrade_UnknownPM(t *testing.T) {
	gwcovForcePATHEmpty(t)
	h := NewSystemUpdatesAPIHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/upgrade", nil)
	w := httptest.NewRecorder()
	h.HandleUpgrade(w, req)
	if w.Code != http.StatusOK {
		// handler doesn't set an error status for streaming responses; it
		// writes ndjson error/complete lines instead.
		t.Errorf("status = %d, want 200 (ndjson stream)", w.Code)
	}
	if !strings.Contains(w.Body.String(), "No supported package manager") {
		t.Errorf("body missing expected error message: %s", w.Body.String())
	}
}

func TestGwcovHandleUpgrade_StartFails(t *testing.T) {
	// PATH intact so a real package manager (apt on this host) is detected;
	// execCommand is swapped to return a command whose binary does not
	// exist, so cmd.Start() fails deterministically before any goroutine
	// (stdout/stderr scanners) is spawned.
	prev := systemUpgradeTestCommand
	systemUpgradeTestCommand = func() *exec.Cmd {
		return exec.Command("/nonexistent/gwcov-binary-does-not-exist")
	}
	t.Cleanup(func() { systemUpgradeTestCommand = prev })
	h := NewSystemUpdatesAPIHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/updates/upgrade", nil)
	w := httptest.NewRecorder()
	h.HandleUpgrade(w, req)
	if !strings.Contains(w.Body.String(), "Failed to start upgrade") {
		t.Errorf("body missing start-failure message: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// system_updates_api.go -- RegisterSystemUpdatesRoutes
// ---------------------------------------------------------------------------

func TestGwcovRegisterSystemUpdatesRoutes_InvalidRouterType(t *testing.T) {
	h := NewSystemUpdatesAPIHandler(nil)
	// A real *mux.Router's HandleFunc returns *mux.Route, whose Methods(...)
	// returns *mux.Route (not interface{}), so it does not satisfy the
	// handler's structural interface{...Methods(...) interface{}} assertion.
	// This deterministically exercises the "invalid router type" warning
	// branch without registering any real routes.
	r := mux.NewRouter()
	h.RegisterSystemUpdatesRoutes(r, nil)
}

// ===========================================================================
// overlay_policy_routing.go
// ===========================================================================

func gwcovPolicyRoutingManager(getDB func() *sql.DB) *PolicyRoutingManager {
	return NewPolicyRoutingManager(getDB)
}

func gwcovNilGetDB() *sql.DB { return nil }

// ---------------------------------------------------------------------------
// createRoutingTable
// ---------------------------------------------------------------------------

func TestGwcovCreateRoutingTable_AlreadyExists(t *testing.T) {
	// checkCmd (grep) succeeds -> the append branch is skipped entirely.
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.createRoutingTable(context.Background(), 105, "ns5"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovCreateRoutingTable_NotExists_AppendSucceeds(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{useExit: true, exit: 1}, // checkCmd fails -> not present
		gwcovStep{},                       // appendCmd succeeds
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.createRoutingTable(context.Background(), 106, "ns6"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovCreateRoutingTable_NotExists_AppendFails(t *testing.T) {
	// appendCmd failure is logged only (non-fatal); function still returns nil.
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{useExit: true, exit: 1},
		gwcovStep{useExit: true, exit: 1},
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.createRoutingTable(context.Background(), 107, "ns7"); err != nil {
		t.Errorf("expected nil error (append failure is non-fatal), got %v", err)
	}
}

// ---------------------------------------------------------------------------
// addDefaultRouteViaNamespace
// ---------------------------------------------------------------------------

func TestGwcovAddDefaultRouteViaNamespace_Success(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{useExit: true, exit: 1}, // delCmd (ignored either way)
		gwcovStep{},                       // addCmd succeeds
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.addDefaultRouteViaNamespace(context.Background(), 108, 8, "ns8"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovAddDefaultRouteViaNamespace_AddFails(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{},                       // delCmd (ignored)
		gwcovStep{useExit: true, exit: 1}, // addCmd fails
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.addDefaultRouteViaNamespace(context.Background(), 109, 9, "ns9"); err == nil {
		t.Error("expected error when add-route command fails")
	}
}

// ---------------------------------------------------------------------------
// addPolicyRule
// ---------------------------------------------------------------------------

func TestGwcovAddPolicyRule_AlreadyExists(t *testing.T) {
	// listCmd succeeds and its output contains "1234:" -> early return nil,
	// no second (add) command is invoked.
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{stdout: "1234: from all lookup overlay_peer_9\n"}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.addPolicyRule(context.Background(), 1234, 109, "wg-server0"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovAddPolicyRule_NotExists_AddSucceeds(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{stdout: "0: from all lookup local\n"}, // listCmd, no match
		gwcovStep{}, // addCmd succeeds
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.addPolicyRule(context.Background(), 1235, 110, "wg-server0"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovAddPolicyRule_ListFails_AddSucceeds(t *testing.T) {
	// listCmd failure is logged only; flow proceeds to add the rule.
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{useExit: true, exit: 1},
		gwcovStep{},
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.addPolicyRule(context.Background(), 1236, 111, "wg-server0"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovAddPolicyRule_AddFails(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{stdout: "0: from all lookup local\n"},
		gwcovStep{useExit: true, exit: 1},
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.addPolicyRule(context.Background(), 1237, 112, "wg-server0"); err == nil {
		t.Error("expected error when add-rule command fails")
	}
}

// ---------------------------------------------------------------------------
// SetupPeerRouting (integration of the above)
// ---------------------------------------------------------------------------

func TestGwcovSetupPeerRouting_Success(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{},                       // createRoutingTable: checkCmd ok -> skip append
		gwcovStep{useExit: true, exit: 1}, // addDefaultRoute: delCmd (ignored)
		gwcovStep{},                       // addDefaultRoute: addCmd ok
		gwcovStep{stdout: "0: from all lookup local\n"}, // addPolicyRule: listCmd, no match
		gwcovStep{}, // addPolicyRule: addCmd ok
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.SetupPeerRouting(context.Background(), 20, "ns20", []string{"wg-server0"}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovSetupPeerRouting_DefaultRouteFails(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{},                       // createRoutingTable ok
		gwcovStep{},                       // delCmd (ignored)
		gwcovStep{useExit: true, exit: 1}, // addCmd fails -> SetupPeerRouting returns early
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.SetupPeerRouting(context.Background(), 21, "ns21", []string{"wg-server0"}); err == nil {
		t.Error("expected error when default-route setup fails")
	}
}

func TestGwcovSetupPeerRouting_PolicyRuleErrorIsNonFatal(t *testing.T) {
	// addPolicyRule errors for a given interface are logged and the loop
	// continues; SetupPeerRouting still returns nil overall.
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{}, // createRoutingTable ok
		gwcovStep{}, // delCmd (ignored)
		gwcovStep{}, // addCmd ok
		gwcovStep{stdout: "0: from all lookup local\n"}, // listCmd, no match
		gwcovStep{useExit: true, exit: 1},               // addCmd (policy rule) fails
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.SetupPeerRouting(context.Background(), 22, "ns22", []string{"wg-server0"}); err != nil {
		t.Errorf("expected nil error (policy-rule failure per-interface is non-fatal), got %v", err)
	}
}

// ---------------------------------------------------------------------------
// deletePolicyRule / DeletePeerRouting
// ---------------------------------------------------------------------------

func TestGwcovDeletePolicyRule_Success(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.deletePolicyRule(context.Background(), 1300); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGwcovDeletePolicyRule_Fails(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{useExit: true, exit: 1}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.deletePolicyRule(context.Background(), 1301); err == nil {
		t.Error("expected error")
	}
}

func TestGwcovDeletePeerRouting_AlwaysNilEvenOnSubErrors(t *testing.T) {
	// Both deletePolicyRule and the flush command fail; DeletePeerRouting
	// only logs these and always returns nil.
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(
		gwcovStep{useExit: true, exit: 1},
		gwcovStep{useExit: true, exit: 1},
	))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.DeletePeerRouting(context.Background(), 30); err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestGwcovDeletePeerRouting_Success(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{}, gwcovStep{}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if err := m.DeletePeerRouting(context.Background(), 31); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// ---------------------------------------------------------------------------
// ListActivePolicyRules
// ---------------------------------------------------------------------------

func TestGwcovListActivePolicyRules_Success(t *testing.T) {
	out := "1000: from all lookup overlay_peer_5\n" +
		"0: from all lookup local\n" +
		"32766: from all table 254 priority 32766\n"
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{stdout: out}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	rules, err := m.ListActivePolicyRules(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rules) != 2 {
		t.Errorf("expected 2 matching rules, got %d (%v)", len(rules), rules)
	}
}

func TestGwcovListActivePolicyRules_Error(t *testing.T) {
	gwcovSwapExecCommandContext(t, gwcovExecCtxSeq(gwcovStep{useExit: true, exit: 1}))
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if _, err := m.ListActivePolicyRules(context.Background()); err == nil {
		t.Error("expected error")
	}
}

// ---------------------------------------------------------------------------
// UpdateRoutingPolicyForInterface (DB-backed)
// ---------------------------------------------------------------------------

func TestGwcovUpdateRoutingPolicyForInterface_GetInterfaceNameError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	// No expectations registered -> the repository query fails immediately.
	m := gwcovPolicyRoutingManager(func() *sql.DB { return db })
	if err := m.UpdateRoutingPolicyForInterface(context.Background(), 5, 50); err == nil {
		t.Error("expected error from GetInterfaceName failure")
	} else if !strings.Contains(err.Error(), "failed to get interface") {
		t.Errorf("unexpected error message: %v", err)
	}
}

// ---------------------------------------------------------------------------
// GetPeerRoutingTable / GetPeerRoutingPriority
// ---------------------------------------------------------------------------

func TestGwcovGetPeerRoutingTableAndPriority(t *testing.T) {
	m := gwcovPolicyRoutingManager(gwcovNilGetDB)
	if got := m.GetPeerRoutingTable(7); got != 107 {
		t.Errorf("GetPeerRoutingTable(7) = %d, want 107", got)
	}
	if got := m.GetPeerRoutingPriority(7); got != 1007 {
		t.Errorf("GetPeerRoutingPriority(7) = %d, want 1007", got)
	}
}
