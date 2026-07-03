package main

import (
	"os/exec"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/suricata_commands_update.go
//
// Strategy:
//   - Pure parsers (parseRPMAvailableVersion, parseAvailableVersion,
//     normalizeDebianVersion, parseRulesetUpdateInfo) are exercised directly
//     with boundary/round-trip inputs -- no swaps needed.
//   - The WebSocketAgent update methods are driven through their
//     deterministic "Suricata is not installed" early-return branch by
//     swapping execCommand so `which suricata` fails. This covers method
//     entry + isSuricataInstalled without depending on host package managers.
//
// All identifiers are prefixed Uc10SuriCmd. Process-global var swaps => no
// t.Parallel(); restoration always via t.Cleanup.
// ============================================================================

// Uc10SuriCmdFailExec forces execCommand to return a command that exits
// non-zero, so isSuricataInstalled() (which runs `which suricata`) reports
// "not installed".
func Uc10SuriCmdFailExec(t *testing.T) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("false")
	}
}

// ----------------------------------------------------------------------------
// parseRPMAvailableVersion
// ----------------------------------------------------------------------------

func TestUc10SuriCmdParseRPMAvailableVersion(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "unknown"},
		{"garbage", "no packages here\njust noise", "unknown"},
		{
			"installed_only",
			"Installed Packages\nsuricata.x86_64   7.0.7-1.el9   @epel",
			"7.0.7",
		},
		{
			"available_wins_over_installed",
			"Installed Packages\nsuricata.x86_64 7.0.5-1.el9 @epel\nAvailable Packages\nsuricata.x86_64 7.0.7-1.el9 epel",
			"7.0.7",
		},
		{
			"no_release_suffix",
			"Available Packages\nsuricata.x86_64 8.0.0 epel",
			"8.0.0",
		},
		{
			"leading_dash_kept",
			// version starting with '-' -> Index("-") == 0, not > 0, so no strip
			"Available Packages\nsuricata.x86_64 -weird epel",
			"-weird",
		},
		{
			"too_few_fields",
			"Available Packages\nsuricata.x86_64",
			"unknown",
		},
	}
	for _, tc := range cases {
		got := parseRPMAvailableVersion(tc.in)
		if got != tc.want {
			t.Errorf("%s: parseRPMAvailableVersion(%q)=%q want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

// ----------------------------------------------------------------------------
// parseAvailableVersion + normalizeDebianVersion
// ----------------------------------------------------------------------------

func TestUc10SuriCmdParseAvailableVersion(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "unknown"},
		{"no_candidate", "suricata:\n  Installed: 7.0.2\n", "unknown"},
		{
			"candidate_with_epoch_and_rev",
			"suricata:\n  Installed: 1:7.0.2-1\n  Candidate: 1:7.0.10-1\n",
			"7.0.10",
		},
		{
			"candidate_plain",
			"  Candidate: 6.0.1\n",
			"6.0.1",
		},
		{
			"candidate_none",
			"  Candidate: (none)",
			"(none)",
		},
		{
			"candidate_missing_value",
			"Candidate:",
			"unknown",
		},
	}
	for _, tc := range cases {
		got := parseAvailableVersion(tc.in)
		if got != tc.want {
			t.Errorf("%s: parseAvailableVersion=%q want %q", tc.name, got, tc.want)
		}
	}
}

func TestUc10SuriCmdNormalizeDebianVersion(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"1:7.0.10-1", "7.0.10"},
		{"7.0.10-1", "7.0.10"},
		{"7.0.10", "7.0.10"},
		{"1:7.0.10", "7.0.10"},
		{"", ""},
		{"2:1.2.3-4ubuntu5", "1.2.3"},
	}
	for _, tc := range cases {
		got := normalizeDebianVersion(tc.in)
		if got != tc.want {
			t.Errorf("normalizeDebianVersion(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}

// ----------------------------------------------------------------------------
// parseRulesetUpdateInfo
// ----------------------------------------------------------------------------

func TestUc10SuriCmdParseRulesetUpdateInfo(t *testing.T) {
	// Empty output -> all defaults preserved.
	info := parseRulesetUpdateInfo("")
	for _, k := range []string{"sources_updated", "rules_loaded", "rules_enabled", "rules_disabled"} {
		if v, ok := info[k].(int); !ok || v != 0 {
			t.Errorf("empty: key %q = %v, want int 0", k, info[k])
		}
	}

	// Loaded + Enabled lines parsed into ints.
	out := "Some header\nLoaded 32424 rules.\nEnabled 30000 rules.\ntrailing"
	info = parseRulesetUpdateInfo(out)
	if info["rules_loaded"] != 32424 {
		t.Errorf("rules_loaded=%v want 32424", info["rules_loaded"])
	}
	if info["rules_enabled"] != 30000 {
		t.Errorf("rules_enabled=%v want 30000", info["rules_enabled"])
	}

	// Line contains the words but no numeric match -> stays 0.
	info = parseRulesetUpdateInfo("Loaded some rules but no count\nEnabled rules maybe")
	if info["rules_loaded"] != 0 {
		t.Errorf("no-number rules_loaded=%v want 0", info["rules_loaded"])
	}
	if info["rules_enabled"] != 0 {
		t.Errorf("no-number rules_enabled=%v want 0", info["rules_enabled"])
	}
}

// ----------------------------------------------------------------------------
// WebSocketAgent update methods: "not installed" early-return branch.
// ----------------------------------------------------------------------------

func TestUc10SuriCmdMethodsNotInstalled(t *testing.T) {
	Uc10SuriCmdFailExec(t)
	w := &WebSocketAgent{}

	cases := []struct {
		name string
		call func() *CommandResult
	}{
		{"checkUpdate", func() *CommandResult { return w.suricataCheckUpdate(nil) }},
		{"update", func() *CommandResult { return w.suricataUpdate(nil) }},
		{"checkRulesetUpdate", func() *CommandResult { return w.suricataCheckRulesetUpdate(nil) }},
		{"updateRules", func() *CommandResult { return w.suricataUpdateRules(nil) }},
	}
	for _, tc := range cases {
		res := tc.call()
		if res == nil {
			t.Fatalf("%s: nil result", tc.name)
		}
		if res.Success {
			t.Errorf("%s: Success=true, want false when not installed", tc.name)
		}
		if res.Error != "Suricata is not installed" {
			t.Errorf("%s: Error=%q want %q", tc.name, res.Error, "Suricata is not installed")
		}
	}
}
