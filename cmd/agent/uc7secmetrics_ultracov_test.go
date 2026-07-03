package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/security_metrics_collector.go
// (and the tightly-coupled process helpers it delegates to).
//
// All swaps of process-global vars are restored via t.Cleanup and NEVER run
// with t.Parallel() (the vars are shared across the package).
// No collector .Start()/ticker goroutine is ever spawned.
// ============================================================================

// Uc7SecMetricsPrintfCmd returns a *exec.Cmd that writes s verbatim to stdout.
func Uc7SecMetricsPrintfCmd(s string) *exec.Cmd {
	return exec.Command("printf", "%s", s)
}

// Uc7SecMetricsFailCmd returns a *exec.Cmd that exits non-zero.
func Uc7SecMetricsFailCmd() *exec.Cmd {
	return exec.Command("false")
}

func Uc7SecMetricsNewCollector() *SecurityMetricsCollector {
	return NewSecurityMetricsCollector("agent-uc7", nil)
}

func TestUc7SecMetricsNewCollectorDefaults(t *testing.T) {
	c := NewSecurityMetricsCollector("agent-xyz", nil)
	if c == nil {
		t.Fatal("expected non-nil collector")
	}
	if c.agentID != "agent-xyz" {
		t.Errorf("agentID = %q, want agent-xyz", c.agentID)
	}
	if c.crowdsecEnabled || c.suricataEnabled {
		t.Errorf("tools should default disabled")
	}
	if c.crowdsecMetricsURL != "http://127.0.0.1:6060/metrics" {
		t.Errorf("unexpected crowdsecMetricsURL: %q", c.crowdsecMetricsURL)
	}
	if c.suricataStatsPath != "/var/log/suricata/stats.log" {
		t.Errorf("unexpected suricataStatsPath: %q", c.suricataStatsPath)
	}
	if c.collectionIntervalSec != 10 {
		t.Errorf("collectionIntervalSec = %d, want 10", c.collectionIntervalSec)
	}
}

func TestUc7SecMetricsParsePrometheusMetrics(t *testing.T) {
	c := Uc7SecMetricsNewCollector()

	text := "" +
		"# HELP some help line\n" +
		"# TYPE gauge\n" +
		"\n" +
		"   \n" +
		"cs_active_decisions 42\n" +
		"cs_ratio 3.14\n" +
		"malformed_single_field\n" +
		"neg_value -7\n" +
		"trailing_ws   99   \n"

	metrics, err := c.parsePrometheusMetrics(text)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := metrics["cs_active_decisions"]; got != 42 {
		t.Errorf("cs_active_decisions = %v, want 42", got)
	}
	if got := metrics["cs_ratio"]; got != 3.14 {
		t.Errorf("cs_ratio = %v, want 3.14", got)
	}
	if got := metrics["neg_value"]; got != -7 {
		t.Errorf("neg_value = %v, want -7", got)
	}
	if got := metrics["trailing_ws"]; got != 99 {
		t.Errorf("trailing_ws = %v, want 99", got)
	}
	if _, ok := metrics["malformed_single_field"]; ok {
		t.Errorf("single-field line should be skipped")
	}
	if _, ok := metrics["#"]; ok {
		t.Errorf("comment lines should be skipped")
	}
}

func TestUc7SecMetricsParsePrometheusMetricsEmpty(t *testing.T) {
	c := Uc7SecMetricsNewCollector()
	metrics, err := c.parsePrometheusMetrics("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(metrics) != 0 {
		t.Errorf("expected empty map, got %v", metrics)
	}
}

func TestUc7SecMetricsParseSuricataStatsLog(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	content := "" +
		"decoder.pkts | Total | 12345\n" +
		"flow.memuse | Total | 6.5\n" +
		"short.line | skip\n" +
		"\n" +
		"   \n" +
		"detect.alert | Total | 7\n"
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd(content)
	}

	c := Uc7SecMetricsNewCollector()
	metrics, err := c.parseSuricataStatsLog()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := metrics["decoder_pkts"]; got != int64(12345) {
		t.Errorf("decoder_pkts = %v (%T), want int64 12345", got, got)
	}
	if got := metrics["flow_memuse"]; got != 6.5 {
		t.Errorf("flow_memuse = %v, want 6.5", got)
	}
	if got := metrics["detect_alert"]; got != int64(7) {
		t.Errorf("detect_alert = %v, want 7", got)
	}
	if _, ok := metrics["short_line"]; ok {
		t.Errorf("line with <3 fields should be skipped")
	}
}

func TestUc7SecMetricsParseSuricataStatsLogReadError(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsFailCmd()
	}

	c := Uc7SecMetricsNewCollector()
	if _, err := c.parseSuricataStatsLog(); err == nil {
		t.Fatal("expected error when tail fails")
	}
}

