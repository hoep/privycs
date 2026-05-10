package entities

import (
	"encoding/json"
	"strings"
	"testing"
)

func intPtr(v int) *int { return &v }

func TestAWGObfuscationConfig_Validate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     AWGObfuscationConfig
		wantErr string
	}{
		{name: "all zero is valid (vanilla-WG semantics)", cfg: AWGObfuscationConfig{}},
		{name: "typical recommended values", cfg: AWGObfuscationConfig{Jc: 7, Jmin: 16, Jmax: 80, S1: 24, S2: 32, S3: 16, S4: 8, H1: 1, H2: 2, H3: 3, H4: 4}},
		{name: "Jc above max", cfg: AWGObfuscationConfig{Jc: 200}, wantErr: "Jc out of range"},
		{name: "Jmin negative", cfg: AWGObfuscationConfig{Jmin: -1}, wantErr: "Jmin out of range"},
		{name: "Jmax below Jmin", cfg: AWGObfuscationConfig{Jmin: 100, Jmax: 50}, wantErr: "Jmax (50) must be >= Jmin (100)"},
		{name: "S4 above max", cfg: AWGObfuscationConfig{S4: 33}, wantErr: "S4 out of range"},
		{name: "S1 at max boundary OK", cfg: AWGObfuscationConfig{S1: 64}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("expected nil, got %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
			}
		})
	}
}

func TestAWGPeerObfuscationOverrides_UnmarshalJSON(t *testing.T) {
	t.Run("only Jc/Jmin/Jmax accepted", func(t *testing.T) {
		var o AWGPeerObfuscationOverrides
		if err := json.Unmarshal([]byte(`{"jc": 5, "jmin": 8, "jmax": 64}`), &o); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if o.Jc == nil || *o.Jc != 5 {
			t.Errorf("Jc not set correctly: %+v", o.Jc)
		}
	})
	t.Run("rejects H1 in payload", func(t *testing.T) {
		var o AWGPeerObfuscationOverrides
		err := json.Unmarshal([]byte(`{"jc": 5, "h1": 1234567890}`), &o)
		if err == nil {
			t.Fatal("expected error for unknown field h1")
		}
		if !strings.Contains(err.Error(), "tunnel-wide") {
			t.Errorf("error should mention tunnel-wide spec violation, got: %v", err)
		}
	})
	t.Run("rejects S1 in payload", func(t *testing.T) {
		var o AWGPeerObfuscationOverrides
		if err := json.Unmarshal([]byte(`{"s1": 24}`), &o); err == nil {
			t.Fatal("expected error for unknown field s1")
		}
	})
	t.Run("rejects I1 in payload", func(t *testing.T) {
		var o AWGPeerObfuscationOverrides
		if err := json.Unmarshal([]byte(`{"i1": "deadbeef"}`), &o); err == nil {
			t.Fatal("expected error for unknown field i1")
		}
	})
	t.Run("nil pointers when empty input", func(t *testing.T) {
		var o AWGPeerObfuscationOverrides
		if err := json.Unmarshal([]byte(`{}`), &o); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !o.IsEmpty() {
			t.Error("expected IsEmpty()=true for {}")
		}
	})
	t.Run("validates ranges via Unmarshal", func(t *testing.T) {
		var o AWGPeerObfuscationOverrides
		if err := json.Unmarshal([]byte(`{"jc": 999}`), &o); err == nil {
			t.Fatal("expected range validation error for jc=999")
		}
	})
}

