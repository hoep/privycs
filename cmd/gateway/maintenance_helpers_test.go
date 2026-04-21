package main

import "testing"

// TestCheckValidIdentifier pins the SQL identifier regex used by the
// maintenance and migration helpers. The function was converted from
// a panic-on-failure assertion to an error-returning check in the
// Production-Readiness Iteration 2 rollout (finding P2-2). These
// tests capture the exact set of legitimate names used by the current
// in-tree callers so that any future regex tightening that would
// reject one of them fails CI instead of silently breaking the
// maintenance worker or migration service at runtime.
func TestCheckValidIdentifier(t *testing.T) {
	// All of these are passed by current callers (hardcoded literals
	// from slices in analyzeAllTables, migrateWireguard, etc.). Any
	// test failure here means a live call site is now rejected.
	validNames := []string{
		// Maintenance tier table names
		"network_metrics_1min",
		"network_metrics_5min",
		"network_metrics_hourly",
		"network_metrics_daily",
		"wireguard_metrics_1min",
		"system_metrics_5min",
		"peer_traffic_metrics_hourly",
		"crowdsec_metrics_daily",
		"server_metrics_1min",
		"site_gateway_latency_hourly",
		"openvpn_traffic_metrics_5min",
		"ipsec_traffic_metrics_daily",
		// Time-column names returned by getTimeColumnForTable
		"time",
		"timestamp",
		// Interface-migration table names
		"wireguard_interfaces",
		"openvpn_interfaces",
		"ipsec_interfaces",
		// Interface-migration column names
		"post_up",
		"post_down",
		"pre_down",
		"pre_up",
		// Schema-qualified form (the regex explicitly allows dots)
		"public.wireguard_interfaces",
	}
	for _, name := range validNames {
		if err := checkValidIdentifier(name); err != nil {
			t.Errorf("checkValidIdentifier(%q) unexpectedly returned error: %v", name, err)
		}
	}
}

// TestCheckValidIdentifier_Rejects pins the set of patterns that must
// never be accepted as valid SQL identifiers. If any of these starts
// passing the regex the defence-in-depth guarantee is weakened and
// that is a serious CI failure.
func TestCheckValidIdentifier_Rejects(t *testing.T) {
	invalidNames := []string{
		// SQL injection attempts
		"users; DROP TABLE users--",
		"users' OR '1'='1",
		"\"; DELETE FROM users WHERE 1=1; --",
		// Leading digit or symbol (not a valid identifier start)
		"1table",
		".leading_dot",
		// Whitespace
		"name with space",
		"name\twith\ttab",
		"name\nwith\nnewline",
		// Empty string
		"",
		// Shell-relevant metacharacters
		"name$(ls)",
		"name`whoami`",
		"name;rm",
		"name|cat",
		// Path-traversal shapes
		"../../../etc/passwd",
		// Unicode (current regex is ASCII-only by design)
		"tábelle",
	}
	for _, name := range invalidNames {
		if err := checkValidIdentifier(name); err == nil {
			t.Errorf("checkValidIdentifier(%q) unexpectedly accepted the value (no error)", name)
		}
	}
}