func TestUc7SecMetricsUpdateInterval(t *testing.T) {
	c := Uc7SecMetricsNewCollector()

	// Out of range low -> ignored.
	c.UpdateInterval(4)
	if c.collectionIntervalSec != 10 {
		t.Errorf("interval changed on invalid low value: %d", c.collectionIntervalSec)
	}

	// Out of range high -> ignored.
	c.UpdateInterval(301)
	if c.collectionIntervalSec != 10 {
		t.Errorf("interval changed on invalid high value: %d", c.collectionIntervalSec)
	}

	// Unchanged -> stays.
	c.UpdateInterval(10)
	if c.collectionIntervalSec != 10 {
		t.Errorf("interval changed on unchanged value: %d", c.collectionIntervalSec)
	}

	// Valid change (ticker is nil so no reset side effect).
	c.UpdateInterval(30)
	if c.collectionIntervalSec != 30 {
		t.Errorf("interval = %d, want 30", c.collectionIntervalSec)
	}
}

func TestUc7SecMetricsGetSuricataVersion(t *testing.T) {
	c := Uc7SecMetricsNewCollector()
	if v := c.getSuricataVersion(); v != "7.0.3" {
		t.Errorf("getSuricataVersion = %q, want 7.0.3", v)
	}
}

func TestUc7SecMetricsGetProcessPID(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd("1234\n")
	}
	c := Uc7SecMetricsNewCollector()
	if pid := c.getProcessPID("crowdsec"); pid != 1234 {
		t.Errorf("getProcessPID = %d, want 1234", pid)
	}

	// Non-numeric output -> 0.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd("not-a-pid")
	}
	if pid := c.getProcessPID("crowdsec"); pid != 0 {
		t.Errorf("getProcessPID(non-numeric) = %d, want 0", pid)
	}

	// Command failure -> 0.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsFailCmd()
	}
	if pid := c.getProcessPID("crowdsec"); pid != 0 {
		t.Errorf("getProcessPID(fail) = %d, want 0", pid)
	}
}

func TestUc7SecMetricsGetCrowdSecAndSuricataPID(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd("777")
	}
	c := Uc7SecMetricsNewCollector()
	if pid := c.getCrowdSecPID(); pid != 777 {
		t.Errorf("getCrowdSecPID = %d, want 777", pid)
	}
	if pid := c.getSuricataPID(); pid != 777 {
		t.Errorf("getSuricataPID = %d, want 777", pid)
	}
}

func TestUc7SecMetricsReadLastLines(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd("line1\nline2\n")
	}
	c := Uc7SecMetricsNewCollector()
	out, err := c.readLastLines("/some/path", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "line1\nline2\n" {
		t.Errorf("readLastLines = %q", out)
	}

	// Command failure -> error.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsFailCmd()
	}
	if _, err := c.readLastLines("/some/path", 10); err == nil {
		t.Fatal("expected error when tail fails")
	}
}

func TestUc7SecMetricsGetCrowdSecActiveDecisions(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })

	// Valid JSON array of 3 decisions.
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd(`[{"id":1},{"id":2},{"id":3}]`)
	}
	c := Uc7SecMetricsNewCollector()
	count, err := c.getCrowdSecActiveDecisions()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Errorf("count = %d, want 3", count)
	}

	// Empty array -> 0.
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd(`[]`)
	}
	if count, err := c.getCrowdSecActiveDecisions(); err != nil || count != 0 {
		t.Errorf("empty array: count=%d err=%v, want 0/nil", count, err)
	}

	// Invalid JSON -> error.
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd("not json")
	}
	if _, err := c.getCrowdSecActiveDecisions(); err == nil {
		t.Fatal("expected error on invalid JSON")
	}

	// Command failure -> error.
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsFailCmd()
	}
	if _, err := c.getCrowdSecActiveDecisions(); err == nil {
		t.Fatal("expected error on command failure")
	}
}

func TestUc7SecMetricsAddCrowdSecDecisionsCount(t *testing.T) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	c := Uc7SecMetricsNewCollector()

	// Success path.
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd(`[{"a":1},{"a":2}]`)
	}
	m := map[string]interface{}{}
	c.addCrowdSecDecisionsCount(m)
	if m["cs_active_decisions_total"] != 2 {
		t.Errorf("cs_active_decisions_total = %v, want 2", m["cs_active_decisions_total"])
	}

	// Error path -> sets 0.
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsFailCmd()
	}
	m2 := map[string]interface{}{}
	c.addCrowdSecDecisionsCount(m2)
	if m2["cs_active_decisions_total"] != 0 {
		t.Errorf("error path should set 0, got %v", m2["cs_active_decisions_total"])
	}
}

