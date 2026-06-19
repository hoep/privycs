package main

// Coverage tests for prometheus_metrics.go (Phase F).
//
// These tests pin the EXACT Prometheus exposition-format text produced by
// the pure rendering helpers and the DB-independent metric writers:
//
//   writeHelp / writeType        -- the "# HELP" / "# TYPE" line format
//   writeGatewayInfo             -- build_info label set + gateway_up + uptime
//   writeAgentMetrics            -- connected-agent gauge, nil-dbManager path
//   writeWebSocketMetrics        -- agent + browser connection gauges
//
// The DB-backed writers (writeVPNMetrics, writeExitHealthMetrics,
// writeSystemMetrics) are exercised here only for their nil-dbManager
// early-return contract -- they MUST emit nothing without a database. Their
// SQL-rendering bodies require a live *sql.DB / repository and are covered by
// integration tests, so they are deliberately skipped for the populated path.

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/version"
)

// newMetricsHandlerNoDB builds a handler over a minimal Gateway with no
// database and no live connections, suitable for the pure/early-return paths.
func newMetricsHandlerNoDB() *PrometheusMetricsHandler {
	g := &Gateway{
		agents:         map[string]*AgentConnection{},
		agentsMutex:    sync.RWMutex{},
		browserClients: map[*BrowserClient]bool{},
		startupTime:    time.Now(),
		// dbManager intentionally nil -> DB writers early-return.
	}
	return NewPrometheusMetricsHandler(g)
}

// CONTRACT PIN: writeHelp/writeType produce exactly one trailing-newline line
// each, in the canonical "# HELP <name> <text>" / "# TYPE <name> <type>"
// shape. Prometheus rejects a scrape if these are malformed, so the format is
// load-bearing.
func TestPromWriteHelpAndType_ExactFormat(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	writeHelp(&b, "privycs_demo_metric", "A demo metric for testing")
	writeType(&b, "privycs_demo_metric", "gauge")

	want := "# HELP privycs_demo_metric A demo metric for testing\n" +
		"# TYPE privycs_demo_metric gauge\n"
	if got := b.String(); got != want {
		t.Errorf("help/type rendering mismatch:\n got: %q\nwant: %q", got, want)
	}
}

// CONTRACT PIN: build_info must use the conventional Prometheus pattern --
// every build component as its own quoted label, value always 1, label keys in
// a stable order. A regression here (e.g. reverting to a single %q on the Info
// struct) breaks the whole scrape parse, so we assert the label keys, ordering
// and the trailing " 1".
func TestPromWriteGatewayInfo_BuildInfoLabelsAndUp(t *testing.T) {
	t.Parallel()
	h := newMetricsHandlerNoDB()
	var b strings.Builder
	h.writeGatewayInfo(&b)
	out := b.String()

	// HELP/TYPE for build_info.
	mustContain(t, out, "# HELP privycs_build_info Build information for the Privycs gateway\n")
	mustContain(t, out, "# TYPE privycs_build_info gauge\n")

	// Build values are dynamic (set via ldflags / runtime); assert the line is
	// rendered from version.GetInfo() rather than hardcoding volatile values.
	info := version.GetInfo()
	wantBuildLine := "privycs_build_info{" +
		"version=\"" + info.Version + "\"," +
		"build=\"" + info.BuildNumber + "\"," +
		"commit=\"" + info.GitCommit + "\"," +
		"build_time=\"" + info.BuildTime + "\"," +
		"go_version=\"" + info.GoVersion + "\"," +
		"platform=\"" + info.Platform + "\"} 1\n"
	mustContain(t, out, wantBuildLine)

	// gateway_up is always 1.
	mustContain(t, out, "# HELP privycs_gateway_up Whether the gateway is running (always 1)\n")
	mustContain(t, out, "# TYPE privycs_gateway_up gauge\n")
	mustContain(t, out, "privycs_gateway_up 1\n")

	// uptime present, integer-formatted (%.0f), non-negative.
	mustContain(t, out, "# TYPE privycs_gateway_uptime_seconds gauge\n")
	if !uptimeLineLooksValid(out) {
		t.Errorf("expected an integer-formatted privycs_gateway_uptime_seconds line, got:\n%s", out)
	}
}

// CONTRACT PIN: label ordering inside build_info is part of the contract for
// scrapers that diff series identity by exact label string. The first label
// MUST be version and the last MUST be platform, with no spaces between
// label=value pairs.
func TestPromWriteGatewayInfo_LabelOrderingStable(t *testing.T) {
	t.Parallel()
	h := newMetricsHandlerNoDB()
	var b strings.Builder
	h.writeGatewayInfo(&b)
	line := extractLine(b.String(), "privycs_build_info{")
	if line == "" {
		t.Fatal("no privycs_build_info line emitted")
	}
	keysInOrder := []string{"version=", "build=", "commit=", "build_time=", "go_version=", "platform="}
	prev := -1
	for _, k := range keysInOrder {
		idx := strings.Index(line, k)
		if idx == -1 {
			t.Fatalf("label %q missing from build_info line: %q", k, line)
		}
		if idx <= prev {
			t.Errorf("label %q out of order in build_info line: %q", k, line)
		}
		prev = idx
	}
	if !strings.HasSuffix(strings.TrimRight(line, "\n"), "} 1") {
		t.Errorf("build_info value must be 1, got line: %q", line)
	}
}

