// Package entities contains domain entity tests.
package entities

import (
	"testing"
	"time"
)

// TestNewJobLog tests job log creation.
func TestNewJobLog(t *testing.T) {
	tier := JobTierRaw

	tests := []struct {
		name            string
		jobName         string
		jobType         JobType
		tier            *JobTier
		triggeredBy     TriggerSource
		triggeredByUser string
		expectError     bool
	}{
		{"valid_cron", "test-job", JobTypeAggregation, &tier, TriggerSourceCron, "", false},
		{"valid_manual", "test-job", JobTypeCleanup, &tier, TriggerSourceManual, "admin", false},
		{"invalid_empty_name", "", JobTypeAggregation, &tier, TriggerSourceCron, "", true},
		{"invalid_job_type", "test-job", JobType("invalid"), &tier, TriggerSourceCron, "", true},
		{"invalid_trigger", "test-job", JobTypeAggregation, &tier, TriggerSource("invalid"), "", true},
		{"invalid_manual_no_user", "test-job", JobTypeAggregation, &tier, TriggerSourceManual, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log, err := NewJobLog(JobLogConfig{
				JobName:         tt.jobName,
				JobType:         tt.jobType,
				Tier:            tt.tier,
				TriggeredBy:     tt.triggeredBy,
				TriggeredByUser: tt.triggeredByUser,
			})

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if log.JobName != tt.jobName {
				t.Errorf("jobName: got %s, want %s", log.JobName, tt.jobName)
			}

			if log.Status != JobStatusRunning {
				t.Errorf("status: got %s, want %s", log.Status, JobStatusRunning)
			}

			if !log.IsRunning() {
				t.Error("expected job to be running")
			}
		})
	}
}

// TestJobLogComplete tests job completion.
func TestJobLogComplete(t *testing.T) {
	tier := JobTierRaw
	log, err := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})
	if err != nil {
		t.Fatalf("failed to create job log: %v", err)
	}

	// Simulate some processing time
	time.Sleep(10 * time.Millisecond)

	log.Complete(1000, 500, 10)

	if !log.IsCompleted() {
		t.Error("expected job to be completed")
	}

	if log.Status != JobStatusSucceeded {
		t.Errorf("status: got %s, want %s", log.Status, JobStatusSucceeded)
	}

	if log.Metrics.RowsProcessed != 1000 {
		t.Errorf("rowsProcessed: got %d, want 1000", log.Metrics.RowsProcessed)
	}

	if log.Metrics.RowsDeleted != 500 {
		t.Errorf("rowsDeleted: got %d, want 500", log.Metrics.RowsDeleted)
	}

	if log.Metrics.SpaceFreedMB != 10 {
		t.Errorf("spaceFreedMB: got %d, want 10", log.Metrics.SpaceFreedMB)
	}

	if log.EndTime == nil {
		t.Error("expected end time to be set")
	}

	if log.Metrics.DurationMS == nil || *log.Metrics.DurationMS < 10 {
		t.Error("expected duration to be at least 10ms")
	}
}

// TestJobLogFail tests job failure.
func TestJobLogFail(t *testing.T) {
	tier := JobTierRaw
	log, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})

	log.Fail("test error message", "ERR_TEST")

	if !log.IsFailed() {
		t.Error("expected job to be failed")
	}

	if log.Status != JobStatusFailed {
		t.Errorf("status: got %s, want %s", log.Status, JobStatusFailed)
	}

	if log.Error.ErrorMessage != "test error message" {
		t.Errorf("errorMessage: got %s, want 'test error message'", log.Error.ErrorMessage)
	}

	if log.Error.ErrorCode != "ERR_TEST" {
		t.Errorf("errorCode: got %s, want ERR_TEST", log.Error.ErrorCode)
	}

	if log.EndTime == nil {
		t.Error("expected end time to be set")
	}
}

// TestJobLogCancel tests job cancellation.
func TestJobLogCancel(t *testing.T) {
	tier := JobTierRaw
	log, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})

	log.Cancel("user cancelled")

	if log.Status != JobStatusCancelled {
		t.Errorf("status: got %s, want %s", log.Status, JobStatusCancelled)
	}

	if log.Error.ErrorMessage != "user cancelled" {
		t.Errorf("errorMessage: got %s, want 'user cancelled'", log.Error.ErrorMessage)
	}

	if log.EndTime == nil {
		t.Error("expected end time to be set")
	}
}

// TestGetDuration tests duration calculation.
func TestGetDuration(t *testing.T) {
	tier := JobTierRaw
	log, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})

	// Running job
	duration := log.GetDuration()
	if duration == 0 {
		t.Error("expected non-zero duration for running job")
	}

	// Complete job
	time.Sleep(10 * time.Millisecond)
	log.Complete(100, 0, 0)

	duration = log.GetDuration()
	if duration < 10*time.Millisecond {
		t.Error("expected duration to be at least 10ms")
	}
}

