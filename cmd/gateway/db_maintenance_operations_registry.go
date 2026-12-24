package main

import (
	"fmt"
	"sync"
	"time"
)

// ============================================================================
// GLOBAL MAINTENANCE OPERATION TRACKER
// ============================================================================
// Tracks running maintenance operations so status persists across page reloads

var (
	runningOperations = make(map[string]*RunningOperation)
	operationsMutex   sync.RWMutex
)

// RunningOperation tracks a long-running maintenance operation
type RunningOperation struct {
	ID          string    `json:"id"`
	Operation   string    `json:"operation"`
	TableName   string    `json:"table_name,omitempty"`
	Status      string    `json:"status"` // "running", "completed", "failed"
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	Progress    string    `json:"progress,omitempty"`
	Message     string    `json:"message,omitempty"`
	Error       string    `json:"error,omitempty"`
}

// setOperationRunning marks an operation as running
func setOperationRunning(opType, tableName string) string {
	operationsMutex.Lock()
	defer operationsMutex.Unlock()

	id := fmt.Sprintf("%s-%d", opType, time.Now().UnixNano())
	runningOperations[opType] = &RunningOperation{
		ID:        id,
		Operation: opType,
		TableName: tableName,
		Status:    "running",
		StartedAt: time.Now(),
		Progress:  "Starting...",
	}
	return id
}

// setOperationCompleted marks an operation as completed
func setOperationCompleted(opType string, success bool, message, errMsg string) {
	operationsMutex.Lock()
	defer operationsMutex.Unlock()

	if op, exists := runningOperations[opType]; exists {
		if success {
			op.Status = "completed"
		} else {
			op.Status = "failed"
		}
		op.CompletedAt = time.Now()
		op.Message = message
		op.Error = errMsg
		op.Progress = ""

		// Keep completed operations for 5 minutes for UI to poll
		id := op.ID
		time.AfterFunc(5*time.Minute, func() { forgetOperation(opType, id) })
	}
}

// forgetOperation removes a finished run. A newer run of the same type stays:
// without its entry its status and the check for a second start were lost.
func forgetOperation(opType, id string) {
	operationsMutex.Lock()
	defer operationsMutex.Unlock()
	if op, ok := runningOperations[opType]; ok && op.ID == id {
		delete(runningOperations, opType)
	}
}

// getRunningOperations returns all current operations
func getRunningOperations() map[string]*RunningOperation {
	operationsMutex.RLock()
	defer operationsMutex.RUnlock()

	// Copies, not the registry's own pointers: the background operation
	// updates its entry under operationsMutex, and callers read and
	// JSON-encode the result after the lock is released (a data race).
	result := make(map[string]*RunningOperation, len(runningOperations))
	for k, v := range runningOperations {
		op := *v
		result[k] = &op
	}
	return result
}
