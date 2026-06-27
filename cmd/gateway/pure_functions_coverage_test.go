package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

// pure_functions_coverage_test.go covers value-in/value-out helpers that perform
// no DB, exec, network, or HTTP I/O. These are the "easy win" pure functions in
// the large cmd/gateway package. All tests are table-driven and run -short safe.

// ---------------------------------------------------------------------------
// notification_email_render.go
// ---------------------------------------------------------------------------

func TestPrettifyMetadataKey_Coverage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"snake_case", "agent_id", "Agent Id"},
		{"kebab_case", "last-handshake", "Last Handshake"},
		{"single_word", "source", "Source"},
		{"mixed_separators", "vpn_peer-name", "Vpn Peer Name"},
		{"already_capitalized", "Agent", "Agent"},
		{"empty", "", ""},
		{"leading_separator", "_agent", "Agent"},
		{"double_separator", "agent__id", "Agent Id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := prettifyMetadataKey(tc.in); got != tc.want {
				t.Fatalf("prettifyMetadataKey(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestPushoverPriorityAndSound_Coverage(t *testing.T) {
	tests := []struct {
		severity     NotificationSeverity
		wantPriority int
		wantSound    string
	}{
		{SeverityCritical, 1, "siren"},
		{"error", 1, "siren"},
		{"ERROR", 1, "siren"}, // case-insensitive
		{SeverityWarning, 0, "pushover"},
		{SeveritySuccess, -1, "magic"},
		{SeverityInfo, -1, "incoming"},
		{"something-else", -1, "incoming"},
		{"", -1, "incoming"},
	}
	for _, tc := range tests {
		t.Run(string(tc.severity), func(t *testing.T) {
			prio, sound := pushoverPriorityAndSound(tc.severity)
			if prio != tc.wantPriority || sound != tc.wantSound {
				t.Fatalf("pushoverPriorityAndSound(%q) = (%d,%q), want (%d,%q)",
					tc.severity, prio, sound, tc.wantPriority, tc.wantSound)
			}
		})
	}
}

func TestNotificationSeverityLabel_Coverage(t *testing.T) {
	tests := []struct {
		in   NotificationSeverity
		want string
	}{
		{SeverityCritical, "CRITICAL"},
		{SeverityInfo, "INFO"},
		{"", "INFO"},
		{"  ", "INFO"}, // whitespace-only trims to empty -> INFO
		{"  warning  ", "WARNING"},
		{"success", "SUCCESS"},
	}
	for _, tc := range tests {
		t.Run(string(tc.in), func(t *testing.T) {
			if got := notificationSeverityLabel(tc.in); got != tc.want {
				t.Fatalf("notificationSeverityLabel(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNotificationSeverityColor_Coverage(t *testing.T) {
	tests := []struct {
		in   NotificationSeverity
		want string
	}{
		{SeverityCritical, dsColorError},
		{"error", dsColorError},
		{SeverityWarning, dsColorWarning},
		{SeveritySuccess, dsColorSuccess},
		{SeverityInfo, dsColorInfo},
		{"unknown", dsColorInfo},
	}
	for _, tc := range tests {
		t.Run(string(tc.in), func(t *testing.T) {
			if got := notificationSeverityColor(tc.in); got != tc.want {
				t.Fatalf("notificationSeverityColor(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestBuildNotificationDetailRows_Coverage(t *testing.T) {
	ts := time.Date(2026, 6, 25, 10, 30, 0, 0, time.UTC)

	// Event with empty Source and Message; metadata sorted deterministically.
	ev := NotificationEvent{
		Severity:  SeverityWarning,
		Category:  NotificationCategory("system"),
		Type:      NotificationEventType("agent_disconnected"),
		Source:    "", // omitted because empty
		Timestamp: ts,
		Metadata: map[string]interface{}{
			"zeta_key":  "last",
			"alpha_key": "first",
			"blank":     "", // omitted because empty after trim
		},
	}

	rows := buildNotificationDetailRows(ev)

	// Build a label->value map for easier assertions.
	got := map[string]string{}
	var labels []string
	for _, r := range rows {
		got[r.Label] = r.Value
		labels = append(labels, r.Label)
	}

	if got["Severity"] != "WARNING" {
		t.Errorf("Severity row = %q, want WARNING", got["Severity"])
	}
	if got["Category"] != "system" {
		t.Errorf("Category row = %q, want system", got["Category"])
	}
	if got["Type"] != "agent_disconnected" {
		t.Errorf("Type row = %q, want agent_disconnected", got["Type"])
	}
	if _, ok := got["Source"]; ok {
		t.Error("empty Source should be omitted")
	}
	if got["Time"] != ts.Format(time.RFC1123) {
		t.Errorf("Time row = %q, want %q", got["Time"], ts.Format(time.RFC1123))
	}
	// metadata: prettified keys, blank value dropped
	if got["Zeta Key"] != "last" || got["Alpha Key"] != "first" {
		t.Errorf("metadata rows wrong: %#v", got)
	}
	if _, ok := got["Blank"]; ok {
		t.Error("blank metadata value should be omitted")
	}

	// Deterministic ordering: metadata keys sorted alphabetically and after Time.
	timeIdx, alphaIdx, zetaIdx := -1, -1, -1
	for i, l := range labels {
		switch l {
		case "Time":
			timeIdx = i
		case "Alpha Key":
			alphaIdx = i
		case "Zeta Key":
			zetaIdx = i
		}
	}
	if !(timeIdx < alphaIdx && alphaIdx < zetaIdx) {
		t.Errorf("ordering wrong: Time=%d Alpha=%d Zeta=%d (labels=%v)", timeIdx, alphaIdx, zetaIdx, labels)
	}
}

func TestBuildNotificationDetailRows_NoMetadata(t *testing.T) {
	ev := NotificationEvent{
		Severity:  SeverityInfo,
		Category:  NotificationCategory("vpn"),
		Type:      NotificationEventType("connected"),
		Source:    "agent-host",
		Timestamp: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	rows := buildNotificationDetailRows(ev)
	// Severity, Category, Type, Source, Time = 5 rows.
	if len(rows) != 5 {
		t.Fatalf("expected 5 rows, got %d: %#v", len(rows), rows)
	}
	if rows[3].Label != "Source" || rows[3].Value != "agent-host" {
		t.Errorf("Source row = %#v", rows[3])
	}
}

func TestRenderNotificationEmailText_Coverage(t *testing.T) {
	ts := time.Date(2026, 6, 25, 10, 30, 0, 0, time.UTC)
	ev := NotificationEvent{
		Severity:  SeverityCritical,
		Category:  NotificationCategory("system"),
		Type:      NotificationEventType("agent_down"),
		Title:     "Agent offline",
		Message:   "Agent failed to respond",
		Source:    "host1",
		Timestamp: ts,
	}

	out := renderNotificationEmailText(ev, "https://dash.example/")

	for _, want := range []string{
		"Privycs notification",
		"====================",
		"[CRITICAL] Agent offline",
		"Agent failed to respond",
		"Severity: CRITICAL",
		"Category: system",
		"Source: host1",
		"View in dashboard: https://dash.example/",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("text output missing %q\n---\n%s", want, out)
		}
	}

	// No dashboard URL and empty message -> omit those lines.
	ev.Message = "   "
	out2 := renderNotificationEmailText(ev, "")
	if strings.Contains(out2, "View in dashboard") {
		t.Error("empty dashboardURL should omit dashboard line")
	}
	if strings.Contains(out2, "Agent failed to respond") {
		t.Error("whitespace-only message should be omitted")
	}
}

func TestRenderNotificationEmailHTML_Coverage(t *testing.T) {
	ts := time.Date(2026, 6, 25, 10, 30, 0, 0, time.UTC)
	ev := NotificationEvent{
		Severity:  SeverityWarning,
		Category:  NotificationCategory("system"),
		Title:     "Disk <space> low",
		Message:   "Free space 5%",
		Source:    "host2",
		Timestamp: ts,
	}

	out := renderNotificationEmailHTML(ev, "https://dash.example/path")

	if !strings.HasPrefix(out, "<!DOCTYPE html>") {
		t.Error("HTML must start with doctype")
	}
	// Title is HTML-escaped.
	if !strings.Contains(out, "Disk &lt;space&gt; low") {
		t.Error("title not HTML-escaped")
	}
	// Accent color is the warning color.
	if !strings.Contains(out, dsColorWarning) {
		t.Error("warning accent color missing")
	}
	// Severity label badge.
	if !strings.Contains(out, "WARNING") {
		t.Error("severity label missing")
	}
	// Dashboard button rendered with escaped URL.
	if !strings.Contains(out, "View in dashboard") {
		t.Error("dashboard button missing when URL present")
	}
	if !strings.Contains(out, "https://dash.example/path") {
		t.Error("dashboard URL missing")
	}

	// Without a dashboard URL the button is omitted.
	out2 := renderNotificationEmailHTML(ev, "")
	if strings.Contains(out2, "View in dashboard") {
		t.Error("dashboard button should be omitted when URL empty")
	}
}

func TestRenderPushoverMessageHTML_Coverage(t *testing.T) {
	ts := time.Date(2026, 6, 25, 10, 30, 0, 0, time.UTC)
	ev := NotificationEvent{
		Severity:  SeverityCritical,
		Category:  NotificationCategory("security"),
		Title:     "Breach",
		Message:   "Unauthorized <login>",
		Source:    "gw",
		Timestamp: ts,
	}

	out := renderPushoverMessageHTML(ev, "")

	if !strings.Contains(out, "<b>CRITICAL</b>") {
		t.Error("severity badge missing")
	}
	if !strings.Contains(out, dsColorError) {
		t.Error("critical accent color missing")
	}
	// Message HTML-escaped.
	if !strings.Contains(out, "Unauthorized &lt;login&gt;") {
		t.Error("message not escaped")
	}
	if !strings.Contains(out, "<b>Source:</b> gw") {
		t.Error("source line missing")
	}
	if !strings.Contains(out, "<b>Category:</b> security") {
		t.Error("category line missing")
	}
	if !strings.Contains(out, "<b>Time:</b>") {
		t.Error("time line missing")
	}

	// Empty source/category/message -> those lines omitted.
	ev2 := NotificationEvent{
		Severity:  SeverityInfo,
		Timestamp: ts,
	}
	out2 := renderPushoverMessageHTML(ev2, "")
	if strings.Contains(out2, "Source:") || strings.Contains(out2, "Category:") {
		t.Error("empty source/category lines should be omitted")
	}
	if !strings.Contains(out2, "<b>Time:</b>") {
		t.Error("time line should always be present")
	}
}

// ---------------------------------------------------------------------------
// gateway_local_routing.go - buildRouteKey (pure; receiver unused)
// ---------------------------------------------------------------------------

func TestBuildRouteKey_Coverage(t *testing.T) {
	g := &Gateway{}
	tests := []struct {
		name  string
		route RouteSpec
		want  string
	}{
		{
			name:  "destination_only",
			route: RouteSpec{Destination: "10.0.0.0/24"},
			want:  "10.0.0.0/24",
		},
		{
			name:  "with_gateway",
			route: RouteSpec{Destination: "10.0.0.0/24", Gateway: "10.0.0.1"},
			want:  "10.0.0.0/24 via 10.0.0.1",
		},
		{
			name:  "with_interface",
			route: RouteSpec{Destination: "10.0.0.0/24", Interface: "wg0"},
			want:  "10.0.0.0/24 dev wg0",
		},
		{
			name:  "gateway_and_interface",
			route: RouteSpec{Destination: "10.0.0.0/24", Gateway: "10.0.0.1", Interface: "wg0"},
			want:  "10.0.0.0/24 via 10.0.0.1 dev wg0",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := g.buildRouteKey(tc.route); got != tc.want {
				t.Fatalf("buildRouteKey(%#v) = %q, want %q", tc.route, got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// security_middleware.go - formatInt
// ---------------------------------------------------------------------------

func TestFormatInt_Coverage(t *testing.T) {
	tests := []struct {
		in   int
		want string
	}{
		{0, "0"},
		{7, "7"},
		{42, "42"},
		{1000, "1000"},
		{-5, "0"}, // negatives clamped to 0
		{123456, "123456"},
	}
	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			if got := formatInt(tc.in); got != tc.want {
				t.Fatalf("formatInt(%d) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// shield_provider_link_integration.go - CalculateVethSubnet
// ---------------------------------------------------------------------------

func TestCalculateVethSubnet_Coverage(t *testing.T) {
	tests := []struct {
		peerID       int
		wantHost     string
		wantNS       string
		wantHostMask string
		wantNSMask   string
	}{
		{
			peerID:       0,
			wantHost:     "10.200.0.1",
			wantNS:       "10.200.0.2",
			wantHostMask: "10.200.0.1/30",
			wantNSMask:   "10.200.0.2/30",
		},
		{
			peerID:       1,
			wantHost:     "10.200.0.5",
			wantNS:       "10.200.0.6",
			wantHostMask: "10.200.0.5/30",
			wantNSMask:   "10.200.0.6/30",
		},
		{
			// peerID 64 -> subnetIndex (64/64)%256 = 1, offset (64%64)*4 = 0
			peerID:       64,
			wantHost:     "10.200.1.1",
			wantNS:       "10.200.1.2",
			wantHostMask: "10.200.1.1/30",
			wantNSMask:   "10.200.1.2/30",
		},
		{
			// peerID 63 -> offset (63%64)*4 = 252
			peerID:       63,
			wantHost:     "10.200.0.253",
			wantNS:       "10.200.0.254",
			wantHostMask: "10.200.0.253/30",
			wantNSMask:   "10.200.0.254/30",
		},
	}
	for _, tc := range tests {
		t.Run(tc.wantHost, func(t *testing.T) {
			host, ns, hostMask, nsMask := CalculateVethSubnet(tc.peerID)
			if host != tc.wantHost || ns != tc.wantNS ||
				hostMask != tc.wantHostMask || nsMask != tc.wantNSMask {
				t.Fatalf("CalculateVethSubnet(%d) = (%q,%q,%q,%q), want (%q,%q,%q,%q)",
					tc.peerID, host, ns, hostMask, nsMask,
					tc.wantHost, tc.wantNS, tc.wantHostMask, tc.wantNSMask)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ipsec_mobile_profiles.go - subtractCIDR / splitCIDRInHalf (delegators)
// ---------------------------------------------------------------------------

func mustCIDR(t *testing.T, s string) *net.IPNet {
	t.Helper()
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		t.Fatalf("ParseCIDR(%q): %v", s, err)
	}
	if n.IP.To4() != nil {
		n.IP = n.IP.To4()
	}
	return n
}

func TestSplitCIDRInHalf_Coverage(t *testing.T) {
	left, right := splitCIDRInHalf(mustCIDR(t, "10.0.0.0/8"))
	if left.String() != "10.0.0.0/9" {
		t.Errorf("left = %q, want 10.0.0.0/9", left.String())
	}
	if right.String() != "10.128.0.0/9" {
		t.Errorf("right = %q, want 10.128.0.0/9", right.String())
	}
}

func TestSubtractCIDR_Coverage(t *testing.T) {
	// exclude covers parent entirely -> nil
	if got := subtractCIDR(mustCIDR(t, "10.0.0.0/24"), mustCIDR(t, "10.0.0.0/16")); got != nil {
		t.Errorf("full-cover exclusion should return nil, got %v", got)
	}

	// no overlap -> parent kept intact
	got := subtractCIDR(mustCIDR(t, "10.0.0.0/24"), mustCIDR(t, "192.168.0.0/24"))
	if len(got) != 1 || got[0].String() != "10.0.0.0/24" {
		t.Errorf("non-overlapping exclusion should keep parent, got %v", got)
	}

	// exclude a /25 from a /24 -> the other /25 remains
	got = subtractCIDR(mustCIDR(t, "10.0.0.0/24"), mustCIDR(t, "10.0.0.0/25"))
	if len(got) != 1 || got[0].String() != "10.0.0.128/25" {
		t.Errorf("subtracting first half should leave second half, got %v", got)
	}

	// the complement of a /32 from a /30 yields multiple ranges covering the rest
	got = subtractCIDR(mustCIDR(t, "10.0.0.0/30"), mustCIDR(t, "10.0.0.0/32"))
	covered := map[string]bool{}
	for _, n := range got {
		covered[n.String()] = true
	}
	// 10.0.0.0/30 minus 10.0.0.0/32 = 10.0.0.1/32, 10.0.0.2/31
	if !covered["10.0.0.2/31"] || !covered["10.0.0.1/32"] {
		t.Errorf("unexpected complement set: %v", got)
	}
}
