package entities

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
)

// ScheduleID represents a unique schedule identifier
type ScheduleID string

// ScheduleType represents the type of schedule
type ScheduleType string

// ScheduleStatus represents the current status of a schedule
type ScheduleStatus string

// ScheduleType constants
const (
	ScheduleTypeCron     ScheduleType = "cron"
	ScheduleTypeInterval ScheduleType = "interval"
	ScheduleTypeOneTime  ScheduleType = "one_time"
	ScheduleTypeDelayed  ScheduleType = "delayed"
)

// ScheduleStatus constants
const (
	ScheduleStatusActive    ScheduleStatus = "active"
	ScheduleStatusInactive  ScheduleStatus = "inactive"
	ScheduleStatusPaused    ScheduleStatus = "paused"
	ScheduleStatusCompleted ScheduleStatus = "completed"
	ScheduleStatusExpired   ScheduleStatus = "expired"
	ScheduleStatusError     ScheduleStatus = "error"
)

// Schedule represents a scheduled job execution with enterprise-grade features
type Schedule struct {
	// Identity and Configuration
	ID          ScheduleID   `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Type        ScheduleType `json:"type"`
	JobType     JobType      `json:"job_type"`

	// Scheduling Configuration
	CronExpression string        `json:"cron_expression,omitempty"`
	Interval       time.Duration `json:"interval,omitempty"`
	StartTime      *time.Time    `json:"start_time,omitempty"`
	EndTime        *time.Time    `json:"end_time,omitempty"`
	MaxRuns        int           `json:"max_runs,omitempty"`

	// Job Configuration
	JobTemplate     *JobCreation   `json:"job_template"`
	TimeoutOverride *time.Duration `json:"timeout_override,omitempty"`

	// Execution Tracking
	Status       ScheduleStatus `json:"status"`
	RunCount     int            `json:"run_count"`
	SuccessCount int            `json:"success_count"`
	FailureCount int            `json:"failure_count"`
	LastRun      *time.Time     `json:"last_run,omitempty"`
	NextRun      *time.Time     `json:"next_run,omitempty"`

	// Error Handling
	ErrorMessage     string `json:"error_message,omitempty"`
	ConsecutiveFails int    `json:"consecutive_fails"`
	MaxFailures      int    `json:"max_failures"`

	// Audit Trail
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`

	// Runtime
	cronSchedule cron.Schedule `json:"-"`
}

// ScheduleCreation represents the data needed to create a new schedule
type ScheduleCreation struct {
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	Type           ScheduleType  `json:"type"`
	JobType        JobType       `json:"job_type"`
	CronExpression string        `json:"cron_expression,omitempty"`
	Interval       time.Duration `json:"interval,omitempty"`
	StartTime      *time.Time    `json:"start_time,omitempty"`
	EndTime        *time.Time    `json:"end_time,omitempty"`
	MaxRuns        int           `json:"max_runs,omitempty"`
	JobTemplate    *JobCreation  `json:"job_template"`
	MaxFailures    int           `json:"max_failures"`
	CreatedBy      string        `json:"created_by"`
}

// NewSchedule creates a new schedule with validation
func NewSchedule(creation ScheduleCreation) (*Schedule, error) {
	// ULTRATHINK: Input validation
	if creation.Name == "" {
		return nil, fmt.Errorf("schedule name cannot be empty")
	}

	if creation.JobType == "" {
		return nil, fmt.Errorf("job type cannot be empty")
	}

	if creation.CreatedBy == "" {
		return nil, fmt.Errorf("created_by cannot be empty")
	}

	if creation.JobTemplate == nil {
		return nil, fmt.Errorf("job template cannot be nil")
	}

	// Validate schedule type specific requirements
	switch creation.Type {
	case ScheduleTypeCron:
		if creation.CronExpression == "" {
			return nil, fmt.Errorf("cron expression is required for cron schedule")
		}
		// Parse and validate cron expression
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
		_, err := parser.Parse(creation.CronExpression)
		if err != nil {
			return nil, fmt.Errorf("invalid cron expression: %w", err)
		}
	case ScheduleTypeInterval:
		if creation.Interval <= 0 {
			return nil, fmt.Errorf("interval must be positive for interval schedule")
		}
	case ScheduleTypeOneTime:
		if creation.StartTime == nil {
			return nil, fmt.Errorf("start time is required for one-time schedule")
		}
	case ScheduleTypeDelayed:
		if creation.StartTime == nil {
			return nil, fmt.Errorf("start time is required for delayed schedule")
		}
	default:
		return nil, fmt.Errorf("invalid schedule type: %s", creation.Type)
	}

	// Set defaults
	if creation.MaxFailures <= 0 {
		creation.MaxFailures = 3
	}

	// Generate unique ID
	id := ScheduleID(uuid.New().String())
	now := time.Now()

	schedule := &Schedule{
		ID:               id,
		Name:             creation.Name,
		Description:      creation.Description,
		Type:             creation.Type,
		JobType:          creation.JobType,
		CronExpression:   creation.CronExpression,
		Interval:         creation.Interval,
		StartTime:        creation.StartTime,
		EndTime:          creation.EndTime,
		MaxRuns:          creation.MaxRuns,
		JobTemplate:      creation.JobTemplate,
		Status:           ScheduleStatusInactive,
		RunCount:         0,
		SuccessCount:     0,
		FailureCount:     0,
		ConsecutiveFails: 0,
		MaxFailures:      creation.MaxFailures,
		CreatedBy:        creation.CreatedBy,
		CreatedAt:        now,
		UpdatedAt:        now,
		Version:          1,
	}

	// Calculate next run time
	if err := schedule.calculateNextRun(); err != nil {
		return nil, fmt.Errorf("failed to calculate next run: %w", err)
	}

	return schedule, nil
}

