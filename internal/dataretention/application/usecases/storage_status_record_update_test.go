package usecases

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// errDR is a generic database error used to drive error branches.
var errDR = errors.New("db boom")

// --- shared fakes ---------------------------------------------------------

// fakeRetentionRepo is a hand-written stub of RetentionConfigRepository whose
// methods can be individually overridden via func fields.
type fakeRetentionRepo struct {
	getActiveFunc func(ctx context.Context) (*entities.RetentionConfig, error)
	createFunc    func(ctx context.Context, c *entities.RetentionConfig) error
	updateFunc    func(ctx context.Context, c *entities.RetentionConfig) error
	db            *sql.DB
}

func (f *fakeRetentionRepo) Create(ctx context.Context, c *entities.RetentionConfig) error {
	if f.createFunc != nil {
		return f.createFunc(ctx, c)
	}
	return nil
}

func (f *fakeRetentionRepo) GetActive(ctx context.Context) (*entities.RetentionConfig, error) {
	if f.getActiveFunc != nil {
		return f.getActiveFunc(ctx)
	}
	return nil, nil
}

func (f *fakeRetentionRepo) GetByID(ctx context.Context, id int64) (*entities.RetentionConfig, error) {
	return nil, nil
}

func (f *fakeRetentionRepo) GetByPreset(ctx context.Context, p entities.Preset) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (f *fakeRetentionRepo) Update(ctx context.Context, c *entities.RetentionConfig) error {
	if f.updateFunc != nil {
		return f.updateFunc(ctx, c)
	}
	return nil
}

func (f *fakeRetentionRepo) Delete(ctx context.Context, id int64) error { return nil }

func (f *fakeRetentionRepo) GetHistory(ctx context.Context, limit int) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (f *fakeRetentionRepo) GetDB() *sql.DB { return f.db }

// fakeTableConfigRepo is a hand-written stub of TableConfigRepository.
type fakeTableConfigRepo struct {
	getAllFunc func(ctx context.Context) ([]*entities.TableConfig, error)
}

func (f *fakeTableConfigRepo) Create(ctx context.Context, c *entities.TableConfig) error { return nil }

func (f *fakeTableConfigRepo) GetByTableName(ctx context.Context, t entities.TableName) (*entities.TableConfig, error) {
	return nil, nil
}

func (f *fakeTableConfigRepo) GetAll(ctx context.Context) ([]*entities.TableConfig, error) {
	if f.getAllFunc != nil {
		return f.getAllFunc(ctx)
	}
	return nil, nil
}

func (f *fakeTableConfigRepo) GetEnabled(ctx context.Context) ([]*entities.TableConfig, error) {
	return nil, nil
}

func (f *fakeTableConfigRepo) Update(ctx context.Context, c *entities.TableConfig) error { return nil }

func (f *fakeTableConfigRepo) UpdateSize(ctx context.Context, t entities.TableName, cur, est int) error {
	return nil
}

func (f *fakeTableConfigRepo) Delete(ctx context.Context, t entities.TableName) error { return nil }

// fakeStorageHistoryRepo is a hand-written stub of StorageHistoryRepository.
type fakeStorageHistoryRepo struct {
	getLatestFunc func(ctx context.Context) (*repositories.StorageSnapshot, error)
	createFunc    func(ctx context.Context, s *repositories.StorageSnapshot) error
}

func (f *fakeStorageHistoryRepo) Create(ctx context.Context, s *repositories.StorageSnapshot) error {
	if f.createFunc != nil {
		return f.createFunc(ctx, s)
	}
	return nil
}

func (f *fakeStorageHistoryRepo) GetByDate(ctx context.Context, d time.Time) (*repositories.StorageSnapshot, error) {
	return nil, nil
}

func (f *fakeStorageHistoryRepo) GetLatest(ctx context.Context) (*repositories.StorageSnapshot, error) {
	if f.getLatestFunc != nil {
		return f.getLatestFunc(ctx)
	}
	return nil, nil
}

func (f *fakeStorageHistoryRepo) GetTrend(ctx context.Context, s, e time.Time) ([]*repositories.StorageSnapshot, error) {
	return nil, nil
}

func (f *fakeStorageHistoryRepo) GetLast30Days(ctx context.Context) ([]*repositories.StorageSnapshot, error) {
	return nil, nil
}