// TestGetRowsPerSecond tests throughput calculation.
func TestGetRowsPerSecond(t *testing.T) {
	tier := JobTierRaw
	log, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})

	time.Sleep(100 * time.Millisecond)
	log.Complete(10000, 0, 0)

	rowsPerSecond := log.GetRowsPerSecond()
	if rowsPerSecond == 0 {
		t.Error("expected non-zero rows per second")
	}

	// Should be around 100,000 rows/second (10000 rows in 0.1 seconds)
	if rowsPerSecond < 50000 || rowsPerSecond > 200000 {
		t.Errorf("rowsPerSecond out of expected range: got %.0f", rowsPerSecond)
	}
}

// TestSetConfigurationSnapshot tests configuration snapshot.
func TestSetConfigurationSnapshot(t *testing.T) {
	tier := JobTierRaw
	log, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})

	config := map[string]interface{}{
		"preset":              "balanced",
		"raw_retention_hours": 6,
	}

	log.SetConfigurationSnapshot(config)

	if log.ConfigurationSnapshot == nil {
		t.Error("expected configuration snapshot to be set")
	}

	snapshotMap, ok := log.ConfigurationSnapshot.(map[string]interface{})
	if !ok {
		t.Error("expected configuration snapshot to be map")
		return
	}

	if snapshotMap["preset"] != "balanced" {
		t.Errorf("preset: got %v, want balanced", snapshotMap["preset"])
	}
}

// TestValidateJobLog tests job log validation.
func TestValidateJobLog(t *testing.T) {
	tier := JobTierRaw

	tests := []struct {
		name        string
		log         *JobLog
		expectError bool
	}{
		{
			"valid_cron_job",
			&JobLog{
				JobName:     "test-job",
				JobType:     JobTypeAggregation,
				Tier:        &tier,
				Status:      JobStatusRunning,
				TriggeredBy: TriggerSourceCron,
			},
			false,
		},
		{
			"valid_manual_job",
			&JobLog{
				JobName:         "test-job",
				JobType:         JobTypeCleanup,
				Tier:            &tier,
				Status:          JobStatusRunning,
				TriggeredBy:     TriggerSourceManual,
				TriggeredByUser: "admin",
			},
			false,
		},
		{
			"invalid_empty_name",
			&JobLog{
				JobName:     "",
				JobType:     JobTypeAggregation,
				Status:      JobStatusRunning,
				TriggeredBy: TriggerSourceCron,
			},
			true,
		},
		{
			"invalid_manual_no_user",
			&JobLog{
				JobName:         "test-job",
				JobType:         JobTypeAggregation,
				Status:          JobStatusRunning,
				TriggeredBy:     TriggerSourceManual,
				TriggeredByUser: "",
			},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.log.Validate()

			if tt.expectError {
				if err == nil {
					t.Error("expected validation error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected validation error: %v", err)
				}
			}
		})
	}
}

// TestJobTypeValidation tests job type enum validation.
func TestJobTypeValidation(t *testing.T) {
	validTypes := []JobType{
		JobTypeAggregation,
		JobTypeCleanup,
		JobTypeVerification,
		JobTypeSnapshot,
	}

	for _, jt := range validTypes {
		tier := JobTierRaw
		_, err := NewJobLog(JobLogConfig{
			JobName:     "test",
			JobType:     jt,
			Tier:        &tier,
			TriggeredBy: TriggerSourceCron,
		})
		if err != nil {
			t.Errorf("valid job type %s failed: %v", jt, err)
		}
	}

	// Invalid type
	tier := JobTierRaw
	_, err := NewJobLog(JobLogConfig{
		JobName:     "test",
		JobType:     JobType("invalid"),
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})
	if err == nil {
		t.Error("expected error for invalid job type")
	}
}

// TestJobStatusStates tests status state checking.
func TestJobStatusStates(t *testing.T) {
	tier := JobTierRaw
	log, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})

	// Initially running
	if !log.IsRunning() {
		t.Error("expected job to be running")
	}
	if log.IsCompleted() || log.IsFailed() {
		t.Error("expected job to not be completed or failed")
	}

	// After completion
	log.Complete(100, 0, 0)
	if log.IsRunning() {
		t.Error("expected job to not be running")
	}
	if !log.IsCompleted() {
		t.Error("expected job to be completed")
	}
	if log.IsFailed() {
		t.Error("expected job to not be failed")
	}

	// Create new job and fail it
	log2, _ := NewJobLog(JobLogConfig{
		JobName:     "test-job-2",
		JobType:     JobTypeAggregation,
		Tier:        &tier,
		TriggeredBy: TriggerSourceCron,
	})
	log2.Fail("error", "ERR")

	if log2.IsRunning() || log2.IsCompleted() {
		t.Error("failed job should not be running or completed")
	}
	if !log2.IsFailed() {
		t.Error("expected job to be failed")
	}
}
