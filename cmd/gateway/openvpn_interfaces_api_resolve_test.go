package main

// Coverage tests for resolveOpenVPNPushDNS (Phase F-184).
//
// This helper ensures CoreDNS is always pushed first to OpenVPN
// clients so internal domains resolve. Then explicit push_dns
// values append behind, deduplicated against agentDNSIP.

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// CONTRACT PIN: when dbManager is nil, the helper falls through to
// the no-agent-DNS branch and just returns the supplied pushDNS
// list verbatim. Pin no-panic on the bootstrap path.
func TestResolveOpenVPNPushDNS_NilDBManagerReturnsPushDNS(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: nil}
	got := g.resolveOpenVPNPushDNS(context.Background(),
		[]string{"1.1.1.1", "8.8.8.8"}, "agent-1")
	if len(got) != 2 || got[0] != "1.1.1.1" || got[1] != "8.8.8.8" {
		t.Errorf("got %v want [1.1.1.1 8.8.8.8]", got)
	}
}

// CONTRACT PIN: the agent's DNS IP MUST come FIRST in the result.
// Without this, OpenVPN clients would try to resolve internal
// domains via the upstream resolver and get NXDOMAIN.
func TestResolveOpenVPNPushDNS_AgentDNSFirst(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT dns_ipv4_primary FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow("10.100.10.150"))

	got := gw.resolveOpenVPNPushDNS(context.Background(),
		[]string{"1.1.1.1", "8.8.8.8"}, "agent-1")
	if len(got) < 1 || got[0] != "10.100.10.150" {
		t.Errorf("agent DNS must be first, got %v", got)
	}
}

// CONTRACT PIN: agentDNSIP MUST be deduplicated from pushDNS. If
// the admin explicitly configured the agent's DNS IP in push_dns,
// it would appear twice without this guard, which OpenVPN tolerates
// but is operator-confusing.
func TestResolveOpenVPNPushDNS_DeduplicatesAgentDNS(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT dns_ipv4_primary FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow("10.100.10.150"))

	// pushDNS has the agent DNS already — must not be doubled.
	got := gw.resolveOpenVPNPushDNS(context.Background(),
		[]string{"10.100.10.150", "1.1.1.1"}, "agent-1")
	count := 0
	for _, dns := range got {
		if dns == "10.100.10.150" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("agent DNS appears %d times, want 1: %v", count, got)
	}
}

// CONTRACT PIN: when the DB lookup returns no rows / NULL,
// agentDNSIP stays empty and the helper returns the pushDNS list
// unchanged (no leading CoreDNS).
func TestResolveOpenVPNPushDNS_DBNullStaysEmpty(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT dns_ipv4_primary FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow(nil))

	got := gw.resolveOpenVPNPushDNS(context.Background(),
		[]string{"1.1.1.1"}, "agent-1")
	if len(got) != 1 || got[0] != "1.1.1.1" {
		t.Errorf("got %v want [1.1.1.1]", got)
	}
}

// CONTRACT PIN: empty pushDNS + agent DNS present -> single-entry
// result. The agent's CoreDNS handles everything via its own
// upstream chain.
func TestResolveOpenVPNPushDNS_EmptyPushDNSWithAgentDNS(t *testing.T) {
	t.Parallel()
	gw, mock := gwWithMockDB(t)
	mock.ExpectQuery("SELECT dns_ipv4_primary FROM agent_configurations").
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"dns_ipv4_primary"}).AddRow("10.100.10.150"))

	got := gw.resolveOpenVPNPushDNS(context.Background(), nil, "agent-1")
	if len(got) != 1 || got[0] != "10.100.10.150" {
		t.Errorf("got %v want [10.100.10.150]", got)
	}
}