// tableEntry builds a per-table snapshot entry as produced by the snapshot repo.
func tableEntry(sizeMB float64) map[string]interface{} {
	return map[string]interface{}{
		"size_bytes": int64(sizeMB * 1048576),
		"size_mb":    sizeMB,
	}
}

// =========================================================================
// GetStorageStatusUseCase
// =========================================================================

func TestGetStorageStatus_Success(t *testing.T) {
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")

	snap := &repositories.StorageSnapshot{
		ID:             7,
		TotalSizeMB:    123,
		TotalSizeBytes: 123 * 1048576,
		PerTableSizes: map[string]interface{}{
			// base "wireguard_metrics": raw 100 MB + hourly 5 MB => target 5, saved 100
			"wireguard_metrics_timeseries": tableEntry(100.0),
			"wireguard_metrics_hourly":     tableEntry(5.0),
			// negligible table should be skipped (< 0.01 MB)
			"orphan_metrics_daily": tableEntry(0.001),
		},
	}

	uc := NewGetStorageStatusUseCase(
		&fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return cfg, nil
		}},
		&fakeTableConfigRepo{getAllFunc: func(ctx context.Context) ([]*entities.TableConfig, error) {
			return nil, nil
		}},
		&fakeStorageHistoryRepo{getLatestFunc: func(ctx context.Context) (*repositories.StorageSnapshot, error) {
			return snap, nil
		}},
	)

	out, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if out.ActivePreset != entities.PresetBalanced {
		t.Errorf("ActivePreset = %s, want %s", out.ActivePreset, entities.PresetBalanced)
	}
	if out.ActiveConfig != cfg {
		t.Error("ActiveConfig not propagated")
	}
	// Only the wireguard_metrics group survives (orphan is negligible).
	if len(out.PerTableBreakdown) != 1 {
		t.Fatalf("PerTableBreakdown len = %d, want 1", len(out.PerTableBreakdown))
	}
	tbl := out.PerTableBreakdown[0]
	if tbl.TableName != entities.TableName("wireguard_metrics") {
		t.Errorf("TableName = %s, want wireguard_metrics", tbl.TableName)
	}
	if tbl.CurrentSizeMB != 105.0 {
		t.Errorf("CurrentSizeMB = %v, want 105", tbl.CurrentSizeMB)
	}
	if tbl.EstimatedSizeMB != 5.0 {
		t.Errorf("EstimatedSizeMB = %v, want 5", tbl.EstimatedSizeMB)
	}
	if tbl.SavedMB != 100.0 {
		t.Errorf("SavedMB = %v, want 100", tbl.SavedMB)
	}
	if out.CurrentSizeMB != 105.0 {
		t.Errorf("aggregate CurrentSizeMB = %v, want 105", out.CurrentSizeMB)
	}
	if out.SavedMB != 100.0 {
		t.Errorf("aggregate SavedMB = %v, want 100", out.SavedMB)
	}
	// SavingsPercent = saved/current*100 = 100/105*100 (~95.238)
	if diff := out.SavingsPercent - (100.0 / 105.0 * 100); diff > 1e-9 || diff < -1e-9 {
		t.Errorf("SavingsPercent = %v, want ~95.238", out.SavingsPercent)
	}
	// Tables alias mirrors PerTableBreakdown.
	if len(out.Tables) != len(out.PerTableBreakdown) {
		t.Error("Tables alias not populated")
	}
}

func TestGetStorageStatus_NilPerTableSizes(t *testing.T) {
	cfg, _ := entities.NewRetentionConfig(entities.PresetMinimalStorage, "tester")
	snap := &repositories.StorageSnapshot{ID: 1, PerTableSizes: nil}

	uc := NewGetStorageStatusUseCase(
		&fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return cfg, nil
		}},
		&fakeTableConfigRepo{},
		&fakeStorageHistoryRepo{getLatestFunc: func(ctx context.Context) (*repositories.StorageSnapshot, error) {
			return snap, nil
		}},
	)

	out, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out.PerTableBreakdown) != 0 {
		t.Errorf("expected empty breakdown, got %d", len(out.PerTableBreakdown))
	}
	if out.CurrentSizeMB != 0 || out.SavedMB != 0 || out.SavingsPercent != 0 {
		t.Error("expected zero aggregates when no tables")
	}
	// CurrentSizeBytes still comes from the snapshot total.
	if out.CurrentSizeBytes != snap.TotalSizeBytes {
		t.Errorf("CurrentSizeBytes = %d, want %d", out.CurrentSizeBytes, snap.TotalSizeBytes)
	}
}