// CONTRACT PIN: with zero connected agents the gauge is exactly 0, and with a
// nil dbManager the function must NOT emit the DB-derived totals
// (agents_total / users_total / users_connected). Emitting them would imply a
// DB read that never happened.
func TestPromWriteAgentMetrics_NoDBOnlyConnectedGauge(t *testing.T) {
	t.Parallel()
	h := newMetricsHandlerNoDB()
	var b strings.Builder
	h.writeAgentMetrics(&b)
	out := b.String()

	mustContain(t, out, "# HELP privycs_agents_connected Number of currently connected agents\n")
	mustContain(t, out, "# TYPE privycs_agents_connected gauge\n")
	mustContain(t, out, "privycs_agents_connected 0\n")

	for _, forbidden := range []string{
		"privycs_agents_total",
		"privycs_users_total",
		"privycs_users_connected",
	} {
		if strings.Contains(out, forbidden) {
			t.Errorf("nil dbManager must not emit %q, but output was:\n%s", forbidden, out)
		}
	}
}

// CONTRACT PIN: websocket gauges count the in-memory connection maps directly.
// Two agent entries + one browser entry must render as the exact integers 2
// and 1 under the documented metric names/types.
func TestPromWriteWebSocketMetrics_CountsMaps(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		agents: map[string]*AgentConnection{
			"a1": {},
			"a2": {},
		},
		agentsMutex: sync.RWMutex{},
		browserClients: map[*BrowserClient]bool{
			{}: true,
		},
		browserClientsMutex: sync.RWMutex{},
	}
	h := NewPrometheusMetricsHandler(g)

	var b strings.Builder
	h.writeWebSocketMetrics(&b)
	out := b.String()

	mustContain(t, out, "# HELP privycs_websocket_agent_connections Active agent WebSocket connections\n")
	mustContain(t, out, "# TYPE privycs_websocket_agent_connections gauge\n")
	mustContain(t, out, "privycs_websocket_agent_connections 2\n")

	mustContain(t, out, "# HELP privycs_websocket_browser_connections Active browser WebSocket connections\n")
	mustContain(t, out, "# TYPE privycs_websocket_browser_connections gauge\n")
	mustContain(t, out, "privycs_websocket_browser_connections 1\n")
}

// CONTRACT PIN: every DB-backed writer must be a no-op without a dbManager.
// This guards the nil-dereference safety contract and ensures we never emit
// VPN/exit/system series sourced from a database that was never queried.
func TestPromDBWriters_NilDBManagerEmitNothing(t *testing.T) {
	t.Parallel()
	h := newMetricsHandlerNoDB()

	var vpn strings.Builder
	h.writeVPNMetrics(&vpn)
	if vpn.Len() != 0 {
		t.Errorf("writeVPNMetrics must emit nothing with nil dbManager, got:\n%s", vpn.String())
	}

	var exits strings.Builder
	h.writeExitHealthMetrics(&exits)
	if exits.Len() != 0 {
		t.Errorf("writeExitHealthMetrics must emit nothing with nil dbManager, got:\n%s", exits.String())
	}

	var sys strings.Builder
	h.writeSystemMetrics(&sys)
	if sys.Len() != 0 {
		t.Errorf("writeSystemMetrics must emit nothing with nil dbManager, got:\n%s", sys.String())
	}
}

// --- small assertion helpers -------------------------------------------------

func mustContain(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("expected output to contain:\n%q\nfull output:\n%s", needle, haystack)
	}
}

// extractLine returns the first line that starts with prefix (newline trimmed
// kept on the returned value for suffix checks), or "" if none.
func extractLine(s, prefix string) string {
	for _, ln := range strings.SplitAfter(s, "\n") {
		if strings.HasPrefix(ln, prefix) {
			return ln
		}
	}
	return ""
}

// uptimeLineLooksValid confirms an integer-formatted, non-negative uptime line.
func uptimeLineLooksValid(s string) bool {
	ln := extractLine(s, "privycs_gateway_uptime_seconds ")
	if ln == "" {
		return false
	}
	val := strings.TrimSpace(strings.TrimPrefix(strings.TrimRight(ln, "\n"), "privycs_gateway_uptime_seconds "))
	if val == "" {
		return false
	}
	// %.0f yields only digits (and possibly a leading '-', which uptime never
	// should be). Reject any decimal point or sign.
	for _, r := range val {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
