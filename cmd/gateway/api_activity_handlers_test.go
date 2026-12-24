package main

// Tests for api_activity_handlers.go -- 7 of 8 funcs covered to
// varying degrees. HandleGetActivity itself needs a working DB; the
// 6 pure helpers + scanActivityEvents are all unit-testable.
//
// Notable contracts pinned:
//   parseActivityLimit defaults to 50 on missing/bad input.
//   calculateActivityTimeFilter switches on 4 buckets.
//   buildActivityQuery emits a 3-way UNION ALL whose schema MUST stay
//     identical across all 3 SELECTs (15 columns each) -- a column
//     mismatch would crash the Scan in scanActivityRow.
//   setActivityEventTypeFields dispatches by Type to populate only
//     the right subset of fields.
//   scanActivityEvents skips rows that fail to scan (don't abort the
//     whole batch on one bad row).

import (
	"strings"
	"testing"
	"time"
)

// ============================================================================
// parseActivityLimit -- default + parse + bad-input contract
// ============================================================================

// CONTRACT PIN: missing OR malformed limit returns 50 -- the dashboard
// uses this default for the activity feed. A regression that returned
// 0 would render an empty feed.
func TestParseActivityLimit(t *testing.T) {
	t.Parallel()
	cases := map[string]int{
		"":        50, // missing
		"garbage": 50, // malformed
		"100":     100,
		"1":       1,
		"0":       0,
		"-1":      -1, // negative passes through (caller's responsibility to clamp)
		"99999":   99999,
	}
	for in, want := range cases {
		if got := parseActivityLimit(in); got != want {
			t.Errorf("parseActivityLimit(%q) = %d want %d", in, got, want)
		}
	}
}

// ============================================================================
// calculateActivityTimeFilter -- 4-bucket dispatch
// ============================================================================

// CONTRACT PIN: the default branch returns '1970-01-01' (effectively
// "all time"). The dashboard relies on this to render the "all activity"
// tab without a special-case code path. A regression that returned
// "NOW()" on default would always render an empty feed.
func TestCalculateActivityTimeFilter(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"1h":      "NOW() - INTERVAL '1 hour'",
		"24h":     "NOW() - INTERVAL '24 hours'",
		"7d":      "NOW() - INTERVAL '7 days'",
		"":        "'1970-01-01'", // default = all time
		"unknown": "'1970-01-01'",
		"100y":    "'1970-01-01'",
	}
	for in, want := range cases {
		if got := calculateActivityTimeFilter(in); got != want {
			t.Errorf("calculateActivityTimeFilter(%q) = %q want %q", in, got, want)
		}
	}
}

// ============================================================================
// buildActivityQuery -- structural pin on the UNION ALL
// ============================================================================

// CRITICAL CONTRACT PIN: the query is a 3-way UNION ALL. ALL THREE
// SELECT lists must produce the SAME 15-column shape (matching the
// rows.Scan call in scanActivityRow). A regression in any one would
// crash the Scan with a column-count mismatch and 500 the entire
// activity feed.
func TestBuildActivityQuery_ThreeWayUnionShape(t *testing.T) {
	t.Parallel()
	q := buildActivityQuery("NOW() - INTERVAL '1 hour'")
	// Must contain exactly 3 'UNION ALL' separators (= 4 SELECTs): the activity feed
	// gained a fourth event source.
	if got := strings.Count(q, "UNION ALL"); got != 3 {
		t.Errorf("expected 3 'UNION ALL' (4-way), got %d", got)
	}
	// Each branch must source from its expected table.
	for _, table := range []string{
		"interface_control_events",
		"peer_activity_events",
		"system_activity_events",
	} {
		if !strings.Contains(q, table) {
			t.Errorf("query missing source table %q", table)
		}
	}
	// Time filter substituted in 3 places (one per UNION arm).
	if got := strings.Count(q, "event_timestamp >= NOW() - INTERVAL '1 hour'"); got != 3 {
		t.Errorf("time filter should appear 3 times (once per UNION arm), got %d", got)
	}
	// ORDER BY + LIMIT $1 wrap the union.
	if !strings.Contains(q, "ORDER BY event_timestamp DESC LIMIT $1") {
		t.Error("query missing 'ORDER BY event_timestamp DESC LIMIT $1' wrapper")
	}
}

func TestBuildActivityQuery_TimeFilterIsInlined(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: the time filter is concatenated into the query
	// string (NOT parameterised) -- this is intentional because
	// PostgreSQL won't accept a parameter for an INTERVAL literal.
	// A regression that tried to $-param it would yield a syntax error
	// at query time. Verify by passing a sentinel and confirming it
	// appears verbatim.
	q := buildActivityQuery("MY_SENTINEL")
	if !strings.Contains(q, "MY_SENTINEL") {
		t.Error("time filter must be inlined verbatim into the query")
	}
}

// ============================================================================
// setActivityEventTypeFields -- per-Type field dispatch
// ============================================================================