func TestGetStorageStatus_ConfigError(t *testing.T) {
	uc := NewGetStorageStatusUseCase(
		&fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, errDR
		}},
		&fakeTableConfigRepo{},
		&fakeStorageHistoryRepo{},
	)

	out, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if out != nil {
		t.Error("expected nil output on error")
	}
	if !contains(err.Error(), "failed to get active config") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetStorageStatus_SnapshotError(t *testing.T) {
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")
	uc := NewGetStorageStatusUseCase(
		&fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return cfg, nil
		}},
		&fakeTableConfigRepo{},
		&fakeStorageHistoryRepo{getLatestFunc: func(ctx context.Context) (*repositories.StorageSnapshot, error) {
			return nil, errDR
		}},
	)

	_, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !contains(err.Error(), "failed to get storage snapshot") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetStorageStatus_TableConfigError(t *testing.T) {
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")
	snap := &repositories.StorageSnapshot{ID: 1, PerTableSizes: map[string]interface{}{}}
	uc := NewGetStorageStatusUseCase(
		&fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return cfg, nil
		}},
		&fakeTableConfigRepo{getAllFunc: func(ctx context.Context) ([]*entities.TableConfig, error) {
			return nil, errDR
		}},
		&fakeStorageHistoryRepo{getLatestFunc: func(ctx context.Context) (*repositories.StorageSnapshot, error) {
			return snap, nil
		}},
	)

	_, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !contains(err.Error(), "failed to get table configs") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGroupTablesByBaseName_Suffixes(t *testing.T) {
	in := map[string]interface{}{
		"foo_metrics_timeseries": tableEntry(1),
		"foo_metrics_1min":       tableEntry(1),
		"foo_metrics_5min":       tableEntry(1),
		"foo_metrics_hourly":     tableEntry(1),
		"foo_metrics_daily":      tableEntry(1),
		"crowdsec_metrics":       tableEntry(1), // no suffix -> raw, own group
	}

	groups := groupTablesByBaseName(in)

	foo, ok := groups["foo_metrics"]
	if !ok {
		t.Fatal("expected foo_metrics group")
	}
	for _, typ := range []string{"raw", "1min", "5min", "hourly", "daily"} {
		if _, ok := foo[typ]; !ok {
			t.Errorf("missing table type %q in foo_metrics group", typ)
		}
	}
	cs, ok := groups["crowdsec_metrics"]
	if !ok {
		t.Fatal("expected crowdsec_metrics group")
	}
	if _, ok := cs["raw"]; !ok {
		t.Error("crowdsec_metrics should be classified as raw")
	}
}

// =========================================================================
// RecordStorageSnapshotUseCase
// =========================================================================

// newRecordUC wires the use case to a go-sqlmock DB.
func newRecordUC(t *testing.T, hist *fakeStorageHistoryRepo, ret *fakeRetentionRepo) (*RecordStorageSnapshotUseCase, sqlmock.Sqlmock, *sql.DB) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewRecordStorageSnapshotUseCase(hist, ret, db), mock, db
}

