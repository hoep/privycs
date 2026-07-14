package main

// Pins the OBSERVABILITY of the VPN metrics write path.
//
// The bug these tests exist for: agent-privycs-dev stopped writing
// wireguard_metrics_timeseries rows at 10:26:37 while everything upstream kept
// working -- the agent collected and sent, the gateway received and parsed
// ("Found 104 interfaces for agent agent-privycs-dev"), and ZERO rows were
// written with NOT A SINGLE log line. The write was guarded by a bare
// `if len(tsRows) > 0`, so "wrote nothing" and "wrote everything" looked
// identical in the log. That silence is what hid the fault for hours.
//
// Every test below fails if a silent no-op is reintroduced anywhere on the path:
//
//	interfaces parsed > 0 and rows produced == 0        -> must be an ERROR
//	rows offered to the DB > 0 and rows accepted == 0    -> must be an ERROR
//	a hole between two row-producing cycles of an agent  -> must be a WARNING
//
// and equally: a healthy cycle must stay QUIET, so the loud path keeps meaning
// something.

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// log capture
// ============================================================================

// mzrCapture is a logger.LogOutput that records what the code under test logged,
// so a test can assert on the log itself. The whole point of the fix is the log
// line, so the log line is what has to be asserted -- a behavioural proxy would
// not fail if someone downgraded the ERROR back to a Debug.
type mzrCapture struct {
	mu      sync.Mutex
	entries []logger.StructuredLog
}

func (c *mzrCapture) Write(entry logger.StructuredLog) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = append(c.entries, entry)
	return nil
}

func (c *mzrCapture) Close() error { return nil }
func (c *mzrCapture) Name() string { return "mzr-capture" }

