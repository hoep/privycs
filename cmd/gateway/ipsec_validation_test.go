package main

// Coverage tests for ipsec_validation.go (Phase F-90).
//
// REGRESSION GUARDS pinned here:
//
//   - validateIPSecSanity tolerates the "%any" wildcard and empty
//     entries in remote_addrs (road-warrior pattern).
//   - validateIPSecSanity rejects loopback variants (localhost,
//     127.0.0.1, ::1) as self-loops.
//   - validateIPSecSanity is case-insensitive for self-host matching
//     (LowerCases both sides before comparison).
//   - identity-collision check is skipped when EITHER ID is empty
//     -- callers may pass partial configs during validation chains.
//   - The catastrophic catch-all-trap check fires ONLY for
//     roadwarrior/overlay_clients/overlay_providers interface types,
//     and ONLY when start_action is "trap" (or empty, which defaults
//     to "trap" at the agent). For other types or other start
//     actions, even a full-wildcard remote_ts is allowed -- the kernel
//     bug from 2026-04-17 only manifests on the trap+catch-all combo.
//   - "remote_ts contains 'dynamic'" is the documented escape hatch:
//     even with a 0.0.0.0/0 entry alongside, dynamic causes per-client
//     policy installation and the check passes.
//   - gatewaySelfHosts always returns a non-empty slice on a normal
//     host (os.Hostname always works) and respects GATEWAY_HOSTNAME
//     / GATEWAY_PUBLIC_IP env injection.
//   - validateIPSecPortAvailable propagates a conflict on the
//     primary IKE port without ever checking NAT-T.
//   - When listenPort == 4500 (unusual but valid), the explicit
//     NAT-T check is skipped to avoid double-counting.
//   - When the IKE port is free but 4500 is taken, the error wraps
//     with the "IPSec NAT-T port 4500 is required" prefix so an
//     operator can tell which port collided.
//   - logIPSecValidationFailure is fire-and-forget; pinned as a
//     smoke test that it doesn't panic on a nil error or empty
//     strings.

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// =========================================================================
// validateIPSecSanity
// =========================================================================

func TestValidateIPSecSanity_HappyMinimal(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "site-to-site",
		RemoteAddrs:   []string{"203.0.113.5"},
	}
	if err := gw.validateIPSecSanity(context.Background(), "a", in); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

// REGRESSION GUARD: %any wildcard + empty strings in remote_addrs
// are tolerated -- road-warrior pattern.
func TestValidateIPSecSanity_AllowsWildcardAndEmpty(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "roadwarrior",
		RemoteAddrs:   []string{"%any", "", "  "},
		RemoteTS:      []string{"dynamic"},
	}
	if err := gw.validateIPSecSanity(context.Background(), "a", in); err != nil {
		t.Fatalf("expected wildcard to be accepted, got %v", err)
	}
}

func TestValidateIPSecSanity_RejectsLoopbackVariants(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	for _, host := range []string{"localhost", "Localhost", "127.0.0.1", "::1"} {
		in := ipsecSanityInput{
			InterfaceType: "site-to-site",
			RemoteAddrs:   []string{host},
		}
		err := gw.validateIPSecSanity(context.Background(), "a", in)
		if err == nil || !strings.Contains(err.Error(), "self-loop") {
			t.Errorf("host=%q expected self-loop rejection, got %v", host, err)
		}
	}
}

// REGRESSION GUARD: identity-collision check is skipped when EITHER
// ID is empty -- callers may pass partial configs.
func TestValidateIPSecSanity_IdentityCollision(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "site-to-site",
		RemoteAddrs:   []string{"203.0.113.5"},
		LocalID:       "gateway.example.com",
		RemoteID:      "gateway.example.com",
	}
	err := gw.validateIPSecSanity(context.Background(), "a", in)
	if err == nil || !strings.Contains(err.Error(), "must differ") {
		t.Fatalf("expected identity collision error, got %v", err)
	}
}

func TestValidateIPSecSanity_PartialIdentitiesAllowed(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	// LocalID set, RemoteID empty -> identity check skipped.
	in := ipsecSanityInput{
		InterfaceType: "site-to-site",
		RemoteAddrs:   []string{"203.0.113.5"},
		LocalID:       "gw.example.com",
		RemoteID:      "",
	}
	if err := gw.validateIPSecSanity(context.Background(), "a", in); err != nil {
		t.Fatalf("expected partial-IDs to pass, got %v", err)
	}
}

