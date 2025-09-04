package entities

import (
	"fmt"
	"time"
)

// Clone creates a deep copy of the queue
func (q *Queue) Clone() *Queue {
	clone := *q

	// Deep copy maps
	if q.PriorityWeights != nil {
		clone.PriorityWeights = make(map[JobPriority]int)
		for k, v := range q.PriorityWeights {
			clone.PriorityWeights[k] = v
		}
	}

	// Deep copy pointers
	if q.DeadLetterQueueID != nil {
		dlqID := *q.DeadLetterQueueID
		clone.DeadLetterQueueID = &dlqID
	}

	if q.MaintenanceWindow != nil {
		maintenanceWindow := *q.MaintenanceWindow
		if q.MaintenanceWindow.Days != nil {
			maintenanceWindow.Days = make([]time.Weekday, len(q.MaintenanceWindow.Days))
			copy(maintenanceWindow.Days, q.MaintenanceWindow.Days)
		}
		clone.MaintenanceWindow = &maintenanceWindow
	}

	return &clone
}

// Validate performs comprehensive queue validation
func (q *Queue) Validate() error {
	if q.ID == "" {
		return fmt.Errorf("queue ID cannot be empty")
	}

	if q.Name == "" {
		return fmt.Errorf("queue name cannot be empty")
	}

	if q.CreatedBy == "" {
		return fmt.Errorf("created_by cannot be empty")
	}

	if q.MaxSize <= 0 {
		return fmt.Errorf("max size must be positive")
	}

	if q.MaxWorkers <= 0 {
		return fmt.Errorf("max workers must be positive")
	}

	if q.MaxRetries < 0 {
		return fmt.Errorf("max retries cannot be negative")
	}

	if q.DefaultTimeout <= 0 {
		return fmt.Errorf("default timeout must be positive")
	}

	if q.RateLimit < 0 {
		return fmt.Errorf("rate limit cannot be negative")
	}

	if q.BurstSize <= 0 {
		return fmt.Errorf("burst size must be positive")
	}

	if q.PendingJobs < 0 || q.RunningJobs < 0 || q.CompletedJobs < 0 ||
		q.FailedJobs < 0 || q.CancelledJobs < 0 {
		return fmt.Errorf("job counts cannot be negative")
	}

	if q.ActiveWorkers < 0 {
		return fmt.Errorf("active workers cannot be negative")
	}

	if q.ActiveWorkers > q.MaxWorkers {
		return fmt.Errorf("active workers cannot exceed max workers")
	}

	if q.ErrorRate < 0 || q.ErrorRate > 100 {
		return fmt.Errorf("error rate must be between 0 and 100")
	}

	return nil
}
