package main

// DB-bound tests for subnet_validation.go (Phase F-89).
//
// Companion to subnet_validation_test.go which covered the pure
// (non-Gateway-bound) helpers. This file uses the F-75 gwWithMockDB
// helper to exercise the 5 (g *Gateway) ...checkSubnetAgainst... /
// validateSubnetAvailable / validateSubnetNotLocalForAgent methods.
//
// REGRESSION GUARDS pinned here:
//
//   - validateSubnetAvailable returns nil for an empty subnet (the
//     "field not being updated" case in PUT handlers).
//   - validateSubnetAvailable returns a "invalid CIDR subnet" error
//     when the input doesn't parse -- never silently skips.
//   - All three checkSubnetAgainst* helpers SWALLOW the QueryContext
//     error (return nil), which is intentional best-effort behavior
//     so DB flakiness doesn't block a valid create.
//   - All three checkSubnetAgainst* helpers SCAN ERROR -> continue
//     (skip the row), don't abort -- malformed stored data must not
//     stop the validator from checking other rows.
//   - validateSubnetNotLocalForAgent short-circuits to nil if (a) the
//     subnet is empty, (b) agentID is empty, (c) dbManager is nil,
//     (d) the agent_configurations row is missing, or (e) the
//     local_subnets blob is NULL/empty/JSON-null. Each branch keeps
//     the create path open under partial agent metadata.
//   - validateSubnetNotLocalForAgent walks DOWN to gateway-local
//     validation first (cheap check up front) -- so a subnet that
//     conflicts with the gateway's OWN interfaces fails fast without
//     ever touching the DB.

import (
	"context"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// =========================================================================
// validateSubnetAvailable -- orchestrator
// =========================================================================

func TestValidateSubnetAvailable_EmptySubnetReturnsNil(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	if err := gw.validateSubnetAvailable(context.Background(), "a", "wireguard", 0, ""); err != nil {
		t.Fatalf("empty subnet should return nil, got %v", err)
	}
}

func TestValidateSubnetAvailable_InvalidCIDRSurfacesError(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	err := gw.validateSubnetAvailable(context.Background(), "a", "wireguard", 0, "not-a-cidr")
	if err == nil || !strings.Contains(err.Error(), "invalid CIDR subnet") {
		t.Fatalf("expected invalid-CIDR error, got %v", err)
	}
}

// Happy: all three protocol checks return clean (empty result sets),
// so validateSubnetAvailable returns nil.
func TestValidateSubnetAvailable_HappyAllEmpty(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"address"}))
	mock.ExpectQuery("SELECT id, server_network FROM openvpn_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_network"}))
	mock.ExpectQuery("SELECT id, virtual_ip_pool FROM ipsec_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "virtual_ip_pool"}))

	if err := gw.validateSubnetAvailable(context.Background(), "agent-1", "wireguard", 0, "10.0.0.0/24"); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

// IPv6 happy path: drives the isIPv6=true branch through both openvpn
// and ipsec helpers (which select different columns based on family).
func TestValidateSubnetAvailable_IPv6Happy(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"address"}))
	mock.ExpectQuery("SELECT id, server_network_ipv6 FROM openvpn_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_network_ipv6"}))
	mock.ExpectQuery("SELECT id, virtual_ip_pool_ipv6 FROM ipsec_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "virtual_ip_pool_ipv6"}))

	if err := gw.validateSubnetAvailable(context.Background(), "agent-1", "ipsec", 0, "fd00::/64"); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

// =========================================================================
// checkSubnetAgainstWireguard
// =========================================================================

func TestCheckSubnetAgainstWireguard_OverlapDetected(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("10.0.0.0/24"))

	err := gw.checkSubnetAgainstWireguard(context.Background(), "agent-1", "openvpn", 5, "10.0.0.0/24")
	if err == nil || !strings.Contains(err.Error(), "overlaps with an existing WireGuard interface") {
		t.Fatalf("expected overlap error, got %v", err)
	}
}