// REGRESSION GUARD: catch-all catastrophic trap detection. The
// 2026-04-17 incident: roadwarrior + remote_ts=0.0.0.0/0 + trap
// installed a kernel xfrm policy that black-holed the entire host.
func TestValidateIPSecSanity_CatastrophicTrap_Roadwarrior(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "roadwarrior",
		RemoteAddrs:   []string{"%any"},
		RemoteTS:      []string{"0.0.0.0/0"},
		StartAction:   "trap",
	}
	err := gw.validateIPSecSanity(context.Background(), "a", in)
	if err == nil || !strings.Contains(err.Error(), "catch-all kernel xfrm") {
		t.Fatalf("expected catch-all-trap rejection, got %v", err)
	}
}

func TestValidateIPSecSanity_CatastrophicTrap_OverlayClients(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "overlay_clients",
		RemoteTS:      []string{"::/0"},
		StartAction:   "trap",
	}
	err := gw.validateIPSecSanity(context.Background(), "a", in)
	if err == nil || !strings.Contains(err.Error(), "catch-all") {
		t.Fatalf("expected catch-all-trap rejection on overlay_clients, got %v", err)
	}
}

// REGRESSION GUARD: empty StartAction defaults to "trap" at the agent
// (per the agent's buildSwanctlConfigFromRequest fallback), so the
// validator must treat empty same as "trap" to catch the case.
func TestValidateIPSecSanity_EmptyStartActionDefaultsToTrap(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "roadwarrior",
		RemoteTS:      []string{"0.0.0.0/0"},
		StartAction:   "", // agent default = trap
	}
	err := gw.validateIPSecSanity(context.Background(), "a", in)
	if err == nil || !strings.Contains(err.Error(), "catch-all") {
		t.Fatalf("expected empty-start-action to be treated as trap, got %v", err)
	}
}

// REGRESSION GUARD: "dynamic" entry alongside 0.0.0.0/0 = OK, the
// kernel installs per-client policies instead of a catch-all.
func TestValidateIPSecSanity_DynamicEscapeHatch(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "roadwarrior",
		RemoteTS:      []string{"0.0.0.0/0", "dynamic"},
		StartAction:   "trap",
	}
	if err := gw.validateIPSecSanity(context.Background(), "a", in); err != nil {
		t.Fatalf("expected dynamic to be the escape hatch, got %v", err)
	}
}

// REGRESSION GUARD: site-to-site is NOT roadwarrior-like, so even
// 0.0.0.0/0 + trap is allowed (the catch-all kernel-bug only fires
// on roadwarrior/overlay interfaces).
func TestValidateIPSecSanity_SiteToSiteAllowsWildcard(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "site-to-site",
		RemoteAddrs:   []string{"203.0.113.5"},
		RemoteTS:      []string{"0.0.0.0/0"},
		StartAction:   "trap",
	}
	if err := gw.validateIPSecSanity(context.Background(), "a", in); err != nil {
		t.Fatalf("expected site-to-site catch-all to pass, got %v", err)
	}
}

// REGRESSION GUARD: start_action=start (not trap) skips the catch-all
// check -- only trap installs the dangerous policy unprompted.
func TestValidateIPSecSanity_NonTrapStartActionSkipsCheck(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	in := ipsecSanityInput{
		InterfaceType: "roadwarrior",
		RemoteTS:      []string{"0.0.0.0/0"},
		StartAction:   "start",
	}
	if err := gw.validateIPSecSanity(context.Background(), "a", in); err != nil {
		t.Fatalf("expected non-trap to skip the check, got %v", err)
	}
}

// =========================================================================
// gatewaySelfHosts
// =========================================================================

func TestGatewaySelfHosts_Smoke(t *testing.T) {
	t.Parallel()
	hosts := gatewaySelfHosts()
	if len(hosts) == 0 {
		t.Fatal("expected at least one self-host on a normal machine")
	}
	for _, h := range hosts {
		if h != strings.ToLower(h) {
			t.Errorf("host %q should be lower-cased", h)
		}
		if strings.TrimSpace(h) != h || h == "" {
			t.Errorf("host %q should be trimmed and non-empty", h)
		}
	}
}

