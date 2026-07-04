package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/hoep/privycs/internal/version"
)

// ----------------------------------------------------------------------------
// cn3Exit / cn3RunExpectExit are defined once in daemoncmd_enrollv2_cn3_test.go
// (same package) and reused here -- do not redeclare them in this file.
// ----------------------------------------------------------------------------

// cn3udeClearState wipes any enrollment left behind by other tests so each
// test in this file starts from a known "not enrolled" baseline, then
// restores nothing (tests that need enrollment write their own state and
// clean it up via t.Cleanup).
func cn3udeClearState(t *testing.T) {
	t.Helper()
	if err := ClearState(); err != nil {
		t.Fatalf("ClearState: %v", err)
	}
}

// cn3udeSaveEnrolledWireGuard writes a minimal, valid enrollment (state +
// wg-config) so cmdUp/cmdDown get past their HasEnrollment/LoadState/
// LoadEnrolledConfig guards. AllowedIPs is deliberately split-tunnel so
// WriteWireGuardConf never calls generateRoutePreservation (which shells out
// via execCommand to detect local routes).
func cn3udeSaveEnrolledWireGuard(t *testing.T) {
	t.Helper()
	state := &ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "cn3ude-agent",
		PeerID:     101,
		InterfName: "privycs0",
	}
	if err := SaveState(state); err != nil {
		t.Fatalf("SaveState: %v", err)
	}

	cfg := &EnrolledConfig{}
	cfg.Interface.PrivateKey = "privkey"
	cfg.Interface.Address = "10.9.0.2/32"
	cfg.Peer.PublicKey = "pubkey"
	cfg.Peer.Endpoint = "vpn.example.com:51820"
	cfg.Peer.AllowedIPs = "10.9.0.0/24"
	if err := SaveEnrolledConfig(cfg); err != nil {
		t.Fatalf("SaveEnrolledConfig: %v", err)
	}

	t.Cleanup(func() { _ = ClearState() })
}

// ----------------------------------------------------------------------------
// cmdUp (main.go)
// ----------------------------------------------------------------------------

// TestCN3CmdUp_NotEnrolledExits1 exercises cmdUp's first guard: no
// enrollment state on disk at all.
func TestCN3CmdUp_NotEnrolledExits1(t *testing.T) {
	cn3udeClearState(t)

	got := cn3RunExpectExit(t, func() { cmdUp(nil) })
	if got != 1 {
		t.Fatalf("cmdUp() exit code = %d, want 1 (not enrolled)", got)
	}
}

// TestCN3CmdUp_CorruptStateExits1 exercises the "Failed to load state"
// branch: connect.json exists (so HasEnrollment() is true) but is not valid
// JSON, so LoadState() fails.
func TestCN3CmdUp_CorruptStateExits1(t *testing.T) {
	cn3udeClearState(t)
	if err := os.WriteFile(statePath("connect.json"), []byte("{not valid json"), 0600); err != nil {
		t.Fatalf("failed to write corrupt state: %v", err)
	}
	t.Cleanup(func() { _ = ClearState() })

	got := cn3RunExpectExit(t, func() { cmdUp(nil) })
	if got != 1 {
		t.Fatalf("cmdUp() exit code = %d, want 1 (corrupt state)", got)
	}
}

// TestCN3CmdUp_MissingConfigExits1 exercises the "Failed to load config"
// branch: valid enrollment state exists, but wg-config.json is absent, so
// LoadEnrolledConfig() fails.
func TestCN3CmdUp_MissingConfigExits1(t *testing.T) {
	cn3udeClearState(t)
	state := &ConnectState{
		GatewayURL: "https://vpn.example.com",
		AgentID:    "cn3ude-noconfig",
		PeerID:     102,
		InterfName: "privycs0",
	}
	if err := SaveState(state); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	t.Cleanup(func() { _ = ClearState() })

	got := cn3RunExpectExit(t, func() { cmdUp(nil) })
	if got != 1 {
		t.Fatalf("cmdUp() exit code = %d, want 1 (missing enrolled config)", got)
	}
}

