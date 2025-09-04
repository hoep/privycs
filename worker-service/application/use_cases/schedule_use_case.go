package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/worker-service/domain/entities"
	"github.com/hoep/privycs/worker-service/domain/repositories"
)

// ScheduleUseCaseInterface defines the contract for schedule use cases
type ScheduleUseCaseInterface interface {
	// Schedule lifecycle operations
	CreateSchedule(ctx context.Context, req *CreateScheduleRequest) (*CreateScheduleResponse, error)
	GetSchedule(ctx context.Context, req *GetScheduleRequest) (*GetScheduleResponse, error)
	UpdateSchedule(ctx context.Context, req *UpdateScheduleRequest) (*UpdateScheduleResponse, error)
	DeleteSchedule(ctx context.Context, req *DeleteScheduleRequest) (*DeleteScheduleResponse, error)

	// Schedule activation and control
	ActivateSchedule(ctx context.Context, req *ActivateScheduleRequest) (*ActivateScheduleResponse, error)
	DeactivateSchedule(ctx context.Context, req *DeactivateScheduleRequest) (*DeactivateScheduleResponse, error)
	PauseSchedule(ctx context.Context, req *PauseScheduleRequest) (*PauseScheduleResponse, error)
	ResumeSchedule(ctx context.Context, req *ResumeScheduleRequest) (*ResumeScheduleResponse, error)

	// Schedule execution management
	GetRunnableSchedules(ctx context.Context, req *GetRunnableSchedulesRequest) (*GetRunnableSchedulesResponse, error)
	ExecuteSchedule(ctx context.Context, req *ExecuteScheduleRequest) (*ExecuteScheduleResponse, error)
	RecordScheduleExecution(ctx context.Context, req *RecordScheduleExecutionRequest) (*RecordScheduleExecutionResponse, error)

	// Schedule listing and search
	ListSchedules(ctx context.Context, req *ListSchedulesRequest) (*ListSchedulesResponse, error)
	SearchSchedules(ctx context.Context, req *SearchSchedulesRequest) (*SearchSchedulesResponse, error)
	GetSchedulesByType(ctx context.Context, req *GetSchedulesByTypeRequest) (*GetSchedulesByTypeResponse, error)
	GetSchedulesByJobType(ctx context.Context, req *GetSchedulesByJobTypeRequest) (*GetSchedulesByJobTypeResponse, error)

	// Schedule analytics and monitoring
	GetScheduleStats(ctx context.Context, req *GetScheduleStatsRequest) (*GetScheduleStatsResponse, error)
	GetScheduleHistory(ctx context.Context, req *GetScheduleHistoryRequest) (*GetScheduleHistoryResponse, error)
	GetSchedulePerformance(ctx context.Context, req *GetSchedulePerformanceRequest) (*GetSchedulePerformanceResponse, error)

	// Schedule maintenance operations
	CleanupExpiredSchedules(ctx context.Context, req *CleanupExpiredSchedulesRequest) (*CleanupExpiredSchedulesResponse, error)
	UpdateStaleSchedules(ctx context.Context, req *UpdateStaleSchedulesRequest) (*UpdateStaleSchedulesResponse, error)

	// Schedule validation and testing
	ValidateSchedule(ctx context.Context, req *ValidateScheduleRequest) (*ValidateScheduleResponse, error)
	TestScheduleExecution(ctx context.Context, req *TestScheduleExecutionRequest) (*TestScheduleExecutionResponse, error)
}

// ScheduleUseCase implements the schedule use case interface
type ScheduleUseCase struct {
	scheduleRepo   repositories.ScheduleRepository
	jobRepo        repositories.JobRepository
	queueRepo      repositories.QueueRepository
	eventPublisher EventPublisher
	validator      Validator
	logger         Logger
	timeProvider   TimeProvider
	cronValidator  CronValidator
}