func TestMergeAWGObfuscation(t *testing.T) {
	iface := AWGObfuscationConfig{
		Jc: 7, Jmin: 16, Jmax: 80,
		S1: 24, S2: 32, S3: 16, S4: 8,
		H1: 100, H2: 200, H3: 300, H4: 400,
		I1: "aabbcc",
	}

	t.Run("nil overrides returns interface unchanged", func(t *testing.T) {
		got := MergeAWGObfuscation(iface, nil)
		if got != iface {
			t.Errorf("expected unchanged, got %+v", got)
		}
	})

	t.Run("partial override only changes named fields", func(t *testing.T) {
		got := MergeAWGObfuscation(iface, &AWGPeerObfuscationOverrides{Jc: intPtr(12)})
		if got.Jc != 12 {
			t.Errorf("Jc = %d, want 12", got.Jc)
		}
		if got.Jmin != iface.Jmin || got.Jmax != iface.Jmax {
			t.Errorf("Jmin/Jmax changed unexpectedly: %+v", got)
		}
		if got.H1 != iface.H1 || got.S1 != iface.S1 || got.I1 != iface.I1 {
			t.Errorf("non-Jc field mutated: %+v", got)
		}
	})

	t.Run("full override of all three Jc fields", func(t *testing.T) {
		got := MergeAWGObfuscation(iface, &AWGPeerObfuscationOverrides{
			Jc: intPtr(4), Jmin: intPtr(32), Jmax: intPtr(256),
		})
		if got.Jc != 4 || got.Jmin != 32 || got.Jmax != 256 {
			t.Errorf("override not applied: %+v", got)
		}
		if got.H2 != 200 || got.S2 != 32 {
			t.Errorf("tunnel-wide field mutated: %+v", got)
		}
	})

	t.Run("explicit zero override is honoured", func(t *testing.T) {
		got := MergeAWGObfuscation(iface, &AWGPeerObfuscationOverrides{Jc: intPtr(0)})
		if got.Jc != 0 {
			t.Errorf("expected Jc=0 (explicit disable), got %d", got.Jc)
		}
	})
}

func TestAWGPeerObfuscationOverrides_IsEmpty(t *testing.T) {
	if !(AWGPeerObfuscationOverrides{}).IsEmpty() {
		t.Error("zero-value should be empty")
	}
	if (AWGPeerObfuscationOverrides{Jc: intPtr(0)}).IsEmpty() {
		t.Error("explicitly-set Jc=0 is NOT empty (matters for inherit-vs-disable distinction)")
	}
}

func TestAWGObfuscationConfig_RenderInterfaceFields(t *testing.T) {
	t.Run("all zero produces empty string", func(t *testing.T) {
		got := (AWGObfuscationConfig{}).RenderInterfaceFields()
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
		got := cfg.RenderInterfaceFields()
		expected := []string{
			"Jc = 7\n", "Jmin = 16\n", "Jmax = 80\n",
			"S1 = 24\n", "S2 = 32\n", "S3 = 16\n", "S4 = 8\n",
			"H1 = 1234567890\n", "H2 = 2345678901\n", "H3 = 3456789012\n", "H4 = 4012345678\n",
		}
		for _, line := range expected {
			if !strings.Contains(got, line) {
				t.Errorf("missing line %q in output:\n%s", line, got)
			}
		}
	})

	t.Run("zero fields are skipped", func(t *testing.T) {
		got := (AWGObfuscationConfig{Jc: 5}).RenderInterfaceFields()
		if got != "Jc = 5\n" {
			t.Errorf("expected only Jc line, got %q", got)
		}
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
		got := cfg.RenderInterfaceFields()
		expectedOrder := []string{"Jc =", "Jmin =", "Jmax =", "S1 =", "S2 =", "S3 =", "S4 =", "H1 =", "H2 =", "H3 =", "H4 =", "I1 =", "I2 ="}
		lastIdx := -1
		for _, prefix := range expectedOrder {
			idx := strings.Index(got, prefix)
			if idx == -1 {
				t.Errorf("missing %q", prefix)
				continue
			}
			if idx <= lastIdx {
				t.Errorf("%q out of order at %d (after %d):\n%s", prefix, idx, lastIdx, got)
			}
			lastIdx = idx
		}
	})

	t.Run("merged peer override flows through", func(t *testing.T) {
		iface := AWGObfuscationConfig{Jc: 7, Jmin: 16, Jmax: 80, H1: 100}
		merged := MergeAWGObfuscation(iface, &AWGPeerObfuscationOverrides{Jc: intPtr(12)})
		got := merged.RenderInterfaceFields()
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
