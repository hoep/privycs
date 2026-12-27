package main

import (
	"testing"
	"time"
)

// ============================================================================
// SECURITY METRICS NORMALIZER TESTS
// ============================================================================
//
// This file tests the SecurityMetricsNormalizer for metric transformation.
//
// COMPLIANCE: CLAUDE.md
// - 80%+ coverage requirement
// - Tests for all normalization functions
// - Edge case testing

func TestNormalizeCrowdSecMetrics(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	raw := &CrowdSecMetricsRaw{
		Buckets:               15,
		BucketOverflowedTotal: 42,
		NodeHitsTotal:         10000,
		NodeHitsOKTotal:       9500,
		NodeHitsKOTotal:       500,
		ParserHitsOKTotal:     9000,
		ParserHitsKOTotal:     1000,
		// BlockDecisionsTotal maps from ActiveDecisionsTotal (cs_active_decisions_total),
		// not LAPIDecisionsOKTotal. See security_metrics_normalizer.go line 67.
		ActiveDecisionsTotal: 25,
		MemoryUsageMB:        256,
		CPUUsagePercent:      15.5,
	}

	agentID := "test-agent"
	timestamp := time.Now()

	common, err := normalizer.NormalizeCrowdSecMetrics(agentID, timestamp, raw)
	if err != nil {
		t.Fatalf("NormalizeCrowdSecMetrics failed: %v", err)
	}

	if common.Source != "crowdsec" {
		t.Errorf("Expected source=crowdsec, got %s", common.Source)
	}

	if common.AlertsGenerated != 42 {
		t.Errorf("Expected alerts_generated=42 (bucket_overflowed), got %d", common.AlertsGenerated)
	}

	if common.EventsProcessedTotal != 10000 {
		t.Errorf("Expected events_processed_total=10000, got %d", common.EventsProcessedTotal)
	}

	if common.EventsProcessedOK != 9500 {
		t.Errorf("Expected events_processed_ok=9500, got %d", common.EventsProcessedOK)
	}

	if common.EventsProcessedFailed != 500 {
		t.Errorf("Expected events_processed_failed=500, got %d", common.EventsProcessedFailed)
	}

	expectedSuccessRate := 95.0
	if common.ProcessingSuccessRate != expectedSuccessRate {
		t.Errorf("Expected success_rate=%.2f, got %.2f", expectedSuccessRate, common.ProcessingSuccessRate)
	}

	if common.ActiveThreats != 15 {
		t.Errorf("Expected active_threats=15 (buckets), got %d", common.ActiveThreats)
	}

	if common.BlockDecisionsTotal != 25 {
		t.Errorf("Expected block_decisions_total=25, got %d", common.BlockDecisionsTotal)
	}

	if common.MemoryUsageMB != 256 {
		t.Errorf("Expected memory_usage_mb=256, got %d", common.MemoryUsageMB)
	}

	if common.CPUUsagePercent != 15.5 {
		t.Errorf("Expected cpu_usage_percent=15.5, got %.2f", common.CPUUsagePercent)
	}
}

func TestNormalizeCrowdSecMetrics_NilInput(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	_, err := normalizer.NormalizeCrowdSecMetrics("test-agent", time.Now(), nil)
	if err == nil {
		t.Fatal("Expected error for nil raw metrics, got nil")
	}
}

func TestNormalizeCrowdSecMetrics_EmptyAgentID(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	raw := &CrowdSecMetricsRaw{}

	_, err := normalizer.NormalizeCrowdSecMetrics("", time.Now(), raw)
	if err == nil {
		t.Fatal("Expected error for empty agent_id, got nil")
	}
}

