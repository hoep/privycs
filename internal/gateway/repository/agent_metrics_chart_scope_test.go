package repository

// Pins the two defects the /sites bar charts had, so neither can come back:
//
//	(a) CROSS-AGENT CONTAMINATION. The WireGuard history query joined
//	    wireguard_metrics_timeseries to wireguard_interfaces on interface_name
//	    ALONE. A site-to-site interface name exists on BOTH ends of the tunnel
//	    (wg_DC1_DC2_ARM lives on dev AND on edge-arm), so rows written by the
//	    REMOTE agent were attributed to this one -- the panel showed dev "2
//	    WireGuard clients" that were in fact edge-arm's and us's rows. Every join
//	    between the timeseries table and the interface table MUST also correlate
//	    agent_id. Deleting an agent_id predicate fails these tests.
//
//	(b) ASYMMETRIC COUNTING. WireGuard counted connected peers only, while
//	    OpenVPN and IPSec counted clients PLUS overlay exits. "26 OpenVPN
//	    clients" was 2 clients + 24 exits next to a WireGuard number that
//	    excluded exits altogether: three bars in one chart, three different
//	    meanings. All three legs must now count clients + overlay exits, and an
//	    exit counts on the SAME criterion everywhere (a network namespace is
//	    present), never on the flapping is_connected flag.

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// chartScopeSourceFile is the implementation these tests pin. Read as text for
// the structural audit below, because "no query in this file may join the
// timeseries table on name alone" is a property of the FILE, not of any one
// query -- a new chart query added later must obey it too.
const chartScopeSourceFile = "agent_metrics_agent_specific_sqlimpl.go"

// ============================================================================
// (a) cross-agent contamination
// ============================================================================

// GUARANTEE: the WireGuard history query correlates agent_id in BOTH places it
// touches wireguard_metrics_timeseries -- the bucket join and the "interface has
// no timeseries" NOT EXISTS probe -- and scopes the timeseries itself by the
// requested agent. Remove any one of those predicates and the SQL no longer
// matches, so this test fails.
func TestGetWGClientHistoryRows_JoinsOnAgentIDNotOnInterfaceNameAlone(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// The bucket join: interface_name AND agent_id, in either order of the two
	// equalities, but both must be there.
	mock.ExpectQuery(`(?s)FROM wireguard_metrics_timeseries wm.+` +
		`JOIN wireguard_interfaces wi\s*(?:--[^\n]*\n\s*)*` +
		`ON wi\.interface_name = wm\.interface_name\s*(?:--[^\n]*\n\s*)*` +
		`AND wi\.agent_id = wm\.agent_id.+` +
		// the timeseries side is scoped to the requested agent, which is also what
		// lets the planner use the (time DESC, agent_id) index
		`AND wm\.agent_id = \$1.+` +
		// the NOT EXISTS probe correlates agent_id too
		`NOT EXISTS.+FROM wireguard_metrics_timeseries wm\s+` +
		`WHERE wm\.interface_name = wi\.interface_name\s+` +
		`AND wm\.agent_id = wi\.agent_id`).
		WithArgs("agent-privycs-dev").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "wg_clients"}).AddRow("t", 0))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetWGClientHistoryRows(context.Background(), "agent-privycs-dev")
	if err != nil {
		t.Fatalf("GetWGClientHistoryRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("the WireGuard history query must join and filter on agent_id: %v", err)
	}
}

// GUARANTEE (structural audit): NO query in this file may compare
// wireguard_metrics_timeseries.interface_name to
// wireguard_interfaces.interface_name without also correlating agent_id. This
// covers queries that do not exist yet -- the contamination was a shape of join,
// not a single typo, and the shape is what is banned.
func TestChartQueries_NoTimeseriesJoinOnInterfaceNameWithoutAgentID(t *testing.T) {
	source, err := os.ReadFile(chartScopeSourceFile)
	if err != nil {
		t.Fatalf("read %s: %v", chartScopeSourceFile, err)
	}

	// A name-only correlation between the timeseries alias and the interface alias.
	nameJoin := regexp.MustCompile(`w[mi]\.interface_name\s*=\s*w[im]\.interface_name`)
	// The agent_id correlation that MUST accompany it.
	agentCorrelation := regexp.MustCompile(`w[mi]\.agent_id\s*=\s*w[im]\.agent_id`)

	lines := strings.Split(string(source), "\n")
	for i, line := range lines {
		if !nameJoin.MatchString(line) {
			continue
		}

		// Look ahead a few lines for the agent_id correlation: the predicate is
		// allowed to sit on the following line (join) or a couple of lines down
		// (NOT EXISTS probe), just not to be absent.
		scoped := false
		for j := i; j < len(lines) && j <= i+4; j++ {
			if agentCorrelation.MatchString(lines[j]) {
				scoped = true
				break
			}
		}
		if !scoped {
			t.Errorf("%s:%d joins the timeseries to the interfaces table on interface_name alone:\n\t%s\n"+
				"A site-to-site interface name exists on BOTH ends of the tunnel, so this attributes the remote agent's rows to this agent. Correlate agent_id.",
				chartScopeSourceFile, i+1, strings.TrimSpace(line))
		}
	}
}

