//go:build integration

package main

import (
	"context"
	"os"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// Every function the cleanup worker calls must exist and return a result the
// worker can read. The worker's own list of result shapes had drifted from the
// database for 19 functions, which no test against a mock could notice.
func TestCleanupFunctions_AllReadableOnRealDatabase(t *testing.T) {
	_, db := newIntegrationGateway(t)
	repo := repository.NewCleanupWorkerSQL(db)
	names := workerCleanupFunctions(t)
	if len(names) < 50 {
		t.Fatalf("only %d cleanup functions found in the worker", len(names))
	}
	for name := range names {
		if _, _, err := repo.CallCleanupFunctionRolledBack(context.Background(), name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// OpenVPN and IPSec traffic data follows the retention settings; it was
// deleted after fixed periods whatever was configured.
func TestTrafficRetention_FollowsSettings(t *testing.T) {
	_, db := newIntegrationGateway(t)
	repo := repository.NewCleanupWorkerSQL(db)
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`DELETE FROM data_retention_policies WHERE table_name ~ '^(openvpn|ipsec)_traffic'`)
	exec(`DELETE FROM data_retention_config`)
	exec(`INSERT INTO data_retention_config (preset, updated_by, dry_run, enabled, raw_retention_hours, one_min_retention_days, five_min_retention_days, hourly_retention_days) VALUES ('custom', 'test', false, true, 48, 14, 60, 200)`)

	seed := func(table, nameCol string, days int) {
		exec(`DELETE FROM ` + table + ``)
		for _, d := range []int{days - 1, days + 1} {
			exec(`INSERT INTO `+table+` (time, `+nameCol+`, interface_name, agent_id) VALUES (NOW() - make_interval(days => $1), 'c', 'i', 'a')`, d)
		}
	}
	count := func(table string) (n int) {
		t.Helper()
		if err := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	call := func(fn string) int {
		t.Helper()
		n, _, err := repo.CallCleanupFunction(context.Background(), fn)
		if err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		return n
	}

	for _, p := range []struct{ proto, col string }{{"openvpn", "common_name"}, {"ipsec", "connection_name"}} {
		for _, tier := range []struct {
			fn, table string
			days      int
		}{
			{"timeseries", "_traffic_timeseries", 2},
			{"1min", "_traffic_metrics_1min", 14},
			{"5min", "_traffic_metrics_5min", 60},
			{"hourly", "_traffic_metrics_hourly", 200},
		} {
			table, fn := p.proto+tier.table, "cleanup_"+p.proto+"_traffic_"+tier.fn
			seed(table, p.col, tier.days)
			if n := call(fn); n != 1 || count(table) != 1 {
				t.Errorf("%s: deleted %d, %d left; want 1 and 1 at %d days", fn, n, count(table), tier.days)
			}
		}
	}

	// A per-table policy wins over the general setting for 1-minute data.
	exec(`INSERT INTO data_retention_policies (table_name, retention_days, aggregation_tier, enabled) VALUES ('openvpn_traffic_metrics_1min', 5, '1min', true)`)
	seed("openvpn_traffic_metrics_1min", "common_name", 5)
	if n := call("cleanup_openvpn_traffic_1min"); n != 1 {
		t.Errorf("per-table policy ignored: deleted %d", n)
	}
	// Test mode only counts, and 0 keeps everything.
	exec(`UPDATE data_retention_config SET dry_run = true`)
	seed("ipsec_traffic_metrics_hourly", "connection_name", 200)
	if n := call("cleanup_ipsec_traffic_hourly"); n != 1 || count("ipsec_traffic_metrics_hourly") != 2 {
		t.Errorf("dry run: counted %d, %d rows left", n, count("ipsec_traffic_metrics_hourly"))
	}
	exec(`UPDATE data_retention_config SET dry_run = false, hourly_retention_days = 0`)
	if n := call("cleanup_ipsec_traffic_hourly"); n != 0 || count("ipsec_traffic_metrics_hourly") != 2 {
		t.Errorf("0 days must keep everything: deleted %d", n)
	}

	// Down and up again.
	for _, dir := range []string{"down", "up"} {
		b, err := os.ReadFile("../../migrations/20261223080000_traffic_retention_follows_settings." + dir + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		exec(string(b))
		call("cleanup_openvpn_traffic_hourly")
		call("cleanup_ipsec_traffic_hourly")
	}
}