func TestRecordStorageSnapshot_Success(t *testing.T) {
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")
	var created *repositories.StorageSnapshot
	hist := &fakeStorageHistoryRepo{
		createFunc: func(ctx context.Context, s *repositories.StorageSnapshot) error {
			s.ID = 99
			created = s
			return nil
		},
	}
	ret := &fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
		return cfg, nil
	}}

	uc, mock, db := newRecordUC(t, hist, ret)
	if uc.GetDB() != db {
		t.Error("GetDB should return the injected db")
	}

	rows := sqlmock.NewRows([]string{"table_name", "size_bytes"}).
		AddRow("wireguard_metrics_timeseries", int64(2*1048576)). // raw
		AddRow("wireguard_metrics_1min", int64(1*1048576)).       // 1min
		AddRow("wireguard_metrics_5min", int64(3*1048576)).       // 5min
		AddRow("wireguard_metrics_hourly", int64(4*1048576)).     // hourly
		AddRow("wireguard_metrics_daily", int64(5*1048576))       // daily
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	out, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}

	if out.SnapshotID != 99 {
		t.Errorf("SnapshotID = %d, want 99", out.SnapshotID)
	}
	if out.RawSizeMB != 2 {
		t.Errorf("RawSizeMB = %v, want 2", out.RawSizeMB)
	}
	if out.OneMinSizeMB != 1 {
		t.Errorf("OneMinSizeMB = %v, want 1", out.OneMinSizeMB)
	}
	if out.FiveMinSizeMB != 3 {
		t.Errorf("FiveMinSizeMB = %v, want 3", out.FiveMinSizeMB)
	}
	if out.HourlySizeMB != 4 {
		t.Errorf("HourlySizeMB = %v, want 4", out.HourlySizeMB)
	}
	if out.DailySizeMB != 5 {
		t.Errorf("DailySizeMB = %v, want 5", out.DailySizeMB)
	}
	if out.TotalSizeMB != 15 {
		t.Errorf("TotalSizeMB = %v, want 15", out.TotalSizeMB)
	}
	if len(out.TablesQueried) != 5 {
		t.Errorf("TablesQueried len = %d, want 5", len(out.TablesQueried))
	}
	if out.ActivePreset != "" {
		t.Errorf("ActivePreset = %q, want empty (getActivePreset always returns \"\")", out.ActivePreset)
	}
	if created == nil || len(created.PerTableSizes) != 5 {
		t.Error("snapshot PerTableSizes not populated correctly")
	}
}

func TestRecordStorageSnapshot_NoActiveConfig(t *testing.T) {
	// getActive returns an error => activeConfig becomes nil, but Execute proceeds.
	hist := &fakeStorageHistoryRepo{
		createFunc: func(ctx context.Context, s *repositories.StorageSnapshot) error { return nil },
	}
	ret := &fakeRetentionRepo{getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) {
		return nil, errDR
	}}

	uc, mock, _ := newRecordUC(t, hist, ret)
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{"table_name", "size_bytes"}).AddRow("peer_traffic_metrics", int64(1048576)),
	)

	out, err := uc.Execute(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.ActivePreset != "" {
		t.Errorf("ActivePreset = %q, want empty", out.ActivePreset)
	}
	if out.RawSizeMB != 1 {
		t.Errorf("RawSizeMB = %v, want 1 (no-suffix table is raw)", out.RawSizeMB)
	}
}

func TestRecordStorageSnapshot_QueryError(t *testing.T) {
	uc, mock, _ := newRecordUC(t, &fakeStorageHistoryRepo{}, &fakeRetentionRepo{})
	mock.ExpectQuery("SELECT").WillReturnError(errDR)

	out, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected query error, got nil")
	}
	if out != nil {
		t.Error("expected nil output on query error")
	}
	if !contains(err.Error(), "failed to query table sizes") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRecordStorageSnapshot_ScanError(t *testing.T) {
	uc, mock, _ := newRecordUC(t, &fakeStorageHistoryRepo{}, &fakeRetentionRepo{})
	// size_bytes is non-numeric => Scan into int64 fails.
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{"table_name", "size_bytes"}).AddRow("t1", "not-a-number"),
	)

	_, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected scan error, got nil")
	}
	if !contains(err.Error(), "failed to query table sizes") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRecordStorageSnapshot_SaveError(t *testing.T) {
	hist := &fakeStorageHistoryRepo{
		createFunc: func(ctx context.Context, s *repositories.StorageSnapshot) error { return errDR },
	}
	uc, mock, _ := newRecordUC(t, hist, &fakeRetentionRepo{})
	mock.ExpectQuery("SELECT").WillReturnRows(
		sqlmock.NewRows([]string{"table_name", "size_bytes"}).AddRow("peer_traffic_metrics", int64(1048576)),
	)

	_, err := uc.Execute(context.Background())
	if err == nil {
		t.Fatal("expected save error, got nil")
	}
	if !contains(err.Error(), "failed to save snapshot") {
		t.Errorf("unexpected error: %v", err)
	}
}

// =========================================================================
// UpdateRetentionConfigUseCase
// =========================================================================

// validUpdateInput returns an input that passes validateInput / range checks.
func validUpdateInput() *UpdateRetentionConfigInput {
	return &UpdateRetentionConfigInput{
		RawRetentionHours:          24,
		OneMinRetentionDays:        7,
		FiveMinRetentionDays:       30,
		HourlyRetentionDays:        365,
		DailyRetentionDays:         0,
		NonAggregatedRetentionDays: 90,
		CleanupEnabled:             true,
		CleanupIntervalHours:       12,
		DryRun:                     false,
		UpdatedBy:                  "admin",
		ChangeReason:               "tuning",
	}
}

