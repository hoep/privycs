// Package usecases contains application business logic.
package usecases

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// TriggerAggregationUseCase manually triggers data aggregation.
//
// BUSINESS RULES:
// - User must be authenticated (triggeredByUser required)
// - Tier must be valid (raw, 1min, 5min, hourly, or all)
// - Job execution is logged for audit
// - Only one aggregation job per tier can run at a time
//
// WORKFLOW:
// 1. Validate input
// 2. Check no running job for same tier
// 3. Create job log entry
// 4. Execute aggregation function
// 5. Update job log with results
type TriggerAggregationUseCase struct {
	jobLogRepo repositories.JobLogRepository
	db         *sql.DB
}

// NewTriggerAggregationUseCase creates a new use case instance.
func NewTriggerAggregationUseCase(jobLogRepo repositories.JobLogRepository, db *sql.DB) *TriggerAggregationUseCase {
	return &TriggerAggregationUseCase{
		jobLogRepo: jobLogRepo,
		db:         db,
	}
}

// TriggerAggregationInput represents aggregation trigger input.
type TriggerAggregationInput struct {
	Tier            entities.JobTier `json:"tier"`
	TriggeredByUser string           `json:"triggered_by_user"`
	DryRun          bool             `json:"dry_run"`
}

// TriggerAggregationOutput represents aggregation results.
type TriggerAggregationOutput struct {
	JobLog          *entities.JobLog `json:"job_log"`
	RowsProcessed   int64            `json:"rows_processed"`
	DurationMS      int              `json:"duration_ms"`
	TablesProcessed []string         `json:"tables_processed"`
}

// Execute triggers manual data aggregation.
func (uc *TriggerAggregationUseCase) Execute(ctx context.Context, input *TriggerAggregationInput) (*TriggerAggregationOutput, error) {
	if err := uc.validateInput(input); err != nil {
		return nil, fmt.Errorf("invalid input: %w", err)
	}

	if err := uc.checkRunningJobs(ctx, input.Tier); err != nil {
		return nil, err
	}

	jobLog, err := uc.createJobLog(ctx, input)
	if err != nil {
		return nil, err
	}

	rowsProcessed, tablesProcessed, err := uc.performAggregation(ctx, input, jobLog)
	if err != nil {
		return nil, err
	}

	jobLog.Complete(rowsProcessed, 0, 0)
	if err := uc.jobLogRepo.Update(ctx, jobLog); err != nil {
		return nil, fmt.Errorf("failed to update job log: %w", err)
	}

	return &TriggerAggregationOutput{
		JobLog:          jobLog,
		RowsProcessed:   rowsProcessed,
		DurationMS:      *jobLog.Metrics.DurationMS,
		TablesProcessed: tablesProcessed,
	}, nil
}

// checkRunningJobs verifies no conflicting jobs are running.
func (uc *TriggerAggregationUseCase) checkRunningJobs(ctx context.Context, tier entities.JobTier) error {
	runningJobs, err := uc.jobLogRepo.GetRunningJobs(ctx)
	if err != nil {
		return fmt.Errorf("failed to check running jobs: %w", err)
	}

	for _, job := range runningJobs {
		if job.Tier != nil && *job.Tier == tier && job.JobType == entities.JobTypeAggregation {
			return fmt.Errorf("aggregation job already running for tier %s", tier)
		}
	}
	return nil
}

