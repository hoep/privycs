// Package http provides HTTP routing for data retention API.
package http

import (
	"net/http"
)

// RegisterRoutes registers all data retention HTTP routes.
//
// ROUTES:
//   - GET    /api/v1/data-retention/config       - Get active configuration
//   - PUT    /api/v1/data-retention/config       - Update configuration
//   - POST   /api/v1/data-retention/preset       - Apply preset
//   - GET    /api/v1/data-retention/presets      - List available presets
//   - GET    /api/v1/data-retention/status       - Get storage status
//   - POST   /api/v1/data-retention/aggregate    - Trigger aggregation
//
// Parameters:
//   - mux: HTTP multiplexer to register routes on
//   - handler: Retention handler with use cases
func RegisterRoutes(mux *http.ServeMux, handler *RetentionHandler) {
	mux.HandleFunc("/api/v1/data-retention/config", handler.GetActiveConfig)
	mux.HandleFunc("/api/v1/data-retention/config/update", handler.UpdateConfig)
	mux.HandleFunc("/api/v1/data-retention/preset", handler.ApplyPreset)
	mux.HandleFunc("/api/v1/data-retention/presets", handler.GetPresetList)
	mux.HandleFunc("/api/v1/data-retention/status", handler.GetStorageStatus)
	mux.HandleFunc("/api/v1/data-retention/aggregate", handler.TriggerAggregation)
}
