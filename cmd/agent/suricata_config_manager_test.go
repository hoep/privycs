package main

import (
	"strings"
	"testing"
)

// ============================================================================
// Tests for the PURE config/YAML builders in suricata_config_manager.go.
//
// Covered (pure, no exec / no file-IO):
//   - buildYAMLHierarchy
//   - tryUpdateExistingKey
//   - addYAMLSection
//   - updateYAMLValue
//   - updateHomeNetInYAML
//
// Deliberately NOT covered (execCommand / os.Stat / os.ReadFile / systemctl,
// i.e. side-effecting wrappers that shell out to `tee`, `suricata -T`,
// `systemctl`):
//   - updateSuricataHomeNet
//   - updateSuricataConfig
//   - validateSuricataConfig
//   - reloadSuricataService
// ============================================================================

func TestSCMBuildYAMLHierarchy(t *testing.T) {
	tests := []struct {
		name     string
		keyParts []string
		value    string
		depth    int
		want     []string
	}{
		{
			name:     "empty key parts yields empty slice",
			keyParts: []string{},
			value:    "x",
			depth:    0,
			want:     []string{},
		},
		{
			name:     "single leaf at depth 0",
			keyParts: []string{"count"},
			value:    "3",
			depth:    0,
			want:     []string{"count: 3"},
		},
		{
			name:     "single leaf at depth 1 has two-space indent",
			keyParts: []string{"count"},
			value:    "3",
			depth:    1,
			want:     []string{"  count: 3"},
		},
		{
			name:     "two-level nesting from depth 0",
			keyParts: []string{"threshold", "count"},
			value:    "5",
			depth:    0,
			want: []string{
				"threshold:",
				"  count: 5",
			},
		},
		{
			name:     "three-level nesting from depth 0",
			keyParts: []string{"auto-ban", "duration", "critical"},
			value:    "168h",
			depth:    0,
			want: []string{
				"auto-ban:",
				"  duration:",
				"    critical: 168h",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := buildYAMLHierarchy(tc.keyParts, tc.value, tc.depth)
			if len(got) != len(tc.want) {
				t.Fatalf("buildYAMLHierarchy(%v) = %#v, want %#v", tc.keyParts, got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Errorf("line %d = %q, want %q", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestSCMTryUpdateExistingKey(t *testing.T) {
	tests := []struct {
		name        string
		lines       []string
		keyParts    []string
		value       string
		wantUpdated bool
		wantLine    string // expected content of a line in the result (when updated)
	}{
		{
			name:        "top-level key updated, indentation preserved",
			lines:       []string{"vars:", "threshold:", "  count: 1"},
			keyParts:    []string{"threshold", "count"},
			value:       "9",
			wantUpdated: true,
			wantLine:    "  count: 9",
		},
		{
			name:        "nested two-level key updated",
			lines:       []string{"auto-ban:", "  enabled: false"},
			keyParts:    []string{"auto-ban", "enabled"},
			value:       "true",
			wantUpdated: true,
			wantLine:    "  enabled: true",
		},
		{
			name:        "three-level nested key updated",
			lines:       []string{"auto-ban:", "  duration:", "    critical: 24h"},
			keyParts:    []string{"auto-ban", "duration", "critical"},
			value:       "168h",
			wantUpdated: true,
			wantLine:    "    critical: 168h",
		},
		{
			name:        "missing parent means no update",
			lines:       []string{"  count: 1"}, // child without its parent at depth 0
			keyParts:    []string{"threshold", "count"},
			value:       "9",
			wantUpdated: false,
		},
		{
			name:        "comment and blank lines skipped, key absent",
			lines:       []string{"# a comment", "", "other: 1"},
			keyParts:    []string{"threshold", "count"},
			value:       "9",
			wantUpdated: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			updated, result := tryUpdateExistingKey(tc.lines, tc.keyParts, tc.value)
			if updated != tc.wantUpdated {
				t.Fatalf("tryUpdateExistingKey updated = %v, want %v (result=%q)", updated, tc.wantUpdated, result)
			}
			if tc.wantUpdated && !strings.Contains(result, tc.wantLine) {
				t.Errorf("result missing expected line %q\nfull result:\n%s", tc.wantLine, result)
			}
		})
	}
}

func TestSCMAddYAMLSectionExistingRoot(t *testing.T) {
	// Root section "auto-ban:" exists; a nested key should be inserted directly
	// after it at depth (rootIndent/2)+1 == 1 (two-space indent).
	lines := []string{"auto-ban:", "  enabled: true", "threshold:"}
	got, err := addYAMLSection(lines, []string{"auto-ban", "critical"}, "true")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	resultLines := strings.Split(got, "\n")
	// Inserted immediately after the root "auto-ban:" line (index 0 -> index 1).
	if resultLines[0] != "auto-ban:" {
		t.Fatalf("first line changed: %q", resultLines[0])
	}
	if resultLines[1] != "  critical: true" {
		t.Errorf("expected inserted nested key at index 1, got %q\nfull:\n%s", resultLines[1], got)
	}
	// The previously existing content must still be present.
	if !strings.Contains(got, "  enabled: true") || !strings.Contains(got, "threshold:") {
		t.Errorf("existing content lost:\n%s", got)
	}
}

func TestSCMAddYAMLSectionNewRoot(t *testing.T) {
	// Root section does NOT exist -> a complete hierarchy is appended after a
	// blank line and the auto-generated comment header.
	lines := []string{"vars:", "  address-groups:"}
	got, err := addYAMLSection(lines, []string{"threshold", "count"}, "3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(got, "# Privycs Auto-Ban Configuration (auto-generated)") {
		t.Errorf("expected auto-generated comment header, got:\n%s", got)
	}
	if !strings.Contains(got, "threshold:") || !strings.Contains(got, "  count: 3") {
		t.Errorf("expected new threshold hierarchy, got:\n%s", got)
	}
	// Original content must be preserved.
	if !strings.HasPrefix(got, "vars:\n  address-groups:") {
		t.Errorf("original content not preserved at start:\n%s", got)
	}
}

func TestSCMUpdateYAMLValue(t *testing.T) {
	t.Run("updates existing key in place", func(t *testing.T) {
		in := "auto-ban:\n  enabled: false\n"
		out, err := updateYAMLValue(in, "auto-ban.enabled", "true")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "  enabled: true") {
			t.Errorf("expected enabled flipped to true, got:\n%s", out)
		}
		if strings.Contains(out, "enabled: false") {
			t.Errorf("stale value still present:\n%s", out)
		}
	})

	t.Run("creates section when key absent", func(t *testing.T) {
		in := "vars:\n  address-groups:\n    HOME_NET: \"[any]\"\n"
		out, err := updateYAMLValue(in, "threshold.count", "3")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "threshold:") || !strings.Contains(out, "  count: 3") {
			t.Errorf("expected threshold section created, got:\n%s", out)
		}
	})
}

func TestSCMUpdateHomeNetInYAML(t *testing.T) {
	t.Run("updates HOME_NET preserving indentation and array formatting", func(t *testing.T) {
		in := strings.Join([]string{
			"vars:",
			"  address-groups:",
			"    HOME_NET: \"[192.168.0.0/16]\"",
			"    EXTERNAL_NET: \"!$HOME_NET\"",
		}, "\n")
		out, err := updateHomeNetInYAML(in, "10.0.0.0/8,172.16.0.0/12")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := "    HOME_NET: \"[10.0.0.0/8,172.16.0.0/12]\""
		if !strings.Contains(out, want) {
			t.Errorf("expected line %q, got:\n%s", want, out)
		}
		// EXTERNAL_NET must be untouched.
		if !strings.Contains(out, "    EXTERNAL_NET: \"!$HOME_NET\"") {
			t.Errorf("EXTERNAL_NET line was modified:\n%s", out)
		}
		// Old value must be gone.
		if strings.Contains(out, "[192.168.0.0/16]") {
			t.Errorf("old HOME_NET value still present:\n%s", out)
		}
	})

	t.Run("returns error when HOME_NET absent", func(t *testing.T) {
		in := "vars:\n  address-groups:\n    EXTERNAL_NET: \"any\"\n"
		_, err := updateHomeNetInYAML(in, "10.0.0.0/8")
		if err == nil {
			t.Fatalf("expected error when HOME_NET missing, got nil")
		}
		if !strings.Contains(err.Error(), "HOME_NET setting not found") {
			t.Errorf("unexpected error message: %v", err)
		}
	})

	t.Run("HOME_NET outside vars/address-groups is NOT updated", func(t *testing.T) {
		// HOME_NET appears, but not under vars.address-groups. The section
		// tracking should prevent a match, so the function returns the
		// not-found error.
		in := strings.Join([]string{
			"logging:",
			"  HOME_NET: \"should-not-match\"",
		}, "\n")
		_, err := updateHomeNetInYAML(in, "10.0.0.0/8")
		if err == nil {
			t.Fatalf("expected not-found error for HOME_NET outside vars section")
		}
	})
}