// TestCN3CmdUp_WireGuardUpFailsNotRootExits1 exercises the "Failed to bring
// up WireGuard" branch. WireGuardUp() checks isRoot() before ever touching
// execCommand, so on a non-root test process it fails deterministically
// regardless of the (defensively) mocked exec backend. Skips itself when the
// test binary happens to run as root, since then WireGuardUp would proceed
// to a real exec.LookPath("wg-quick") call this test does not control.
func TestCN3CmdUp_WireGuardUpFailsNotRootExits1(t *testing.T) {
	if isRoot() {
		t.Skip("running as root: WireGuardUp's isRoot() guard is not reachable, skipping")
	}

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	cn3udeClearState(t)
	cn3udeSaveEnrolledWireGuard(t)

	got := cn3RunExpectExit(t, func() { cmdUp(nil) })
	if got != 1 {
		t.Fatalf("cmdUp() exit code = %d, want 1 (WireGuardUp fails without root)", got)
	}
}

// TestCN3CmdUp_SuccessRoot exercises the full success path of cmdUp: valid
// enrollment, mocked execCommand for "wg-quick up", and no os.Exit call at
// all. WireGuardUp additionally requires isRoot() AND a real
// exec.LookPath("wg-quick") to succeed (the LookPath call is not mediated by
// the execCommand seam), so this test only runs when both conditions are
// met; it self-skips otherwise rather than risk touching a real interface.
func TestCN3CmdUp_SuccessRoot(t *testing.T) {
	if !isRoot() {
		t.Skip("requires root: WireGuardUp's isRoot() guard blocks the success path otherwise")
	}
	if _, err := exec.LookPath("wg-quick"); err != nil {
		t.Skip("wg-quick not found in PATH: WireGuardUp would fail before reaching execCommand")
	}

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("true")
	}

	cn3udeClearState(t)
	cn3udeSaveEnrolledWireGuard(t)

	got := cn3RunExpectExit(t, func() { cmdUp(nil) })
	if got != -1 {
		t.Fatalf("cmdUp() exit code = %d, want no exit (success)", got)
	}

	state, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState after cmdUp: %v", err)
	}
	if state.LastConnect.IsZero() {
		t.Error("expected LastConnect to be updated on successful cmdUp")
	}
}

// ----------------------------------------------------------------------------
// cmdDown (main.go)
// ----------------------------------------------------------------------------

// TestCN3CmdDown_NotEnrolledExits1 exercises cmdDown's first guard: no
// enrollment state on disk at all.
func TestCN3CmdDown_NotEnrolledExits1(t *testing.T) {
	cn3udeClearState(t)

	got := cn3RunExpectExit(t, func() { cmdDown(nil) })
	if got != 1 {
		t.Fatalf("cmdDown() exit code = %d, want 1 (not enrolled)", got)
	}
}

// TestCN3CmdDown_CorruptStateExits1 exercises the "Failed to load state"
// branch of cmdDown: connect.json exists but is not valid JSON.
func TestCN3CmdDown_CorruptStateExits1(t *testing.T) {
	cn3udeClearState(t)
	if err := os.WriteFile(statePath("connect.json"), []byte("{not valid json"), 0600); err != nil {
		t.Fatalf("failed to write corrupt state: %v", err)
	}
	t.Cleanup(func() { _ = ClearState() })

	got := cn3RunExpectExit(t, func() { cmdDown(nil) })
	if got != 1 {
		t.Fatalf("cmdDown() exit code = %d, want 1 (corrupt state)", got)
	}
}

// TestCN3CmdDown_WireGuardDownFailsNotRootExits1 exercises the "Failed to
// bring down WireGuard" branch. WireGuardDown() checks isRoot() before
// touching execCommand and returns an error in that case (unlike a real
// wg-quick failure, which it only warns about), so on a non-root test
// process this is the one deterministic way to reach cmdDown's os.Exit(1).
// Skips on a root test process, mirroring the precedent in
// main_cmds_cncov2_test.go's cmdDown success test.
func TestCN3CmdDown_WireGuardDownFailsNotRootExits1(t *testing.T) {
	if isRoot() {
		t.Skip("running as root: WireGuardDown's isRoot() guard is not reachable, skipping")
	}

	origExec := execCommand
	t.Cleanup(func() { execCommand = origExec })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	}

	cn3udeClearState(t)
	cn3udeSaveEnrolledWireGuard(t)

	got := cn3RunExpectExit(t, func() { cmdDown(nil) })
	if got != 1 {
		t.Fatalf("cmdDown() exit code = %d, want 1 (WireGuardDown fails without root)", got)
	}
}