// newUpdateUC wires an UpdateRetentionConfigUseCase against a repo whose GetDB
// returns a go-sqlmock DB (for synchronizeTableConfigs).
func newUpdateUC(t *testing.T, repo *fakeRetentionRepo) (*UpdateRetentionConfigUseCase, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	repo.db = db
	return NewUpdateRetentionConfigUseCase(repo), mock
}

func TestUpdateRetentionConfig_Success(t *testing.T) {
	prev, _ := entities.NewRetentionConfig(entities.PresetBalanced, "admin")

	repo := &fakeRetentionRepo{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return prev, nil },
	}
	uc, mock := newUpdateUC(t, repo)
	mock.ExpectExec("UPDATE data_retention_table_config").
		WillReturnResult(sqlmock.NewResult(0, 3))

	out, err := uc.Execute(context.Background(), validUpdateInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
	if out.Config == nil {
		t.Fatal("expected new config")
	}
	// Retention periods changed vs balanced preset -> preset becomes custom.
	if out.Config.Preset != entities.PresetCustom {
		t.Errorf("Preset = %s, want custom", out.Config.Preset)
	}
	if !out.Config.Enabled {
		t.Error("new config should be enabled")
	}
	if out.PreviousConfig != prev {
		t.Error("PreviousConfig should be the disabled previous config")
	}
	if out.PreviousConfig.Enabled {
		t.Error("previous config should have been disabled")
	}
	if out.EstimatedSavingsPercent != 95.0 {
		t.Errorf("EstimatedSavingsPercent = %v, want 95", out.EstimatedSavingsPercent)
	}
	// estimateStorageSize: 24*15 + 7*2 + 30*1 + 365*1 = 360+14+30+365 = 769
	if out.EstimatedSizeMB != 769 {
		t.Errorf("EstimatedSizeMB = %d, want 769", out.EstimatedSizeMB)
	}
}

func TestUpdateRetentionConfig_NoPreviousConfig(t *testing.T) {
	// GetActive errors -> disableCurrentConfig returns (nil, nil); preset stays custom.
	repo := &fakeRetentionRepo{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return nil, errDR },
	}
	uc, mock := newUpdateUC(t, repo)
	mock.ExpectExec("UPDATE data_retention_table_config").
		WillReturnResult(sqlmock.NewResult(0, 0))

	out, err := uc.Execute(context.Background(), validUpdateInput())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.PreviousConfig != nil {
		t.Error("expected nil PreviousConfig")
	}
	if out.Config.Preset != entities.PresetCustom {
		t.Errorf("Preset = %s, want custom", out.Config.Preset)
	}
}

func TestUpdateRetentionConfig_PresetPreservedWhenOnlyExecutionChanged(t *testing.T) {
	// Previous config is a non-custom preset; input keeps the same retention
	// periods so only DryRun differs -> preset must be preserved.
	prev, _ := entities.NewRetentionConfig(entities.PresetCompliance365, "admin")

	in := &UpdateRetentionConfigInput{
		RawRetentionHours:          prev.RawRetentionHours,
		OneMinRetentionDays:        prev.OneMinRetentionDays,
		FiveMinRetentionDays:       prev.FiveMinRetentionDays,
		HourlyRetentionDays:        prev.HourlyRetentionDays,
		DailyRetentionDays:         prev.DailyRetentionDays,
		NonAggregatedRetentionDays: prev.NonAggregatedRetentionDays,
		CleanupEnabled:             true,
		CleanupIntervalHours:       24,
		DryRun:                     true, // only execution setting changed
		UpdatedBy:                  "admin",
		ChangeReason:               "toggle dry run",
	}

	repo := &fakeRetentionRepo{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return prev, nil },
	}
	uc, mock := newUpdateUC(t, repo)
	mock.ExpectExec("UPDATE data_retention_table_config").
		WillReturnResult(sqlmock.NewResult(0, 1))

	out, err := uc.Execute(context.Background(), in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Config.Preset != entities.PresetCompliance365 {
		t.Errorf("Preset = %s, want compliance_365 (preserved)", out.Config.Preset)
	}
}

