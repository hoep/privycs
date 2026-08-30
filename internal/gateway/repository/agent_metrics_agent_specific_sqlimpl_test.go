package repository

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestAgentMetricsAgentSpecificSQL_GetSystemMetricsTimeseriesRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM system_metrics_timeseries\s+WHERE agent_id = \$1.+ORDER BY time DESC\s+LIMIT \$2`).
		WithArgs("agentA", 150).
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow("t"))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetSystemMetricsTimeseriesRows(context.Background(), "agentA", 150)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetNetworkMetricsDeltaRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH time_aggregated AS.+FROM network_metrics_timeseries.+with_deltas AS.+ORDER BY time ASC`).
		WithArgs("agentA", 50).
		WillReturnRows(sqlmock.NewRows([]string{"time"}).AddRow("t"))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetNetworkMetricsDeltaRows(context.Background(), "agentA", 50)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetClientBreakdownRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)wireguard_clients,.+openvpn_clients,.+ipsec_clients`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"wg", "ovpn", "ipsec"}).AddRow(3, 2, 1))

	var wg, ovpn, ips int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetClientBreakdownRow(context.Background(), "agentA").Scan(&wg, &ovpn, &ips); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if wg != 3 || ovpn != 2 || ips != 1 {
		t.Errorf("got wg=%d ovpn=%d ips=%d", wg, ovpn, ips)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetWGClientHistoryRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH time_buckets AS.+wg_buckets AS.+wg_exit_buckets AS.+ORDER BY tb.bucket ASC\s+LIMIT 30`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "wg_clients"}).AddRow("t", 5))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetWGClientHistoryRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetOpenVPNCurrentClientCountRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_clients oc.+FROM openvpn_overlay_exits ooe`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(4))

	var n int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetOpenVPNCurrentClientCountRow(context.Background(), "agentA").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 4 {
		t.Errorf("n = %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetIPSecCurrentClientCountRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_connections ic.+FROM ipsec_overlay_exits ioe`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(2))

	var n int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetIPSecCurrentClientCountRow(context.Background(), "agentA").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 2 {
		t.Errorf("n = %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetWGCurrentClientCountRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)SELECT COUNT\(\*\) FROM wireguard_peers wp.+WHERE wp.is_connected = true AND wi.agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"c"}).AddRow(7))

	var n int
	if err := NewAgentMetricsAgentSpecificSQL(db).GetWGCurrentClientCountRow(context.Background(), "agentA").Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 7 {
		t.Errorf("n = %d, want 7", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAgentMetricsAgentSpecificSQL_GetPeerBandwidthRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)WITH latest AS.+DISTINCT ON \(t\.peer_public_key\).+FROM wireguard_metrics_timeseries.+peer_public_key IS NOT NULL.+ORDER BY t\.peer_public_key, t\.time DESC`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"peer_public_key"}).AddRow("k"))

	rows, err := NewAgentMetricsAgentSpecificSQL(db).GetPeerBandwidthRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// The peer name join carries two non-obvious properties that a later
// "simplification" would silently break. Both are asserted against the query
// text because neither is observable through sqlmock.
//
//  1. LATERAL ... LIMIT 1 -- public_key is NOT unique (451 peers, 264 distinct
//     keys; one key on up to six interfaces). A plain JOIN on the key alone
//     multiplies the result rows and can attribute a foreign interface's name
//     to a peer.
//  2. the tiered ORDER BY -- metrics carry namespace-suffixed interface names
//     ("X@ns-X") absent from wireguard_interfaces, so an exact
//     (agent, interface, key) match alone leaves 260 peers unnamed. The
//     fallback widens to same-agent, then any, with p.id breaking ties so the
//     chosen name is deterministic.
func TestAgentMetricsAgentSpecificSQL_GetPeerBandwidth_JoinIsCollisionSafe(t *testing.T) {
	src, err := os.ReadFile("agent_metrics_agent_specific_sqlimpl.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	q := string(src)
	start := strings.Index(q, "func (r *AgentMetricsAgentSpecificSQL) GetPeerBandwidthRows(")
	if start < 0 {
		t.Fatal("GetPeerBandwidthRows not found")
	}
	body := q[start:]
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}

	for _, want := range []string{
		"LEFT JOIN LATERAL",                    // one name per metrics row, no multiplication
		"LIMIT 1",                              // ... enforced
		"wi.interface_name = l.interface_name", // tier 1: exact interface
		"(wi.agent_id = $1) DESC",              // tier 2: same agent
		"p.id",                                 // tier 3: deterministic tiebreak
	} {
		if !strings.Contains(body, want) {
			t.Errorf("peer name join lost %q -- see the doc comment; this reintroduces duplicate or misattributed peer names", want)
		}
	}

	// A bare equi-join on the key alone is exactly the bug this guards against.
	if strings.Contains(body, "JOIN wireguard_peers p\n\t\t\tON p.public_key") {
		t.Error("joins wireguard_peers on public_key alone -- the key is not unique")
	}
}

// peer_name must never reach the caller empty: the query has to substitute
// allowed_ips, then endpoint, then a key prefix.
func TestAgentMetricsAgentSpecificSQL_GetPeerBandwidth_NameHasFallbackChain(t *testing.T) {
	src, err := os.ReadFile("agent_metrics_agent_specific_sqlimpl.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	q := string(src)
	start := strings.Index(q, "func (r *AgentMetricsAgentSpecificSQL) GetPeerBandwidthRows(")
	body := q[start:]
	if end := strings.Index(body, "\n}\n"); end > 0 {
		body = body[:end]
	}

	for _, want := range []string{
		"NULLIF(m.peer_name, '')",
		"NULLIF(m.allowed_ips, '')",
		"NULLIF(m.endpoint, '')",
		"LEFT(l.peer_public_key, 8)",
		"AS peer_name_resolved",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("peer_name fallback chain lost %q -- entries could render as a bare public key", want)
		}
	}
}
