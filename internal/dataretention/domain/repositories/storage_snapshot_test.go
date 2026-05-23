package repositories

import "testing"

func TestStorageSnapshot_GetTierSize(t *testing.T) {
	t.Parallel()
	ss := &StorageSnapshot{
		RawSizeBytes:     2 * 1024 * 1024,    // 2 MB
		OneMinSizeBytes:  10 * 1024 * 1024,   // 10 MB
		FiveMinSizeBytes: 100 * 1024 * 1024,  // 100 MB
		HourlySizeBytes:  500 * 1024 * 1024,  // 500 MB
		DailySizeBytes:   1024 * 1024 * 1024, // 1 GB
	}
	tests := map[string]int{
		"raw":    2,
		"1min":   10,
		"5min":   100,
		"hourly": 500,
		"daily":  1024,
		"bogus":  0, // default branch
	}
	for tier, want := range tests {
		if got := ss.GetTierSize(tier); got != want {
			t.Errorf("GetTierSize(%q) = %d, want %d", tier, got, want)
		}
	}
}

func TestStorageSnapshot_CalculateReduction_NilOrZero(t *testing.T) {
	t.Parallel()
	ss := &StorageSnapshot{TotalSizeMB: 100}
	mb, pct := ss.CalculateReduction(nil)
	if mb != 0 || pct != 0 {
		t.Errorf("nil previous should yield (0, 0), got (%d, %g)", mb, pct)
	}
	mb, pct = ss.CalculateReduction(&StorageSnapshot{TotalSizeMB: 0})
	if mb != 0 || pct != 0 {
		t.Errorf("zero previous size should yield (0, 0), got (%d, %g)", mb, pct)
	}
}

func TestStorageSnapshot_CalculateReduction_Normal(t *testing.T) {
	t.Parallel()
	prev := &StorageSnapshot{TotalSizeMB: 1000}
	curr := &StorageSnapshot{TotalSizeMB: 600}
	mb, pct := curr.CalculateReduction(prev)
	if mb != 400 {
		t.Errorf("savedMB = %d, want 400", mb)
	}
	if pct != 40.0 {
		t.Errorf("savingsPercent = %g, want 40.0", pct)
	}
}

func TestStorageSnapshot_CalculateReduction_NegativeWhenGrew(t *testing.T) {
	t.Parallel()
	prev := &StorageSnapshot{TotalSizeMB: 500}
	curr := &StorageSnapshot{TotalSizeMB: 600}
	mb, pct := curr.CalculateReduction(prev)
	if mb != -100 {
		t.Errorf("savedMB = %d, want -100 (storage grew)", mb)
	}
	if pct != -20.0 {
		t.Errorf("savingsPercent = %g, want -20.0", pct)
	}
}