// has reports whether an entry at the given level contains every one of the
// given substrings.
func (c *mzrCapture) has(level string, substrings ...string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, entry := range c.entries {
		if entry.Level != level {
			continue
		}
		matched := true
		for _, want := range substrings {
			if !strings.Contains(entry.Message, want) {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

// hasAnyFor reports whether ANY WARNING or ERROR mentioning the agent was logged.
// Used to pin the quiet direction: a healthy cycle must not be noisy.
func (c *mzrCapture) hasAnyFor(agentID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, entry := range c.entries {
		if entry.Level != "WARNING" && entry.Level != "ERROR" {
			continue
		}
		if strings.Contains(entry.Message, agentID) {
			return true
		}
	}
	return false
}

func (c *mzrCapture) dump() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	var b strings.Builder
	for _, entry := range c.entries {
		fmt.Fprintf(&b, "\n  [%s] %s", entry.Level, entry.Message)
	}
	if b.Len() == 0 {
		return "\n  (nothing logged)"
	}
	return b.String()
}

// mzrCaptureLogs redirects the global structured logger into a capture for the
// duration of the test. Level WARNING: the two outcomes under test are a WARNING
// and an ERROR, and staying above DEBUG keeps the capture from filling up with
// the rest of the package's chatter.
func mzrCaptureLogs(t *testing.T) *mzrCapture {
	t.Helper()
	capture := &mzrCapture{}
	previous := logger.GetGlobalLogger()
	logger.SetGlobalLogger(logger.NewStructuredLogger(logger.LoggerConfig{
		Component: "gateway-test",
		Level:     logger.WARNING,
		Outputs:   []logger.LogOutput{capture},
	}))
	t.Cleanup(func() { logger.SetGlobalLogger(previous) })
	return capture
}

// mzrResetCycleStats clears the per-agent cycle bookkeeping for one agent so the
// tests do not depend on each other's ordering.
func mzrResetCycleStats(agentID string) {
	vpnCycleStatsMu.Lock()
	delete(vpnCycleStats, agentID)
	vpnCycleStatsMu.Unlock()
}

// ============================================================================
// noteVPNMetricsCycle -- the accounting itself
// ============================================================================

// GUARANTEE: a cycle that carried interfaces but produced ZERO timeseries rows
// MUST be logged at ERROR. This is exactly the agent-privycs-dev failure: 104
// interfaces in, 0 rows out, no log line. Delete the Error call and this fails.
func TestNoteVPNMetricsCycle_ZeroRowsWithInterfacesIsLoud(t *testing.T) {
	const agentID = "mzr-agent-zero-rows"
	mzrResetCycleStats(agentID)
	capture := mzrCaptureLogs(t)

	noteVPNMetricsCycle(agentID, 104, 0)

	if !capture.has("ERROR", agentID, "ZERO", "104") {
		t.Fatalf("a cycle with 104 interfaces and 0 rows must be logged at ERROR naming the agent, the word ZERO and the interface count; got:%s", capture.dump())
	}
}

// GUARANTEE: consecutive zero-row cycles keep being reported, and the report
// carries how many in a row -- a fault that persists must not decay into silence
// after the first cycle.
func TestNoteVPNMetricsCycle_ConsecutiveZeroCyclesKeepReporting(t *testing.T) {
	const agentID = "mzr-agent-consecutive"
	mzrResetCycleStats(agentID)
	capture := mzrCaptureLogs(t)

	noteVPNMetricsCycle(agentID, 12, 0)
	noteVPNMetricsCycle(agentID, 12, 0)
	noteVPNMetricsCycle(agentID, 12, 0)

	if !capture.has("ERROR", agentID, "3 consecutive zero-row cycles") {
		t.Fatalf("the third consecutive zero-row cycle must still be reported and must count the streak; got:%s", capture.dump())
	}
}

// GUARANTEE (quiet direction): a healthy cycle that wrote rows logs NOTHING at
// WARNING/ERROR. Without this, the loud path could be "fixed" by logging on every
// cycle, which is just a different way of hiding the fault.
func TestNoteVPNMetricsCycle_HealthyCycleIsQuiet(t *testing.T) {
	const agentID = "mzr-agent-healthy"
	mzrResetCycleStats(agentID)
	capture := mzrCaptureLogs(t)

	noteVPNMetricsCycle(agentID, 104, 771)
	noteVPNMetricsCycle(agentID, 104, 771)

	if capture.hasAnyFor(agentID) {
		t.Fatalf("a cycle that wrote rows must not log at WARNING/ERROR; got:%s", capture.dump())
	}
}

// GUARANTEE: an EMPTY payload (no interfaces, no rows) is not an error. An agent
// with no VPN interfaces is a normal state, and reporting it would train everyone
// to ignore the message.
func TestNoteVPNMetricsCycle_NoInterfacesIsNotAnError(t *testing.T) {
	const agentID = "mzr-agent-no-interfaces"
	mzrResetCycleStats(agentID)
	capture := mzrCaptureLogs(t)

	noteVPNMetricsCycle(agentID, 0, 0)

	if capture.hasAnyFor(agentID) {
		t.Fatalf("an agent that reports no interfaces at all must not be reported as broken; got:%s", capture.dump())
	}
}

// GUARANTEE: a HOLE in an agent's row output is reported when the next cycle
// lands. Cycles that never reach the writer (dropped in the gateway's inbound
// queue) cannot log for themselves; the next surviving cycle notices the gap.
func TestNoteVPNMetricsCycle_GapBetweenRowProducingCyclesIsReported(t *testing.T) {
	const agentID = "mzr-agent-gap"
	mzrResetCycleStats(agentID)

	// A previous cycle wrote rows well beyond the gap threshold ago.
	vpnCycleStatsMu.Lock()
	vpnCycleStats[agentID] = &vpnCycleStat{lastRowWrite: time.Now().Add(-10 * vpnMetricsCycleGap)}
	vpnCycleStatsMu.Unlock()

	capture := mzrCaptureLogs(t)
	noteVPNMetricsCycle(agentID, 104, 771)

	if !capture.has("WARNING", agentID, "gap") {
		t.Fatalf("a gap larger than %s between two row-producing cycles must be reported; got:%s", vpnMetricsCycleGap, capture.dump())
	}
}

// GUARANTEE (quiet direction): back-to-back healthy cycles inside the threshold
// do not report a gap.
func TestNoteVPNMetricsCycle_NormalCadenceReportsNoGap(t *testing.T) {
	const agentID = "mzr-agent-cadence"
	mzrResetCycleStats(agentID)

	// The agents' real cadence is 16-21 s, comfortably inside the threshold.
	vpnCycleStatsMu.Lock()
	vpnCycleStats[agentID] = &vpnCycleStat{lastRowWrite: time.Now().Add(-20 * time.Second)}
	vpnCycleStatsMu.Unlock()

	capture := mzrCaptureLogs(t)
	noteVPNMetricsCycle(agentID, 104, 771)

	if capture.hasAnyFor(agentID) {
		t.Fatalf("a cycle at the normal 16-21 s cadence must not be reported as a gap; got:%s", capture.dump())
	}
}

// ============================================================================
// writeAgentMetricsVPNData -- the parse path that produced the silent no-op
// ============================================================================

// mzrWriter builds a DatabaseMetricsWriter backed by sqlmock.
func mzrWriter(t *testing.T) (*DatabaseMetricsWriter, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewDatabaseMetricsWriter(&ConnectionPoolManager{currentDB: db}), mock
}

// GUARANTEE: the END-TO-END parse path is loud. 104 interface entries arrive,
// every one of them is dropped by the collection loop, no INSERT is issued -- and
// that MUST NOT be silent. This is the shape of the production incident, driven
// through the real entry point (WriteVPNMetrics), not through the helper.
//
// The mock deliberately declares NO INSERT expectation: if the code inserted
// anything here the test would fail on an unexpected call, which pins the other
// half of the statement ("zero rows were written").
func TestWriteAgentMetricsVPNData_InterfacesParsedButZeroRowsIsLoud(t *testing.T) {
	const agentID = "mzr-agent-parse-path"
	mzrResetCycleStats(agentID)
	capture := mzrCaptureLogs(t)

	dmw, mock := mzrWriter(t)

	// Interface entries that carry no "name" -- the collection loop drops them, so
	// 104 interfaces produce 0 timeseries rows.
	interfaces := make([]interface{}, 0, 104)
	for i := 0; i < 104; i++ {
		interfaces = append(interfaces, map[string]interface{}{
			"connected_peers": 1,
			"bytes_received":  float64(i),
		})
	}

	// The site-to-site reconcile at the tail of the path always runs; it is not what
	// is under test, so it is simply allowed to execute.
	mock.ExpectExec("UPDATE site_to_site_links").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE site_to_site_links").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("UPDATE site_to_site_links").WillReturnResult(sqlmock.NewResult(0, 0))

	err := dmw.WriteVPNMetrics(agentID, []GatewayMessage{{
		Type:      "metrics",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "agent_metrics",
			"vpn":         map[string]interface{}{"interfaces": interfaces},
		},
	}})
	if err != nil {
		t.Fatalf("WriteVPNMetrics: %v", err)
	}

	if !capture.has("ERROR", agentID, "ZERO", "104") {
		t.Fatalf("104 parsed interfaces that produce no rows must be reported at ERROR; got:%s", capture.dump())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unexpected database traffic on a zero-row cycle: %v", err)
	}
}

// GUARANTEE: a payload whose "interfaces" key is present but is not an array
// drops the WHOLE cycle -- that must be a WARNING, not a Debug. Same class of
// silent no-op, different trigger.
func TestWriteAgentMetricsVPNData_MalformedInterfacesIsLoud(t *testing.T) {
	const agentID = "mzr-agent-malformed"
	mzrResetCycleStats(agentID)
	capture := mzrCaptureLogs(t)

	dmw, _ := mzrWriter(t)

	err := dmw.WriteVPNMetrics(agentID, []GatewayMessage{{
		Type:      "metrics",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "agent_metrics",
			// interfaces as an object instead of an array
			"vpn": map[string]interface{}{"interfaces": map[string]interface{}{"wg0": "up"}},
		},
	}})
	if err != nil {
		t.Fatalf("WriteVPNMetrics: %v", err)
	}

	if !capture.has("WARNING", agentID, "interfaces") {
		t.Fatalf("a non-array interfaces payload drops the whole cycle and must be reported; got:%s", capture.dump())
	}
}

// ============================================================================
// WriteWireGuardTimeseriesBatch -- the INSERT that can succeed and write nothing
// ============================================================================

func mzrRows(n int) []wgTimeseriesRow {
	ts := time.Now()
	rows := make([]wgTimeseriesRow, 0, n)
	for i := 0; i < n; i++ {
		rows = append(rows, wgTimeseriesRow{
			ts:            ts,
			interfaceName: fmt.Sprintf("wg%d", i),
			rxBytes:       int64(i),
			txBytes:       int64(i),
		})
	}
	return rows
}

// GUARANTEE: an INSERT that COMMITS successfully while accepting zero rows (every
// row swallowed by ON CONFLICT DO NOTHING) must be an ERROR. Before the fix this
// returned nil and looked exactly like a healthy write -- the database was the
// last place the rows could vanish silently, and it did not report either.
func TestWriteWireGuardTimeseriesBatch_ZeroRowsAcceptedIsLoud(t *testing.T) {
	const agentID = "mzr-agent-conflict"
	capture := mzrCaptureLogs(t)
	dmw, mock := mzrWriter(t)

	mock.ExpectBegin()
	mock.ExpectExec("SET LOCAL synchronous_commit").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO wireguard_metrics_timeseries").
		WillReturnResult(sqlmock.NewResult(0, 0)) // committed, but nothing accepted
	mock.ExpectCommit()

	if err := dmw.WriteWireGuardTimeseriesBatch(context.Background(), agentID, mzrRows(3)); err != nil {
		t.Fatalf("WriteWireGuardTimeseriesBatch: %v", err)
	}

	if !capture.has("ERROR", agentID, "inserted 0 of 3") {
		t.Fatalf("an INSERT that accepts none of the offered rows must be reported at ERROR; got:%s", capture.dump())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// GUARANTEE (quiet direction): when the database accepts the rows, nothing is
// logged. Pins that the accounting reads the REAL RowsAffected and does not just
// shout on every batch.
func TestWriteWireGuardTimeseriesBatch_AcceptedRowsAreQuiet(t *testing.T) {
	const agentID = "mzr-agent-accepted"
	capture := mzrCaptureLogs(t)
	dmw, mock := mzrWriter(t)

	mock.ExpectBegin()
	mock.ExpectExec("SET LOCAL synchronous_commit").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO wireguard_metrics_timeseries").
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectCommit()

	if err := dmw.WriteWireGuardTimeseriesBatch(context.Background(), agentID, mzrRows(3)); err != nil {
		t.Fatalf("WriteWireGuardTimeseriesBatch: %v", err)
	}

	if capture.hasAnyFor(agentID) {
		t.Fatalf("a batch whose rows were accepted must not log at WARNING/ERROR; got:%s", capture.dump())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// ============================================================================
// execMetricsChunkNoSyncRows -- the row count the accounting is built on
// ============================================================================

// GUARANTEE: the low-level exec reports how many rows the database accepted.
// Everything above depends on this number being real.
func TestExecMetricsChunkNoSyncRows_ReturnsAcceptedRowCount(t *testing.T) {
	dmw, mock := mzrWriter(t)

	mock.ExpectBegin()
	mock.ExpectExec("SET LOCAL synchronous_commit").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO wireguard_metrics_timeseries").WillReturnResult(sqlmock.NewResult(0, 7))
	mock.ExpectCommit()

	affected, err := dmw.execMetricsChunkNoSyncRows(context.Background(),
		"INSERT INTO wireguard_metrics_timeseries (time) VALUES (NOW())", nil)
	if err != nil {
		t.Fatalf("execMetricsChunkNoSyncRows: %v", err)
	}
	if affected != 7 {
		t.Errorf("affected rows = %d, want 7", affected)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// GUARANTEE: a driver that cannot report RowsAffected yields -1 ("not
// measurable"), NOT 0. Conflating the two would turn every write into a false
// "inserted 0 rows" alarm and the loud path would be discarded as noise within a
// day.
func TestExecMetricsChunkNoSyncRows_UnknownRowCountIsNotZero(t *testing.T) {
	dmw, mock := mzrWriter(t)

	mock.ExpectBegin()
	mock.ExpectExec("SET LOCAL synchronous_commit").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO wireguard_metrics_timeseries").
		WillReturnResult(sqlmock.NewErrorResult(fmt.Errorf("RowsAffected not supported")))
	mock.ExpectCommit()

	affected, err := dmw.execMetricsChunkNoSyncRows(context.Background(),
		"INSERT INTO wireguard_metrics_timeseries (time) VALUES (NOW())", nil)
	if err != nil {
		t.Fatalf("a committed write whose row count is unknown must not be an error, got: %v", err)
	}
	if affected != -1 {
		t.Errorf("unknown row count = %d, want -1 (not 0, which means 'nothing was written')", affected)
	}
}

// GUARANTEE: when the row count is UNKNOWN, the batch must not raise the
// zero-row alarm. Pairs with the test above: unknown is not zero.
func TestWriteWireGuardTimeseriesBatch_UnknownRowCountRaisesNoFalseAlarm(t *testing.T) {
	const agentID = "mzr-agent-unknown-count"
	capture := mzrCaptureLogs(t)
	dmw, mock := mzrWriter(t)

	mock.ExpectBegin()
	mock.ExpectExec("SET LOCAL synchronous_commit").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO wireguard_metrics_timeseries").
		WillReturnResult(sqlmock.NewErrorResult(fmt.Errorf("RowsAffected not supported")))
	mock.ExpectCommit()

	if err := dmw.WriteWireGuardTimeseriesBatch(context.Background(), agentID, mzrRows(2)); err != nil {
		t.Fatalf("WriteWireGuardTimeseriesBatch: %v", err)
	}

	if capture.has("ERROR", agentID, "inserted 0 of") {
		t.Fatalf("an unmeasurable row count must not be reported as 'nothing written'; got:%s", capture.dump())
	}
}
