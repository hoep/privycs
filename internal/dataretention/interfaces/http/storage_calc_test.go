package http

// Pure-helper tests for storage_handlers.go.
//
// calculatePerTableBreakdown and groupTablesByBaseName don't touch the DB --
// they just transform an in-memory map. Coverage here is independent of the
// HTTP layer.

import (
	"testing"

	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

func TestGroupTablesByBaseName(t *testing.T) {
	t.Parallel()
	h := &StorageHandler{}
	input := map[string]interface{}{
		"security_metrics_timeseries": map[string]interface{}{"size_mb": 100.0},
		"security_metrics_1min":       map[string]interface{}{"size_mb": 50.0},
		"security_metrics_5min":       map[string]interface{}{"size_mb": 20.0},
		"security_metrics_hourly":     map[string]interface{}{"size_mb": 10.0},
		"security_metrics_daily":      map[string]interface{}{"size_mb": 5.0},
		"plain_table":                 map[string]interface{}{"size_mb": 1.0},
	}
	groups := h.groupTablesByBaseName(input)
	sec, ok := groups["security_metrics"]
	if !ok {
		t.Fatalf("expected security_metrics group, got keys: %v", keysOf(groups))
	}
	wantTypes := []string{"raw", "1min", "5min", "hourly", "daily"}
	for _, ty := range wantTypes {
		if _, ok := sec[ty]; !ok {
			t.Errorf("security_metrics missing tier %q", ty)
		}
	}
	// "plain_table" with no recognized suffix -> "raw" classification, baseName unchanged.
	if _, ok := groups["plain_table"]; !ok {
		t.Error("plain_table should appear as a base group")
	}
}

func TestCalculatePerTableBreakdown(t *testing.T) {
	t.Parallel()
	h := &StorageHandler{}
	snapshot := &repositories.StorageSnapshot{
		PerTableSizes: map[string]interface{}{
			"metrics_timeseries": map[string]interface{}{"size_mb": 100.0},
			"metrics_1min":       map[string]interface{}{"size_mb": 50.0},
			"metrics_5min":       map[string]interface{}{"size_mb": 20.0},
		},
	}
	out := h.calculatePerTableBreakdown(snapshot)
	metrics, ok := out["metrics"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected metrics group: %+v", out)
	}
	if metrics["current_size_mb"] != 170.0 {
		t.Errorf("current_size_mb = %v, want 170", metrics["current_size_mb"])
	}
	if metrics["raw_size_mb"] != 100.0 {
		t.Errorf("raw = %v, want 100", metrics["raw_size_mb"])
	}
	// Target = 1min+5min+hourly+daily = 50+20 = 70
	if metrics["target_size_mb"] != 70.0 {
		t.Errorf("target = %v, want 70", metrics["target_size_mb"])
	}
	if metrics["savings_mb"] != 100.0 {
		t.Errorf("savings_mb = %v, want 100", metrics["savings_mb"])
	}
	if pct, ok := metrics["savings_percent"].(float64); !ok || pct < 58 || pct > 60 {
		t.Errorf("savings_percent = %v, want ~58.8", pct)
	}
}

func TestCalculatePerTableBreakdown_NilPerTableSizes(t *testing.T) {
	t.Parallel()
	h := &StorageHandler{}
	out := h.calculatePerTableBreakdown(&repositories.StorageSnapshot{})
	if len(out) != 0 {
		t.Errorf("nil per-table sizes -> empty result, got %v", out)
	}
}

func TestCalculatePerTableBreakdown_ZeroSize(t *testing.T) {
	t.Parallel()
	h := &StorageHandler{}
	snapshot := &repositories.StorageSnapshot{
		PerTableSizes: map[string]interface{}{
			"metrics_timeseries": map[string]interface{}{"size_mb": 0.0},
		},
	}
	out := h.calculatePerTableBreakdown(snapshot)
	metrics := out["metrics"].(map[string]interface{})
	// With 0 current size, savings_percent is 0 (not NaN).
	if metrics["savings_percent"] != 0.0 {
		t.Errorf("0-current should yield 0%% savings, got %v", metrics["savings_percent"])
	}
}

func TestNewStorageHandler(t *testing.T) {
	t.Parallel()
	h := NewStorageHandler(nil)
	if h == nil {
		t.Fatal("nil")
	}
}

func keysOf[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
