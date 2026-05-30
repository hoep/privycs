package main

// Coverage tests for buildOpenVPNCCDIPv6Fields (Phase F-206).
//
// This is the OpenVPN equivalent of derivePerClientIPv6 from
// the WireGuard backfill — turns a client's IPv4 last octet
// into a deterministic per-client IPv6 within the interface's
// pool. Pin every reject branch and the happy path.

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// CONTRACT PIN: empty IPv4 short-circuits to empty map. The agent
// treats empty as "skip IPv6 CCD"; without this guard the function
// would still hit the DB needlessly.
func TestBuildOpenVPNCCDIPv6Fields_EmptyIPv4(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	got := g.buildOpenVPNCCDIPv6Fields(context.Background(), 1, "")
	if len(got) != 0 {
		t.Errorf("empty IPv4 must yield empty map, got %v", got)
	}
}

// CONTRACT PIN: when the interface has no server_network_ipv6
// configured, the function returns empty (the caller silently
// skips IPv6 CCD).
func TestBuildOpenVPNCCDIPv6Fields_NoIPv6InDB(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT COALESCE.*FROM openvpn_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"v6"}).AddRow(""))

	got := gw.buildOpenVPNCCDIPv6Fields(context.Background(), 1, "10.0.0.42")
	if len(got) != 0 {
		t.Errorf("no IPv6 must yield empty map, got %v", got)
	}
}

// CONTRACT PIN: invalid CIDR / IPv4 in the server_network_ipv6
// column yields empty. The caller must never see partial data.
func TestBuildOpenVPNCCDIPv6Fields_InvalidServerCIDR(t *testing.T) {
	t.Parallel()
	for _, srv := range []string{"not-a-cidr", "10.0.0.0/24"} {
		gw, mock := gwWithMockDB(t)
		mock.ExpectQuery("SELECT COALESCE.*FROM openvpn_interfaces").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{"v6"}).AddRow(srv))

		got := gw.buildOpenVPNCCDIPv6Fields(context.Background(), 1, "10.0.0.42")
		if len(got) != 0 {
			t.Errorf("server=%q must yield empty map, got %v", srv, got)
		}
	}
}

// CONTRACT PIN: malformed IPv4 client address (wrong dot count or
// out-of-range last octet) yields empty.
func TestBuildOpenVPNCCDIPv6Fields_MalformedIPv4(t *testing.T) {
	t.Parallel()
	cases := []string{"10.0.0", "10.0.0.0", "10.0.0.255", "10.0.0.abc"}
	for _, ipv4 := range cases {
		gw, mock := gwWithMockDB(t)
		mock.ExpectQuery("SELECT COALESCE.*FROM openvpn_interfaces").
			WithArgs(1).
			WillReturnRows(sqlmock.NewRows([]string{"v6"}).AddRow("fd00::/64"))

		got := gw.buildOpenVPNCCDIPv6Fields(context.Background(), 1, ipv4)
		if len(got) != 0 {
			t.Errorf("malformed IPv4 %q must yield empty map, got %v", ipv4, got)
		}
	}
}

// CONTRACT PIN: happy path emits both assigned_ipv6 (CIDR form)
// and server_ipv6 (bare address). Pin the keys + the IPv6
// derivation logic.
func TestBuildOpenVPNCCDIPv6Fields_HappyPath(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT COALESCE.*FROM openvpn_interfaces").
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"v6"}).AddRow("fd00::1/64"))

	got := gw.buildOpenVPNCCDIPv6Fields(context.Background(), 1, "10.0.0.42")
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %d (%v)", len(got), got)
	}
	if _, ok := got["assigned_ipv6"]; !ok {
		t.Error("assigned_ipv6 missing")
	}
	if _, ok := got["server_ipv6"]; !ok {
		t.Error("server_ipv6 missing")
	}
	// assigned_ipv6 must have CIDR form.
	if !strings.Contains(got["assigned_ipv6"], "/") {
		t.Errorf("assigned_ipv6 not CIDR form: %q", got["assigned_ipv6"])
	}
	// server_ipv6 must NOT have CIDR form.
	if strings.Contains(got["server_ipv6"], "/") {
		t.Errorf("server_ipv6 must be bare addr: %q", got["server_ipv6"])
	}
}