// Activate activates the schedule
func (s *Schedule) Activate() error {
	if s.Status == ScheduleStatusCompleted || s.Status == ScheduleStatusExpired {
		return fmt.Errorf("cannot activate schedule in status %s", s.Status)
	}

	s.Status = ScheduleStatusActive
	s.UpdatedAt = time.Now()
	s.Version++

	return s.calculateNextRun()
}

// Deactivate deactivates the schedule
func (s *Schedule) Deactivate() error {
	s.Status = ScheduleStatusInactive
	s.NextRun = nil
	s.UpdatedAt = time.Now()
	s.Version++

	return nil
}

// Pause pauses the schedule
func (s *Schedule) Pause() error {
	if s.Status != ScheduleStatusActive {
		return fmt.Errorf("can only pause active schedules")
	}

	s.Status = ScheduleStatusPaused
	s.UpdatedAt = time.Now()
	s.Version++

	return nil
}

// Resume resumes a paused schedule
func (s *Schedule) Resume() error {
	if s.Status != ScheduleStatusPaused {
		return fmt.Errorf("can only resume paused schedules")
	}

	s.Status = ScheduleStatusActive
	s.UpdatedAt = time.Now()
	s.Version++

	return s.calculateNextRun()
}

// RecordExecution records the execution of a scheduled job
func (s *Schedule) RecordExecution(success bool) error {
	now := time.Now()
	s.LastRun = &now
	s.RunCount++
	s.UpdatedAt = now
	s.Version++

	if success {
		s.SuccessCount++
		s.ConsecutiveFails = 0
		s.ErrorMessage = ""
	} else {
		s.FailureCount++
		s.ConsecutiveFails++

		// Check if max failures exceeded
		if s.ConsecutiveFails >= s.MaxFailures {
			s.Status = ScheduleStatusError
			return nil
		}
	}

	// Check if max runs reached
	if s.MaxRuns > 0 && s.RunCount >= s.MaxRuns {
		s.Status = ScheduleStatusCompleted
		s.NextRun = nil
		return nil
	}

	// Check if end time reached
	if s.EndTime != nil && now.After(*s.EndTime) {
		s.Status = ScheduleStatusExpired
		s.NextRun = nil
		return nil
	}

	// Calculate next run if still active
	if s.Status == ScheduleStatusActive {
		return s.calculateNextRun()
	}

	return nil
}

// SetError sets the schedule to error status with message
func (s *Schedule) SetError(errorMessage string) error {
	s.Status = ScheduleStatusError
	s.ErrorMessage = errorMessage
	s.NextRun = nil
	s.UpdatedAt = time.Now()
	s.Version++

	return nil
}

// IsRunnable checks if the schedule can be executed now
func (s *Schedule) IsRunnable() bool {
	if s.Status != ScheduleStatusActive {
		return false
	}

	if s.NextRun == nil {
		return false
	}

	return time.Now().After(*s.NextRun) || time.Now().Equal(*s.NextRun)
}

// IsExpired checks if the schedule has expired
func (s *Schedule) IsExpired() bool {
	if s.EndTime != nil && time.Now().After(*s.EndTime) {
		return true
	}

	if s.MaxRuns > 0 && s.RunCount >= s.MaxRuns {
		return true
	}

	return false
}

// GetSuccessRate returns the success rate as a percentage
func (s *Schedule) GetSuccessRate() float64 {
	if s.RunCount == 0 {
		return 0
	}

	return float64(s.SuccessCount) / float64(s.RunCount) * 100
}

// GetFailureRate returns the failure rate as a percentage
func (s *Schedule) GetFailureRate() float64 {
	if s.RunCount == 0 {
		return 0
	}

	return float64(s.FailureCount) / float64(s.RunCount) * 100
}

