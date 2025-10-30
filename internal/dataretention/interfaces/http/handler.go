// Package http provides HTTP handlers for data retention API endpoints.
//
// COMPLIANCE: CLAUDE.md - Clean Architecture
// - Presentation layer implementation
// - Depends on application/use cases layer
// - HTTP-specific concerns isolated here
package http

import (
	"github.com/hoep/privycs/internal/dataretention/application/usecases"
)

// RetentionHandler handles HTTP requests for data retention configuration.
//
// ARCHITECTURE:
// - HTTP layer implementation (Presentation)
// - Delegates business logic to Use Cases
// - Marshals/unmarshals JSON
// - Handles HTTP status codes
type RetentionHandler struct {
	getActiveConfigUC    *usecases.GetActiveConfigUseCase
	applyPresetUC        *usecases.ApplyPresetUseCase
	updateConfigUC       *usecases.UpdateRetentionConfigUseCase
	getStorageStatusUC   *usecases.GetStorageStatusUseCase
	triggerAggregationUC *usecases.TriggerAggregationUseCase
}

// NewRetentionHandler creates a new HTTP handler.
//
// Parameters:
//   - All use cases required for retention management
//
// Returns:
//   - *RetentionHandler: Configured HTTP handler
func NewRetentionHandler(
	getActiveConfig *usecases.GetActiveConfigUseCase,
	applyPreset *usecases.ApplyPresetUseCase,
	updateConfig *usecases.UpdateRetentionConfigUseCase,
	getStorageStatus *usecases.GetStorageStatusUseCase,
	triggerAggregation *usecases.TriggerAggregationUseCase,
) *RetentionHandler {
	return &RetentionHandler{
		getActiveConfigUC:    getActiveConfig,
		applyPresetUC:        applyPreset,
		updateConfigUC:       updateConfig,
		getStorageStatusUC:   getStorageStatus,
		triggerAggregationUC: triggerAggregation,
	}
}
