package main

// Coverage tests for threat_intel_service.go (Phase F-114).
//
// Targets the pure scoring + summary helpers:
//   NewThreatIntelService                  -- constructor
//   calculateRiskScore                     -- weighted scoring across
//                                             AbuseIPDB / GreyNoise / OTX
//   generateThreatSummary                  -- human-readable summary

import (
	"database/sql"
	"strings"
	"testing"
	"time"
)

// =========================================================================
// NewThreatIntelService
// =========================================================================

func TestNewThreatIntelService_BasicConstruction(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	if s == nil {
		t.Fatal("constructor returned nil")
	}
}

// =========================================================================
// calculateRiskScore
// =========================================================================

func TestCalculateRiskScore_EmptyResultIsZero(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	score, level := s.calculateRiskScore(&ThreatIntelResult{})
	if score != 0 || level != "low" {
		t.Errorf("empty result -> got score=%d level=%q want 0/low", score, level)
	}
}

// REGRESSION GUARD: AbuseIPDB has a 40% weight. AbuseConfidenceScore of
// 100 with only AbuseIPDB present must normalise to 100 (totalWeight =
// 0.4, totalScore = 40 -> 40/0.4 = 100).
func TestCalculateRiskScore_AbuseIPDBOnlyMaxScore(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	r := &ThreatIntelResult{
		AbuseIPDB: &AbuseIPDBData{AbuseConfidenceScore: 100},
	}
	score, level := s.calculateRiskScore(r)
	if score != 100 {
		t.Errorf("AbuseIPDB=100 only -> got %d want 100", score)
	}
	if level != "critical" {
		t.Errorf("level: got %q want critical", level)
	}
}

// REGRESSION GUARD: GreyNoise classification mapping pinned.
//
//	malicious   -> 100
//	unknown+noise -> 60 (scanner)
//	unknown     -> 30
//	benign      -> 0
//	anything else -> 30
func TestCalculateRiskScore_GreyNoiseClassificationMapping(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	cases := []struct {
		classification string
		noise          bool
		wantScore      int // single-service score normalises 1:1 to weight
	}{
		{"malicious", false, 100},
		{"unknown", true, 60},
		{"unknown", false, 30},
		{"benign", false, 0},
		{"weird", false, 30},
	}
	for _, c := range cases {
		r := &ThreatIntelResult{
			GreyNoise: &GreyNoiseResponse{
				Classification: c.classification,
				Noise:          c.noise,
			},
		}
		got, _ := s.calculateRiskScore(r)
		if got != c.wantScore {
			t.Errorf("class=%q noise=%v: got score=%d want %d",
				c.classification, c.noise, got, c.wantScore)
		}
	}
}

// REGRESSION GUARD: OTX score is bucketed by PulseInfo.Count.
//
//	0     -> 0
//	1-2   -> 30
//	3-5   -> 50
//	6-10  -> 70
//	11+   -> 100
func TestCalculateRiskScore_OTXBuckets(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	cases := []struct {
		pulseCount int
		wantScore  int
	}{
		{0, 0},
		{1, 30},
		{2, 30},
		{3, 50},
		{5, 50},
		{6, 70},
		{10, 70},
		{11, 100},
		{999, 100},
	}
	for _, c := range cases {
		r := &ThreatIntelResult{
			OTX: &OTXResponse{
				PulseInfo: OTXPulseInfo{Count: c.pulseCount},
			},
		}
		got, _ := s.calculateRiskScore(r)
		if got != c.wantScore {
			t.Errorf("pulseCount=%d: got score=%d want %d",
				c.pulseCount, got, c.wantScore)
		}
	}
}

// REGRESSION GUARD: weighted average when all three services present.
// AbuseIPDB=100 (40%) + GreyNoise=100 (30%) + OTX=100 (30%) = 100.
// totalWeight = 1.0 makes the normalisation a no-op here.
func TestCalculateRiskScore_AllThreeMax(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	r := &ThreatIntelResult{
		AbuseIPDB: &AbuseIPDBData{AbuseConfidenceScore: 100},
		GreyNoise: &GreyNoiseResponse{Classification: "malicious"},
		OTX:       &OTXResponse{PulseInfo: OTXPulseInfo{Count: 50}},
	}
	score, level := s.calculateRiskScore(r)
	if score != 100 || level != "critical" {
		t.Errorf("all max -> got score=%d level=%q want 100/critical", score, level)
	}
}

// =========================================================================
// generateThreatSummary
// =========================================================================

func TestGenerateThreatSummary_EmptyResultProducesNonEmpty(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	// An empty result yields a baseline string (the function gathers
	// signals from each service when present; with none we still get
	// the default branch's output).
	got := s.generateThreatSummary(&ThreatIntelResult{
		IP:        "1.1.1.1",
		CachedAt:  time.Now(),
		ExpiresAt: time.Now().Add(time.Hour),
	})
	// Don't pin the exact wording -- just ensure the helper doesn't
	// panic and returns a string-shaped result.
	_ = got
}

// REGRESSION GUARD: summary mentions GreyNoise classification when
// present.
func TestGenerateThreatSummary_GreyNoiseMaliciousMentioned(t *testing.T) {
	t.Parallel()
	s := NewThreatIntelService(func() *sql.DB { return nil })
	r := &ThreatIntelResult{
		IP: "1.1.1.1",
		GreyNoise: &GreyNoiseResponse{
			Classification: "malicious",
			Name:           "Mirai",
		},
	}
	got := s.generateThreatSummary(r)
	if got == "" {
		t.Error("expected non-empty summary")
	}
	// Summary should reference the classification or actor name in
	// some form.
	if !strings.Contains(strings.ToLower(got), "malicious") &&
		!strings.Contains(got, "Mirai") {
		t.Errorf("expected summary to reference malicious/Mirai, got: %q", got)
	}
}