// createJobLog creates and saves initial job log entry.
func (uc *TriggerAggregationUseCase) createJobLog(ctx context.Context, input *TriggerAggregationInput) (*entities.JobLog, error) {
	jobLog, err := entities.NewJobLog(entities.JobLogConfig{
		JobName:         fmt.Sprintf("manual-aggregation-%s", input.Tier),
		JobType:         entities.JobTypeAggregation,
		Tier:            &input.Tier,
		TriggeredBy:     entities.TriggerSourceManual,
		TriggeredByUser: input.TriggeredByUser,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create job log: %w", err)
	}

	if createErr := uc.jobLogRepo.Create(ctx, jobLog); createErr != nil {
		return nil, fmt.Errorf("failed to save job log: %w", createErr)
	}

	return jobLog, nil
}

// performAggregation executes aggregation or dry-run.
func (uc *TriggerAggregationUseCase) performAggregation(ctx context.Context, input *TriggerAggregationInput, jobLog *entities.JobLog) (int64, []string, error) {
	if input.DryRun {
		return 0, []string{"peer_traffic_metrics (dry-run)"}, nil
	}

	rowsProcessed, tablesProcessed, err := uc.executeAggregation(ctx, input.Tier)
	if err != nil {
		jobLog.Fail(err.Error(), "AGG_FAILED")
		_ = uc.jobLogRepo.Update(ctx, jobLog)
		return 0, nil, fmt.Errorf("aggregation failed: %w", err)
	}

	return rowsProcessed, tablesProcessed, nil
}

// validateInput validates trigger input.
func (uc *TriggerAggregationUseCase) validateInput(input *TriggerAggregationInput) error {
	if input == nil {
		return fmt.Errorf("input is required")
	}

	if input.TriggeredByUser == "" {
		return fmt.Errorf("triggered_by_user is required")
	}

	// Validate tier
	validTiers := []entities.JobTier{
		entities.JobTierRaw,
		entities.JobTier1Min,
		entities.JobTier5Min,
		entities.JobTierHourly,
		entities.JobTierAll,
	}

	isValid := false
	for _, tier := range validTiers {
		if input.Tier == tier {
			isValid = true
			break
		}
	}

	if !isValid {
		return fmt.Errorf("invalid tier: %s", input.Tier)
	}

	return nil
}

// executeAggregation executes the actual aggregation SQL functions.
func (uc *TriggerAggregationUseCase) executeAggregation(ctx context.Context, tier entities.JobTier) (int64, []string, error) {
	switch tier {
	case entities.JobTierRaw, entities.JobTier1Min:
		return uc.aggregate1Min(ctx)
	case entities.JobTier5Min:
		return uc.aggregate5Min(ctx)
	case entities.JobTierHourly:
		return uc.aggregateHourly(ctx)
	case entities.JobTierAll:
		return uc.aggregateAll(ctx)
	default:
		return 0, nil, fmt.Errorf("unknown tier: %s", tier)
	}
}

// aggregate1Min executes 1-minute tier aggregation.
func (uc *TriggerAggregationUseCase) aggregate1Min(ctx context.Context) (int64, []string, error) {
	var rows int64
	err := uc.db.QueryRowContext(ctx, "SELECT rows_aggregated FROM aggregate_peer_traffic_to_1min()").Scan(&rows)
	if err != nil {
		return 0, nil, fmt.Errorf("1min aggregation failed: %w", err)
	}
	return rows, []string{"peer_traffic_metrics → 1min"}, nil
}

// aggregate5Min executes 5-minute tier aggregation.
func (uc *TriggerAggregationUseCase) aggregate5Min(ctx context.Context) (int64, []string, error) {
	var rows int64
	err := uc.db.QueryRowContext(ctx, "SELECT rows_aggregated FROM aggregate_peer_traffic_1min_to_5min()").Scan(&rows)
	if err != nil {
		return 0, nil, fmt.Errorf("5min aggregation failed: %w", err)
	}
	return rows, []string{"peer_traffic_1min → 5min"}, nil
}

// aggregateHourly executes hourly tier aggregation.
func (uc *TriggerAggregationUseCase) aggregateHourly(ctx context.Context) (int64, []string, error) {
	var rows int64
	err := uc.db.QueryRowContext(ctx, "SELECT rows_aggregated FROM aggregate_peer_traffic_5min_to_hourly()").Scan(&rows)
	if err != nil {
		return 0, nil, fmt.Errorf("hourly aggregation failed: %w", err)
	}
	return rows, []string{"peer_traffic_5min → hourly"}, nil
}

// aggregateAll executes all aggregation tiers in sequence.
func (uc *TriggerAggregationUseCase) aggregateAll(ctx context.Context) (int64, []string, error) {
	rows1, tables1, err := uc.aggregate1Min(ctx)
	if err != nil {
		return 0, nil, err
	}
	rows2, tables2, err := uc.aggregate5Min(ctx)
	if err != nil {
		return 0, nil, err
	}
	rows3, tables3, err := uc.aggregateHourly(ctx)
	if err != nil {
		return 0, nil, err
	}

	totalRows := rows1 + rows2 + rows3
	tables := append(tables1, tables2...)
	tables = append(tables, tables3...)
	return totalRows, tables, nil
}