func TestUpdateRetentionConfig_ValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*UpdateRetentionConfigInput)
		wantSub string
	}{
		{"nil updated_by", func(i *UpdateRetentionConfigInput) { i.UpdatedBy = "" }, "updated_by is required"},
		{"empty reason", func(i *UpdateRetentionConfigInput) { i.ChangeReason = "" }, "change_reason is required"},
		{"raw too low", func(i *UpdateRetentionConfigInput) { i.RawRetentionHours = 1 }, "raw_retention_hours must be between 6 and 48"},
		{"one_min too high", func(i *UpdateRetentionConfigInput) { i.OneMinRetentionDays = 99 }, "one_min_retention_days must be between 3 and 14"},
		{"five_min out of range", func(i *UpdateRetentionConfigInput) { i.FiveMinRetentionDays = 1 }, "five_min_retention_days must be between 7 and 90"},
		{"hourly too high", func(i *UpdateRetentionConfigInput) { i.HourlyRetentionDays = 9999 }, "hourly_retention_days must be between 0 and 730"},
		{"non_agg too low", func(i *UpdateRetentionConfigInput) { i.NonAggregatedRetentionDays = 1 }, "non_aggregated_retention_days must be between 30 and 2555"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRetentionRepo{}
			uc, _ := newUpdateUC(t, repo)
			in := validUpdateInput()
			tc.mutate(in)

			out, err := uc.Execute(context.Background(), in)
			if err == nil {
				t.Fatal("expected validation error, got nil")
			}
			if out != nil {
				t.Error("expected nil output on validation error")
			}
			if !contains(err.Error(), tc.wantSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestUpdateRetentionConfig_NilInput(t *testing.T) {
	repo := &fakeRetentionRepo{}
	uc, _ := newUpdateUC(t, repo)

	out, err := uc.Execute(context.Background(), nil)
	if err == nil {
		t.Fatal("expected error for nil input")
	}
	if out != nil {
		t.Error("expected nil output")
	}
	if !contains(err.Error(), "input is required") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUpdateRetentionConfig_DisableUpdateError(t *testing.T) {
	prev, _ := entities.NewRetentionConfig(entities.PresetBalanced, "admin")
	repo := &fakeRetentionRepo{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return prev, nil },
		updateFunc:    func(ctx context.Context, c *entities.RetentionConfig) error { return errDR },
	}
	uc, _ := newUpdateUC(t, repo)

	out, err := uc.Execute(context.Background(), validUpdateInput())
	if err == nil {
		t.Fatal("expected error from disabling current config")
	}
	if out != nil {
		t.Error("expected nil output")
	}
	if !contains(err.Error(), "failed to update current config") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUpdateRetentionConfig_CreateErrorTriggersRollback(t *testing.T) {
	prev, _ := entities.NewRetentionConfig(entities.PresetBalanced, "admin")
	var rolledBack bool
	repo := &fakeRetentionRepo{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return prev, nil },
		createFunc:    func(ctx context.Context, c *entities.RetentionConfig) error { return errDR },
		updateFunc: func(ctx context.Context, c *entities.RetentionConfig) error {
			// Second Update (during rollback) re-enables the previous config.
			if c == prev && c.Enabled {
				rolledBack = true
			}
			return nil
		},
	}
	uc, _ := newUpdateUC(t, repo)

	out, err := uc.Execute(context.Background(), validUpdateInput())
	if err == nil {
		t.Fatal("expected error from creating new config")
	}
	if out != nil {
		t.Error("expected nil output")
	}
	if !contains(err.Error(), "failed to save new config") {
		t.Errorf("unexpected error: %v", err)
	}
	if !rolledBack {
		t.Error("expected rollback to re-enable previous config")
	}
}

func TestUpdateRetentionConfig_SyncFailureIsNonFatal(t *testing.T) {
	prev, _ := entities.NewRetentionConfig(entities.PresetBalanced, "admin")
	repo := &fakeRetentionRepo{
		getActiveFunc: func(ctx context.Context) (*entities.RetentionConfig, error) { return prev, nil },
	}
	uc, mock := newUpdateUC(t, repo)
	// synchronizeTableConfigs Exec fails, but Execute must still succeed.
	mock.ExpectExec("UPDATE data_retention_table_config").WillReturnError(errDR)

	out, err := uc.Execute(context.Background(), validUpdateInput())
	if err != nil {
		t.Fatalf("sync failure must be non-fatal, got error: %v", err)
	}
	if out.Config == nil {
		t.Error("expected config despite sync failure")
	}
}
