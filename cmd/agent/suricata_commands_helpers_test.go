package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSuricataCountActiveRules verifies the rule-prefix classification logic in
// countActiveRules. The function reads a file at a caller-supplied path and
// counts lines that begin (after trimming whitespace) with one of the active
// Suricata rule actions: "alert ", "drop ", "reject ", "pass " (note the
// required trailing space after each keyword).
func TestSuricataCountActiveRules(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    int
	}{
		{
			name:    "empty file",
			content: "",
			want:    0,
		},
		{
			name: "all four active actions",
			content: "alert tcp any any -> any any (msg:\"a\"; sid:1;)\n" +
				"drop tcp any any -> any any (msg:\"b\"; sid:2;)\n" +
				"reject tcp any any -> any any (msg:\"c\"; sid:3;)\n" +
				"pass tcp any any -> any any (msg:\"d\"; sid:4;)\n",
			want: 4,
		},
		{
			name: "commented and blank lines are ignored",
			content: "# this is a comment\n" +
				"\n" +
				"alert tcp any any -> any any (sid:1;)\n" +
				"# alert tcp any any -> any any (sid:2;)\n" +
				"   \n",
			want: 1,
		},
		{
			name: "leading whitespace is trimmed before matching",
			content: "    alert tcp any any -> any any (sid:1;)\n" +
				"\t\tdrop tcp any any -> any any (sid:2;)\n",
			want: 2,
		},
		{
			name: "keyword without trailing space does not match",
			// "alertx" / "dropper" must NOT be counted because the prefixes
			// require a trailing space ("alert ", "drop ").
			content: "alertx tcp any any -> any any (sid:1;)\n" +
				"dropper tcp any any -> any any (sid:2;)\n" +
				"passive monitoring note\n" +
				"rejected idea\n",
			want: 0,
		},
		{
			name: "bare keyword with no trailing space or args does not match",
			content: "alert\n" +
				"drop\n",
			want: 0,
		},
		{
			name: "log/output actions are not active rules",
			content: "log tcp any any -> any any (sid:1;)\n" +
				"output tcp any any -> any any (sid:2;)\n",
			want: 0,
		},
		{
			name: "mixed realistic ruleset",
			content: "# Suricata rules\n" +
				"alert http any any -> any any (msg:\"x\"; sid:10;)\n" +
				"\n" +
				"#disabled rule\n" +
				"#alert tcp any any -> any any (sid:11;)\n" +
				"   drop ip any any -> any any (sid:12;)\n" +
				"pass dns any any -> any any (sid:13;)\n",
			want: 3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "suricata.rules")
			if err := os.WriteFile(path, []byte(tc.content), 0o600); err != nil {
				t.Fatalf("write temp rules file: %v", err)
			}
			if got := countActiveRules(path); got != tc.want {
				t.Errorf("countActiveRules() = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestSuricataCountActiveRulesMissingFile verifies the error path: a
// non-existent path returns 0 (the open error is swallowed and treated as
// "no rules").
func TestSuricataCountActiveRulesMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.rules")
	if got := countActiveRules(path); got != 0 {
		t.Errorf("countActiveRules(missing) = %d, want 0", got)
	}
}
