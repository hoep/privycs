package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The baseline migration is a schema-only dump, so the rows that switch data
// retention on must come from a migration. Without them a fresh install has
// no data_retention_config row, the cleanup worker reads that as "disabled",
// and nothing is ever deleted.
func TestDefaultRetentionSeedMigration(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", "migrations", "20261214150000_default_data_retention.up.sql"))
	if err != nil {
		t.Fatalf("seed migration missing: %v", err)
	}
	sql := string(body)

	// The large tables of a running installation must have a policy.
	for _, table := range []string{"agent_logs", "suricata_alerts", "security_events", "audit_log",
		"wireguard_metrics_timeseries", "network_metrics_timeseries", "peer_traffic_metrics",
		"security_metrics_source_specific", "system_metrics_timeseries", "service_health_history"} {
		if !regexp.MustCompile(`\('` + table + `', \d+,`).MatchString(sql) {
			t.Errorf("no default policy for %s", table)
		}
	}
	// Existing admin choices win.
	if !strings.Contains(sql, "ON CONFLICT (table_name) DO NOTHING") {
		t.Error("policies must not overwrite existing ones")
	}
	// The global row is created with cleanup on and not in dry-run mode
	// (the column default dry_run=true deletes nothing).
	if !regexp.MustCompile(`(?s)INSERT INTO data_retention_config.*true, true, 6, false`).MatchString(sql) {
		t.Error("config row must be created with enabled, cleanup_enabled, interval 6 h, dry_run off")
	}
	if !strings.Contains(sql, "WHERE NOT EXISTS (SELECT 1 FROM data_retention_config WHERE enabled = true)") {
		t.Error("config row must only be created where none is active")
	}
	// Rollups must run, or deleting raw data after 24 h loses all history.
	if !strings.Contains(sql, "INSERT INTO data_retention_aggregation_config") ||
		!strings.Contains(sql, "WHERE NOT EXISTS (SELECT 1 FROM data_retention_aggregation_config WHERE enabled = true)") {
		t.Error("aggregation must be switched on where no active row exists")
	}
	// Installations that have a row but never switched cleanup on get it on.
	if !regexp.MustCompile(`(?s)UPDATE data_retention_config\s+SET cleanup_enabled = true,\s+dry_run = false`).MatchString(sql) {
		t.Error("existing installations must get cleanup switched on")
	}
}