// NewScheduleUseCase creates a new schedule use case
func NewScheduleUseCase(
	scheduleRepo repositories.ScheduleRepository,
	jobRepo repositories.JobRepository,
	queueRepo repositories.QueueRepository,
	eventPublisher EventPublisher,
	validator Validator,
	logger Logger,
	timeProvider TimeProvider,
	cronValidator CronValidator,
) *ScheduleUseCase {
	return &ScheduleUseCase{
		scheduleRepo:   scheduleRepo,
		jobRepo:        jobRepo,
		queueRepo:      queueRepo,
		eventPublisher: eventPublisher,
		validator:      validator,
		logger:         logger,
		timeProvider:   timeProvider,
		cronValidator:  cronValidator,
	}
}

// CreateSchedule creates a new schedule
func (uc *ScheduleUseCase) CreateSchedule(ctx context.Context, req *CreateScheduleRequest) (*CreateScheduleResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Validate cron expression if provided
	if req.Type == entities.ScheduleTypeCron && req.CronExpression != "" {
		if err := uc.cronValidator.Validate(req.CronExpression); err != nil {
			return nil, fmt.Errorf("invalid cron expression: %w", err)
		}
	}

	// Create job template
	jobTemplate := &entities.JobCreation{
		Type:        req.JobType,
		Name:        req.JobTemplate.Name,
		Description: req.JobTemplate.Description,
		Payload:     req.JobTemplate.Payload,
		Priority:    req.JobTemplate.Priority,
		MaxRetries:  req.JobTemplate.MaxRetries,
		RetryDelay:  req.JobTemplate.RetryDelay,
		Timeout:     req.JobTemplate.Timeout,
		QueueName:   req.JobTemplate.QueueName,
		CreatedBy:   req.CreatedBy,
		Tags:        req.JobTemplate.Tags,
		Context:     req.JobTemplate.Context,
	}

	// Create schedule entity
	scheduleCreation := entities.ScheduleCreation{
		Name:           req.Name,
		Description:    req.Description,
		Type:           req.Type,
		JobType:        req.JobType,
		CronExpression: req.CronExpression,
		Interval:       req.Interval,
		StartTime:      req.StartTime,
		EndTime:        req.EndTime,
		MaxRuns:        req.MaxRuns,
		JobTemplate:    jobTemplate,
		MaxFailures:    req.MaxFailures,
		CreatedBy:      req.CreatedBy,
	}

	schedule, err := entities.NewSchedule(scheduleCreation)
	if err != nil {
		return nil, fmt.Errorf("failed to create schedule entity: %w", err)
	}

	// Validate schedule against business rules
	if err := uc.validateScheduleBusinessRules(ctx, schedule); err != nil {
		return nil, fmt.Errorf("business rule validation failed: %w", err)
	}

	// Save schedule to repository
	if err := uc.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to save schedule: %w", err)
	}

	// Publish schedule created event
	event := &ScheduleCreatedEvent{
		ScheduleID: schedule.ID,
		Name:       schedule.Name,
		Type:       schedule.Type,
		JobType:    schedule.JobType,
		CreatedBy:  schedule.CreatedBy,
		CreatedAt:  schedule.CreatedAt,
		NextRun:    schedule.NextRun,
	}

	if err := uc.eventPublisher.Publish(ctx, "schedule.created", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish schedule created event", map[string]interface{}{
			"schedule_id": schedule.ID,
			"error":       err.Error(),
		})
	}

	uc.logger.Info(ctx, "Schedule created successfully", map[string]interface{}{
		"schedule_id": schedule.ID,
		"name":        schedule.Name,
		"type":        schedule.Type,
		"job_type":    schedule.JobType,
		"created_by":  schedule.CreatedBy,
		"next_run":    schedule.NextRun,
	})

	return &CreateScheduleResponse{
		Schedule: schedule,
	}, nil
}

