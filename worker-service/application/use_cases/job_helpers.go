package use_cases

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/worker-service/domain/entities"
)

// Helper methods for job use case

func (uc *JobUseCase) validateJobBusinessRules(ctx context.Context, job *entities.Job) error {
	// Validate queue exists and is active
	queue, err := uc.queueRepo.GetByName(ctx, job.QueueName)
	if err != nil {
		return fmt.Errorf("queue not found: %s", job.QueueName)
	}

	if queue.Status != entities.QueueStatusActive {
		return fmt.Errorf("queue is not active: %s (status: %s)", job.QueueName, queue.Status)
	}

	// Check queue capacity
	if queue.PendingJobs >= int64(queue.MaxSize) {
		return fmt.Errorf("queue is at maximum capacity: %s", job.QueueName)
	}

	return nil
}

func (uc *JobUseCase) canUpdateJob(job *entities.Job) bool {
	// Jobs can only be updated when they are pending, queued, or scheduled
	return job.Status == entities.JobStatusPending ||
		job.Status == entities.JobStatusQueued ||
		(job.Status == entities.JobStatusRetrying && job.IsDelayed())
}

func (uc *JobUseCase) updateQueueForJobStart(ctx context.Context, job *entities.Job) error {
	queue, err := uc.queueRepo.GetByName(ctx, job.QueueName)
	if err != nil {
		return err
	}

	return queue.StartJob()
}

func (uc *JobUseCase) updateQueueForJobCompletion(ctx context.Context, job *entities.Job, success bool) error {
	queue, err := uc.queueRepo.GetByName(ctx, job.QueueName)
	if err != nil {
		return err
	}

	duration := job.GetExecutionDuration()

	if success {
		return queue.CompleteJob(duration)
	}

	return queue.FailJob(duration)
}

func (uc *JobUseCase) recordScheduleExecution(ctx context.Context, scheduleID entities.ScheduleID, success bool, jobID entities.JobID) error {
	return uc.scheduleRepo.RecordExecution(ctx, scheduleID, success, jobID)
}

func getJobResultID(result *entities.JobResult) *entities.JobResultID {
	if result == nil {
		return nil
	}
	return &result.ID
}