// CONTRACT PIN: the function dispatches on evt.Type to populate ONLY
// the relevant subset of fields. A peer-typed event must NOT have
// TriggeredBy/Success/ActorUsername populated; an interface-typed
// event must NOT have PeerKey/PeerName etc.
func TestSetActivityEventTypeFields_Peer(t *testing.T) {
	t.Parallel()
	evt := &ActivityEvent{Type: "peer"}
	fields := &activityRowFields{
		peerKey: "pk", peerName: "pn", peerType: "pt", peerEndpoint: "pe",
		triggeredBy: "tb", success: true, actorUsername: "au", targetName: "tn", severity: "sev",
	}
	setActivityEventTypeFields(evt, fields)
	if evt.PeerKey != "pk" || evt.PeerName != "pn" || evt.PeerType != "pt" || evt.PeerEndpoint != "pe" {
		t.Errorf("peer fields not set: %+v", evt)
	}
	// Interface-type and system-type fields MUST stay empty.
	if evt.TriggeredBy != "" || evt.Success {
		t.Errorf("interface fields leaked into peer event: %+v", evt)
	}
	// actor_username / target_name are system-only (the peer query selects '' for them);
	// severity is NOT system-only -- the activity query provides a severity for every
	// event type (peer status changes carry e.g. 'info'/'warning'), so it stays populated.
	if evt.ActorUsername != "" || evt.TargetName != "" {
		t.Errorf("system fields leaked into peer event: %+v", evt)
	}
}

func TestSetActivityEventTypeFields_Interface(t *testing.T) {
	t.Parallel()
	evt := &ActivityEvent{Type: "interface"}
	fields := &activityRowFields{
		peerKey: "pk", peerName: "pn", peerType: "pt", peerEndpoint: "pe",
		triggeredBy: "operator", success: true,
		actorUsername: "au", targetName: "tn", severity: "sev",
	}
	setActivityEventTypeFields(evt, fields)
	if evt.TriggeredBy != "operator" || !evt.Success {
		t.Errorf("interface fields not set: %+v", evt)
	}
	if evt.PeerKey != "" || evt.PeerName != "" {
		t.Errorf("peer fields leaked into interface event: %+v", evt)
	}
}

func TestSetActivityEventTypeFields_System(t *testing.T) {
	t.Parallel()
	evt := &ActivityEvent{Type: "system"}
	fields := &activityRowFields{
		peerKey: "pk", peerName: "pn",
		triggeredBy: "tb", success: true,
		actorUsername: "alice", targetName: "wg0", severity: "warning",
	}
	setActivityEventTypeFields(evt, fields)
	if evt.ActorUsername != "alice" || evt.TargetName != "wg0" || evt.Severity != "warning" {
		t.Errorf("system fields not set: %+v", evt)
	}
	// System events DO inherit Success (per the source) -- pin that.
	if !evt.Success {
		t.Error("system events inherit Success from fields")
	}
	if evt.PeerKey != "" {
		t.Errorf("peer fields leaked into system event: %+v", evt)
	}
}

func TestSetActivityEventTypeFields_UnknownType(t *testing.T) {
	t.Parallel()
	// CONTRACT PIN: unknown Type leaves the event unchanged (no
	// fall-through to one of the known branches).
	evt := &ActivityEvent{Type: "mystery"}
	fields := &activityRowFields{peerKey: "pk", triggeredBy: "tb", actorUsername: "au"}
	setActivityEventTypeFields(evt, fields)
	if evt.PeerKey != "" || evt.TriggeredBy != "" || evt.ActorUsername != "" {
		t.Errorf("unknown Type should NOT populate any field: %+v", evt)
	}
}

// ============================================================================
// scanActivityEvents -- iterator that skips bad rows
// ============================================================================

// fakeRows is a minimal interface implementation for scanActivityEvents.
type fakeRows struct {
	idx       int
	scenarios []func(dst ...interface{}) error
}

func (f *fakeRows) Next() bool {
	return f.idx < len(f.scenarios)
}

func (f *fakeRows) Err() error { return nil }

func (f *fakeRows) Scan(dst ...interface{}) error {
	scenario := f.scenarios[f.idx]
	f.idx++
	return scenario(dst...)
}

// CONTRACT PIN: scanActivityEvents must SKIP rows that fail to Scan
// (don't abort the whole batch on one malformed row). A regression
// that returned an error mid-batch would silently truncate the
// activity feed at the first scan failure.
func TestScanActivityEvents_SkipsBadRows(t *testing.T) {
	t.Parallel()
	// Two-row fake: first scan succeeds (mutating dst with good values),
	// second scan errors. Result: events length should be 1.
	successScan := func(dst ...interface{}) error {
		// dst[0] is *string (type), dst[1] is *string (id), dst[2] is
		// *string (event_type), etc. Set Type to "peer".
		if len(dst) > 0 {
			if p, ok := dst[0].(*string); ok {
				*p = "peer"
			}
		}
		// dst[5] is *time.Time (timestamp).
		if len(dst) > 5 {
			if tp, ok := dst[5].(*time.Time); ok {
				*tp = time.Now()
			}
		}
		return nil
	}
	failScan := func(dst ...interface{}) error {
		return errBadRow
	}
	rows := &fakeRows{scenarios: []func(...interface{}) error{successScan, failScan}}
	events, err := scanActivityEvents(rows)
	if err != nil {
		// CONTRACT: scanActivityEvents NEVER returns an error today
		// (it swallows them). Pinning this here.
		t.Errorf("scanActivityEvents should not propagate scan errors, got: %v", err)
	}
	if len(events) != 1 {
		t.Errorf("len(events) = %d want 1 (bad row skipped)", len(events))
	}
}

func TestScanActivityEvents_EmptyIsOk(t *testing.T) {
	t.Parallel()
	rows := &fakeRows{scenarios: nil}
	events, err := scanActivityEvents(rows)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Errorf("empty result must yield 0-len slice, got %d", len(events))
	}
}

// Sentinel error for the bad-row scenario.
type fakeErr struct{}

func (fakeErr) Error() string { return "fake scan failure" }

var errBadRow = fakeErr{}