// REGRESSION GUARD: GATEWAY_HOSTNAME and GATEWAY_PUBLIC_IP env vars
// are added into the self-host list so operator-injected identifiers
// surface for self-loop detection.
func TestGatewaySelfHosts_EnvVarInjection(t *testing.T) {
	// NOT t.Parallel -- mutates env.
	t.Setenv("GATEWAY_HOSTNAME", "gw.example.test")
	t.Setenv("GATEWAY_PUBLIC_IP", "198.51.100.99")
	hosts := gatewaySelfHosts()
	wantHostname := "gw.example.test"
	wantIP := "198.51.100.99"
	foundHostname, foundIP := false, false
	for _, h := range hosts {
		if h == wantHostname {
			foundHostname = true
		}
		if h == wantIP {
			foundIP = true
		}
	}
	if !foundHostname {
		t.Errorf("expected GATEWAY_HOSTNAME=%q in self-hosts, got %v", wantHostname, hosts)
	}
	if !foundIP {
		t.Errorf("expected GATEWAY_PUBLIC_IP=%q in self-hosts, got %v", wantIP, hosts)
	}
}

// REGRESSION GUARD: identical env values aren't duplicated in the
// returned slice (the `seen` map de-dupes case-insensitively).
func TestGatewaySelfHosts_DeduplicatesEntries(t *testing.T) {
	// NOT t.Parallel -- mutates env.
	hostname, _ := os.Hostname()
	t.Setenv("GATEWAY_HOSTNAME", hostname)
	hosts := gatewaySelfHosts()
	count := 0
	lower := strings.ToLower(hostname)
	for _, h := range hosts {
		if h == lower {
			count++
		}
	}
	if count > 1 {
		t.Errorf("expected hostname %q to appear once, found %d times", lower, count)
	}
}

// =========================================================================
// validateIPSecPortAvailable
// =========================================================================

// Mocks the 3-table sequence performed by validatePortAvailable.
// Order: wireguard_interfaces, openvpn_interfaces, ipsec_interfaces.
func expectPortChainOK(mock sqlmock.Sqlmock, agentID string, port, excludeID int) {
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs(agentID, port, excludeID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs(agentID, port, excludeID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs(agentID, port, excludeID).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
}

func TestValidateIPSecPortAvailable_HappyDistinctPorts(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	// Primary IKE port (500) check + NAT-T port (4500) check.
	expectPortChainOK(mock, "a", 500, 0)
	expectPortChainOK(mock, "a", 4500, 0)

	if err := gw.validateIPSecPortAvailable(context.Background(), "a", 0, 500); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

func TestValidateIPSecPortAvailable_IKEPortConflict(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("a", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	err := gw.validateIPSecPortAvailable(context.Background(), "a", 0, 500)
	if err == nil {
		t.Fatal("expected IKE port conflict")
	}
	// IKE error must NOT carry the NAT-T prefix (it's the primary
	// port that conflicted, not 4500).
	if strings.Contains(err.Error(), "NAT-T port 4500") {
		t.Errorf("IKE port error should not mention NAT-T, got %v", err)
	}
}

// REGRESSION GUARD: when only port 4500 is taken, the error wraps
// with a clear "IPSec NAT-T port 4500 is required but unavailable"
// prefix so the operator can tell which port collided.
func TestValidateIPSecPortAvailable_NATTConflictWraps(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	expectPortChainOK(mock, "a", 500, 0)
	// Now the 4500 chain: wg ok, ovpn ok, ipsec conflict.
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM wireguard_interfaces`).
		WithArgs("a", 4500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_interfaces`).
		WithArgs("a", 4500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("a", 4500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	err := gw.validateIPSecPortAvailable(context.Background(), "a", 0, 500)
	if err == nil || !strings.Contains(err.Error(), "NAT-T port 4500 is required") {
		t.Fatalf("expected NAT-T wrap message, got %v", err)
	}
}

// REGRESSION GUARD: when listenPort happens to be 4500, the explicit
// secondary check is skipped (the primary check already covered it).
// Test by mocking only ONE chain.
func TestValidateIPSecPortAvailable_Port4500SkipsSecondaryCheck(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	expectPortChainOK(mock, "a", 4500, 0)
	// No second chain expected.

	if err := gw.validateIPSecPortAvailable(context.Background(), "a", 0, 4500); err != nil {
		t.Fatalf("expected nil err on port-4500-only config, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unexpected query / unmet expectation: %v", err)
	}
}

// =========================================================================
// logIPSecValidationFailure
// =========================================================================

// REGRESSION GUARD: log call is fire-and-forget. Must not panic on
// nil error or empty strings. Defensive against rare debug callers.
func TestLogIPSecValidationFailure_SmokeDoesNotPanic(t *testing.T) {
	t.Parallel()
	logIPSecValidationFailure("create", "agent-1", "ips0", errors.New("boom"))
	logIPSecValidationFailure("", "", "", nil)
}