// ----------------------------------------------------------------------------
// cmdEnroll (main.go)
// ----------------------------------------------------------------------------

// TestCN3CmdEnroll_BadArgsExits1 exercises the usage-guard branch: fewer
// than the required two positional args (gateway-url, token).
func TestCN3CmdEnroll_BadArgsExits1(t *testing.T) {
	got := cn3RunExpectExit(t, func() { cmdEnroll([]string{"only-one-arg"}) })
	if got != 1 {
		t.Fatalf("cmdEnroll() exit code = %d, want 1 (missing token arg)", got)
	}
}

// TestCN3CmdEnroll_NoArgsExits1 exercises the same usage guard with zero
// positional args.
func TestCN3CmdEnroll_NoArgsExits1(t *testing.T) {
	got := cn3RunExpectExit(t, func() { cmdEnroll(nil) })
	if got != 1 {
		t.Fatalf("cmdEnroll() exit code = %d, want 1 (no args)", got)
	}
}

// TestCN3CmdEnroll_AlreadyEnrolledExits1 exercises the "already enrolled"
// guard: HasEnrollment() is true, so cmdEnroll must exit before ever
// attempting a network call.
func TestCN3CmdEnroll_AlreadyEnrolledExits1(t *testing.T) {
	cn3udeClearState(t)
	cn3udeSaveEnrolledWireGuard(t)

	got := cn3RunExpectExit(t, func() { cmdEnroll([]string{"https://vpn.example.com", "sometoken"}) })
	if got != 1 {
		t.Fatalf("cmdEnroll() exit code = %d, want 1 (already enrolled)", got)
	}
}

// TestCN3CmdEnroll_RunEnrollFailsExits1 exercises the "Enrollment failed"
// branch: not currently enrolled, but the gateway rejects the enrollment
// request over a real (httptest) HTTP round trip.
func TestCN3CmdEnroll_RunEnrollFailsExits1(t *testing.T) {
	cn3udeClearState(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		resp := enrollmentResponse{Success: false, Error: "invalid token"}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	got := cn3RunExpectExit(t, func() { cmdEnroll([]string{srv.URL, "bad-token"}) })
	if got != 1 {
		t.Fatalf("cmdEnroll() exit code = %d, want 1 (gateway rejected enrollment)", got)
	}
}

// TestCN3CmdEnroll_Success exercises the full success path: not enrolled,
// gateway accepts, RunEnroll persists state/config, and cmdEnroll returns
// without ever calling osExit. AllowedIPs is split-tunnel so
// WriteWireGuardConf never shells out via execCommand.
func TestCN3CmdEnroll_Success(t *testing.T) {
	cn3udeClearState(t)
	t.Cleanup(func() { _ = ClearState() })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody enrollmentRequest
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		if reqBody.Token != "good-token" {
			t.Errorf("unexpected token sent: %q", reqBody.Token)
		}

		resp := enrollmentResponse{
			Success: true,
			PeerID:  55,
			AgentID: "cn3ude-enroll-agent",
		}
		resp.Config.Interface.PrivateKey = "privkey"
		resp.Config.Interface.Address = "10.9.1.2/32"
		resp.Config.Peer.PublicKey = "pubkey"
		resp.Config.Peer.Endpoint = "vpn.example.com:51820"
		resp.Config.Peer.AllowedIPs = "10.9.1.0/24"
		resp.JWTToken = "jwt-cn3ude"

		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	got := cn3RunExpectExit(t, func() { cmdEnroll([]string{srv.URL, "good-token"}) })
	if got != -1 {
		t.Fatalf("cmdEnroll() exit code = %d, want no exit (success)", got)
	}

	if !HasEnrollment() {
		t.Fatal("expected HasEnrollment()==true after successful cmdEnroll")
	}
	state, err := LoadState()
	if err != nil {
		t.Fatalf("LoadState after cmdEnroll: %v", err)
	}
	if state.AgentID != "cn3ude-enroll-agent" || state.PeerID != 55 {
		t.Errorf("unexpected saved state: %+v", state)
	}

	// Sanity: version package is linked (used indirectly via cmdEnroll ->
	// RunEnroll -> version.GetVersionString()).
	_ = version.Version
}
