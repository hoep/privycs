package main

import (
	"os/exec"
	"testing"
)

// This suite lifts coverage for cmd/agent/websocket_agent_dns.go. It focuses
// FIRST on the pure parsing/formatting helpers (splitLines, containsString,
// findString, parseMetricValue, trimSpace, parsePrometheusMetrics) which need
// no swaps, then on the thin exec/send-backed methods (handleDNSTest,
// sendDNSConfigAck, sendDNSTestResult, GetDNSStatus) which are exercised by
// swapping the package-level execCommand var and relying on the fact that
// sendMessage falls to its `default` (nil prioritySendCh) branch and returns an
// error without spawning a goroutine.
//
// NOTE: none of these tests may call t.Parallel() -- the exec-swapping ones
// mutate the process-global execCommand var and would data-race.

// uc8WsDnsCmdOK returns an *exec.Cmd that exits 0 and emits `out` on stdout.
func uc8WsDnsCmdOK(out string) *exec.Cmd {
	return exec.Command("printf", "%s", out)
}

// uc8WsDnsCmdFail returns an *exec.Cmd that exits non-zero (error branch).
func uc8WsDnsCmdFail() *exec.Cmd {
	return exec.Command("false")
}

// uc8WsDnsNewAgent returns a minimally-populated *WebSocketAgent whose config is
// non-nil (so w.config.AgentID does not panic) and whose send channels are nil
// (so sendMessage returns the "channel full" error without blocking).
func uc8WsDnsNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		config:  &GatewayClientConfig{AgentID: "uc8-agent"},
		agentID: "uc8-agent",
	}
}

// ---------------------------------------------------------------------------
// Pure helpers
// ---------------------------------------------------------------------------

