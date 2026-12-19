package http

// Tests for the use-case dispatch paths of the retention HTTP handlers.
//
// handlers_test.go covers the OPTIONS/method-gate/bad-JSON short-circuits that
// return BEFORE touching a use case. This file goes one layer deeper: it builds
// real use cases backed by in-memory fake repositories, injects them into a
// RetentionHandler, and drives the handlers through httptest so the
// happy-path and use-case-error branches execute.
//
// No DB, no network -- the fakes implement the repository interfaces and return
// canned values/errors.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/application/usecases"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// mockDB returns a sqlmock-backed *sql.DB whose any Exec succeeds. The DB never
// opens a real connection. Callers use it for use cases that call
// GetDB().ExecContext directly (which would panic on a nil *sql.DB).
func mockDB(t *testing.T) *sql.DB {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectExec(".*").WillReturnResult(sqlmock.NewResult(0, 0))
	return db
}

// ===== Fake RetentionConfigRepository =====

type fakeRetentionConfigRepo struct {
	getActive func(ctx context.Context) (*entities.RetentionConfig, error)
	create    func(ctx context.Context, config *entities.RetentionConfig) error
	update    func(ctx context.Context, config *entities.RetentionConfig) error
	db        *sql.DB
}

func (f *fakeRetentionConfigRepo) Create(ctx context.Context, config *entities.RetentionConfig) error {
	if f.create != nil {
		return f.create(ctx, config)
	}
	return nil
}

func (f *fakeRetentionConfigRepo) GetActive(ctx context.Context) (*entities.RetentionConfig, error) {
	if f.getActive != nil {
		return f.getActive(ctx)
	}
	return nil, errors.New("no active config")
}

func (f *fakeRetentionConfigRepo) GetByID(ctx context.Context, id int64) (*entities.RetentionConfig, error) {
	return nil, nil
}

func (f *fakeRetentionConfigRepo) GetByPreset(ctx context.Context, preset entities.Preset) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

func (f *fakeRetentionConfigRepo) Update(ctx context.Context, config *entities.RetentionConfig) error {
	if f.update != nil {
		return f.update(ctx, config)
	}
	return nil
}

func (f *fakeRetentionConfigRepo) Delete(ctx context.Context, id int64) error { return nil }

func (f *fakeRetentionConfigRepo) GetHistory(ctx context.Context, limit int) ([]*entities.RetentionConfig, error) {
	return nil, nil
}

// GetDB returns the configured DB. Use cases that touch the DB directly
// (ApplyPreset auto-enable aggregation, UpdateConfig table-config sync) call
// db.ExecContext on this value -- a nil *sql.DB would panic, so happy-path
// tests supply a sqlmock-backed *sql.DB instead.
func (f *fakeRetentionConfigRepo) GetDB() *sql.DB { return f.db }

// ===== Fake TableConfigRepository =====

type fakeTableConfigRepo struct {
	getAll func(ctx context.Context) ([]*entities.TableConfig, error)
}

func (f *fakeTableConfigRepo) Create(ctx context.Context, config *entities.TableConfig) error {
	return nil
}

func (f *fakeTableConfigRepo) GetByTableName(ctx context.Context, tableName entities.TableName) (*entities.TableConfig, error) {
	return nil, nil
}

func (f *fakeTableConfigRepo) GetAll(ctx context.Context) ([]*entities.TableConfig, error) {
	if f.getAll != nil {
		return f.getAll(ctx)
	}
	return nil, nil
}

func (f *fakeTableConfigRepo) GetEnabled(ctx context.Context) ([]*entities.TableConfig, error) {
	return nil, nil
}

func (f *fakeTableConfigRepo) Update(ctx context.Context, config *entities.TableConfig) error {
	return nil
}

func (f *fakeTableConfigRepo) UpdateSize(ctx context.Context, tableName entities.TableName, currentMB, estimatedMB int) error {
	return nil
}

func (f *fakeTableConfigRepo) Delete(ctx context.Context, tableName entities.TableName) error {
	return nil
}

// ===== Fake StorageHistoryRepository =====

type fakeStorageHistoryRepo struct {
	getLatest func(ctx context.Context) (*repositories.StorageSnapshot, error)
}

func (f *fakeStorageHistoryRepo) Create(ctx context.Context, snapshot *repositories.StorageSnapshot) error {
	return nil
}

func (f *fakeStorageHistoryRepo) GetByDate(ctx context.Context, date time.Time) (*repositories.StorageSnapshot, error) {
	return nil, nil
}

