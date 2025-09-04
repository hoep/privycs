package entities

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNewJob(t *testing.T) {
	creation := JobCreation{
		Type:        JobTypeEmailNotification,
		Name:        "Test Email Job",
		Description: "Test job for sending email notifications",
		Payload:     json.RawMessage(`{"to": "test@example.com", "subject": "Test"}`),
		Priority:    JobPriorityNormal,
		MaxRetries:  3,
		RetryDelay:  30 * time.Second,
		Timeout:     5 * time.Minute,
		QueueName:   "email-queue",
		CreatedBy:   "test-user",
		Tags:        []string{"email", "notification"},
		Context:     map[string]interface{}{"source": "test"},
	}

	job, err := NewJob(creation)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.ID == "" {
		t.Error("Expected job ID to be generated")
	}

	if job.Type != JobTypeEmailNotification {
		t.Errorf("Expected job type %s, got %s", JobTypeEmailNotification, job.Type)
	}

	if job.Name != "Test Email Job" {
		t.Errorf("Expected job name 'Test Email Job', got %s", job.Name)
	}

	if job.Status != JobStatusPending {
		t.Errorf("Expected job status %s, got %s", JobStatusPending, job.Status)
	}

	if job.Priority != JobPriorityNormal {
		t.Errorf("Expected job priority %d, got %d", JobPriorityNormal, job.Priority)
	}

	if job.MaxRetries != 3 {
		t.Errorf("Expected max retries 3, got %d", job.MaxRetries)
	}

	if job.CurrentAttempt != 0 {
		t.Errorf("Expected current attempt 0, got %d", job.CurrentAttempt)
	}

	if len(job.Tags) != 2 {
		t.Errorf("Expected 2 tags, got %d", len(job.Tags))
	}

	if job.Version != 1 {
		t.Errorf("Expected version 1, got %d", job.Version)
	}
}

func TestNewJob_ValidationErrors(t *testing.T) {
	testCases := []struct {
		name     string
		creation JobCreation
		wantErr  bool
	}{
		{
			name: "empty type",
			creation: JobCreation{
				Name:      "Test Job",
				CreatedBy: "test-user",
			},
			wantErr: true,
		},
		{
			name: "empty name",
			creation: JobCreation{
				Type:      JobTypeEmailNotification,
				CreatedBy: "test-user",
			},
			wantErr: true,
		},
		{
			name: "empty created by",
			creation: JobCreation{
				Type: JobTypeEmailNotification,
				Name: "Test Job",
			},
			wantErr: true,
		},
		{
			name: "invalid priority",
			creation: JobCreation{
				Type:      JobTypeEmailNotification,
				Name:      "Test Job",
				Priority:  JobPriority(10),
				CreatedBy: "test-user",
			},
			wantErr: false, // Should set to default normal priority
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewJob(tc.creation)
			if tc.wantErr && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("Expected no error, got %v", err)
			}
		})
	}
}

