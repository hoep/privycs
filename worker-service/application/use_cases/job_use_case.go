package use_cases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/worker-service/domain/entities"
	"github.com/hoep/privycs/worker-service/domain/repositories"
)

// JobUseCaseInterface defines the contract for job use cases
type JobUseCaseInterface interface {
	// Job lifecycle operations
	CreateJob(ctx context.Context, req *CreateJobRequest) (*CreateJobResponse, error)
	GetJob(ctx context.Context, req *GetJobRequest) (*GetJobResponse, error)
	UpdateJob(ctx context.Context, req *UpdateJobRequest) (*UpdateJobResponse, error)
	DeleteJob(ctx context.Context, req *DeleteJobRequest) (*DeleteJobResponse, error)

	// Job execution operations
	StartJob(ctx context.Context, req *StartJobRequest) (*StartJobResponse, error)
	CompleteJob(ctx context.Context, req *CompleteJobRequest) (*CompleteJobResponse, error)
	FailJob(ctx context.Context, req *FailJobRequest) (*FailJobResponse, error)
	CancelJob(ctx context.Context, req *CancelJobRequest) (*CancelJobResponse, error)

	// Job progress and monitoring
	UpdateJobProgress(ctx context.Context, req *UpdateJobProgressRequest) (*UpdateJobProgressResponse, error)
	GetJobStatus(ctx context.Context, req *GetJobStatusRequest) (*GetJobStatusResponse, error)
	GetJobHistory(ctx context.Context, req *GetJobHistoryRequest) (*GetJobHistoryResponse, error)

	// Job retry operations
	RetryJob(ctx context.Context, req *RetryJobRequest) (*RetryJobResponse, error)
	ScheduleRetry(ctx context.Context, req *ScheduleRetryRequest) (*ScheduleRetryResponse, error)
	GetRetryableJobs(ctx context.Context, req *GetRetryableJobsRequest) (*GetRetryableJobsResponse, error)

	// Queue operations
	EnqueueJob(ctx context.Context, req *EnqueueJobRequest) (*EnqueueJobResponse, error)
	DequeueJob(ctx context.Context, req *DequeueJobRequest) (*DequeueJobResponse, error)
	RequeueJob(ctx context.Context, req *RequeueJobRequest) (*RequeueJobResponse, error)

	// Batch operations
	CreateJobBatch(ctx context.Context, req *CreateJobBatchRequest) (*CreateJobBatchResponse, error)
	ProcessJobBatch(ctx context.Context, req *ProcessJobBatchRequest) (*ProcessJobBatchResponse, error)

	// Job search and listing
	ListJobs(ctx context.Context, req *ListJobsRequest) (*ListJobsResponse, error)
	SearchJobs(ctx context.Context, req *SearchJobsRequest) (*SearchJobsResponse, error)
	GetJobsByQueue(ctx context.Context, req *GetJobsByQueueRequest) (*GetJobsByQueueResponse, error)
	GetJobsByStatus(ctx context.Context, req *GetJobsByStatusRequest) (*GetJobsByStatusResponse, error)

	// Job analytics and metrics
	GetJobStats(ctx context.Context, req *GetJobStatsRequest) (*GetJobStatsResponse, error)
	GetJobMetrics(ctx context.Context, req *GetJobMetricsRequest) (*GetJobMetricsResponse, error)
	GetWorkerStats(ctx context.Context, req *GetWorkerStatsRequest) (*GetWorkerStatsResponse, error)

	// Job cleanup operations
	CleanupJobs(ctx context.Context, req *CleanupJobsRequest) (*CleanupJobsResponse, error)
	ArchiveJobs(ctx context.Context, req *ArchiveJobsRequest) (*ArchiveJobsResponse, error)
	PurgeJobs(ctx context.Context, req *PurgeJobsRequest) (*PurgeJobsResponse, error)
}

// JobUseCase implements the job use case interface
type JobUseCase struct {
	jobRepo        repositories.JobRepository
	queueRepo      repositories.QueueRepository
	scheduleRepo   repositories.ScheduleRepository
	resultRepo     repositories.JobResultRepository
	eventPublisher EventPublisher
	validator      Validator
	logger         Logger
	timeProvider   TimeProvider
}

