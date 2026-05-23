package services

// Tests for MetricsTableSelector. We provide a fake
// RetentionConfigRepository that returns a caller-supplied *RetentionConfig
// on GetActive() and stubs every other method to satisfy the interface; the
// service only calls GetActive.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// fakeRetentionConfigRepo implements repositories.RetentionConfigRepository
// for unit tests. Tests construct it with a Config and optional Err that
// GetActive should return; all other methods are pass-through stubs.
type fakeRetentionConfigRepo struct {
	Config *entities.RetentionConfig
	Err    error
}

func (f *fakeRetentionConfigRepo) Create(context.Context, *entities.RetentionConfig) error {
	return nil
}
func (f *fakeRetentionConfigRepo) GetActive(context.Context) (*entities.RetentionConfig, error) {
	return f.Config, f.Err
}
func (f *fakeRetentionConfigRepo) GetByID(context.Context, int64) (*entities.RetentionConfig, error) {
	return nil, nil
}
func (f *fakeRetentionConfigRepo) GetByPreset(context.Context, entities.Preset) ([]*entities.RetentionConfig, error) {
	return nil, nil
}
func (f *fakeRetentionConfigRepo) Update(context.Context, *entities.RetentionConfig) error {
	return nil
}
func (f *fakeRetentionConfigRepo) Delete(context.Context, int64) error { return nil }
func (f *fakeRetentionConfigRepo) GetHistory(context.Context, int) ([]*entities.RetentionConfig, error) {
	return nil, nil
}
func (f *fakeRetentionConfigRepo) GetDB() *sql.DB { return nil }

// makeConfig builds a RetentionConfig with the given retention values.
// Defaults reflect the "balanced" preset.
func makeConfig() *entities.RetentionConfig {
	return &entities.RetentionConfig{
		RawRetentionHours:    48,  // 2 days
		OneMinRetentionDays:  7,   // 1 week
		FiveMinRetentionDays: 30,  // 1 month
		HourlyRetentionDays:  90,  // 3 months
		DailyRetentionDays:   730, // 2 years
		CleanupEnabled:       true,
		DryRun:               false,
	}
}

// ===== SelectTableForTimeRange =====

func TestSelectTableForTimeRange_RepoError(t *testing.T) {
	t.Parallel()
	repo := &fakeRetentionConfigRepo{Err: errors.New("db down")}
	s := NewMetricsTableSelector(repo)
	_, err := s.SelectTableForTimeRange(context.Background(), "metrics", time.Now(), time.Now())
	if err == nil {
		t.Fatal("expected error to propagate from repo, got nil")
	}
}

