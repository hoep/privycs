package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

func TestSerializeObfuscationConfig(t *testing.T) {
	t.Run("disabled returns nil/nil — DB stores NULL", func(t *testing.T) {
		raw, err := serializeObfuscationConfig(false, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if raw != nil {
			t.Errorf("expected nil bytes when disabled, got %q", raw)
		}
	})

	t.Run("disabled but config provided still returns nil — toggle off resets", func(t *testing.T) {
		raw, err := serializeObfuscationConfig(false, &entities.AWGObfuscationConfig{Jc: 7})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if raw != nil {
			t.Errorf("toggle off must clear config, got %q", raw)
		}
	})

	t.Run("enabled without config returns error", func(t *testing.T) {
		_, err := serializeObfuscationConfig(true, nil)
		if err == nil {
			t.Fatal("expected error when enabled=true and config=nil")
		}
		if !strings.Contains(err.Error(), "requires obfuscation_config") {
			t.Errorf("error should mention requirement, got: %v", err)
		}
	})

	t.Run("enabled with invalid config returns validation error", func(t *testing.T) {
		_, err := serializeObfuscationConfig(true, &entities.AWGObfuscationConfig{Jc: 9999})
		if err == nil {
			t.Fatal("expected validation error for Jc=9999")
		}
		if !strings.Contains(err.Error(), "invalid obfuscation_config") {
			t.Errorf("error should wrap as 'invalid obfuscation_config', got: %v", err)
		}
	})

	t.Run("enabled with valid config returns marshalled JSON", func(t *testing.T) {
		cfg := &entities.AWGObfuscationConfig{Jc: 7, Jmin: 16, Jmax: 80, H1: 1234567890}
		raw, err := serializeObfuscationConfig(true, cfg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Round-trip through JSON to verify shape.
		var roundTrip entities.AWGObfuscationConfig
		if jsonErr := json.Unmarshal(raw, &roundTrip); jsonErr != nil {
			t.Fatalf("output is not valid JSON: %v\n%s", jsonErr, raw)
		}
		if roundTrip != *cfg {
			t.Errorf("round-trip mismatch: got %+v, want %+v", roundTrip, *cfg)
		}
	})
}

func TestSerializeObfuscationOverrides(t *testing.T) {
	t.Run("nil returns nil/nil — peer inherits interface default", func(t *testing.T) {
		raw, err := serializeObfuscationOverrides(nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if raw != nil {
			t.Errorf("expected nil bytes for nil overrides, got %q", raw)
		}
	})

	t.Run("empty overrides returns nil/nil", func(t *testing.T) {
		raw, err := serializeObfuscationOverrides(&entities.AWGPeerObfuscationOverrides{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if raw != nil {
			t.Errorf("empty overrides must store NULL, got %q", raw)
		}
	})

	t.Run("Jc-only override marshals to JSON with just Jc key", func(t *testing.T) {
		jc := 12
		raw, err := serializeObfuscationOverrides(&entities.AWGPeerObfuscationOverrides{Jc: &jc})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(string(raw), `"jc":12`) {
			t.Errorf("expected jc=12 in output, got %s", raw)
		}
		if strings.Contains(string(raw), "jmin") || strings.Contains(string(raw), "jmax") {
			t.Errorf("nil-pointer fields must be omitted, got %s", raw)
		}
	})

	t.Run("explicit zero Jc preserved through round-trip", func(t *testing.T) {
		zero := 0
		raw, err := serializeObfuscationOverrides(&entities.AWGPeerObfuscationOverrides{Jc: &zero})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var rt entities.AWGPeerObfuscationOverrides
		if e := json.Unmarshal(raw, &rt); e != nil {
			t.Fatalf("round-trip failed: %v", e)
		}
		if rt.Jc == nil || *rt.Jc != 0 {
			t.Errorf("expected explicit Jc=0 to round-trip, got %v", rt.Jc)
		}
	})
}
