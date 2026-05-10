package main

import (
	"strings"
	"testing"
)

func TestFormatAWGFields(t *testing.T) {
	t.Run("all zero produces empty string", func(t *testing.T) {
		got := FormatAWGFields(AWGObfuscationConfig{})
		if got != "" {
			t.Errorf("expected empty output for zero-value config, got %q", got)
		}
	})

	t.Run("recommended values emits all junk + padding + headers", func(t *testing.T) {
		cfg := AWGObfuscationConfig{
			Jc: 7, Jmin: 16, Jmax: 80,
			S1: 24, S2: 32, S3: 16, S4: 8,
			H1: 1234567890, H2: 2345678901, H3: 3456789012, H4: 4012345678,
		}
		got := FormatAWGFields(cfg)
		expected := []string{
			"Jc = 7\n",
			"Jmin = 16\n",
			"Jmax = 80\n",
			"S1 = 24\n",
			"S2 = 32\n",
			"S3 = 16\n",
			"S4 = 8\n",
			"H1 = 1234567890\n",
			"H2 = 2345678901\n",
			"H3 = 3456789012\n",
			"H4 = 4012345678\n",
		}
		for _, line := range expected {
			if !strings.Contains(got, line) {
				t.Errorf("missing line %q in output:\n%s", line, got)
			}
		}
	})

	t.Run("zero fields are skipped (never emitted as = 0)", func(t *testing.T) {
		// Only Jc set; everything else is zero. Expect ONE line.
		cfg := AWGObfuscationConfig{Jc: 5}
		got := FormatAWGFields(cfg)
		if got != "Jc = 5\n" {
			t.Errorf("expected only Jc line, got %q", got)
		}
		// Make absolutely sure no "= 0" line slipped in.
		if strings.Contains(got, "= 0") {
			t.Errorf("output contains '= 0' line — zero fields must be skipped: %q", got)
		}
	})

	t.Run("field order matches AWG spec", func(t *testing.T) {
		cfg := AWGObfuscationConfig{
			Jc: 1, Jmin: 1, Jmax: 1,
			S1: 1, S2: 1, S3: 1, S4: 1,
			H1: 1, H2: 1, H3: 1, H4: 1,
			I1: "a", I2: "b",
		}
		got := FormatAWGFields(cfg)
		// Each field name should appear in the canonical order.
		expectedOrder := []string{"Jc =", "Jmin =", "Jmax =", "S1 =", "S2 =", "S3 =", "S4 =", "H1 =", "H2 =", "H3 =", "H4 =", "I1 =", "I2 ="}
		lastIdx := -1
		for _, prefix := range expectedOrder {
			idx := strings.Index(got, prefix)
			if idx == -1 {
				t.Errorf("missing %q in output", prefix)
				continue
			}
			if idx <= lastIdx {
				t.Errorf("%q appears out of order (expected after position %d, got %d)\noutput:\n%s", prefix, lastIdx, idx, got)
			}
			lastIdx = idx
		}
	})

	t.Run("I-fields with empty string are skipped", func(t *testing.T) {
		cfg := AWGObfuscationConfig{Jc: 1, I1: "deadbeef", I2: "", I3: ""}
		got := FormatAWGFields(cfg)
		if !strings.Contains(got, "I1 = deadbeef") {
			t.Errorf("expected I1 line, got %q", got)
		}
		if strings.Contains(got, "I2") || strings.Contains(got, "I3") {
			t.Errorf("empty I2/I3 should not appear, got %q", got)
		}
	})

	t.Run("merged peer override flows into output", func(t *testing.T) {
		iface := AWGObfuscationConfig{Jc: 7, Jmin: 16, Jmax: 80, H1: 100}
		merged := MergeObfuscation(iface, &AWGPeerObfuscationOverrides{Jc: intPtr(12)})
		got := FormatAWGFields(merged)
		if !strings.Contains(got, "Jc = 12\n") {
			t.Errorf("override Jc=12 not in output: %q", got)
		}
		if !strings.Contains(got, "Jmin = 16\n") {
			t.Errorf("inherited Jmin=16 not in output: %q", got)
		}
		if !strings.Contains(got, "H1 = 100\n") {
			t.Errorf("tunnel-wide H1=100 not in output: %q", got)
		}
	})
}
