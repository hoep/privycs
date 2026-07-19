package main

import (
	"strings"
	"testing"
	"time"
)

// TestCrowdSecEscapeYAMLString verifies escapeYAMLString sanitizes/truncates
// reason strings for safe inline-comment embedding.
func TestCrowdSecEscapeYAMLString(t *testing.T) {
	w := NewCrowdSecParserWriter()

	longInput := strings.Repeat("a", 150)
	// After truncation: first 97 chars + "..." == 100 chars total.
	wantLong := strings.Repeat("a", 97) + "..."

	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "hello world", "hello world"},
		{"empty", "", ""},
		{"newline_to_space", "line1\nline2", "line1 line2"},
		{"double_quote_to_single", `say "hi"`, "say 'hi'"},
		{"carriage_return_removed", "abc\r\ndef", "abc def"},
		{"crlf_combo", "a\r\nb\rc", "a bc"},
		{"truncate_long", longInput, wantLong},
		{"boundary_100_kept", strings.Repeat("x", 100), strings.Repeat("x", 100)},
		{"boundary_101_truncated", strings.Repeat("x", 101), strings.Repeat("x", 97) + "..."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := w.escapeYAMLString(tt.in)
			if got != tt.want {
				t.Fatalf("escapeYAMLString(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}

	// Length invariant: output never exceeds 100 chars.
	for _, in := range []string{longInput, strings.Repeat("z", 1000)} {
		if got := w.escapeYAMLString(in); len(got) > 100 {
			t.Errorf("escapeYAMLString output too long: len=%d", len(got))
		}
	}
}

// TestCrowdSecGenerateParserYAMLEmpty verifies the empty-entries path emits a
// match-nothing sentinel expression and a zero entry count.
func TestCrowdSecGenerateParserYAMLEmpty(t *testing.T) {
	w := NewCrowdSecParserWriter()

	yaml := w.generateParserYAML([]WhitelistEntry{})

	mustContain := []string{
		"# Entries: 0",
		"name: privycs/whitelist",
		`description: "Privycs managed IP/CIDR whitelist"`,
		`filter: "1 == 1"`,
		"onsuccess: next_stage",
		"whitelist:",
		"expression:",
		// Sentinel: match-nothing entry so whitelist is effectively empty.
		"evt.Meta.source_ip == '255.255.255.255'",
	}
	for _, s := range mustContain {
		if !strings.Contains(yaml, s) {
			t.Errorf("empty YAML missing %q\n---\n%s", s, yaml)
		}
	}

	// No real whitelist expression should be present for an empty set.
	if strings.Contains(yaml, "IpInRange(") {
		t.Errorf("empty YAML should not contain IpInRange expressions\n---\n%s", yaml)
	}

	// Nil slice path must behave identically to empty slice.
	if w.generateParserYAML(nil) != yaml {
		t.Errorf("nil entries produced different output than empty slice")
	}
}

// TestCrowdSecGenerateParserYAMLEntries verifies entry formatting, the default
// reason fallback, and reason escaping inside the generated YAML.
func TestCrowdSecGenerateParserYAMLEntries(t *testing.T) {
	w := NewCrowdSecParserWriter()

	customReason := "office network"
	emptyReason := ""
	dirtyReason := "bad\nguy \"quoted\""

	entries := []WhitelistEntry{
		{CIDRNotation: "10.0.0.0/8", Reason: &customReason},
		{CIDRNotation: "192.168.1.1", Reason: nil},            // nil -> default reason
		{CIDRNotation: "172.16.0.0/12", Reason: &emptyReason}, // empty -> default reason
		{CIDRNotation: "203.0.113.5", Reason: &dirtyReason},
	}

	yaml := w.generateParserYAML(entries)

	mustContain := []string{
		"# Entries: 4",
		"IpInRange(evt.Meta.source_ip, '10.0.0.0/8')",
		"IpInRange(evt.Meta.source_ip, '192.168.1.1/32')", // single host normalized to /32
		"IpInRange(evt.Meta.source_ip, '172.16.0.0/12')",
		"IpInRange(evt.Meta.source_ip, '203.0.113.5/32')", // single host normalized to /32
		"# office network",
		// nil and empty reasons fall back to the default comment.
		"# Whitelisted by admin",
		// Dirty reason: newline->space, double->single quote.
		"# bad guy 'quoted'",
	}
	for _, s := range mustContain {
		if !strings.Contains(yaml, s) {
			t.Errorf("entries YAML missing %q\n---\n%s", s, yaml)
		}
	}

	// The default fallback must appear at least twice (nil + empty reason).
	if got := strings.Count(yaml, "# Whitelisted by admin"); got < 2 {
		t.Errorf("expected default reason comment >=2 times, got %d", got)
	}

	// Sentinel must NOT be present when real entries exist.
	if strings.Contains(yaml, "255.255.255.255") {
		t.Errorf("non-empty YAML should not contain the match-nothing sentinel")
	}
}

// TestCrowdSecGenerateParserYAMLHeader verifies header timestamp is a valid
// RFC3339 value and the auto-generated banner is present.
func TestCrowdSecGenerateParserYAMLHeader(t *testing.T) {
	w := NewCrowdSecParserWriter()
	yaml := w.generateParserYAML(nil)

	if !strings.Contains(yaml, "# Privycs Whitelist Parser") {
		t.Errorf("missing banner header")
	}

	var genLine string
	for _, line := range strings.Split(yaml, "\n") {
		if strings.HasPrefix(line, "# Generated: ") {
			genLine = strings.TrimPrefix(line, "# Generated: ")
			break
		}
	}
	if genLine == "" {
		t.Fatalf("missing '# Generated:' header line\n---\n%s", yaml)
	}
	if _, err := time.Parse(time.RFC3339, genLine); err != nil {
		t.Errorf("Generated timestamp %q is not valid RFC3339: %v", genLine, err)
	}
}

// TestCrowdSecGetParserPath verifies the constructed parser path.
func TestCrowdSecGetParserPath(t *testing.T) {
	w := NewCrowdSecParserWriter()
	want := "/etc/crowdsec/parsers/s02-enrich/privycs-whitelist.yaml"
	if got := w.GetParserPath(); got != want {
		t.Errorf("GetParserPath() = %q, want %q", got, want)
	}
}