// calculateNextRun calculates the next execution time based on schedule type
func (s *Schedule) calculateNextRun() error {
	now := time.Now()

	switch s.Type {
	case ScheduleTypeCron:
		if s.cronSchedule == nil {
			parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)
			schedule, err := parser.Parse(s.CronExpression)
			if err != nil {
				return fmt.Errorf("failed to parse cron expression: %w", err)
			}
			s.cronSchedule = schedule
		}

		nextRun := s.cronSchedule.Next(now)

		// Check against start time
		if s.StartTime != nil && nextRun.Before(*s.StartTime) {
			nextRun = s.cronSchedule.Next(*s.StartTime)
		}

		// Check against end time
		if s.EndTime != nil && nextRun.After(*s.EndTime) {
			s.Status = ScheduleStatusExpired
			s.NextRun = nil
			return nil
		}

		s.NextRun = &nextRun

	case ScheduleTypeInterval:
		var nextRun time.Time

		if s.LastRun != nil {
			nextRun = s.LastRun.Add(s.Interval)
		} else if s.StartTime != nil {
			nextRun = *s.StartTime
		} else {
			nextRun = now.Add(s.Interval)
		}

		// Ensure next run is not in the past
		if nextRun.Before(now) {
			nextRun = now.Add(s.Interval)
		}

		// Check against end time
		if s.EndTime != nil && nextRun.After(*s.EndTime) {
			s.Status = ScheduleStatusExpired
			s.NextRun = nil
			return nil
		}

		s.NextRun = &nextRun

	case ScheduleTypeOneTime:
		if s.RunCount > 0 {
			s.Status = ScheduleStatusCompleted
			s.NextRun = nil
			return nil
		}

		if s.StartTime != nil {
			s.NextRun = s.StartTime
		} else {
			nextRun := now
			s.NextRun = &nextRun
		}

	case ScheduleTypeDelayed:
		if s.RunCount > 0 {
			s.Status = ScheduleStatusCompleted
			s.NextRun = nil
			return nil
		}

		s.NextRun = s.StartTime
	}

	return nil
}

// Clone creates a deep copy of the schedule
func (s *Schedule) Clone() *Schedule {
	clone := *s

	// Deep copy pointer fields
	if s.StartTime != nil {
		startTime := *s.StartTime
		clone.StartTime = &startTime
	}

	if s.EndTime != nil {
		endTime := *s.EndTime
		clone.EndTime = &endTime
	}

	if s.LastRun != nil {
		lastRun := *s.LastRun
		clone.LastRun = &lastRun
	}

	if s.NextRun != nil {
		nextRun := *s.NextRun
		clone.NextRun = &nextRun
	}

	if s.JobTemplate != nil {
		// Deep copy JobTemplate
		jobTemplate := *s.JobTemplate
		clone.JobTemplate = &jobTemplate

		// Deep copy slices in JobTemplate
		if s.JobTemplate.Tags != nil {
			clone.JobTemplate.Tags = make([]string, len(s.JobTemplate.Tags))
			copy(clone.JobTemplate.Tags, s.JobTemplate.Tags)
		}

		if s.JobTemplate.Context != nil {
			clone.JobTemplate.Context = make(map[string]interface{})
			for k, v := range s.JobTemplate.Context {
				clone.JobTemplate.Context[k] = v
			}
		}
	}

	if s.TimeoutOverride != nil {
		timeoutOverride := *s.TimeoutOverride
		clone.TimeoutOverride = &timeoutOverride
	}

	return &clone
}

// Validate performs comprehensive schedule validation
func (s *Schedule) Validate() error {
	if s.ID == "" {
		return fmt.Errorf("schedule ID cannot be empty")
	}

	if s.Name == "" {
		return fmt.Errorf("schedule name cannot be empty")
	}

	if s.JobType == "" {
		return fmt.Errorf("job type cannot be empty")
	}

	if s.CreatedBy == "" {
		return fmt.Errorf("created_by cannot be empty")
	}

	if s.JobTemplate == nil {
		return fmt.Errorf("job template cannot be nil")
	}

	if s.MaxFailures <= 0 {
		return fmt.Errorf("max failures must be positive")
	}

	// Validate based on schedule type
	switch s.Type {
	case ScheduleTypeCron:
		if s.CronExpression == "" {
			return fmt.Errorf("cron expression is required")
		}
	case ScheduleTypeInterval:
		if s.Interval <= 0 {
			return fmt.Errorf("interval must be positive")
		}
	case ScheduleTypeOneTime, ScheduleTypeDelayed:
		if s.StartTime == nil {
			return fmt.Errorf("start time is required")
		}
	default:
		return fmt.Errorf("invalid schedule type: %s", s.Type)
	}

	// Validate time constraints
	if s.StartTime != nil && s.EndTime != nil && s.EndTime.Before(*s.StartTime) {
		return fmt.Errorf("end time cannot be before start time")
	}

	if s.MaxRuns < 0 {
		return fmt.Errorf("max runs cannot be negative")
	}

	if s.RunCount < 0 {
		return fmt.Errorf("run count cannot be negative")
	}

	if s.ConsecutiveFails < 0 {
		return fmt.Errorf("consecutive fails cannot be negative")
	}

	return nil
}

// IsInMaintenanceWindow checks if current time is in maintenance window
func (s *Schedule) IsInMaintenanceWindow() bool {
	// For now, return false as we don't have maintenance windows in the base schedule
	return false
}
