package usecases

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
)

// Mock Repository for TriggerAggregationUseCase
type mockJobLogRepoForTriggerAggregation struct {
	createFunc               func(ctx context.Context, log *entities.JobLog) error
	updateFunc               func(ctx context.Context, log *entities.JobLog) error
	getRunningJobsByTierFunc func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error)
}

func (m *mockJobLogRepoForTriggerAggregation) Create(ctx context.Context, log *entities.JobLog) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, log)
	}
	log.ID = 1
	return nil
}

func (m *mockJobLogRepoForTriggerAggregation) Update(ctx context.Context, log *entities.JobLog) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, log)
	}
	return nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetByID(ctx context.Context, id int64) (*entities.JobLog, error) {
	return nil, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetRecent(ctx context.Context, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetByStatus(ctx context.Context, status entities.JobStatus, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetRunningJobs(ctx context.Context) ([]*entities.JobLog, error) {
	if m.getRunningJobsByTierFunc != nil {
		return m.getRunningJobsByTierFunc(ctx, entities.JobTier1Min)
	}
	return []*entities.JobLog{}, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetSuccessRate(ctx context.Context, jobType entities.JobType, since time.Time) (float64, error) {
	return 100.0, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetByType(ctx context.Context, jobType entities.JobType, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetByTimeRange(ctx context.Context, startTime, endTime time.Time) ([]*entities.JobLog, error) {
	return nil, nil
}

func (m *mockJobLogRepoForTriggerAggregation) GetFailedJobs(ctx context.Context, since time.Time, limit int) ([]*entities.JobLog, error) {
	return nil, nil
}

// Mock DB for TriggerAggregationUseCase
type mockDBForTriggerAggregation struct {
	queryRowFunc func(query string, args ...interface{}) *sql.Row
	execFunc     func(query string, args ...interface{}) (sql.Result, error)
}

func (m *mockDBForTriggerAggregation) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	if m.queryRowFunc != nil {
		return m.queryRowFunc(query, args...)
	}
	return nil
}

func (m *mockDBForTriggerAggregation) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if m.execFunc != nil {
		return m.execFunc(query, args...)
	}
	return nil, nil
}

func TestTriggerAggregationUseCase_Execute_Success_1Min(t *testing.T) {
	jobLogRepo := &mockJobLogRepoForTriggerAggregation{
		getRunningJobsByTierFunc: func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error) {
			return []*entities.JobLog{}, nil
		},
		createFunc: func(ctx context.Context, log *entities.JobLog) error {
			log.ID = 1
			return nil
		},
		updateFunc: func(ctx context.Context, log *entities.JobLog) error {
			if log.Status != entities.JobStatusSucceeded {
				t.Errorf("Expected job status succeeded, got %s", log.Status)
			}
			return nil
		},
	}

	input := &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "test-user",
	}

	uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if output.JobLog.JobType != entities.JobTypeAggregation {
		t.Errorf("Expected job type aggregation, got %s", output.JobLog.JobType)
	}

	tier := entities.JobTier1Min
	if output.JobLog.Tier == nil || *output.JobLog.Tier != tier {
		t.Errorf("Expected tier 1min, got %v", output.JobLog.Tier)
	}
}

func TestTriggerAggregationUseCase_Execute_InvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input *TriggerAggregationInput
	}{
		{
			name: "Empty Tier",
			input: &TriggerAggregationInput{
				Tier:            "",
				TriggeredByUser: "user",
			},
		},
		{
			name: "Empty TriggeredByUser",
			input: &TriggerAggregationInput{
				Tier:            entities.JobTier1Min,
				TriggeredByUser: "",
			},
		},
		{
			name: "Invalid Tier",
			input: &TriggerAggregationInput{
				Tier:            entities.JobTier("invalid"),
				TriggeredByUser: "user",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobLogRepo := &mockJobLogRepoForTriggerAggregation{}
			uc := NewTriggerAggregationUseCase(jobLogRepo, nil)

			output, err := uc.Execute(context.Background(), tt.input)

			if err == nil {
				t.Fatal("Expected validation error, got nil")
			}

			if output != nil {
				t.Error("Expected nil output on validation error")
			}
		})
	}
}