// GetSchedule retrieves a schedule by ID
func (uc *ScheduleUseCase) GetSchedule(ctx context.Context, req *GetScheduleRequest) (*GetScheduleResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	schedule, err := uc.scheduleRepo.GetByID(ctx, req.ScheduleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	return &GetScheduleResponse{
		Schedule: schedule,
	}, nil
}

// ActivateSchedule activates a schedule
func (uc *ScheduleUseCase) ActivateSchedule(ctx context.Context, req *ActivateScheduleRequest) (*ActivateScheduleResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get schedule
	schedule, err := uc.scheduleRepo.GetByID(ctx, req.ScheduleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	// Activate schedule
	if err := schedule.Activate(); err != nil {
		return nil, fmt.Errorf("failed to activate schedule: %w", err)
	}

	// Save schedule
	if err := uc.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to update schedule: %w", err)
	}

	// Publish schedule activated event
	event := &ScheduleActivatedEvent{
		ScheduleID:  schedule.ID,
		ActivatedBy: req.ActivatedBy,
		ActivatedAt: uc.timeProvider.Now(),
		NextRun:     schedule.NextRun,
	}

	if err := uc.eventPublisher.Publish(ctx, "schedule.activated", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish schedule activated event", map[string]interface{}{
			"schedule_id": schedule.ID,
			"error":       err.Error(),
		})
	}

	uc.logger.Info(ctx, "Schedule activated successfully", map[string]interface{}{
		"schedule_id":  schedule.ID,
		"activated_by": req.ActivatedBy,
		"next_run":     schedule.NextRun,
	})

	return &ActivateScheduleResponse{
		Schedule: schedule,
		Success:  true,
		Message:  "Schedule activated successfully",
	}, nil
}

// GetRunnableSchedules retrieves schedules that are ready to be executed
func (uc *ScheduleUseCase) GetRunnableSchedules(ctx context.Context, req *GetRunnableSchedulesRequest) (*GetRunnableSchedulesResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	schedules, err := uc.scheduleRepo.GetRunnableSchedules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get runnable schedules: %w", err)
	}

	// Filter schedules that are actually runnable based on current time
	now := uc.timeProvider.Now()
	runnableSchedules := make([]*entities.Schedule, 0)

	for _, schedule := range schedules {
		if schedule.IsRunnable() && !schedule.IsInMaintenanceWindow() {
			// Additional business logic checks
			if uc.canExecuteSchedule(ctx, schedule, now) {
				runnableSchedules = append(runnableSchedules, schedule)
			}
		}
	}

	// Apply limit if specified
	if req.Limit > 0 && len(runnableSchedules) > req.Limit {
		runnableSchedules = runnableSchedules[:req.Limit]
	}

	return &GetRunnableSchedulesResponse{
		Schedules: runnableSchedules,
		Count:     len(runnableSchedules),
		Timestamp: now,
	}, nil
}

// ExecuteSchedule executes a schedule by creating and enqueuing a job
func (uc *ScheduleUseCase) ExecuteSchedule(ctx context.Context, req *ExecuteScheduleRequest) (*ExecuteScheduleResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get schedule
	schedule, err := uc.scheduleRepo.GetByID(ctx, req.ScheduleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	// Check if schedule can be executed
	if !schedule.IsRunnable() {
		return nil, fmt.Errorf("schedule is not runnable (status: %s)", schedule.Status)
	}

	// Create job from schedule template
	jobCreation := *schedule.JobTemplate
	jobCreation.Name = fmt.Sprintf("%s-%s", schedule.Name, uc.timeProvider.Now().Format("20060102150405"))

	// Apply timeout override if set
	if schedule.TimeoutOverride != nil {
		jobCreation.Timeout = *schedule.TimeoutOverride
	}

	job, err := entities.NewJob(jobCreation)
	if err != nil {
		return nil, fmt.Errorf("failed to create job from schedule: %w", err)
	}

	// Save job
	if err := uc.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	// Enqueue job
	if err := uc.jobRepo.Enqueue(ctx, job.QueueName, job); err != nil {
		return nil, fmt.Errorf("failed to enqueue job: %w", err)
	}

	// Record schedule execution
	success := true
	if err := uc.scheduleRepo.RecordExecution(ctx, schedule.ID, success, job.ID); err != nil {
		uc.logger.Error(ctx, "Failed to record schedule execution", map[string]interface{}{
			"schedule_id": schedule.ID,
			"job_id":      job.ID,
			"error":       err.Error(),
		})
	}

	// Publish schedule executed event
	event := &ScheduleExecutedEvent{
		ScheduleID: schedule.ID,
		JobID:      job.ID,
		ExecutedAt: uc.timeProvider.Now(),
		ExecutedBy: req.ExecutedBy,
		Success:    success,
		NextRun:    schedule.NextRun,
	}

	if err := uc.eventPublisher.Publish(ctx, "schedule.executed", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish schedule executed event", map[string]interface{}{
			"schedule_id": schedule.ID,
			"job_id":      job.ID,
			"error":       err.Error(),
		})
	}

	uc.logger.Info(ctx, "Schedule executed successfully", map[string]interface{}{
		"schedule_id": schedule.ID,
		"job_id":      job.ID,
		"executed_by": req.ExecutedBy,
	})

	return &ExecuteScheduleResponse{
		Schedule: schedule,
		Job:      job,
		Success:  true,
		Message:  "Schedule executed successfully",
	}, nil
}