func TestNormalizeSuricataMetrics(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	raw := &SuricataMetricsRaw{
		DecoderPackets:      100000,
		DecoderInvalid:      500,
		DetectAlert:         85,
		FlowActive:          250,
		FlowMemuse:          5242880, // 5 MB in bytes
		TCPMemuse:           3145728, // 3 MB in bytes
		TCPReassemblyMemuse: 2097152, // 2 MB in bytes
		CPUUsagePercent:     25.3,
	}

	agentID := "test-agent"
	timestamp := time.Now()

	common, err := normalizer.NormalizeSuricataMetrics(agentID, timestamp, raw)
	if err != nil {
		t.Fatalf("NormalizeSuricataMetrics failed: %v", err)
	}

	if common.Source != "suricata" {
		t.Errorf("Expected source=suricata, got %s", common.Source)
	}

	if common.AlertsGenerated != 85 {
		t.Errorf("Expected alerts_generated=85, got %d", common.AlertsGenerated)
	}

	if common.EventsProcessedTotal != 100000 {
		t.Errorf("Expected events_processed_total=100000, got %d", common.EventsProcessedTotal)
	}

	expectedValidPackets := int64(99500) // 100000 - 500
	if common.EventsProcessedOK != expectedValidPackets {
		t.Errorf("Expected events_processed_ok=%d, got %d", expectedValidPackets, common.EventsProcessedOK)
	}

	if common.EventsProcessedFailed != 500 {
		t.Errorf("Expected events_processed_failed=500, got %d", common.EventsProcessedFailed)
	}

	expectedSuccessRate := 99.5
	if common.ProcessingSuccessRate != expectedSuccessRate {
		t.Errorf("Expected success_rate=%.2f, got %.2f", expectedSuccessRate, common.ProcessingSuccessRate)
	}

	if common.ActiveThreats != 250 {
		t.Errorf("Expected active_threats=250 (flow_active), got %d", common.ActiveThreats)
	}

	// Memory: (5 + 3 + 2) MB = 10 MB
	expectedMemoryMB := 10
	if common.MemoryUsageMB != expectedMemoryMB {
		t.Errorf("Expected memory_usage_mb=%d, got %d", expectedMemoryMB, common.MemoryUsageMB)
	}

	if common.CPUUsagePercent != 25.3 {
		t.Errorf("Expected cpu_usage_percent=25.3, got %.2f", common.CPUUsagePercent)
	}
}

func TestNormalizeSuricataMetrics_NilInput(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	_, err := normalizer.NormalizeSuricataMetrics("test-agent", time.Now(), nil)
	if err == nil {
		t.Fatal("Expected error for nil raw metrics, got nil")
	}
}

func TestCalculateSuccessRate(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	tests := []struct {
		name     string
		success  int64
		total    int64
		expected float64
	}{
		{"Normal case", 95, 100, 95.0},
		{"Perfect success", 100, 100, 100.0},
		{"No success", 0, 100, 0.0},
		{"Zero total", 0, 0, 0.0},
		{"Partial success", 7500, 10000, 75.0},
		{"More invalid than packets", -4000, 100, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizer.calculateSuccessRate(tt.success, tt.total)
			if result != tt.expected {
				t.Errorf("Expected %.2f, got %.2f", tt.expected, result)
			}
		})
	}
}

func TestSerializeCrowdSecMetrics(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	raw := &CrowdSecMetricsRaw{
		Buckets:               15,
		BucketOverflowedTotal: 42,
		NodeHitsTotal:         10000,
	}

	data, err := normalizer.SerializeCrowdSecMetrics(raw)
	if err != nil {
		t.Fatalf("SerializeCrowdSecMetrics failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Expected non-empty serialized data")
	}

	// Verify it's valid JSON
	dataStr := string(data)
	if dataStr[0] != '{' {
		t.Errorf("Expected JSON object, got: %s", dataStr)
	}
}

func TestSerializeCrowdSecMetrics_NilInput(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	_, err := normalizer.SerializeCrowdSecMetrics(nil)
	if err == nil {
		t.Fatal("Expected error for nil input, got nil")
	}
}

func TestSerializeSuricataMetrics(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	raw := &SuricataMetricsRaw{
		DecoderPackets: 100000,
		DetectAlert:    85,
		FlowActive:     250,
	}

	data, err := normalizer.SerializeSuricataMetrics(raw)
	if err != nil {
		t.Fatalf("SerializeSuricataMetrics failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Expected non-empty serialized data")
	}

	// Verify it's valid JSON
	dataStr := string(data)
	if dataStr[0] != '{' {
		t.Errorf("Expected JSON object, got: %s", dataStr)
	}
}

func TestSerializeSuricataMetrics_NilInput(t *testing.T) {
	normalizer := NewSecurityMetricsNormalizer()

	_, err := normalizer.SerializeSuricataMetrics(nil)
	if err == nil {
		t.Fatal("Expected error for nil input, got nil")
	}
}