func TestTriggerAggregationUseCase_Execute_RunningJobExists(t *testing.T) {
	tier := entities.JobTier1Min
	runningJob, _ := entities.NewJobLog(entities.JobLogConfig{
		JobName:         "peer_traffic_1min_agg",
		JobType:         entities.JobTypeAggregation,
		Tier:            &tier,
		TriggeredBy:     entities.TriggerSourceCron,
		TriggeredByUser: "system",
	})
	runningJob.Status = entities.JobStatusRunning

	jobLogRepo := &mockJobLogRepoForTriggerAggregation{
		getRunningJobsByTierFunc: func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error) {
			return []*entities.JobLog{runningJob}, nil
		},
	}

	uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
	input := &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "test-user",
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Expected error for running job, got nil")
	}

	if output != nil {
		t.Error("Expected nil output when job is running")
	}

	expectedMsg := "aggregation job already running"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestTriggerAggregationUseCase_Execute_GetRunningJobsError(t *testing.T) {
	jobLogRepo := &mockJobLogRepoForTriggerAggregation{
		getRunningJobsByTierFunc: func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error) {
			return nil, errors.New("database error")
		},
	}

	uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
	input := &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "test-user",
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if output != nil {
		t.Error("Expected nil output on error")
	}

	expectedMsg := "failed to check running jobs"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestTriggerAggregationUseCase_Execute_CreateJobLogError(t *testing.T) {
	jobLogRepo := &mockJobLogRepoForTriggerAggregation{
		getRunningJobsByTierFunc: func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error) {
			return []*entities.JobLog{}, nil
		},
		createFunc: func(ctx context.Context, log *entities.JobLog) error {
			return errors.New("failed to create job log")
		},
	}

	uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
	input := &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "test-user",
	}

	output, err := uc.Execute(context.Background(), input)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if output != nil {
		t.Error("Expected nil output on error")
	}

	expectedMsg := "failed to create job log"
	if !contains(err.Error(), expectedMsg) {
		t.Errorf("Expected error message to contain '%s', got: %s", expectedMsg, err.Error())
	}
}

func TestTriggerAggregationUseCase_Execute_AllTiers(t *testing.T) {
	tiers := []entities.JobTier{
		entities.JobTier1Min,
		entities.JobTier5Min,
		entities.JobTierHourly,
	}

	for _, tier := range tiers {
		t.Run(string(tier), func(t *testing.T) {
			jobLogRepo := &mockJobLogRepoForTriggerAggregation{
				getRunningJobsByTierFunc: func(ctx context.Context, t entities.JobTier) ([]*entities.JobLog, error) {
					return []*entities.JobLog{}, nil
				},
				createFunc: func(ctx context.Context, log *entities.JobLog) error {
					log.ID = 1
					return nil
				},
				updateFunc: func(ctx context.Context, log *entities.JobLog) error {
					return nil
				},
			}

			uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
			input := &TriggerAggregationInput{
				Tier:            tier,
				TriggeredByUser: "test-user",
			}

			output, err := uc.Execute(context.Background(), input)

			if err != nil {
				t.Fatalf("Expected no error for tier %s, got: %v", tier, err)
			}

			if output.JobLog.Tier == nil || *output.JobLog.Tier != tier {
				t.Errorf("Expected tier %s, got %v", tier, output.JobLog.Tier)
			}
		})
	}
}

func TestTriggerAggregationUseCase_Execute_DryRun(t *testing.T) {
	jobLogRepo := &mockJobLogRepoForTriggerAggregation{
		getRunningJobsByTierFunc: func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error) {
			return []*entities.JobLog{}, nil
		},
		createFunc: func(ctx context.Context, log *entities.JobLog) error {
			log.ID = 1
			return nil
		},
		updateFunc: func(ctx context.Context, log *entities.JobLog) error {
			return nil
		},
	}

	uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
	input := &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "test-user",
		DryRun:          true,
	}

	output, err := uc.Execute(context.Background(), input)

	if err != nil {
		t.Fatalf("Expected no error for dry run, got: %v", err)
	}

	if output.RowsProcessed != 0 {
		t.Errorf("Expected 0 rows processed in dry run, got %d", output.RowsProcessed)
	}

	if len(output.TablesProcessed) == 0 {
		t.Error("Expected tables processed list in dry run")
	}
}

func TestTriggerAggregationUseCase_Execute_ContextCancellation(t *testing.T) {
	jobLogRepo := &mockJobLogRepoForTriggerAggregation{
		getRunningJobsByTierFunc: func(ctx context.Context, tier entities.JobTier) ([]*entities.JobLog, error) {
			return nil, context.Canceled
		},
	}

	uc := NewTriggerAggregationUseCase(jobLogRepo, nil)
	input := &TriggerAggregationInput{
		Tier:            entities.JobTier1Min,
		TriggeredByUser: "test-user",
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	output, err := uc.Execute(ctx, input)

	if err == nil {
		t.Fatal("Expected context cancellation error, got nil")
	}

	if output != nil {
		t.Error("Expected nil output on context cancellation")
	}
}