// GetScheduleStats retrieves schedule statistics
func (uc *ScheduleUseCase) GetScheduleStats(ctx context.Context, req *GetScheduleStatsRequest) (*GetScheduleStatsResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	stats, err := uc.scheduleRepo.GetScheduleStats(ctx, req.From, req.To)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule stats: %w", err)
	}

	return &GetScheduleStatsResponse{
		TimeRange:            TimeRange{From: req.From, To: req.To},
		TotalSchedules:       stats.TotalSchedules,
		SchedulesByStatus:    stats.SchedulesByStatus,
		SchedulesByType:      stats.SchedulesByType,
		SchedulesByJobType:   stats.SchedulesByJobType,
		ActiveSchedules:      stats.ActiveSchedules,
		InactiveSchedules:    stats.InactiveSchedules,
		PausedSchedules:      stats.PausedSchedules,
		ErrorSchedules:       stats.ErrorSchedules,
		CompletedSchedules:   stats.CompletedSchedules,
		ExpiredSchedules:     stats.ExpiredSchedules,
		TotalExecutions:      stats.TotalExecutions,
		SuccessfulExecutions: stats.SuccessfulExecutions,
		FailedExecutions:     stats.FailedExecutions,
		AverageSuccessRate:   stats.AverageSuccessRate,
		AverageExecutionTime: stats.AverageExecutionTime,
		CreatedToday:         stats.CreatedToday,
		ExecutedToday:        stats.ExecutedToday,
		NextHourExecutions:   stats.NextHourExecutions,
	}, nil
}