// NewJobUseCase creates a new job use case
func NewJobUseCase(
	jobRepo repositories.JobRepository,
	queueRepo repositories.QueueRepository,
	scheduleRepo repositories.ScheduleRepository,
	resultRepo repositories.JobResultRepository,
	eventPublisher EventPublisher,
	validator Validator,
	logger Logger,
	timeProvider TimeProvider,
) *JobUseCase {
	return &JobUseCase{
		jobRepo:        jobRepo,
		queueRepo:      queueRepo,
		scheduleRepo:   scheduleRepo,
		resultRepo:     resultRepo,
		eventPublisher: eventPublisher,
		validator:      validator,
		logger:         logger,
		timeProvider:   timeProvider,
	}
}

// CreateJob creates a new job
func (uc *JobUseCase) CreateJob(ctx context.Context, req *CreateJobRequest) (*CreateJobResponse, error) {
	// ULTRATHINK: Input validation
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Create job entity
	jobCreation := entities.JobCreation{
		Type:        req.Type,
		Name:        req.Name,
		Description: req.Description,
		Payload:     req.Payload,
		Priority:    req.Priority,
		MaxRetries:  req.MaxRetries,
		RetryDelay:  req.RetryDelay,
		Timeout:     req.Timeout,
		ScheduledAt: req.ScheduledAt,
		QueueName:   req.QueueName,
		CreatedBy:   req.CreatedBy,
		Tags:        req.Tags,
		Context:     req.Context,
	}

	job, err := entities.NewJob(jobCreation)
	if err != nil {
		return nil, fmt.Errorf("failed to create job entity: %w", err)
	}

	// Validate job against business rules
	if err := uc.validateJobBusinessRules(ctx, job); err != nil {
		return nil, fmt.Errorf("business rule validation failed: %w", err)
	}

	// Save job to repository
	if err := uc.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save job: %w", err)
	}

	// Publish job created event
	event := &JobCreatedEvent{
		JobID:     job.ID,
		Type:      job.Type,
		QueueName: job.QueueName,
		Priority:  job.Priority,
		CreatedBy: job.CreatedBy,
		CreatedAt: job.CreatedAt,
	}

	if err := uc.eventPublisher.Publish(ctx, "job.created", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish job created event", map[string]interface{}{
			"job_id": job.ID,
			"error":  err.Error(),
		})
		// Don't fail the operation for event publishing errors
	}

	uc.logger.Info(ctx, "Job created successfully", map[string]interface{}{
		"job_id":     job.ID,
		"job_type":   job.Type,
		"queue_name": job.QueueName,
		"created_by": job.CreatedBy,
	})

	return &CreateJobResponse{
		Job: job,
	}, nil
}

