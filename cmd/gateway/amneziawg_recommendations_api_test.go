package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestGenerateRecommendedAWGConfig_RangesAndFreshness(t *testing.T) {
	a, err := generateRecommendedAWGConfig()
	if err != nil {
		t.Fatalf("first call failed: %v", err)
	}
	if err := a.Validate(); err != nil {
		t.Fatalf("recommendation should pass Validate, got %v", err)
	}

	// Sanity: junk profile matches the documented upstream defaults.
	if a.Jc != 7 || a.Jmin != 16 || a.Jmax != 80 {
		t.Errorf("expected upstream junk defaults Jc/Jmin/Jmax = 7/16/80, got %d/%d/%d", a.Jc, a.Jmin, a.Jmax)
	}
	if a.S1 == 0 || a.S2 == 0 || a.S3 == 0 || a.S4 == 0 {
		t.Errorf("padding fields should be non-zero in a recommendation, got %+v", a)
	}

	// Freshness: two consecutive calls should not produce identical
	// H1-H4. Random uint32 collision is theoretically possible but
	// astronomically unlikely (~1 in 2^128) — flag it as a real bug
	// if it ever fires.
	b, err := generateRecommendedAWGConfig()
	if err != nil {
		t.Fatalf("second call failed: %v", err)
	}
	if a.H1 == b.H1 && a.H2 == b.H2 && a.H3 == b.H3 && a.H4 == b.H4 {
		t.Errorf("two recommendations produced identical H1-H4: a=%v b=%v", a, b)
	}
}

func TestHandleAWGRecommended_JSONResponse(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest("GET", "/api/v1/wireguard/amneziawg/recommended", nil)
	rec := httptest.NewRecorder()

	g.handleAWGRecommended(rec, req)

	if rec.Code != 200 {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("expected JSON content type, got %q", ct)
	}

	var resp struct {
		Success           bool                   `json:"success"`
		ObfuscationConfig map[string]interface{} `json:"obfuscation_config"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response not valid JSON: %v\nbody=%s", err, rec.Body.String())
	}
	if !resp.Success {
		t.Error("expected success=true")
	}
	if _, ok := resp.ObfuscationConfig["jc"]; !ok {
		t.Errorf("response missing jc, got %+v", resp.ObfuscationConfig)
	}
	if _, ok := resp.ObfuscationConfig["h1"]; !ok {
		t.Errorf("response missing h1, got %+v", resp.ObfuscationConfig)
	}
}