// ValidateSchedule validates a schedule configuration
func (uc *ScheduleUseCase) ValidateSchedule(ctx context.Context, req *ValidateScheduleRequest) (*ValidateScheduleResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	var validationErrors []ValidationError
	var warnings []ValidationWarning

	// Validate cron expression
	if req.Type == entities.ScheduleTypeCron {
		if req.CronExpression == "" {
			validationErrors = append(validationErrors, ValidationError{
				Field:   "cron_expression",
				Message: "Cron expression is required for cron schedule",
			})
		} else {
			if err := uc.cronValidator.Validate(req.CronExpression); err != nil {
				validationErrors = append(validationErrors, ValidationError{
					Field:   "cron_expression",
					Message: fmt.Sprintf("Invalid cron expression: %v", err),
				})
			}

			// Check for too frequent execution
			if uc.cronValidator.IsTooFrequent(req.CronExpression, time.Minute) {
				warnings = append(warnings, ValidationWarning{
					Field:   "cron_expression",
					Message: "Schedule will execute very frequently (less than 1 minute intervals)",
				})
			}
		}
	}

	// Validate interval
	if req.Type == entities.ScheduleTypeInterval {
		if req.Interval <= 0 {
			validationErrors = append(validationErrors, ValidationError{
				Field:   "interval",
				Message: "Interval must be positive for interval schedule",
			})
		} else if req.Interval < time.Minute {
			warnings = append(warnings, ValidationWarning{
				Field:   "interval",
				Message: "Very short interval may cause high system load",
			})
		}
	}

	// Validate time constraints
	if req.StartTime != nil && req.EndTime != nil {
		if req.EndTime.Before(*req.StartTime) {
			validationErrors = append(validationErrors, ValidationError{
				Field:   "end_time",
				Message: "End time cannot be before start time",
			})
		}

		if req.StartTime.Before(uc.timeProvider.Now()) {
			warnings = append(warnings, ValidationWarning{
				Field:   "start_time",
				Message: "Start time is in the past",
			})
		}
	}

	// Validate job template
	if req.JobTemplate == nil {
		validationErrors = append(validationErrors, ValidationError{
			Field:   "job_template",
			Message: "Job template is required",
		})
	} else {
		// Validate queue exists
		if req.JobTemplate.QueueName != "" {
			_, err := uc.queueRepo.GetByName(ctx, req.JobTemplate.QueueName)
			if err != nil {
				validationErrors = append(validationErrors, ValidationError{
					Field:   "job_template.queue_name",
					Message: fmt.Sprintf("Queue does not exist: %s", req.JobTemplate.QueueName),
				})
			}
		}
	}

	isValid := len(validationErrors) == 0

	return &ValidateScheduleResponse{
		Valid:    isValid,
		Errors:   validationErrors,
		Warnings: warnings,
		Message:  uc.getValidationMessage(isValid, len(validationErrors), len(warnings)),
	}, nil
}

// Helper methods
func (uc *ScheduleUseCase) validateScheduleBusinessRules(ctx context.Context, schedule *entities.Schedule) error {
	// Validate queue exists and is active
	if schedule.JobTemplate != nil && schedule.JobTemplate.QueueName != "" {
		queue, err := uc.queueRepo.GetByName(ctx, schedule.JobTemplate.QueueName)
		if err != nil {
			return fmt.Errorf("queue not found: %s", schedule.JobTemplate.QueueName)
		}

		if queue.Status != entities.QueueStatusActive {
			return fmt.Errorf("queue is not active: %s (status: %s)", schedule.JobTemplate.QueueName, queue.Status)
		}
	}

	// Check for conflicting schedules (same name, different config)
	existing, err := uc.scheduleRepo.GetByName(ctx, schedule.Name)
	if err == nil && existing.ID != schedule.ID {
		return fmt.Errorf("schedule with name already exists: %s", schedule.Name)
	}

	return nil
}

func (uc *ScheduleUseCase) canExecuteSchedule(ctx context.Context, schedule *entities.Schedule, now time.Time) bool {
	// Check if queue is available and has capacity
	if schedule.JobTemplate != nil && schedule.JobTemplate.QueueName != "" {
		queue, err := uc.queueRepo.GetByName(ctx, schedule.JobTemplate.QueueName)
		if err != nil {
			uc.logger.Error(ctx, "Failed to get queue for schedule execution", map[string]interface{}{
				"schedule_id": schedule.ID,
				"queue_name":  schedule.JobTemplate.QueueName,
				"error":       err.Error(),
			})
			return false
		}

		// Check if queue is active and has capacity
		if queue.Status != entities.QueueStatusActive {
			return false
		}

		if queue.PendingJobs >= int64(queue.MaxSize) {
			return false
		}
	}

	return true
}

func (uc *ScheduleUseCase) getValidationMessage(isValid bool, errorCount, warningCount int) string {
	if isValid {
		if warningCount > 0 {
			return fmt.Sprintf("Validation passed with %d warning(s)", warningCount)
		}
		return "Validation passed"
	}

	message := fmt.Sprintf("Validation failed with %d error(s)", errorCount)
	if warningCount > 0 {
		message += fmt.Sprintf(" and %d warning(s)", warningCount)
	}

	return message
}