// GetJob retrieves a job by ID
func (uc *JobUseCase) GetJob(ctx context.Context, req *GetJobRequest) (*GetJobResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	job, err := uc.jobRepo.GetByID(ctx, req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	return &GetJobResponse{
		Job: job,
	}, nil
}

// UpdateJob updates a job
func (uc *JobUseCase) UpdateJob(ctx context.Context, req *UpdateJobRequest) (*UpdateJobResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get existing job
	job, err := uc.jobRepo.GetByID(ctx, req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Check if job can be updated
	if !uc.canUpdateJob(job) {
		return nil, fmt.Errorf("job cannot be updated in current status: %s", job.Status)
	}

	// Update fields
	if req.Name != nil {
		job.Name = *req.Name
	}
	if req.Description != nil {
		job.Description = *req.Description
	}
	if req.Priority != nil {
		job.Priority = *req.Priority
	}
	if req.ScheduledAt != nil {
		job.ScheduledAt = req.ScheduledAt
	}
	if req.Tags != nil {
		job.Tags = req.Tags
	}
	if req.Context != nil {
		job.Context = req.Context
	}

	job.UpdatedAt = uc.timeProvider.Now()
	job.Version++

	// Save updated job
	if err := uc.jobRepo.Update(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	// Publish job updated event
	event := &JobUpdatedEvent{
		JobID:     job.ID,
		UpdatedBy: req.UpdatedBy,
		UpdatedAt: job.UpdatedAt,
		Changes:   req.getChanges(),
	}

	if err := uc.eventPublisher.Publish(ctx, "job.updated", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish job updated event", map[string]interface{}{
			"job_id": job.ID,
			"error":  err.Error(),
		})
	}

	return &UpdateJobResponse{
		Job: job,
	}, nil
}

// StartJob starts a job execution
func (uc *JobUseCase) StartJob(ctx context.Context, req *StartJobRequest) (*StartJobResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get job
	job, err := uc.jobRepo.GetByID(ctx, req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Start job execution
	if err := job.Start(req.WorkerID); err != nil {
		return nil, fmt.Errorf("failed to start job: %w", err)
	}

	// Save job
	if err := uc.jobRepo.Update(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	// Update queue metrics
	if err := uc.updateQueueForJobStart(ctx, job); err != nil {
		uc.logger.Error(ctx, "Failed to update queue metrics for job start", map[string]interface{}{
			"job_id":     job.ID,
			"queue_name": job.QueueName,
			"error":      err.Error(),
		})
	}

	// Publish job started event
	event := &JobStartedEvent{
		JobID:     job.ID,
		WorkerID:  job.WorkerID,
		StartedAt: *job.StartedAt,
		Attempt:   job.CurrentAttempt,
	}

	if err := uc.eventPublisher.Publish(ctx, "job.started", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish job started event", map[string]interface{}{
			"job_id": job.ID,
			"error":  err.Error(),
		})
	}

	uc.logger.Info(ctx, "Job started successfully", map[string]interface{}{
		"job_id":    job.ID,
		"worker_id": job.WorkerID,
		"attempt":   job.CurrentAttempt,
	})

	return &StartJobResponse{
		Job: job,
	}, nil
}

// CompleteJob marks a job as completed
func (uc *JobUseCase) CompleteJob(ctx context.Context, req *CompleteJobRequest) (*CompleteJobResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get job
	job, err := uc.jobRepo.GetByID(ctx, req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Complete job
	if err := job.Complete(req.Result); err != nil {
		return nil, fmt.Errorf("failed to complete job: %w", err)
	}

	// Save job
	if err := uc.jobRepo.Update(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	// Create job result if provided
	var jobResult *entities.JobResult
	if req.CreateResult {
		resultCreation := entities.JobResultCreation{
			JobID:         job.ID,
			WorkerID:      job.WorkerID,
			AttemptNumber: job.CurrentAttempt,
			Status:        entities.ExecutionStatusSuccess,
			StartedAt:     *job.StartedAt,
			CompletedAt:   *job.CompletedAt,
			ResultType:    req.ResultType,
			ResultData:    req.Result,
		}

		jobResult, err = entities.NewJobResult(resultCreation)
		if err != nil {
			uc.logger.Error(ctx, "Failed to create job result", map[string]interface{}{
				"job_id": job.ID,
				"error":  err.Error(),
			})
		} else {
			if err := uc.resultRepo.Create(ctx, jobResult); err != nil {
				uc.logger.Error(ctx, "Failed to save job result", map[string]interface{}{
					"job_id": job.ID,
					"error":  err.Error(),
				})
			}
		}
	}

	// Update queue metrics
	if err := uc.updateQueueForJobCompletion(ctx, job, true); err != nil {
		uc.logger.Error(ctx, "Failed to update queue metrics for job completion", map[string]interface{}{
			"job_id":     job.ID,
			"queue_name": job.QueueName,
			"error":      err.Error(),
		})
	}

	// Update schedule if this is a scheduled job
	if req.ScheduleID != nil {
		if err := uc.recordScheduleExecution(ctx, *req.ScheduleID, true, job.ID); err != nil {
			uc.logger.Error(ctx, "Failed to record schedule execution", map[string]interface{}{
				"job_id":      job.ID,
				"schedule_id": *req.ScheduleID,
				"error":       err.Error(),
			})
		}
	}

	// Publish job completed event
	event := &JobCompletedEvent{
		JobID:       job.ID,
		WorkerID:    job.WorkerID,
		CompletedAt: *job.CompletedAt,
		Duration:    job.GetExecutionDuration(),
		Success:     true,
		ResultID:    getJobResultID(jobResult),
	}

	if err := uc.eventPublisher.Publish(ctx, "job.completed", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish job completed event", map[string]interface{}{
			"job_id": job.ID,
			"error":  err.Error(),
		})
	}

	uc.logger.Info(ctx, "Job completed successfully", map[string]interface{}{
		"job_id":    job.ID,
		"duration":  job.GetExecutionDuration(),
		"worker_id": job.WorkerID,
	})

	return &CompleteJobResponse{
		Job:       job,
		JobResult: jobResult,
	}, nil
}

// FailJob marks a job as failed
func (uc *JobUseCase) FailJob(ctx context.Context, req *FailJobRequest) (*FailJobResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get job
	job, err := uc.jobRepo.GetByID(ctx, req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Fail job
	if err := job.Fail(req.ErrorMessage, req.ErrorCode); err != nil {
		return nil, fmt.Errorf("failed to fail job: %w", err)
	}

	// Save job
	if err := uc.jobRepo.Update(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	// Create job result
	var jobResult *entities.JobResult
	if req.CreateResult {
		resultCreation := entities.JobResultCreation{
			JobID:         job.ID,
			WorkerID:      job.WorkerID,
			AttemptNumber: job.CurrentAttempt,
			Status:        entities.ExecutionStatusFailure,
			StartedAt:     *job.StartedAt,
			CompletedAt:   *job.CompletedAt,
			ErrorMessage:  req.ErrorMessage,
			ErrorCode:     req.ErrorCode,
		}

		jobResult, err = entities.NewJobResult(resultCreation)
		if err != nil {
			uc.logger.Error(ctx, "Failed to create job result", map[string]interface{}{
				"job_id": job.ID,
				"error":  err.Error(),
			})
		} else {
			if err := uc.resultRepo.Create(ctx, jobResult); err != nil {
				uc.logger.Error(ctx, "Failed to save job result", map[string]interface{}{
					"job_id": job.ID,
					"error":  err.Error(),
				})
			}
		}
	}

	// Check if job is retryable
	willRetry := job.IsRetryable()

	// Update queue metrics
	if err := uc.updateQueueForJobCompletion(ctx, job, false); err != nil {
		uc.logger.Error(ctx, "Failed to update queue metrics for job failure", map[string]interface{}{
			"job_id":     job.ID,
			"queue_name": job.QueueName,
			"error":      err.Error(),
		})
	}

	// Update schedule if this is a scheduled job
	if req.ScheduleID != nil {
		if err := uc.recordScheduleExecution(ctx, *req.ScheduleID, false, job.ID); err != nil {
			uc.logger.Error(ctx, "Failed to record schedule execution", map[string]interface{}{
				"job_id":      job.ID,
				"schedule_id": *req.ScheduleID,
				"error":       err.Error(),
			})
		}
	}

	// Publish job failed event
	event := &JobFailedEvent{
		JobID:        job.ID,
		WorkerID:     job.WorkerID,
		FailedAt:     *job.CompletedAt,
		Duration:     job.GetExecutionDuration(),
		ErrorMessage: req.ErrorMessage,
		ErrorCode:    req.ErrorCode,
		WillRetry:    willRetry,
		Attempt:      job.CurrentAttempt,
		ResultID:     getJobResultID(jobResult),
	}

	if err := uc.eventPublisher.Publish(ctx, "job.failed", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish job failed event", map[string]interface{}{
			"job_id": job.ID,
			"error":  err.Error(),
		})
	}

	uc.logger.Error(ctx, "Job failed", map[string]interface{}{
		"job_id":        job.ID,
		"error_code":    req.ErrorCode,
		"error_message": req.ErrorMessage,
		"will_retry":    willRetry,
		"attempt":       job.CurrentAttempt,
	})

	return &FailJobResponse{
		Job:       job,
		JobResult: jobResult,
		WillRetry: willRetry,
	}, nil
}

// RetryJob schedules a job for retry
func (uc *JobUseCase) RetryJob(ctx context.Context, req *RetryJobRequest) (*RetryJobResponse, error) {
	if err := uc.validator.Validate(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Get job
	job, err := uc.jobRepo.GetByID(ctx, req.JobID)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Check if job can be retried
	if !job.IsRetryable() {
		return nil, fmt.Errorf("job is not retryable")
	}

	// Retry job
	if err := job.Retry(); err != nil {
		return nil, fmt.Errorf("failed to retry job: %w", err)
	}

	// Save job
	if err := uc.jobRepo.Update(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to update job: %w", err)
	}

	// Publish job retry event
	event := &JobRetryEvent{
		JobID:      job.ID,
		Attempt:    job.CurrentAttempt,
		DelayUntil: job.DelayUntil,
	}

	if err := uc.eventPublisher.Publish(ctx, "job.retry", event); err != nil {
		uc.logger.Error(ctx, "Failed to publish job retry event", map[string]interface{}{
			"job_id": job.ID,
			"error":  err.Error(),
		})
	}

	uc.logger.Info(ctx, "Job scheduled for retry", map[string]interface{}{
		"job_id":   job.ID,
		"attempt":  job.CurrentAttempt,
		"retry_at": job.DelayUntil,
	})

	return &RetryJobResponse{
		Job: job,
	}, nil
}