func TestJob_Start(t *testing.T) {
	job := createTestJob(t)
	workerID := "test-worker-1"

	err := job.Start(workerID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.Status != JobStatusRunning {
		t.Errorf("Expected job status %s, got %s", JobStatusRunning, job.Status)
	}

	if job.WorkerID != workerID {
		t.Errorf("Expected worker ID %s, got %s", workerID, job.WorkerID)
	}

	if job.CurrentAttempt != 1 {
		t.Errorf("Expected current attempt 1, got %d", job.CurrentAttempt)
	}

	if job.StartedAt == nil {
		t.Error("Expected started at time to be set")
	}

	if job.Version != 2 {
		t.Errorf("Expected version 2, got %d", job.Version)
	}
}

func TestJob_Start_InvalidStatus(t *testing.T) {
	job := createTestJob(t)
	job.Status = JobStatusCompleted

	err := job.Start("test-worker-1")
	if err == nil {
		t.Error("Expected error when starting completed job")
	}
}

func TestJob_Complete(t *testing.T) {
	job := createTestJob(t)
	job.Start("test-worker-1")

	result := json.RawMessage(`{"success": true, "message": "Email sent"}`)
	err := job.Complete(result)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.Status != JobStatusCompleted {
		t.Errorf("Expected job status %s, got %s", JobStatusCompleted, job.Status)
	}

	if job.Progress != 100 {
		t.Errorf("Expected progress 100, got %d", job.Progress)
	}

	if job.CompletedAt == nil {
		t.Error("Expected completed at time to be set")
	}

	if job.Duration == nil {
		t.Error("Expected duration to be set")
	}

	if string(job.Result) != string(result) {
		t.Errorf("Expected result %s, got %s", string(result), string(job.Result))
	}
}

func TestJob_Fail(t *testing.T) {
	job := createTestJob(t)
	job.Start("test-worker-1")

	errorMessage := "Failed to send email"
	errorCode := "SMTP_ERROR"

	err := job.Fail(errorMessage, errorCode)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.Status != JobStatusFailed {
		t.Errorf("Expected job status %s, got %s", JobStatusFailed, job.Status)
	}

	if job.ErrorMessage != errorMessage {
		t.Errorf("Expected error message %s, got %s", errorMessage, job.ErrorMessage)
	}

	if job.ErrorCode != errorCode {
		t.Errorf("Expected error code %s, got %s", errorCode, job.ErrorCode)
	}

	if job.CompletedAt == nil {
		t.Error("Expected completed at time to be set")
	}

	if job.Duration == nil {
		t.Error("Expected duration to be set")
	}
}

func TestJob_Retry(t *testing.T) {
	job := createTestJob(t)
	job.Start("test-worker-1")
	job.Fail("Test error", "TEST_ERROR")

	err := job.Retry()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.Status != JobStatusRetrying {
		t.Errorf("Expected job status %s, got %s", JobStatusRetrying, job.Status)
	}

	if job.DelayUntil == nil {
		t.Error("Expected delay until time to be set")
	}

	if job.ErrorMessage != "" {
		t.Errorf("Expected error message to be cleared, got %s", job.ErrorMessage)
	}

	if job.ErrorCode != "" {
		t.Errorf("Expected error code to be cleared, got %s", job.ErrorCode)
	}

	if job.StartedAt != nil {
		t.Error("Expected started at time to be cleared")
	}

	if job.CompletedAt != nil {
		t.Error("Expected completed at time to be cleared")
	}

	if job.Duration != nil {
		t.Error("Expected duration to be cleared")
	}
}

func TestJob_Retry_MaxRetriesExceeded(t *testing.T) {
	job := createTestJob(t)
	job.CurrentAttempt = job.MaxRetries

	err := job.Retry()
	if err == nil {
		t.Error("Expected error when max retries exceeded")
	}
}

func TestJob_Cancel(t *testing.T) {
	job := createTestJob(t)
	reason := "User cancelled"

	err := job.Cancel(reason)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.Status != JobStatusCancelled {
		t.Errorf("Expected job status %s, got %s", JobStatusCancelled, job.Status)
	}

	expectedMessage := "Cancelled: " + reason
	if job.ErrorMessage != expectedMessage {
		t.Errorf("Expected error message %s, got %s", expectedMessage, job.ErrorMessage)
	}

	if job.CompletedAt == nil {
		t.Error("Expected completed at time to be set")
	}
}

func TestJob_UpdateProgress(t *testing.T) {
	job := createTestJob(t)
	job.Start("test-worker-1")

	err := job.UpdateProgress(50)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if job.Progress != 50 {
		t.Errorf("Expected progress 50, got %d", job.Progress)
	}
}

func TestJob_UpdateProgress_InvalidProgress(t *testing.T) {
	job := createTestJob(t)
	job.Start("test-worker-1")

	err := job.UpdateProgress(-10)
	if err == nil {
		t.Error("Expected error for negative progress")
	}

	err = job.UpdateProgress(150)
	if err == nil {
		t.Error("Expected error for progress > 100")
	}
}

func TestJob_UpdateProgress_InvalidStatus(t *testing.T) {
	job := createTestJob(t)

	err := job.UpdateProgress(50)
	if err == nil {
		t.Error("Expected error when updating progress for non-running job")
	}
}

func TestJob_IsRetryable(t *testing.T) {
	job := createTestJob(t)
	job.Status = JobStatusFailed
	job.CurrentAttempt = 1

	if !job.IsRetryable() {
		t.Error("Expected job to be retryable")
	}

	job.CurrentAttempt = job.MaxRetries
	if job.IsRetryable() {
		t.Error("Expected job not to be retryable when max retries reached")
	}
}

func TestJob_IsExecutable(t *testing.T) {
	job := createTestJob(t)

	if !job.IsExecutable() {
		t.Error("Expected pending job to be executable")
	}

	job.Status = JobStatusQueued
	if !job.IsExecutable() {
		t.Error("Expected queued job to be executable")
	}

	job.Status = JobStatusRunning
	if job.IsExecutable() {
		t.Error("Expected running job not to be executable")
	}

	// Test scheduled job
	job.Status = JobStatusPending
	futureTime := time.Now().Add(1 * time.Hour)
	job.ScheduledAt = &futureTime

	if job.IsExecutable() {
		t.Error("Expected scheduled job not to be executable before scheduled time")
	}
}

func TestJob_GetExecutionDuration(t *testing.T) {
	job := createTestJob(t)

	// Job not started
	duration := job.GetExecutionDuration()
	if duration != 0 {
		t.Errorf("Expected duration 0 for non-started job, got %v", duration)
	}

	// Job started but not completed
	job.Start("test-worker-1")
	time.Sleep(10 * time.Millisecond) // Small delay for duration

	duration = job.GetExecutionDuration()
	if duration <= 0 {
		t.Error("Expected positive duration for running job")
	}

	// Job completed
	job.Complete(json.RawMessage(`{"result": "success"}`))
	completedDuration := job.GetExecutionDuration()
	if completedDuration != *job.Duration {
		t.Errorf("Expected duration %v, got %v", *job.Duration, completedDuration)
	}
}

func TestJob_Clone(t *testing.T) {
	job := createTestJob(t)
	job.Tags = []string{"tag1", "tag2"}
	job.Context = map[string]interface{}{"key": "value"}

	clone := job.Clone()

	// Check that clone is a separate instance
	if clone == job {
		t.Error("Expected clone to be a different instance")
	}

	// Check that values are equal
	if clone.ID != job.ID {
		t.Error("Expected clone ID to match original")
	}

	if clone.Name != job.Name {
		t.Error("Expected clone name to match original")
	}

	// Check that slices are deep copied
	if &clone.Tags[0] == &job.Tags[0] {
		t.Error("Expected tags slice to be deep copied")
	}

	if &clone.Context == &job.Context {
		t.Error("Expected context map to be deep copied")
	}

	// Modify clone to ensure independence
	clone.Name = "Modified Name"
	clone.Tags[0] = "modified-tag"
	clone.Context["key"] = "modified-value"

	if job.Name == clone.Name {
		t.Error("Original job should not be affected by clone modification")
	}

	if job.Tags[0] == clone.Tags[0] {
		t.Error("Original job tags should not be affected by clone modification")
	}

	if job.Context["key"] == clone.Context["key"] {
		t.Error("Original job context should not be affected by clone modification")
	}
}

func TestJob_Validate(t *testing.T) {
	job := createTestJob(t)

	err := job.Validate()
	if err != nil {
		t.Fatalf("Expected valid job to pass validation, got %v", err)
	}

	// Test validation errors
	testCases := []struct {
		name    string
		modify  func(*Job)
		wantErr bool
	}{
		{
			name:    "empty ID",
			modify:  func(j *Job) { j.ID = "" },
			wantErr: true,
		},
		{
			name:    "empty type",
			modify:  func(j *Job) { j.Type = "" },
			wantErr: true,
		},
		{
			name:    "empty name",
			modify:  func(j *Job) { j.Name = "" },
			wantErr: true,
		},
		{
			name:    "empty created by",
			modify:  func(j *Job) { j.CreatedBy = "" },
			wantErr: true,
		},
		{
			name:    "empty queue name",
			modify:  func(j *Job) { j.QueueName = "" },
			wantErr: true,
		},
		{
			name:    "invalid priority",
			modify:  func(j *Job) { j.Priority = JobPriority(10) },
			wantErr: true,
		},
		{
			name:    "negative max retries",
			modify:  func(j *Job) { j.MaxRetries = -1 },
			wantErr: true,
		},
		{
			name:    "negative retry delay",
			modify:  func(j *Job) { j.RetryDelay = -1 * time.Second },
			wantErr: true,
		},
		{
			name:    "zero timeout",
			modify:  func(j *Job) { j.Timeout = 0 },
			wantErr: true,
		},
		{
			name:    "invalid progress",
			modify:  func(j *Job) { j.Progress = 150 },
			wantErr: true,
		},
		{
			name:    "negative current attempt",
			modify:  func(j *Job) { j.CurrentAttempt = -1 },
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			testJob := job.Clone()
			tc.modify(testJob)

			err := testJob.Validate()
			if tc.wantErr && err == nil {
				t.Error("Expected validation error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("Expected no validation error, got %v", err)
			}
		})
	}
}

// Helper function to create a test job
func createTestJob(t *testing.T) *Job {
	creation := JobCreation{
		Type:        JobTypeEmailNotification,
		Name:        "Test Job",
		Description: "Test job description",
		Payload:     json.RawMessage(`{"test": true}`),
		Priority:    JobPriorityNormal,
		MaxRetries:  3,
		RetryDelay:  30 * time.Second,
		Timeout:     5 * time.Minute,
		QueueName:   "test-queue",
		CreatedBy:   "test-user",
	}

	job, err := NewJob(creation)
	if err != nil {
		t.Fatalf("Failed to create test job: %v", err)
	}

	return job
}

// Benchmark tests
func BenchmarkNewJob(b *testing.B) {
	creation := JobCreation{
		Type:        JobTypeEmailNotification,
		Name:        "Benchmark Job",
		Description: "Benchmark test job",
		Payload:     json.RawMessage(`{"test": true}`),
		Priority:    JobPriorityNormal,
		MaxRetries:  3,
		RetryDelay:  30 * time.Second,
		Timeout:     5 * time.Minute,
		QueueName:   "benchmark-queue",
		CreatedBy:   "benchmark-user",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewJob(creation)
		if err != nil {
			b.Fatalf("Failed to create job: %v", err)
		}
	}
}

func BenchmarkJob_Clone(b *testing.B) {
	job := &Job{
		ID:          JobID(uuid.New().String()),
		Type:        JobTypeEmailNotification,
		Name:        "Benchmark Job",
		Description: "Benchmark test job",
		Tags:        []string{"tag1", "tag2", "tag3"},
		Priority:    JobPriorityNormal,
		Context:     map[string]interface{}{"key1": "value1", "key2": "value2"},
		CreatedBy:   "benchmark-user",
		QueueName:   "benchmark-queue",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		job.Clone()
	}
}
