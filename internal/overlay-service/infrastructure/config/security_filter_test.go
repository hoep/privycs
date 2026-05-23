package config

import (
	"strings"
	"testing"
)

func TestSecurityFilter_FilterPostUpDown(t *testing.T) {
	t.Parallel()
	sf := NewSecurityFilter()
	r, err := sf.FilterPostUpDown(
		[]string{"iptables -A FORWARD -i wg0 -j ACCEPT"},
		[]string{"rm -rf /", "iptables -D FORWARD -i wg0 -j ACCEPT"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.AllowedCommands) != 2 {
		t.Errorf("expected 2 allowed (one PostUp, one PostDown), got %d", len(r.AllowedCommands))
	}
	if len(r.BlockedCommands) != 1 {
		t.Errorf("expected rm to be blocked, got %d blocks", len(r.BlockedCommands))
	}
	if !r.HasWarnings() {
		t.Error("blocked command should generate warning")
	}
	if r.GetBlockedCommandsCount() != 1 {
		t.Errorf("blocked count = %d", r.GetBlockedCommandsCount())
	}
	if !strings.Contains(r.GetWarningsString(), "rm") {
		t.Errorf("warnings should mention rm: %q", r.GetWarningsString())
	}
}

func TestSecurityFilter_IsCommandSafe(t *testing.T) {
	t.Parallel()
	sf := NewSecurityFilter()
	cases := []struct {
		cmd  string
		want bool
	}{
		{"", false},
		{"   ", false},
		{"iptables -A FORWARD", true},
		{"/sbin/iptables -A FORWARD", true}, // path stripped
		{"ip route add default", true},
		{"wg-quick up wg0", true},
		{"rm -rf /", false},
		{"sudo iptables", false},
		{"unknown-command", false},
		{"iptables -A FORWARD; rm -rf /", false}, // shell metachar
		{"iptables -A FORWARD | grep", false},
		{"iptables -A $(echo)", false}, // metachar
	}
	for _, tc := range cases {
		t.Run(tc.cmd, func(t *testing.T) {
			if got := sf.isCommandSafe(tc.cmd); got != tc.want {
				t.Errorf("isCommandSafe(%q) = %v, want %v", tc.cmd, got, tc.want)
			}
		})
	}
}

func TestSecurityFilter_ContainsShellMetacharacters(t *testing.T) {
	t.Parallel()
	sf := NewSecurityFilter()
	dangerous := []string{";", "|", "&", "$", "`", "(", ")", ">", "<", "'", `"`, "\\"}
	for _, c := range dangerous {
		s := "arg" + c + "more"
		if !sf.containsShellMetacharacters(s) {
			t.Errorf("char %q should be flagged", c)
		}
	}
	if sf.containsShellMetacharacters("safe-string-123") {
		t.Error("safe string flagged")
	}
}

func TestSecurityFilter_SanitizeConfig(t *testing.T) {
	t.Parallel()
	sf := NewSecurityFilter()
	cfg := &ParsedConfig{InterfaceSection: &InterfaceConfig{
		PostUp:   []string{"iptables -A FORWARD -i wg0 -j ACCEPT", "rm -rf /"},
		PostDown: []string{"ip rule del"},
		PreUp:    []string{"echo hi"},
		PreDown:  []string{"echo bye"},
	}}
	r, err := sf.SanitizeConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.InterfaceSection.PreUp) != 0 || len(cfg.InterfaceSection.PreDown) != 0 {
		t.Error("PreUp/PreDown should be cleared")
	}
	if len(cfg.InterfaceSection.PostUp) != 0 || len(cfg.InterfaceSection.PostDown) != 0 {
		t.Error("if any PostUp blocked, all PostUp/Down cleared")
	}
	if r.GetBlockedCommandsCount() != 1 {
		t.Errorf("expected 1 blocked, got %d", r.GetBlockedCommandsCount())
	}

	// Nil config returns error
	if _, err := sf.SanitizeConfig(nil); err == nil {
		t.Error("nil config should err")
	}
	if _, err := sf.SanitizeConfig(&ParsedConfig{}); err == nil {
		t.Error("missing InterfaceSection should err")
	}
}

func TestFilterResult_Helpers(t *testing.T) {
	t.Parallel()
	r := &FilterResult{}
	if r.HasWarnings() {
		t.Error("empty has no warnings")
	}
	if r.GetBlockedCommandsCount() != 0 {
		t.Error("empty has 0 blocked")
	}
	if r.GetWarningsString() != "" {
		t.Error("empty warnings string")
	}

	r.Warnings = []string{"a", "b"}
	if !r.HasWarnings() {
		t.Error("nonempty has warnings")
	}
	if r.GetWarningsString() != "a; b" {
		t.Errorf("warning string = %q", r.GetWarningsString())
	}
}