func (f *fakeStorageHistoryRepo) GetLatest(ctx context.Context) (*repositories.StorageSnapshot, error) {
	if f.getLatest != nil {
		return f.getLatest(ctx)
	}
	return nil, errors.New("no snapshot")
}

func (f *fakeStorageHistoryRepo) GetTrend(ctx context.Context, startDate, endDate time.Time) ([]*repositories.StorageSnapshot, error) {
	return nil, nil
}

func (f *fakeStorageHistoryRepo) GetLast30Days(ctx context.Context) ([]*repositories.StorageSnapshot, error) {
	return nil, nil
}

// ===== Fake JobLogRepository =====

type fakeJobLogRepo struct {
	getRunning func(ctx context.Context) ([]*entities.JobLog, error)
	create     func(ctx context.Context, log *entities.JobLog) error
	update     func(ctx context.Context, log *entities.JobLog) error
}

func (f *fakeJobLogRepo) Create(ctx context.Context, log *entities.JobLog) error {
	if f.create != nil {
		return f.create(ctx, log)
	}
	log.ID = 1
	return nil
}

func (f *fakeJobLogRepo) GetByID(ctx context.Context, id int64) (*entities.JobLog, error) {
	return nil, nil
}

func (f *fakeJobLogRepo) GetRecent(ctx context.Context, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (f *fakeJobLogRepo) GetByType(ctx context.Context, jobType entities.JobType, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (f *fakeJobLogRepo) GetByStatus(ctx context.Context, status entities.JobStatus, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (f *fakeJobLogRepo) GetByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entities.JobLog, error) {
	return nil, nil
}

func (f *fakeJobLogRepo) GetFailedJobs(ctx context.Context, since time.Time, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (f *fakeJobLogRepo) GetRunningJobs(ctx context.Context) ([]*entities.JobLog, error) {
	if f.getRunning != nil {
		return f.getRunning(ctx)
	}
	return []*entities.JobLog{}, nil
}

func (f *fakeJobLogRepo) Update(ctx context.Context, log *entities.JobLog) error {
	if f.update != nil {
		return f.update(ctx, log)
	}
	return nil
}

func (f *fakeJobLogRepo) GetSuccessRate(ctx context.Context, jobType entities.JobType, since time.Time) (float64, error) {
	return 100.0, nil
}

// ===== Helpers =====

// handlerWith wires a RetentionHandler with real use cases backed by the given
// fake repos. Any of the fakes may be nil-configured for unused paths.
func handlerWith(configRepo *fakeRetentionConfigRepo, tableRepo *fakeTableConfigRepo, histRepo *fakeStorageHistoryRepo, jobRepo *fakeJobLogRepo) *RetentionHandler {
	if configRepo == nil {
		configRepo = &fakeRetentionConfigRepo{}
	}
	if tableRepo == nil {
		tableRepo = &fakeTableConfigRepo{}
	}
	if histRepo == nil {
		histRepo = &fakeStorageHistoryRepo{}
	}
	if jobRepo == nil {
		jobRepo = &fakeJobLogRepo{}
	}
	return NewRetentionHandler(
		usecases.NewGetActiveConfigUseCase(configRepo),
		usecases.NewApplyPresetUseCase(configRepo),
		usecases.NewUpdateRetentionConfigUseCase(configRepo),
		usecases.NewGetStorageStatusUseCase(configRepo, tableRepo, histRepo),
		usecases.NewTriggerAggregationUseCase(jobRepo, nil),
	)
}

func doRequest(t *testing.T, fn http.HandlerFunc, method, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/x", nil)
	} else {
		r = httptest.NewRequest(method, "/x", bytes.NewBufferString(body))
	}
	w := httptest.NewRecorder()
	fn(w, r)
	return w
}

// ===== GetActiveConfig dispatch =====

func TestGetActiveConfig_Happy(t *testing.T) {
	t.Parallel()
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	mock.ExpectQuery(`FROM data_retention_policies`).WithArgs("agent_logs").
		WillReturnRows(sqlmock.NewRows([]string{"retention_days"}).AddRow(14))
	h := handlerWith(&fakeRetentionConfigRepo{
		getActive: func(ctx context.Context) (*entities.RetentionConfig, error) { return cfg, nil },
		db:        db,
	}, nil, nil, nil)

	w := doRequest(t, h.GetActiveConfig, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GetActiveConfig -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got entities.RetentionConfig
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("body not valid config JSON: %v (%q)", err, w.Body.String())
	}
	if got.Preset != entities.PresetBalanced {
		t.Errorf("preset = %q, want %q", got.Preset, entities.PresetBalanced)
	}
	if got.DailyRetentionDays != 730 {
		t.Errorf("daily_retention_days = %d, want 730", got.DailyRetentionDays)
	}
	var extra struct {
		AgentLogsRetentionDays int `json:"agent_logs_retention_days"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &extra); err != nil {
		t.Fatalf("decode agent_logs_retention_days: %v", err)
	}
	if extra.AgentLogsRetentionDays != 14 {
		t.Errorf("agent_logs_retention_days = %d, want the policy value 14", extra.AgentLogsRetentionDays)
	}
}

// TestGetActiveConfig_AgentLogsReadError: a failed policy read must fail the
// request instead of reporting a period that may not be in force.
func TestGetActiveConfig_AgentLogsReadError(t *testing.T) {
	t.Parallel()
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")
	h := handlerWith(&fakeRetentionConfigRepo{
		getActive: func(ctx context.Context) (*entities.RetentionConfig, error) { return cfg, nil },
	}, nil, nil, nil)
	if w := doRequest(t, h.GetActiveConfig, http.MethodGet, ""); w.Code != http.StatusInternalServerError {
		t.Fatalf("GetActiveConfig without DB -> %d, want 500", w.Code)
	}
}

// TestUpdateConfig_ActorOverridesBody: the logged-in user set by the gateway
// is recorded as updated_by, not the name the request body claims.
func TestUpdateConfig_ActorOverridesBody(t *testing.T) {
	t.Parallel()
	var created *entities.RetentionConfig
	h := handlerWith(&fakeRetentionConfigRepo{
		getActive: func(ctx context.Context) (*entities.RetentionConfig, error) { return nil, errors.New("none") },
		create: func(ctx context.Context, c *entities.RetentionConfig) error {
			created = c
			return nil
		},
		db: mockDB(t),
	}, &fakeTableConfigRepo{}, nil, nil)
	body := `{"raw_retention_hours":6,"one_min_retention_days":7,"five_min_retention_days":30,` +
		`"hourly_retention_days":90,"daily_retention_days":730,"non_aggregated_retention_days":90,` +
		`"cleanup_enabled":true,"cleanup_interval_hours":12,"updated_by":"admin","change_reason":"t"}`
	r := WithActor(httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body)), "ops@example.test")
	w := httptest.NewRecorder()
	h.UpdateConfig(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateConfig -> %d; body=%q", w.Code, w.Body.String())
	}
	if created == nil || created.UpdatedBy != "ops@example.test" {
		t.Fatalf("updated_by = %+v, want the actor", created)
	}
	if created.DailyRetentionDays != 730 {
		t.Errorf("daily_retention_days = %d, want 730", created.DailyRetentionDays)
	}
}

func TestGetActiveConfig_UseCaseError(t *testing.T) {
	t.Parallel()
	h := handlerWith(&fakeRetentionConfigRepo{
		getActive: func(ctx context.Context) (*entities.RetentionConfig, error) {
			return nil, errors.New("db down")
		},
	}, nil, nil, nil)

	w := doRequest(t, h.GetActiveConfig, http.MethodGet, "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("GetActiveConfig error -> %d, want 500", w.Code)
	}
	if !strings.Contains(w.Body.String(), "failed to get active config") {
		t.Errorf("body should surface use-case error: %q", w.Body.String())
	}
}

// ===== ApplyPreset dispatch =====

func TestApplyPreset_Happy(t *testing.T) {
	t.Parallel()
	// GetActive returns an error so disableCurrentConfig takes the "no previous
	// config" branch; Create succeeds via default fake; GetDB() returns a
	// sqlmock DB so enableAggregation's ExecContext succeeds.
	h := handlerWith(&fakeRetentionConfigRepo{db: mockDB(t)}, nil, nil, nil)

	body := `{"preset":"balanced","updated_by":"tester","change_reason":"unit test"}`
	w := doRequest(t, h.ApplyPreset, http.MethodPost, body)
	if w.Code != http.StatusOK {
		t.Fatalf("ApplyPreset -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	var out usecases.ApplyPresetOutput
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("body not valid output JSON: %v (%q)", err, w.Body.String())
	}
	if out.Config == nil || out.Config.Preset != entities.PresetBalanced {
		t.Errorf("output config preset wrong: %+v", out.Config)
	}
}

func TestApplyPreset_ValidationError(t *testing.T) {
	t.Parallel()
	h := handlerWith(&fakeRetentionConfigRepo{}, nil, nil, nil)

	// Valid JSON but missing required updated_by -> use case returns error -> 400.
	body := `{"preset":"balanced","change_reason":"x"}`
	w := doRequest(t, h.ApplyPreset, http.MethodPost, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("ApplyPreset missing field -> %d, want 400; body=%q", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid input") {
		t.Errorf("body should surface validation error: %q", w.Body.String())
	}
}

func TestApplyPreset_InvalidPreset(t *testing.T) {
	t.Parallel()
	h := handlerWith(&fakeRetentionConfigRepo{}, nil, nil, nil)

	body := `{"preset":"bogus","updated_by":"tester","change_reason":"x"}`
	w := doRequest(t, h.ApplyPreset, http.MethodPost, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("ApplyPreset invalid preset -> %d, want 400", w.Code)
	}
}

func TestApplyPreset_CreateError(t *testing.T) {
	t.Parallel()
	h := handlerWith(&fakeRetentionConfigRepo{
		create: func(ctx context.Context, config *entities.RetentionConfig) error {
			return errors.New("insert failed")
		},
	}, nil, nil, nil)

	body := `{"preset":"balanced","updated_by":"tester","change_reason":"x"}`
	w := doRequest(t, h.ApplyPreset, http.MethodPost, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("ApplyPreset create error -> %d, want 400", w.Code)
	}
}

// ===== UpdateConfig dispatch =====

func TestUpdateConfig_Happy(t *testing.T) {
	t.Parallel()
	// GetDB() returns a sqlmock DB so synchronizeTableConfigs' ExecContext
	// succeeds instead of panicking on a nil *sql.DB.
	h := handlerWith(&fakeRetentionConfigRepo{db: mockDB(t)}, nil, nil, nil)

	body := `{
		"raw_retention_hours": 6,
		"one_min_retention_days": 7,
		"five_min_retention_days": 30,
		"hourly_retention_days": 0,
		"non_aggregated_retention_days": 90,
		"updated_by": "tester",
		"change_reason": "unit test"
	}`
	w := doRequest(t, h.UpdateConfig, http.MethodPut, body)
	if w.Code != http.StatusOK {
		t.Fatalf("UpdateConfig -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	var out usecases.UpdateRetentionConfigOutput
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("body not valid output JSON: %v (%q)", err, w.Body.String())
	}
	if out.Config == nil {
		t.Fatal("expected non-nil config in output")
	}
}

func TestUpdateConfig_ValidationError(t *testing.T) {
	t.Parallel()
	h := handlerWith(&fakeRetentionConfigRepo{}, nil, nil, nil)

	// raw_retention_hours out of allowed range (6-48) -> use case error -> 400.
	body := `{
		"raw_retention_hours": 999,
		"one_min_retention_days": 7,
		"five_min_retention_days": 30,
		"hourly_retention_days": 0,
		"non_aggregated_retention_days": 90,
		"updated_by": "tester",
		"change_reason": "unit test"
	}`
	w := doRequest(t, h.UpdateConfig, http.MethodPut, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateConfig out-of-range -> %d, want 400; body=%q", w.Code, w.Body.String())
	}
}

func TestUpdateConfig_MissingUser(t *testing.T) {
	t.Parallel()
	h := handlerWith(&fakeRetentionConfigRepo{}, nil, nil, nil)

	body := `{
		"raw_retention_hours": 6,
		"one_min_retention_days": 7,
		"five_min_retention_days": 30,
		"hourly_retention_days": 0,
		"non_aggregated_retention_days": 90,
		"change_reason": "unit test"
	}`
	w := doRequest(t, h.UpdateConfig, http.MethodPut, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("UpdateConfig missing updated_by -> %d, want 400", w.Code)
	}
}

// ===== TriggerAggregation dispatch =====

func TestTriggerAggregation_HappyDryRun(t *testing.T) {
	t.Parallel()
	h := handlerWith(nil, nil, nil, &fakeJobLogRepo{})

	body := `{"tier":"1min","triggered_by_user":"tester","dry_run":true}`
	w := doRequest(t, h.TriggerAggregation, http.MethodPost, body)
	if w.Code != http.StatusOK {
		t.Fatalf("TriggerAggregation -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	var out usecases.TriggerAggregationOutput
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("body not valid output JSON: %v (%q)", err, w.Body.String())
	}
	if len(out.TablesProcessed) == 0 {
		t.Error("dry-run should report tables processed")
	}
}

func TestTriggerAggregation_InvalidTier_400(t *testing.T) {
	t.Parallel()
	h := handlerWith(nil, nil, nil, &fakeJobLogRepo{})

	// Valid JSON, but tier is invalid -> use case "invalid input" -> handler
	// maps the "invalid" substring to 400.
	body := `{"tier":"nope","triggered_by_user":"tester"}`
	w := doRequest(t, h.TriggerAggregation, http.MethodPost, body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("TriggerAggregation invalid tier -> %d, want 400; body=%q", w.Code, w.Body.String())
	}
}

func TestTriggerAggregation_AlreadyRunning_409(t *testing.T) {
	t.Parallel()
	tier := entities.JobTier1Min
	running, _ := entities.NewJobLog(entities.JobLogConfig{
		JobName:         "agg",
		JobType:         entities.JobTypeAggregation,
		Tier:            &tier,
		TriggeredBy:     entities.TriggerSourceCron,
		TriggeredByUser: "system",
	})
	running.Status = entities.JobStatusRunning

	h := handlerWith(nil, nil, nil, &fakeJobLogRepo{
		getRunning: func(ctx context.Context) ([]*entities.JobLog, error) {
			return []*entities.JobLog{running}, nil
		},
	})

	body := `{"tier":"1min","triggered_by_user":"tester"}`
	w := doRequest(t, h.TriggerAggregation, http.MethodPost, body)
	if w.Code != http.StatusConflict {
		t.Fatalf("TriggerAggregation already-running -> %d, want 409; body=%q", w.Code, w.Body.String())
	}
}

func TestTriggerAggregation_RepoError_500(t *testing.T) {
	t.Parallel()
	h := handlerWith(nil, nil, nil, &fakeJobLogRepo{
		getRunning: func(ctx context.Context) ([]*entities.JobLog, error) {
			return nil, errors.New("db error")
		},
	})

	body := `{"tier":"1min","triggered_by_user":"tester"}`
	w := doRequest(t, h.TriggerAggregation, http.MethodPost, body)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("TriggerAggregation repo error -> %d, want 500; body=%q", w.Code, w.Body.String())
	}
}

// ===== GetStorageStatus dispatch =====

func TestGetStorageStatus_Happy(t *testing.T) {
	t.Parallel()
	cfg, _ := entities.NewRetentionConfig(entities.PresetBalanced, "tester")
	h := handlerWith(
		&fakeRetentionConfigRepo{
			getActive: func(ctx context.Context) (*entities.RetentionConfig, error) { return cfg, nil },
		},
		&fakeTableConfigRepo{
			getAll: func(ctx context.Context) ([]*entities.TableConfig, error) { return nil, nil },
		},
		&fakeStorageHistoryRepo{
			getLatest: func(ctx context.Context) (*repositories.StorageSnapshot, error) {
				return &repositories.StorageSnapshot{
					ID:             7,
					TotalSizeBytes: 1024 * 1024 * 100,
					TotalSizeMB:    100,
					PerTableSizes: map[string]interface{}{
						"peer_traffic_metrics":      map[string]interface{}{"size_mb": 80.0},
						"peer_traffic_metrics_1min": map[string]interface{}{"size_mb": 20.0},
					},
				}, nil
			},
		},
		nil,
	)

	w := doRequest(t, h.GetStorageStatus, http.MethodGet, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GetStorageStatus -> %d, want 200; body=%q", w.Code, w.Body.String())
	}
	var out usecases.StorageStatusOutput
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("body not valid output JSON: %v (%q)", err, w.Body.String())
	}
	if out.ActivePreset != entities.PresetBalanced {
		t.Errorf("active_preset = %q, want %q", out.ActivePreset, entities.PresetBalanced)
	}
}

func TestGetStorageStatus_UseCaseError(t *testing.T) {
	t.Parallel()
	h := handlerWith(
		&fakeRetentionConfigRepo{
			getActive: func(ctx context.Context) (*entities.RetentionConfig, error) {
				return nil, errors.New("config repo down")
			},
		},
		nil, nil, nil,
	)

	w := doRequest(t, h.GetStorageStatus, http.MethodGet, "")
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("GetStorageStatus error -> %d, want 500; body=%q", w.Code, w.Body.String())
	}
}