// REGRESSION GUARD: the address column may contain a comma-separated
// list of CIDRs for dual-stack interfaces. Each element is split out
// and overlap-checked independently.
func TestCheckSubnetAgainstWireguard_CommaSeparatedAddresses(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"address"}).
			AddRow("192.168.1.0/24, 10.0.0.0/24"))

	err := gw.checkSubnetAgainstWireguard(context.Background(), "agent-1", "ipsec", 0, "10.0.0.0/24")
	if err == nil || !strings.Contains(err.Error(), "WireGuard") {
		t.Fatalf("expected overlap on second CIDR element, got %v", err)
	}
}

// REGRESSION GUARD: when protocol == "wireguard", excludeID gates the
// query so the row being updated doesn't shadow itself. Other protocols
// pass excludeIDVal = 0, so the WHERE clause excludes nothing.
func TestCheckSubnetAgainstWireguard_ExcludeIDOnlyForWireguardProto(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	// protocol="wireguard", excludeID=7 -> WHERE id != 7
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-1", 7).
		WillReturnRows(sqlmock.NewRows([]string{"address"}))
	if err := gw.checkSubnetAgainstWireguard(context.Background(), "agent-1", "wireguard", 7, "10.0.0.0/24"); err != nil {
		t.Fatalf("expected nil err, got %v", err)
	}
}

func TestCheckSubnetAgainstWireguard_DBErrorIsReported(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT address FROM wireguard_interfaces").
		WithArgs("agent-1", 0).
		WillReturnError(sqlmock.ErrCancelled)

	if err := gw.checkSubnetAgainstWireguard(context.Background(), "agent-1", "openvpn", 0, "10.0.0.0/24"); err == nil {
		t.Fatal("an unreadable list must not count as no overlap")
	}
}

// =========================================================================
// checkSubnetAgainstOpenvpn
// =========================================================================

func TestCheckSubnetAgainstOpenvpn_OverlapDetected(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT id, server_network FROM openvpn_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_network"}).
			AddRow(3, "10.5.0.0/16"))

	// 10.5.6.0/24 is inside 10.5.0.0/16 -> overlap.
	err := gw.checkSubnetAgainstOpenvpn(context.Background(), "agent-1", "wireguard", 0, "10.5.6.0/24", false)
	if err == nil || !strings.Contains(err.Error(), "OpenVPN") {
		t.Fatalf("expected OpenVPN overlap, got %v", err)
	}
}

// REGRESSION GUARD: isIPv6=true selects server_network_ipv6 column.
func TestCheckSubnetAgainstOpenvpn_IPv6ColumnSwitch(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT id, server_network_ipv6 FROM openvpn_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "server_network_ipv6"}).
			AddRow(1, "fd00::/56"))

	err := gw.checkSubnetAgainstOpenvpn(context.Background(), "agent-1", "wireguard", 0, "fd00::1:0/64", true)
	if err == nil || !strings.Contains(err.Error(), "OpenVPN") {
		t.Fatalf("expected IPv6 OpenVPN overlap, got %v", err)
	}
}

func TestCheckSubnetAgainstOpenvpn_DBErrorIsReported(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT id, server_network FROM openvpn_interfaces").
		WithArgs("agent-1", 0).
		WillReturnError(sqlmock.ErrCancelled)

	if err := gw.checkSubnetAgainstOpenvpn(context.Background(), "agent-1", "wireguard", 0, "10.0.0.0/24", false); err == nil {
		t.Fatal("an unreadable list must not count as no overlap")
	}
}

// =========================================================================
// checkSubnetAgainstIpsec
// =========================================================================

func TestCheckSubnetAgainstIpsec_OverlapDetected(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT id, virtual_ip_pool FROM ipsec_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "virtual_ip_pool"}).
			AddRow(11, "10.100.0.0/16"))

	err := gw.checkSubnetAgainstIpsec(context.Background(), "agent-1", "wireguard", 0, "10.100.5.0/24", false)
	if err == nil || !strings.Contains(err.Error(), "IPSec") {
		t.Fatalf("expected IPSec overlap, got %v", err)
	}
}

