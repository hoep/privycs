package main

import (
	"os"
	"strings"
	"testing"
)

// The operationalBulkTables predicate lives in SQL, and every existing test for
// it mocks the database away -- sqlmock matches on "FROM pg_class" and returns
// canned rows, so the WHERE clause is never evaluated by anything. That left the
// crowdsec exemption unguarded: a prefix match written to protect compliance
// data instead spared 2.8 GB of pure telemetry from every standard backup, and
// no test noticed.
//
// These tests read the clause from the source. That is weaker than executing it,
// but it is the strongest check available without a live database, and it pins
// the exact mistake that was made.
func bulkTableClause(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile("backup_db_scope.go")
	if err != nil {
		t.Fatalf("read backup_db_scope.go: %v", err)
	}
	const marker = "func operationalBulkTables("
	i := strings.Index(string(src), marker)
	if i < 0 {
		t.Fatalf("operationalBulkTables not found -- was it renamed?")
	}
	rest := string(src)[i:]
	end := strings.Index(rest, "ORDER BY c.relname")
	if end < 0 {
		t.Fatalf("the bulk-table query no longer ends in ORDER BY c.relname")
	}
	return rest[:end]
}

// TestCrowdsecExemptionDoesNotSpareMetrics guards the narrowed predicate.
func TestCrowdsecExemptionDoesNotSpareMetrics(t *testing.T) {
	clause := bulkTableClause(t)

	// The blanket form. Anything of this shape spares crowdsec_metrics and its
	// four rollups (2.8 GB measured on the production schema) while protecting
	// nothing: the security tables match none of the bulk patterns anyway.
	for _, blanket := range []string{
		"AND c.relname NOT LIKE 'crowdsec%'",
		"AND c.relname NOT LIKE 'crowdsec_%'",
	} {
		if strings.Contains(clause, blanket) {
			t.Errorf("the bulk-table query carries the blanket exemption %q again; "+
				"it spares crowdsec_metrics{,_1min,_5min,_hourly,_daily} from the "+
				"standard backup scope while protecting no compliance data", blanket)
		}
	}

	// The narrowed form must keep the compliance intent explicit.
	if !strings.Contains(clause, "c.relname LIKE 'crowdsec%'") ||
		!strings.Contains(clause, "c.relname NOT LIKE '%metric%'") {
		t.Error("the crowdsec exemption no longer distinguishes security records " +
			"from metrics; alerts, decisions, whitelist and taxonomy must stay " +
			"protected even if a future rollup of them matches a bulk pattern")
	}
}

// TestBulkTableProtectionsSurvive pins the two neighbouring exemptions, which
// the crowdsec change sits between and must not disturb.
func TestBulkTableProtectionsSurvive(t *testing.T) {
	clause := bulkTableClause(t)
	for _, want := range []string{
		"AND c.relname NOT LIKE '%audit%'",
		"AND c.relname NOT LIKE 'suricata_alert%'",
	} {
		if !strings.Contains(clause, want) {
			t.Errorf("protection %q is gone from the bulk-table query", want)
		}
	}
}