func TestUc8WsDnsSplitLines(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"empty", "", nil},
		{"single_no_newline", "abc", []string{"abc"}},
		{"single_trailing_newline", "abc\n", []string{"abc"}},
		{"two_lines", "a\nb", []string{"a", "b"}},
		{"blank_between", "a\n\nb", []string{"a", "", "b"}},
		{"trailing_content", "a\nb\nc", []string{"a", "b", "c"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := splitLines(tc.in)
			if len(got) != len(tc.want) {
				t.Fatalf("len=%d want %d (%q -> %#v)", len(got), len(tc.want), tc.in, got)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("line %d = %q want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestUc8WsDnsFindAndContainsString(t *testing.T) {
	if findString("hello world", "world") != 6 {
		t.Fatalf("expected index 6")
	}
	if findString("hello", "xyz") != -1 {
		t.Fatalf("expected -1 for absent substr")
	}
	if findString("abc", "") != 0 {
		t.Fatalf("empty substr should match at 0")
	}
	// substr longer than string -> containsString short-circuits to false.
	if containsString("ab", "abc") {
		t.Fatalf("longer substr must not be contained")
	}
	if !containsString("coredns_dns_requests_total 5", "requests_total") {
		t.Fatalf("expected containment")
	}
	if containsString("", "x") {
		t.Fatalf("empty string cannot contain non-empty substr")
	}
	if !containsString("anything", "") {
		t.Fatalf("empty substr is always contained")
	}
}

func TestUc8WsDnsParseMetricValue(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want float64
	}{
		{"integer", "coredns_dns_requests_total 42", 42},
		{"float", "cache_hit_ratio 0.75", 0.75},
		{"labels", `coredns_dns_responses_total{rcode="NOERROR"} 13`, 13},
		{"no_space", "novalue", 0},
		{"empty", "", 0},
		{"scientific", "process_resident_memory_bytes 1.5e6", 1.5e6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseMetricValue(tc.in); got != tc.want {
				t.Fatalf("parseMetricValue(%q)=%v want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestUc8WsDnsTrimSpace(t *testing.T) {
	cases := []struct{ in, want string }{
		{"  abc  ", "abc"},
		{"\t\r\n abc \n\t", "abc"},
		{"notouch", "notouch"},
		{"", ""},
		{"   ", ""},
		{"a b", "a b"},
	}
	for _, tc := range cases {
		if got := trimSpace(tc.in); got != tc.want {
			t.Fatalf("trimSpace(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// parsePrometheusMetrics
// ---------------------------------------------------------------------------

func TestUc8WsDnsParsePrometheusMetricsDefaults(t *testing.T) {
	w := uc8WsDnsNewAgent()
	// Only comments/blank lines -> all defaults preserved, ratio 0.
	m := w.parsePrometheusMetrics("# HELP something\n\n# TYPE gauge\n")
	if m["queries_total"].(int64) != 0 {
		t.Fatalf("queries_total default should be 0")
	}
	if m["cache_hit_ratio"].(float64) != 0 {
		t.Fatalf("cache_hit_ratio default should be 0")
	}
	if _, ok := m["cache_size"]; ok {
		t.Fatalf("cache_size must be absent when not present in input")
	}
}

func TestUc8WsDnsParsePrometheusMetricsFull(t *testing.T) {
	w := uc8WsDnsNewAgent()
	input := "" +
		"# comment line ignored\n" +
		"coredns_dns_requests_total 100\n" +
		"coredns_cache_hits_total 75\n" +
		"coredns_cache_misses_total 25\n" +
		`coredns_dns_responses_total{rcode="NOERROR"} 90` + "\n" +
		`coredns_dns_responses_total{rcode="NXDOMAIN"} 5` + "\n" +
		`coredns_dns_responses_total{rcode="SERVFAIL"} 3` + "\n" +
		`coredns_dns_responses_total{rcode="REFUSED"} 2` + "\n" +
		"coredns_forward_requests_total 60\n" +
		"coredns_forward_healthcheck_failures_total 4\n" +
		"coredns_cache_entries 512\n" +
		"process_resident_memory_bytes 1048576\n" +
		"go_goroutines 17\n"

	m := w.parsePrometheusMetrics(input)

	if m["queries_total"].(int64) != 100 {
		t.Fatalf("queries_total=%v", m["queries_total"])
	}
	if m["cache_hits"].(int64) != 75 || m["cache_misses"].(int64) != 25 {
		t.Fatalf("cache hits/misses wrong: %v/%v", m["cache_hits"], m["cache_misses"])
	}
	if got := m["cache_hit_ratio"].(float64); got != 0.75 {
		t.Fatalf("cache_hit_ratio=%v want 0.75", got)
	}
	if m["response_noerror"].(int64) != 90 || m["response_nxdomain"].(int64) != 5 ||
		m["response_servfail"].(int64) != 3 || m["response_refused"].(int64) != 2 {
		t.Fatalf("rcode buckets wrong: %#v", m)
	}
	if m["upstream_requests_total"].(int64) != 60 {
		t.Fatalf("upstream_requests_total=%v", m["upstream_requests_total"])
	}
	if m["upstream_errors"].(int64) != 4 {
		t.Fatalf("upstream_errors=%v", m["upstream_errors"])
	}
	if m["cache_size"].(int) != 512 {
		t.Fatalf("cache_size=%v", m["cache_size"])
	}
	if m["coredns_memory_bytes"].(int64) != 1048576 {
		t.Fatalf("coredns_memory_bytes=%v", m["coredns_memory_bytes"])
	}
	if m["coredns_goroutines"].(int) != 17 {
		t.Fatalf("coredns_goroutines=%v", m["coredns_goroutines"])
	}
}

func TestUc8WsDnsParsePrometheusMetricsRatioZeroDivGuard(t *testing.T) {
	w := uc8WsDnsNewAgent()
	// hits+misses == 0 -> ratio must stay at default 0 (no divide-by-zero).
	m := w.parsePrometheusMetrics("coredns_dns_requests_total 3\n")
	if m["cache_hit_ratio"].(float64) != 0 {
		t.Fatalf("ratio should remain 0 when no cache activity")
	}
}

// ---------------------------------------------------------------------------
// GetDNSStatus (nil manager branch)
// ---------------------------------------------------------------------------

func TestUc8WsDnsGetDNSStatusNilManager(t *testing.T) {
	w := uc8WsDnsNewAgent()
	st := w.GetDNSStatus()
	if st["installed"].(bool) || st["running"].(bool) || st["healthy"].(bool) {
		t.Fatalf("nil coreDNSManager must report all-false status, got %#v", st)
	}
}

// ---------------------------------------------------------------------------
// send helpers -- sendMessage hits the nil-channel default branch (returns err)
// but the functions must not panic and must construct the correct message.
// ---------------------------------------------------------------------------

func TestUc8WsDnsSendDNSConfigAck(t *testing.T) {
	w := uc8WsDnsNewAgent()
	// success without error message
	w.sendDNSConfigAck(true, 7, "")
	// failure with error message (exercises the errorMsg branch)
	w.sendDNSConfigAck(false, 0, "boom")
}

func TestUc8WsDnsSendDNSTestResult(t *testing.T) {
	w := uc8WsDnsNewAgent()
	w.sendDNSTestResult("req-1", true, 12.5, "1.2.3.4", "")
	w.sendDNSTestResult("req-2", false, 0, "", "dig failed")
}

// ---------------------------------------------------------------------------
// handleDNSTest -- all branches via execCommand swap
// ---------------------------------------------------------------------------

func TestUc8WsDnsHandleDNSTestMissingFields(t *testing.T) {
	w := uc8WsDnsNewAgent()
	// Empty Data map -> all fields blank -> early "missing required fields" branch,
	// no execCommand call.
	w.handleDNSTest(GatewayMessage{Data: map[string]interface{}{}})
}

func TestUc8WsDnsHandleDNSTestSuccess(t *testing.T) {
	w := uc8WsDnsNewAgent()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return uc8WsDnsCmdOK("1.2.3.4\n")
	}
	w.handleDNSTest(GatewayMessage{Data: map[string]interface{}{
		"dns_server":  "10.0.0.1",
		"test_domain": "example.com",
		"request_id":  "req-ok",
	}})
}

func TestUc8WsDnsHandleDNSTestEmptyResult(t *testing.T) {
	w := uc8WsDnsNewAgent()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// dig exits 0 but produces no answer -> "no result from DNS query" branch.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return uc8WsDnsCmdOK("")
	}
	w.handleDNSTest(GatewayMessage{Data: map[string]interface{}{
		"dns_server":  "10.0.0.1",
		"test_domain": "example.com",
		"request_id":  "req-empty",
	}})
}

func TestUc8WsDnsHandleDNSTestDigFailure(t *testing.T) {
	w := uc8WsDnsNewAgent()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return uc8WsDnsCmdFail()
	}
	w.handleDNSTest(GatewayMessage{Data: map[string]interface{}{
		"dns_server":  "10.0.0.1",
		"test_domain": "example.com",
		"request_id":  "req-fail",
	}})
}

// isLocalHostAddress decides whether the DNS test may fall back to loopback when a
// host cannot round-trip a query to its own VPN-facing DNS IP. Loopback is always a
// local address; a public / TEST-NET address never is.
func TestUc8WsDnsIsLocalHostAddress(t *testing.T) {
	if !isLocalHostAddress("127.0.0.1") {
		t.Errorf("127.0.0.1 must be recognised as a local address")
	}
	if isLocalHostAddress("8.8.8.8") {
		t.Errorf("8.8.8.8 must NOT be treated as local (remote servers are tested directly, no loopback fallback)")
	}
	if isLocalHostAddress("not-an-ip") {
		t.Errorf("an unparseable address must not be treated as local")
	}
}

// handleDNSConfigSyncMessage is a thin wrapper; ensure the DNS message-type
// constants stay stable (regression guard, no side effects).
func TestUc8WsDnsMessageTypeConstants(t *testing.T) {
	if DNSMessageTypeConfigSync != "dns_config_sync" ||
		DNSMessageTypeConfigAck != "dns_config_ack" ||
		DNSMessageTypeMetrics != "dns_metrics" {
		t.Fatalf("DNS message type constants changed unexpectedly")
	}
}
