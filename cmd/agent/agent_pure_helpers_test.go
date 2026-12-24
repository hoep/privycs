package main

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// This file adds tests for PURE helper/parser functions across cmd/agent that
// were previously uncovered. Every function under test takes plain Go values
// (strings/maps/structs) and returns plain values: no filesystem, no exec, no
// goroutines, no os.Exit. The WebSocketAgent used by buildDownloadURL is built
// as a bare struct literal (NOT via NewAgent/NewWebSocketAgent) and only its
// config.GatewayURL field is read.

// ---------------------------------------------------------------------------
// command_acknowledgment.go: getBool / getStringSlice / getIntSlice
// ---------------------------------------------------------------------------

func TestCmdAck_GetBool(t *testing.T) {
	payload := map[string]interface{}{
		"flag_true":  true,
		"flag_false": false,
		"not_bool":   "true",
	}
	if !getBool(payload, "flag_true") {
		t.Error("expected true for flag_true")
	}
	if getBool(payload, "flag_false") {
		t.Error("expected false for flag_false")
	}
	if getBool(payload, "not_bool") {
		t.Error("expected false: string value is not a bool")
	}
	if getBool(payload, "missing") {
		t.Error("expected false for a missing key")
	}
}

func TestCmdAck_GetStringSlice(t *testing.T) {
	payload := map[string]interface{}{
		// JSON arrays decode to []interface{}.
		"items": []interface{}{"a", "b", 3, "c"}, // non-strings skipped
		"empty": []interface{}{},
		"wrong": "not-a-slice",
	}

	got := getStringSlice(payload, "items")
	want := []string{"a", "b", "c"}
	if len(got) != len(want) {
		t.Fatalf("items: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("items[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	if len(getStringSlice(payload, "empty")) != 0 {
		t.Error("empty slice should produce empty result")
	}
	if len(getStringSlice(payload, "wrong")) != 0 {
		t.Error("non-slice value should produce empty result")
	}
	if len(getStringSlice(payload, "missing")) != 0 {
		t.Error("missing key should produce empty result")
	}
}

func TestCmdAck_GetIntSlice(t *testing.T) {
	payload := map[string]interface{}{
		// Mixed int and float64 (JSON numbers) both coerce; strings are skipped.
		"nums":  []interface{}{int(1), float64(2), "x", float64(3.9)},
		"wrong": 42,
	}

	got := getIntSlice(payload, "nums")
	want := []int{1, 2, 3} // 3.9 truncates to 3
	if len(got) != len(want) {
		t.Fatalf("nums: got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("nums[%d] = %d, want %d", i, got[i], want[i])
		}
	}
	if len(getIntSlice(payload, "wrong")) != 0 {
		t.Error("non-slice value should produce empty result")
	}
	if len(getIntSlice(payload, "missing")) != 0 {
		t.Error("missing key should produce empty result")
	}
}

func TestCmdAck_GetActiveCommandsAndToJSON(t *testing.T) {
	// NewCommandHandler does not touch the (nil) agent; the methods we exercise
	// only read/marshal the activeCommands map.
	ch := NewCommandHandler(nil)
	if ch == nil {
		t.Fatal("NewCommandHandler returned nil")
	}
	if got := ch.GetActiveCommands(); len(got) != 0 {
		t.Fatalf("new handler should have no active commands, got %d", len(got))
	}

	id := uuid.New()
	ac := &ActiveCommand{ID: id, CommandType: "interface_create"}
	ch.activeCommands[id] = ac

	cmds := ch.GetActiveCommands()
	if len(cmds) != 1 || cmds[0].ID != id {
		t.Fatalf("expected one active command with id %s, got %#v", id, cmds)
	}

	data, err := ac.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON error: %v", err)
	}
	if !strings.Contains(string(data), "interface_create") {
		t.Errorf("ToJSON output missing command_type: %s", string(data))
	}
}

// ---------------------------------------------------------------------------
// agent_self_update.go: buildDownloadURL (pure URL rewriting)
// ---------------------------------------------------------------------------

func TestBuildDownloadURL(t *testing.T) {
	cases := []struct {
		name       string
		gatewayURL string
		path       string
		want       string
		wantErr    bool
	}{
		{
			name:       "wss becomes https and path is replaced",
			gatewayURL: "wss://gw.example.com/ws",
			path:       "/downloads/privycs-agent-amd64",
			want:       "https://gw.example.com/downloads/privycs-agent-amd64",
		},
		{
			name:       "ws becomes http",
			gatewayURL: "ws://gw.example.com:8090/ws?token=abc",
			path:       "/downloads/x",
			want:       "http://gw.example.com:8090/downloads/x",
		},
		{
			name:       "https scheme is preserved",
			gatewayURL: "https://gw.example.com/api",
			path:       "/downloads/y",
			want:       "https://gw.example.com/downloads/y",
		},
		{
			name:       "invalid URL errors",
			gatewayURL: "://bad url with spaces",
			path:       "/downloads/z",
			wantErr:    true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Bare struct literal: does NOT spawn goroutines or open connections.
			w := &WebSocketAgent{config: &GatewayClientConfig{GatewayURL: tc.gatewayURL}}
			got, err := w.buildDownloadURL(tc.path)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %q", tc.gatewayURL, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("buildDownloadURL = %q, want %q", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// crowdsec_commands.go: convertPermanentDuration / buildCscliCommand / version parsers
// ---------------------------------------------------------------------------

func TestConvertPermanentDuration(t *testing.T) {
	ip := "1.2.3.4"
	if got := convertPermanentDuration("0", &ip, "ban", "test"); got != "876000h" {
		t.Errorf("permanent (\"0\") should map to 876000h, got %q", got)
	}
	if got := convertPermanentDuration("4h", &ip, "ban", "test"); got != "4h" {
		t.Errorf("non-permanent duration should pass through, got %q", got)
	}
}

func TestBuildCscliCommand(t *testing.T) {
	t.Run("single IP uses --ip and combines scenario+reason", func(t *testing.T) {
		args := buildCscliCommand("9.9.9.9", true, false, "ban", "4h", "bad actor", "Suricata")
		joined := strings.Join(args, " ")
		if !strings.Contains(joined, "--ip 9.9.9.9") {
			t.Errorf("expected --ip flag, got %v", args)
		}
		if !strings.Contains(joined, "--range") {
			// good: range must NOT be present
		} else {
			t.Errorf("did not expect --range for single IP, got %v", args)
		}
		// scenario prefixes reason via "scenario: reason".
		if !containsArg(args, "Suricata: bad actor") {
			t.Errorf("expected combined reason 'Suricata: bad actor', got %v", args)
		}
		if !containsArg(args, "ban") || !containsArg(args, "4h") {
			t.Errorf("expected type and duration in args, got %v", args)
		}
	})

	t.Run("CIDR uses --range", func(t *testing.T) {
		args := buildCscliCommand("10.0.0.0/24", false, true, "ban", "1h", "subnet", "")
		joined := strings.Join(args, " ")
		if !strings.Contains(joined, "--range 10.0.0.0/24") {
			t.Errorf("expected --range flag, got %v", args)
		}
		// No scenario: reason stands alone.
		if !containsArg(args, "subnet") {
			t.Errorf("expected bare reason 'subnet', got %v", args)
		}
	})
}

// TestBuildBlockCommand_SuricataSignatureReason is a regression guard for the
// auto-ban failure "argument validation failed: argument 10: ... matches
// dangerous pattern [;&|><$`]": a Suricata signature embedded in the --reason
// value legitimately contains shell metacharacters (and words like "exec"), but
// cscli runs via exec.Command (no shell) so the reason cannot inject a command.
// The build must SUCCEED and the reason must be normalised to a clean label.
func TestBuildBlockCommand_SuricataSignatureReason(t *testing.T) {
	// Mimics a real signature: metacharacters (> | $) AND the reserved word "exec".
	reason := "ET EXPLOIT possible RCE via <script> $HOME_NET -> exec() | pipe & bg"
	scenario := "Suricata IDS Alert (severity:high)"

	args, err := buildBlockCommand("157.230.123.113", "ban", "24h", reason, scenario)
	if err != nil {
		t.Fatalf("build must succeed for a signature-bearing reason, got error: %v", err)
	}

	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--ip 157.230.123.113") {
		t.Errorf("expected the IP to be blocked, got %v", args)
	}
	// The sanitised --reason value must be free of shell metacharacters.
	for _, r := range args {
		if strings.ContainsAny(r, ";&|><$`") {
			t.Errorf("no arg may contain shell metacharacters after sanitisation, got %q in %v", r, args)
		}
	}
	// The reason should still carry readable signature text (words preserved).
	if !strings.Contains(joined, "exec") || !strings.Contains(joined, "RCE") {
		t.Errorf("expected readable signature text preserved in reason, got %v", args)
	}
}

func TestSanitizeCscliReason(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"metacharacters dropped", "a > b | c $x `d` e;f&g", "a b c x d e f g"},
		{"newlines and tabs collapse", "line1\nline2\tline3", "line1 line2 line3"},
		{"empty falls back", "", "Privycs ban"},
		{"only-metachars falls back", ">|$;&", "Privycs ban"},
		{"clean text unchanged", "Suricata IDS Alert (severity:high): ET SCAN", "Suricata IDS Alert (severity:high): ET SCAN"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := sanitizeCscliReason(c.in); got != c.want {
				t.Errorf("sanitizeCscliReason(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
	// Length cap.
	long := strings.Repeat("x", 500)
	if got := sanitizeCscliReason(long); len(got) > 200 {
		t.Errorf("expected reason capped at 200 chars, got %d", len(got))
	}
}

func TestParseAvailableVersionFromApt(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   string
	}{
		{
			name:   "candidate with epoch and suffix",
			output: "crowdsec:\n  Installed: 1.5.0\n  Candidate: 1:1.5.6-1\n",
			want:   "1.5.6",
		},
		{
			name:   "candidate with suffix only",
			output: "  Candidate: 1.6.0-2\n",
			want:   "1.6.0",
		},
		{
			name:   "no candidate line",
			output: "crowdsec:\n  Installed: 1.5.0\n",
			want:   "unknown",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseAvailableVersionFromApt(tc.output); got != tc.want {
				t.Fatalf("parseAvailableVersionFromApt = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseAvailableVersionFromYum(t *testing.T) {
	out := "Available Packages\ncrowdsec.x86_64    1.5.6-1.el8    crowdsec-repo\n"
	if got := parseAvailableVersionFromYum(out); got != "1.5.6" {
		t.Errorf("parseAvailableVersionFromYum = %q, want 1.5.6", got)
	}
	if got := parseAvailableVersionFromYum("nothing here\n"); got != "unknown" {
		t.Errorf("expected unknown for output without crowdsec line, got %q", got)
	}
}

// ---------------------------------------------------------------------------
// crowdsec_whitelist_watcher.go: extractCIDRFromExpression
// ---------------------------------------------------------------------------

func TestExtractCIDRFromExpression(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"IpInRange(evt.Meta.source_ip, '10.0.0.0/24')", "10.0.0.0/24"},
		{"evt.Meta.source_ip == '10.0.0.1'", "10.0.0.1"},
		{`IpInRange(evt.Meta.source_ip, "192.168.1.0/24")`, "192.168.1.0/24"},
		{"no quotes here", ""},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			if got := extractCIDRFromExpression(tc.in); got != tc.want {
				t.Fatalf("extractCIDRFromExpression(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ipsec_commands.go: sanitizeConnName + getStringArg/getIntArg/getBoolArg
// ---------------------------------------------------------------------------

func TestSanitizeConnName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"clean-name123", "clean-name123"},
		{"user@example.com", "user-example-com"},
		{"a  b__c", "a-b-c"},        // runs of unsafe chars collapse to one hyphen
		{"trailing!!!", "trailing"}, // trailing hyphen trimmed
		{"CN=foo, O=bar", "CN-foo-O-bar"},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			if got := sanitizeConnName(tc.in); got != tc.want {
				t.Fatalf("sanitizeConnName(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestIPSecArgHelpers(t *testing.T) {
	args := map[string]interface{}{
		"name":    "ipsShield",
		"port":    float64(500), // JSON numbers are float64
		"count":   int(7),
		"enabled": true,
	}

	if got := getStringArg(args, "name", "def"); got != "ipsShield" {
		t.Errorf("getStringArg present = %q, want ipsShield", got)
	}
	if got := getStringArg(args, "missing", "def"); got != "def" {
		t.Errorf("getStringArg missing = %q, want def", got)
	}

	if got := getIntArg(args, "port", -1); got != 500 {
		t.Errorf("getIntArg float64 = %d, want 500", got)
	}
	if got := getIntArg(args, "count", -1); got != 7 {
		t.Errorf("getIntArg int = %d, want 7", got)
	}
	if got := getIntArg(args, "missing", 42); got != 42 {
		t.Errorf("getIntArg missing = %d, want 42", got)
	}

	if got := getBoolArg(args, "enabled", false); !got {
		t.Error("getBoolArg present should be true")
	}
	if got := getBoolArg(args, "missing", true); !got {
		t.Error("getBoolArg missing should return default true")
	}
}

// ---------------------------------------------------------------------------
// ipsec_commands.go: parseSwanctl* output parsers
// ---------------------------------------------------------------------------

func TestParseSwanctlStatsOutput(t *testing.T) {
	out := "uptime: 5 days\n  worker threads: 16\n\nempty line skipped\n"
	stats := parseSwanctlStatsOutput(out)
	if stats["uptime"] != "5 days" {
		t.Errorf("uptime = %v, want '5 days'", stats["uptime"])
	}
	// "worker threads" -> snake_case + lower.
	if stats["worker_threads"] != "16" {
		t.Errorf("worker_threads = %v, want '16'", stats["worker_threads"])
	}
	// A line without ':' must be ignored.
	if _, ok := stats["empty line skipped"]; ok {
		t.Error("line without colon should be skipped")
	}
}

func TestParseSwanctlConnsOutput(t *testing.T) {
	out := "ipsShield1: IKEv2\n  local_addrs: 0.0.0.0\n  remote_addrs: %any\nipsShield2:\n  local_addrs: 10.0.0.1\n"
	conns := parseSwanctlConnsOutput(out)
	if len(conns) != 2 {
		t.Fatalf("expected 2 connections, got %d: %#v", len(conns), conns)
	}
	if conns[0]["name"] != "ipsShield1" {
		t.Errorf("conn[0] name = %v, want ipsShield1", conns[0]["name"])
	}
	if conns[0]["version"] != "IKEv2" {
		t.Errorf("conn[0] version = %v, want IKEv2", conns[0]["version"])
	}
	if conns[0]["local_addrs"] != "0.0.0.0" {
		t.Errorf("conn[0] local_addrs = %v, want 0.0.0.0", conns[0]["local_addrs"])
	}
	if conns[1]["name"] != "ipsShield2" {
		t.Errorf("conn[1] name = %v, want ipsShield2", conns[1]["name"])
	}
	// ipsShield2 has no inline version after the colon.
	if _, ok := conns[1]["version"]; ok {
		t.Errorf("conn[1] should have no version, got %v", conns[1]["version"])
	}
}

func TestParseSwanctlSAOutput(t *testing.T) {
	// parseSwanctlSAOutput trims each line first, so the indentation-based
	// child-SA detection cannot fire: every "key: value" line is recognised as
	// a new top-level SA. We assert that documented actual behaviour: each
	// colon-bearing line yields one entry with name/state populated and an
	// (empty) child_sas slice.
	out := "ipsShield1: ESTABLISHED\nother: COMPLETED\n"
	sas := parseSwanctlSAOutput(out)
	if len(sas) != 2 {
		t.Fatalf("expected 2 SA entries, got %d: %#v", len(sas), sas)
	}
	if sas[0]["name"] != "ipsShield1" || sas[0]["state"] != "ESTABLISHED" {
		t.Errorf("SA[0] = %#v, want name=ipsShield1 state=ESTABLISHED", sas[0])
	}
	if sas[1]["name"] != "other" || sas[1]["state"] != "COMPLETED" {
		t.Errorf("SA[1] = %#v, want name=other state=COMPLETED", sas[1])
	}
	if _, ok := sas[0]["child_sas"]; !ok {
		t.Error("each SA should carry a child_sas slice")
	}
}

// ---------------------------------------------------------------------------
// dns_custom_records.go: validateCustomDNSRecord / renderCustomDNSRecords
// ---------------------------------------------------------------------------

func TestValidateCustomDNSRecord(t *testing.T) {
	cases := []struct {
		name    string
		rec     CustomDNSRecord
		want    string
		wantErr bool
	}{
		{
			name: "A record host-record",
			rec:  CustomDNSRecord{Domain: "nas.lan", Type: "A", Value: "10.0.0.5"},
			want: "host-record=nas.lan,10.0.0.5",
		},
		{
			name: "A record wildcard uses address=",
			rec:  CustomDNSRecord{Domain: "lan", Type: "a", Value: "10.0.0.5", IsWildcard: true},
			want: "address=/lan/10.0.0.5",
		},
		{
			name: "AAAA record",
			rec:  CustomDNSRecord{Domain: "v6.lan", Type: "AAAA", Value: "fd00::1"},
			want: "host-record=v6.lan,fd00::1",
		},
		{
			name: "CNAME record",
			rec:  CustomDNSRecord{Domain: "alias.lan", Type: "CNAME", Value: "target.lan"},
			want: "cname=alias.lan,target.lan",
		},
		{
			name:    "empty domain errors",
			rec:     CustomDNSRecord{Domain: "", Type: "A", Value: "10.0.0.5"},
			wantErr: true,
		},
		{
			name:    "A with non-IPv4 errors",
			rec:     CustomDNSRecord{Domain: "x.lan", Type: "A", Value: "not-an-ip"},
			wantErr: true,
		},
		{
			name:    "AAAA with IPv4 errors",
			rec:     CustomDNSRecord{Domain: "x.lan", Type: "AAAA", Value: "10.0.0.5"},
			wantErr: true,
		},
		{
			name:    "CNAME pointing at IP errors",
			rec:     CustomDNSRecord{Domain: "x.lan", Type: "CNAME", Value: "10.0.0.5"},
			wantErr: true,
		},
		{
			name:    "unsupported type errors",
			rec:     CustomDNSRecord{Domain: "x.lan", Type: "TXT", Value: "hello"},
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := validateCustomDNSRecord(tc.rec)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("validateCustomDNSRecord = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRenderCustomDNSRecords(t *testing.T) {
	t.Run("mixed valid and invalid records", func(t *testing.T) {
		recs := []CustomDNSRecord{
			{Domain: "a.lan", Type: "A", Value: "10.0.0.1"},
			{Domain: "bad.lan", Type: "A", Value: "not-ip"}, // skipped
			{Domain: "c.lan", Type: "CNAME", Value: "a.lan"},
			{Domain: "v6.lan", Type: "AAAA", Value: "fd00::2"},
		}
		body, a, aaaa, cname := renderCustomDNSRecords(recs)
		if a != 1 || aaaa != 1 || cname != 1 {
			t.Fatalf("counts A=%d AAAA=%d CNAME=%d, want 1/1/1", a, aaaa, cname)
		}
		if !strings.HasSuffix(body, "\n") {
			t.Error("rendered body should end with a trailing newline")
		}
		if !strings.Contains(body, "host-record=a.lan,10.0.0.1") {
			t.Errorf("missing A directive in body: %q", body)
		}
		if strings.Contains(body, "bad.lan") {
			t.Errorf("invalid record should be skipped, body: %q", body)
		}
	})

	t.Run("another order is not a change", func(t *testing.T) {
		a := CustomDNSRecord{Domain: "a.lan", Type: "A", Value: "10.0.0.1"}
		b := CustomDNSRecord{Domain: "b.lan", Type: "CNAME", Value: "a.lan"}
		first, _, _, _ := renderCustomDNSRecords([]CustomDNSRecord{a, b})
		second, _, _, _ := renderCustomDNSRecords([]CustomDNSRecord{b, a, b})
		if first != second {
			t.Errorf("%q and %q differ", first, second)
		}
	})

	t.Run("all invalid yields empty body and zero counts", func(t *testing.T) {
		body, a, aaaa, cname := renderCustomDNSRecords([]CustomDNSRecord{
			{Domain: "x.lan", Type: "A", Value: "nope"},
		})
		if body != "" || a != 0 || aaaa != 0 || cname != 0 {
			t.Fatalf("expected empty render, got body=%q a=%d aaaa=%d cname=%d", body, a, aaaa, cname)
		}
	})
}

// containsArg reports whether any element of args equals target exactly.
func containsArg(args []string, target string) bool {
	for _, a := range args {
		if a == target {
			return true
		}
	}
	return false
}