func TestSelectTableForTimeRange_CleanupDisabled_UsesRawTable(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	cfg.CleanupEnabled = false
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)

	sel, err := s.SelectTableForTimeRange(context.Background(), "metrics",
		time.Now().Add(-365*24*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableTypeRaw || sel.TableName != "metrics" {
		t.Errorf("expected raw table, got %+v", sel)
	}
	if !sel.Available {
		t.Error("cleanup-disabled selection should always be available")
	}
}

func TestSelectTableForTimeRange_DryRunIgnoresRetention(t *testing.T) {
	t.Parallel()
	// DryRun semantics: it short-circuits to raw table same as CleanupEnabled=false
	// per the production code's `if !config.CleanupEnabled || config.DryRun` guard.
	cfg := makeConfig()
	cfg.DryRun = true
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	sel, err := s.SelectTableForTimeRange(context.Background(), "m",
		time.Now().Add(-365*24*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableTypeRaw {
		t.Errorf("DryRun should use raw table, got %q", sel.TableType)
	}
}

func TestSelectTableForTimeRange_RecentData_UsesRaw(t *testing.T) {
	t.Parallel()
	repo := &fakeRetentionConfigRepo{Config: makeConfig()}
	s := NewMetricsTableSelector(repo)

	// 1-hour-old data is well within 48h raw retention.
	sel, err := s.SelectTableForTimeRange(context.Background(), "m",
		time.Now().Add(-1*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableTypeRaw {
		t.Errorf("recent data should use raw, got %q", sel.TableType)
	}
	if !sel.Available {
		t.Error("recent data should be available")
	}
}

func TestSelectTableForTimeRange_FallbackChain(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)

	tests := []struct {
		name    string
		age     time.Duration
		wantTbl TableType
	}{
		{"raw window", 24 * time.Hour, TableTypeRaw},            // <48h
		{"1min window", 5 * 24 * time.Hour, TableType1Min},      // 5d, <7d
		{"5min window", 14 * 24 * time.Hour, TableType5Min},     // 14d, <30d
		{"hourly window", 60 * 24 * time.Hour, TableTypeHourly}, // 60d, <90d
		{"daily window", 300 * 24 * time.Hour, TableTypeDaily},  // 300d, <730d
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sel, err := s.SelectTableForTimeRange(context.Background(), "m",
				time.Now().Add(-tc.age), time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if sel.TableType != tc.wantTbl {
				t.Errorf("age=%s got %q want %q", tc.age, sel.TableType, tc.wantTbl)
			}
			if !sel.Available {
				t.Error("should be available within retention")
			}
		})
	}
}

func TestSelectTableForTimeRange_AllDataExpired(t *testing.T) {
	t.Parallel()
	cfg := makeConfig() // daily = 730d
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)

	// 1000-day-old data exceeds even daily retention.
	sel, err := s.SelectTableForTimeRange(context.Background(), "m",
		time.Now().Add(-1000*24*time.Hour), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if sel.Available {
		t.Error("data older than all retention tiers should be unavailable")
	}
	if sel.Granularity != "unavailable" {
		t.Errorf("granularity should be 'unavailable', got %q", sel.Granularity)
	}
}

// ===== SelectOptimalTable =====

func TestSelectOptimalTable_RepoErrorPropagated(t *testing.T) {
	t.Parallel()
	repo := &fakeRetentionConfigRepo{Err: errors.New("boom")}
	s := NewMetricsTableSelector(repo)
	_, err := s.SelectOptimalTable(context.Background(), "m", time.Now(), time.Now())
	if err == nil {
		t.Fatal("expected error to propagate")
	}
}

func TestSelectOptimalTable_ShortRange_HighestResolution(t *testing.T) {
	t.Parallel()
	repo := &fakeRetentionConfigRepo{Config: makeConfig()}
	s := NewMetricsTableSelector(repo)
	// Last 30 minutes -- should pick the highest-res table available.
	sel, err := s.SelectOptimalTable(context.Background(), "m",
		time.Now().Add(-30*time.Minute), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableTypeRaw {
		t.Errorf("short range should use highest resolution, got %q", sel.TableType)
	}
}

func TestSelectOptimalTable_DayRange_Uses5Min(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	// 2-hour window -- timeRange > 1h triggers the 5min optimization branch.
	end := time.Now()
	start := end.Add(-2 * time.Hour)
	sel, err := s.SelectOptimalTable(context.Background(), "m", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableType5Min {
		t.Errorf("2h range should use 5min, got %q", sel.TableType)
	}
}

func TestSelectOptimalTable_WeekRange_UsesHourly(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	end := time.Now()
	start := end.Add(-10 * 24 * time.Hour) // 10d range
	sel, err := s.SelectOptimalTable(context.Background(), "m", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableTypeHourly {
		t.Errorf("weekly range should use hourly, got %q", sel.TableType)
	}
}

func TestSelectOptimalTable_MonthRange_UsesDaily(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	end := time.Now()
	start := end.Add(-45 * 24 * time.Hour) // 45d range
	sel, err := s.SelectOptimalTable(context.Background(), "m", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if sel.TableType != TableTypeDaily {
		t.Errorf("month+ range should use daily, got %q", sel.TableType)
	}
}

func TestSelectOptimalTable_UnavailableForwardedThrough(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	end := time.Now()
	start := end.Add(-2000 * 24 * time.Hour) // way past daily retention
	sel, err := s.SelectOptimalTable(context.Background(), "m", start, end)
	if err != nil {
		t.Fatal(err)
	}
	if sel.Available {
		t.Error("very old data should remain unavailable through SelectOptimalTable")
	}
}

// ===== GetTableAvailability =====

func TestGetTableAvailability_CleanupEnabled(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	av, err := s.GetTableAvailability(context.Background(), "m")
	if err != nil {
		t.Fatal(err)
	}
	if av[TableTypeRaw] != 48*time.Hour {
		t.Errorf("raw retention = %s, want 48h", av[TableTypeRaw])
	}
	if av[TableType1Min] != 7*24*time.Hour {
		t.Errorf("1min retention wrong: %s", av[TableType1Min])
	}
	if av[TableTypeDaily] != 730*24*time.Hour {
		t.Errorf("daily retention wrong: %s", av[TableTypeDaily])
	}
}

func TestGetTableAvailability_CleanupDisabled(t *testing.T) {
	t.Parallel()
	cfg := makeConfig()
	cfg.CleanupEnabled = false
	repo := &fakeRetentionConfigRepo{Config: cfg}
	s := NewMetricsTableSelector(repo)
	av, err := s.GetTableAvailability(context.Background(), "m")
	if err != nil {
		t.Fatal(err)
	}
	// With cleanup disabled every tier is set to 365d.
	want := 365 * 24 * time.Hour
	for _, tt := range []TableType{TableTypeRaw, TableType1Min, TableType5Min, TableTypeHourly, TableTypeDaily} {
		if av[tt] != want {
			t.Errorf("with cleanup disabled, %s should be %s, got %s", tt, want, av[tt])
		}
	}
}

func TestGetTableAvailability_RepoError(t *testing.T) {
	t.Parallel()
	repo := &fakeRetentionConfigRepo{Err: errors.New("nope")}
	s := NewMetricsTableSelector(repo)
	if _, err := s.GetTableAvailability(context.Background(), "m"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== formatDuration =====

func TestFormatDuration(t *testing.T) {
	t.Parallel()
	tests := []struct {
		d    time.Duration
		want string
	}{
		{30 * time.Second, "30s"},
		{90 * time.Second, "2m"}, // 90s = 1.5m, formatted as %.0f
		{5 * time.Hour, "5.0h"},
		{36 * time.Hour, "1.5d"},
		{72 * time.Hour, "3.0d"},
	}
	for _, tc := range tests {
		if got := formatDuration(tc.d); got != tc.want {
			t.Errorf("formatDuration(%s) = %q, want %q", tc.d, got, tc.want)
		}
	}
}