// ============================================================================
// (b) the three protocols must count the SAME thing
// ============================================================================

// countingLeg describes what one protocol bar of the breakdown must contain: a
// connected-client leg and an overlay-exit leg.
type countingLeg struct {
	protocol string
	// clients: the connected end-user sessions on this agent's own interfaces
	clients *regexp.Regexp
	// exits: the overlay exit tunnels, counted by NAMESPACE PRESENCE -- the same
	// criterion for all three protocols
	exits *regexp.Regexp
}

func chartCountingLegs() []countingLeg {
	return []countingLeg{
		{
			protocol: "wireguard",
			clients: regexp.MustCompile(`(?s)COUNT\(\*\) FROM wireguard_peers wp.+` +
				`WHERE wp\.is_connected = true AND wi\.agent_id = \$1.+` +
				`AND wi\.interface_role IS DISTINCT FROM 'overlay_providers'`),
			exits: regexp.MustCompile(`(?s)COUNT\(\*\) FROM wireguard_peers wp.+` +
				`AND wi\.interface_role = 'overlay_providers'.+` +
				`AND wp\.network_namespace IS NOT NULL AND wp\.network_namespace != ''`),
		},
		{
			protocol: "openvpn",
			clients: regexp.MustCompile(`(?s)COUNT\(\*\) FROM openvpn_clients oc.+` +
				`WHERE oc\.is_connected = true AND oi\.agent_id = \$1`),
			exits: regexp.MustCompile(`(?s)COUNT\(\*\) FROM openvpn_overlay_exits ooe.+` +
				`WHERE ooe\.network_namespace IS NOT NULL AND ooe\.network_namespace != ''.+` +
				`AND oop\.agent_id = \$1`),
		},
		{
			protocol: "ipsec",
			clients: regexp.MustCompile(`(?s)COUNT\(\*\) FROM ipsec_connections ic.+` +
				`WHERE ic\.is_connected = true AND ii\.agent_id = \$1`),
			// IPSec has no overlay exits (IPSec as an exit tunnel was removed),
			// so its count is the clients leg only.
			exits: nil,
		},
	}
}

// GUARANTEE: the breakdown counts clients + overlay exits for every protocol
// that has overlay exits (WireGuard, OpenVPN), with the exit leg keyed on
// namespace presence in each of them. IPSec counts clients only.
// Delete the WireGuard exit leg (the old asymmetry) and this test fails; count
// WireGuard exits via the flapping is_connected flag instead of the namespace and
// it fails too.
func TestGetClientBreakdownRow_AllThreeProtocolsCountClientsPlusExits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	// One expectation per leg would consume the query six times; instead capture the
	// query once and assert every leg against the captured text.
	var captured string
	mock.ExpectQuery(`(?s)wireguard_clients.+openvpn_clients.+ipsec_clients`).
		WithArgs("agent-privycs-dev").
		WillReturnRows(sqlmock.NewRows([]string{"wireguard_clients", "openvpn_clients", "ipsec_clients"}).AddRow(2, 26, 1))

	row := NewAgentMetricsAgentSpecificSQL(db).GetClientBreakdownRow(context.Background(), "agent-privycs-dev")
	var wg, ovpn, ipsec int
	if err := row.Scan(&wg, &ovpn, &ipsec); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expectations: %v", err)
	}

	captured = chartQuerySource(t, "GetClientBreakdownRow")
	for _, leg := range chartCountingLegs() {
		if !leg.clients.MatchString(captured) {
			t.Errorf("GetClientBreakdownRow: the %s CLIENTS leg is missing or no longer agent-scoped", leg.protocol)
		}
		if leg.exits != nil && !leg.exits.MatchString(captured) {
			t.Errorf("GetClientBreakdownRow: the %s EXITS leg is missing. Every protocol with overlay exits must count clients + overlay exits, "+
				"and an exit must count on namespace presence -- otherwise the three bars in one chart mean three different things.", leg.protocol)
		}
	}
}