func TestUc7SecMetricsAddSuricataConfig(t *testing.T) {
	c := Uc7SecMetricsNewCollector()
	m := map[string]interface{}{}
	c.addSuricataConfig(m)
	if m["version"] != "7.0.3" {
		t.Errorf("version = %v, want 7.0.3", m["version"])
	}
	if m["mode"] != "IDS" {
		t.Errorf("mode = %v, want IDS", m["mode"])
	}
	if m["interface"] != "ens18" {
		t.Errorf("interface = %v, want ens18", m["interface"])
	}
}

func TestUc7SecMetricsAddProcessMetricsPIDZero(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// pgrep returns empty -> pid 0 -> early return, no keys added.
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd("")
	}
	c := Uc7SecMetricsNewCollector()

	m := map[string]interface{}{}
	c.addCrowdSecProcessMetrics(m)
	if len(m) != 0 {
		t.Errorf("expected no metrics when pid=0, got %v", m)
	}

	m2 := map[string]interface{}{}
	c.addSuricataProcessMetrics(m2)
	if len(m2) != 0 {
		t.Errorf("expected no metrics when pid=0, got %v", m2)
	}
}

func TestUc7SecMetricsAddProcessMetricsRealPID(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	// pgrep returns the current test process PID, whose /proc entries exist.
	self := os.Getpid()
	execCommand = func(name string, args ...string) *exec.Cmd {
		return Uc7SecMetricsPrintfCmd(itoaUc7(self))
	}
	c := Uc7SecMetricsNewCollector()

	m := map[string]interface{}{}
	c.addCrowdSecProcessMetrics(m)
	if _, ok := m["cpu_usage_percent"]; !ok {
		t.Errorf("expected cpu_usage_percent key for real pid")
	}
	if _, ok := m["memory_usage_mb"]; !ok {
		t.Errorf("expected memory_usage_mb key for real pid")
	}
}

func TestUc7SecMetricsProcessCPUAndMemoryInvalidPID(t *testing.T) {
	c := Uc7SecMetricsNewCollector()
	// A PID extremely unlikely to exist.
	const bogus = 2147480000
	if cpu := c.getProcessCPU(bogus); cpu != 0.0 {
		t.Errorf("getProcessCPU(bogus) = %v, want 0", cpu)
	}
	if mem := c.getProcessMemory(bogus); mem != 0 {
		t.Errorf("getProcessMemory(bogus) = %v, want 0", mem)
	}
}

func TestUc7SecMetricsProcessMemoryRealPID(t *testing.T) {
	c := Uc7SecMetricsNewCollector()
	mem := c.getProcessMemory(os.Getpid())
	if mem < 0 {
		t.Errorf("getProcessMemory(self) = %d, want >= 0", mem)
	}
	// Also exercise the CPU path for a real pid (value not asserted).
	_ = c.getProcessCPU(os.Getpid())
}

func TestUc7SecMetricsCheckInstalledTools(t *testing.T) {
	dir := t.TempDir()
	statsPath := filepath.Join(dir, "stats.log")
	if err := os.WriteFile(statsPath, []byte("x"), 0o600); err != nil {
		t.Fatalf("write temp stats: %v", err)
	}
	c := Uc7SecMetricsNewCollector()
	c.suricataStatsPath = statsPath
	c.checkInstalledTools()
	if !c.suricataEnabled {
		t.Errorf("suricataEnabled should be true when stats path exists")
	}
}

func TestUc7SecMetricsFetchCrowdSecPrometheusMetrics(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("# comment\ncs_active_decisions 5\ncs_ratio 1.5\n"))
	}))
	t.Cleanup(srv.Close)

	c := Uc7SecMetricsNewCollector()
	c.crowdsecMetricsURL = srv.URL
	metrics, err := c.fetchCrowdSecPrometheusMetrics()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metrics["cs_active_decisions"] != 5 {
		t.Errorf("cs_active_decisions = %v, want 5", metrics["cs_active_decisions"])
	}
	if metrics["cs_ratio"] != 1.5 {
		t.Errorf("cs_ratio = %v, want 1.5", metrics["cs_ratio"])
	}
}

func TestUc7SecMetricsFetchCrowdSecPrometheusMetricsNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	c := Uc7SecMetricsNewCollector()
	c.crowdsecMetricsURL = srv.URL
	if _, err := c.fetchCrowdSecPrometheusMetrics(); err == nil {
		t.Fatal("expected error on non-200 status")
	}
}

func TestUc7SecMetricsFetchCrowdSecPrometheusMetricsBadURL(t *testing.T) {
	c := Uc7SecMetricsNewCollector()
	c.crowdsecMetricsURL = "http://%zz-invalid"
	if _, err := c.fetchCrowdSecPrometheusMetrics(); err == nil {
		t.Fatal("expected error on malformed URL")
	}
}

// itoaUc7 avoids importing strconv solely for one conversion in a helper.
func itoaUc7(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
