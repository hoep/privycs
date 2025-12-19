package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// OverlayImportJob represents an .ovpn import operation
type OverlayImportJob struct {
	ID                int
	JobID             uuid.UUID
	AgentID           string
	ProviderType      string
	ProviderName      string
	Status            string // pending, processing, completed, failed, cancelled
	TotalFiles        int
	ProcessedFiles    int
	SuccessfulImports int
	FailedImports     int
	SkippedDuplicates int
	Errors            []ImportError
	Warnings          []ImportWarning
	ProviderID        *int
	ExitIDs           []int
	StartedAt         *time.Time
	CompletedAt       *time.Time
	CreatedAt         time.Time
	CreatedBy         *string
}

// ImportError represents an error during import
type ImportError struct {
	FileName string `json:"file_name"`
	Error    string `json:"error"`
	Line     *int   `json:"line,omitempty"`
}

// ImportWarning represents a warning during import
type ImportWarning struct {
	FileName string `json:"file_name"`
	Warning  string `json:"warning"`
}

// OverlayImportJobRepository defines the interface for import job persistence
type OverlayImportJobRepository interface {
	// Create creates a new import job
	Create(ctx context.Context, job *OverlayImportJob) error

	// GetByID retrieves an import job by ID
	GetByID(ctx context.Context, id int) (*OverlayImportJob, error)

	// GetByJobID retrieves an import job by UUID
	GetByJobID(ctx context.Context, jobID uuid.UUID) (*OverlayImportJob, error)

	// GetByAgentID retrieves all import jobs for an agent
	GetByAgentID(ctx context.Context, agentID string) ([]*OverlayImportJob, error)

	// GetPending retrieves all pending jobs
	GetPending(ctx context.Context) ([]*OverlayImportJob, error)

	// GetProcessing retrieves all currently processing jobs
	GetProcessing(ctx context.Context) ([]*OverlayImportJob, error)

	// Update updates an existing import job
	Update(ctx context.Context, job *OverlayImportJob) error

	// UpdateStatus updates only the status
	UpdateStatus(ctx context.Context, id int, status string) error

	// UpdateProgress updates processing progress
	UpdateProgress(ctx context.Context, id int, processed, successful, failed, skipped int) error

	// SetStarted marks job as started
	SetStarted(ctx context.Context, id int) error

	// SetCompleted marks job as completed
	SetCompleted(ctx context.Context, id int, providerID *int, exitIDs []int) error

	// SetFailed marks job as failed
	SetFailed(ctx context.Context, id int, errors []ImportError) error

	// AddError adds an error to the job
	AddError(ctx context.Context, id int, err ImportError) error

	// AddWarning adds a warning to the job
	AddWarning(ctx context.Context, id int, warn ImportWarning) error

	// Delete deletes an import job
	Delete(ctx context.Context, id int) error

	// DeleteOld deletes jobs older than specified duration
	DeleteOld(ctx context.Context, olderThan time.Duration) (int, error)
}