// GUARANTEE: the no-timeseries FALLBACK count for WireGuard counts the same thing
// as the breakdown (clients + exits). Two endpoints on the same page that
// disagree about what a "client" is are just a slower version of the same lie.
func TestGetWGCurrentClientCountRow_MatchesTheBreakdownDefinition(t *testing.T) {
	fallback := chartQuerySource(t, "GetWGCurrentClientCountRow")

	wgLeg := chartCountingLegs()[0]
	if !wgLeg.clients.MatchString(fallback) {
		t.Error("GetWGCurrentClientCountRow: missing the non-overlay CLIENTS leg that GetClientBreakdownRow uses")
	}
	if !wgLeg.exits.MatchString(fallback) {
		t.Error("GetWGCurrentClientCountRow: missing the overlay EXITS leg. It must agree with GetClientBreakdownRow, " +
			"or the fallback point the history endpoint synthesises contradicts the breakdown endpoint next to it.")
	}
}

// GUARANTEE: the OpenVPN snapshot count keeps both legs too (IPSec has only the
// clients leg), so the snapshot the history endpoint appends is comparable
// across protocols.
func TestCurrentClientCountRows_OpenVPNAndIPSecKeepBothLegs(t *testing.T) {
	legs := chartCountingLegs()
	for _, tc := range []struct {
		fn  string
		leg countingLeg
	}{
		{"GetOpenVPNCurrentClientCountRow", legs[1]},
		{"GetIPSecCurrentClientCountRow", legs[2]},
	} {
		source := chartQuerySource(t, tc.fn)
		if !tc.leg.clients.MatchString(source) {
			t.Errorf("%s: missing the CLIENTS leg", tc.fn)
		}
		if tc.leg.exits != nil && !tc.leg.exits.MatchString(source) {
			t.Errorf("%s: missing the overlay EXITS leg", tc.fn)
		}
	}
}

// GUARANTEE: the WireGuard history query counts exits as its own leg (the
// '@ns-' namespace timeseries), scoped to this agent -- so the HISTORY bars and
// the BREAKDOWN bars count the same thing rather than one including exits and the
// other not.
func TestGetWGClientHistoryRows_CountsExitsAsItsOwnAgentScopedLeg(t *testing.T) {
	history := chartQuerySource(t, "GetWGClientHistoryRows")

	exitLeg := regexp.MustCompile(`(?s)wg_exit_buckets AS \(.+FROM wireguard_metrics_timeseries wm.+` +
		`AND wm\.agent_id = \$1.+AND wm\.interface_name LIKE '%@ns-%'`)
	if !exitLeg.MatchString(history) {
		t.Error("GetWGClientHistoryRows: the overlay EXITS leg must be present and scoped by wm.agent_id = $1")
	}

	// And the clients leg must exclude the overlay-provider interfaces, so an exit
	// is never counted twice (once as a peer, once as a namespace).
	clientsLeg := regexp.MustCompile(`AND wi\.interface_role IS DISTINCT FROM 'overlay_providers'`)
	if !clientsLeg.MatchString(history) {
		t.Error("GetWGClientHistoryRows: the CLIENTS leg must exclude overlay-provider interfaces, or exits are counted twice")
	}
}

// ============================================================================
// helper
// ============================================================================

// chartQuerySource returns the source text of one query function from
// chartScopeSourceFile. Asserting against the source rather than against a
// sqlmock capture keeps the SQL of the non-executed helpers (which return
// *sql.Row and would need a driver round-trip each) pinned just as tightly.
func chartQuerySource(t *testing.T, funcName string) string {
	t.Helper()

	source, err := os.ReadFile(chartScopeSourceFile)
	if err != nil {
		t.Fatalf("read %s: %v", chartScopeSourceFile, err)
	}

	start := strings.Index(string(source), "func (r *AgentMetricsAgentSpecificSQL) "+funcName+"(")
	if start < 0 {
		t.Fatalf("%s: function %s not found -- it must not be deleted, the /sites chart calls it", chartScopeSourceFile, funcName)
	}
	body := string(source)[start:]

	// The function ends at the first line that is exactly a closing brace.
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}
	return body
}