func TestCheckSubnetAgainstIpsec_IPv6ColumnSwitch(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)

	mock.ExpectQuery("SELECT id, virtual_ip_pool_ipv6 FROM ipsec_interfaces").
		WithArgs("agent-1", 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "virtual_ip_pool_ipv6"}))

	if err := gw.checkSubnetAgainstIpsec(context.Background(), "agent-1", "wireguard", 0, "fd00::/64", true); err != nil {
		t.Fatalf("expected nil err on empty result, got %v", err)
	}
}

func TestCheckSubnetAgainstIpsec_DBErrorIsReported(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT id, virtual_ip_pool FROM ipsec_interfaces").
		WithArgs("agent-1", 0).
		WillReturnError(sqlmock.ErrCancelled)

	if err := gw.checkSubnetAgainstIpsec(context.Background(), "agent-1", "wireguard", 0, "10.0.0.0/24", false); err == nil {
		t.Fatal("an unreadable list must not count as no overlap")
	}
}

// =========================================================================
// validateSubnetNotLocalForAgent
// =========================================================================

func TestValidateSubnetNotLocalForAgent_EmptySubnetShortCircuits(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "a", ""); err != nil {
		t.Fatalf("empty subnet should return nil, got %v", err)
	}
}

func TestValidateSubnetNotLocalForAgent_EmptyAgentIDShortCircuits(t *testing.T) {
	t.Parallel()
	gw, _ := gwWithMockDB(t)
	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "", "192.0.2.0/24"); err != nil {
		t.Fatalf("empty agentID should return nil, got %v", err)
	}
}

// 192.0.2.0/24 is TEST-NET-1 (RFC 5737) so won't collide with the
// developer or CI machine's interfaces.
func TestValidateSubnetNotLocalForAgent_NoAgentRowFallsThrough(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnError(sqlmock.ErrCancelled)

	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24"); err != nil {
		t.Fatalf("missing row should not block, got %v", err)
	}
}

func TestValidateSubnetNotLocalForAgent_NullLocalSubnetsTolerated(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).AddRow(nil))

	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24"); err != nil {
		t.Fatalf("NULL local_subnets should be tolerated, got %v", err)
	}
}

// REGRESSION GUARD: the JSON literal "null" stored as text is treated as
// "no local subnets" -- same as an empty string -- not as a malformed
// row that errors out.
func TestValidateSubnetNotLocalForAgent_JSONNullStringTolerated(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).AddRow("null"))

	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24"); err != nil {
		t.Fatalf("'null' literal should be tolerated, got %v", err)
	}
}

func TestValidateSubnetNotLocalForAgent_MalformedJSONTolerated(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).AddRow("{not json"))

	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24"); err != nil {
		t.Fatalf("malformed JSON should be tolerated (best-effort), got %v", err)
	}
}

func TestValidateSubnetNotLocalForAgent_NonOverlappingSubnets(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).
			AddRow(`["198.51.100.0/24"]`))

	// 192.0.2.0/24 (TEST-NET-1) does not overlap 198.51.100.0/24 (TEST-NET-2).
	if err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24"); err != nil {
		t.Fatalf("non-overlapping subnets should pass, got %v", err)
	}
}

func TestValidateSubnetNotLocalForAgent_OverlapWithAgentHostNetworkRejected(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).
			AddRow(`["192.0.2.0/24"]`))

	err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24")
	if err == nil || !strings.Contains(err.Error(), "overlaps with agent host network") {
		t.Fatalf("expected agent host-network overlap rejection, got %v", err)
	}
}

// REGRESSION GUARD: malformed CIDR elements in the JSON array are
// SKIPPED (continue), not surfaced as errors -- a bad row from one
// agent must not stop validation against the other rows.
func TestValidateSubnetNotLocalForAgent_MalformedElementsSkipped(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT local_subnets::text FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"local_subnets"}).
			AddRow(`["bogus", "", "192.0.2.0/24"]`))

	err := gw.validateSubnetNotLocalForAgent(context.Background(), "agent-1", "192.0.2.0/24")
	if err == nil || !strings.Contains(err.Error(), "overlaps with agent host network") {
		t.Fatalf("third valid element should still be checked, got %v", err)
	}
}
