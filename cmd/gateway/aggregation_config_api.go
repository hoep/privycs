package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// AggregationConfig represents the aggregation worker configuration
type AggregationConfig struct {
	ID                     int       `json:"id"`
	Enabled                bool      `json:"enabled"`
	Timeseries1MinInterval int       `json:"timeseries_1min_interval_minutes"`
	OneMin5MinInterval     int       `json:"one_min_5min_interval_minutes"`
	FiveMinHourlyInterval  int       `json:"five_min_hourly_interval_minutes"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
	UpdatedBy              string    `json:"updated_by"`
	ChangeReason           string    `json:"change_reason"`
}

// GetAggregationConfig returns the active aggregation configuration
func (gw *Gateway) GetAggregationConfig(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := gw.dbManager.GetDB()

	query := `
		SELECT
			id, enabled,
			timeseries_1min_interval_minutes,
			one_min_5min_interval_minutes,
			five_min_hourly_interval_minutes,
			created_at, updated_at,
			COALESCE(updated_by, '') as updated_by,
			COALESCE(change_reason, '') as change_reason
		FROM data_retention_aggregation_config
		ORDER BY created_at DESC
		LIMIT 1
	`

	var config AggregationConfig
	err := db.QueryRowContext(ctx, query).Scan(
		&config.ID,
		&config.Enabled,
		&config.Timeseries1MinInterval,
		&config.OneMin5MinInterval,
		&config.FiveMinHourlyInterval,
		&config.CreatedAt,
		&config.UpdatedAt,
		&config.UpdatedBy,
		&config.ChangeReason,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// No config exists, return default
			config = AggregationConfig{
				Enabled:                false,
				Timeseries1MinInterval: 2,
				OneMin5MinInterval:     5,
				FiveMinHourlyInterval:  60,
			}
		} else {
			logger.Error("Failed to get aggregation config: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to get aggregation config", nil)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(config)
}

// UpdateAggregationConfigRequest represents the request to update aggregation config
type UpdateAggregationConfigRequest struct {
	Enabled                bool   `json:"enabled"`
	Timeseries1MinInterval int    `json:"timeseries_1min_interval_minutes"`
	OneMin5MinInterval     int    `json:"one_min_5min_interval_minutes"`
	FiveMinHourlyInterval  int    `json:"five_min_hourly_interval_minutes"`
	UpdatedBy              string `json:"updated_by"`
	ChangeReason           string `json:"change_reason"`
}

// UpdateAggregationConfig updates the aggregation worker configuration
func (gw *Gateway) UpdateAggregationConfig(w http.ResponseWriter, r *http.Request) {
	var req UpdateAggregationConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate intervals
	if req.Timeseries1MinInterval < 1 || req.Timeseries1MinInterval > 60 {
		respondWithError(w, http.StatusBadRequest, "Timeseries→1min interval must be between 1 and 60 minutes", nil)
		return
	}
	if req.OneMin5MinInterval < 1 || req.OneMin5MinInterval > 60 {
		respondWithError(w, http.StatusBadRequest, "1min→5min interval must be between 1 and 60 minutes", nil)
		return
	}
	if req.FiveMinHourlyInterval < 1 || req.FiveMinHourlyInterval > 1440 {
		respondWithError(w, http.StatusBadRequest, "5min→hourly interval must be between 1 and 1440 minutes", nil)
		return
	}

	ctx := r.Context()
	db := gw.dbManager.GetDB()

	// Start transaction
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("Failed to start transaction: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}
	defer tx.Rollback()

	// Disable old configurations
	_, err = tx.ExecContext(ctx, "UPDATE data_retention_aggregation_config SET enabled = false WHERE enabled = true")
	if err != nil {
		logger.Error("Failed to disable old config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}

	// Insert new configuration
	query := `
		INSERT INTO data_retention_aggregation_config (
			enabled,
			timeseries_1min_interval_minutes,
			one_min_5min_interval_minutes,
			five_min_hourly_interval_minutes,
			updated_by,
			change_reason
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`

	var config AggregationConfig
	err = tx.QueryRowContext(ctx, query,
		req.Enabled,
		req.Timeseries1MinInterval,
		req.OneMin5MinInterval,
		req.FiveMinHourlyInterval,
		req.UpdatedBy,
		req.ChangeReason,
	).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)

	if err != nil {
		logger.Error("Failed to insert new config: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		logger.Error("Failed to commit transaction: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update configuration", nil)
		return
	}

	// Populate response
	config.Enabled = req.Enabled
	config.Timeseries1MinInterval = req.Timeseries1MinInterval
	config.OneMin5MinInterval = req.OneMin5MinInterval
	config.FiveMinHourlyInterval = req.FiveMinHourlyInterval
	config.UpdatedBy = req.UpdatedBy
	config.ChangeReason = req.ChangeReason

	logger.Info("Aggregation config updated: enabled=%v, intervals=[%dm, %dm, %dm]",
		config.Enabled, config.Timeseries1MinInterval, config.OneMin5MinInterval, config.FiveMinHourlyInterval)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(config)
}

// GetAggregationConfigHistory returns the configuration change history
func (gw *Gateway) GetAggregationConfigHistory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := gw.dbManager.GetDB()

	query := `
		SELECT
			id, enabled,
			timeseries_1min_interval_minutes,
			one_min_5min_interval_minutes,
			five_min_hourly_interval_minutes,
			created_at, updated_at,
			COALESCE(updated_by, '') as updated_by,
			COALESCE(change_reason, '') as change_reason
		FROM data_retention_aggregation_config
		ORDER BY created_at DESC
		LIMIT 50
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		logger.Error("Failed to get aggregation config history: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get configuration history", nil)
		return
	}
	defer rows.Close()

	configs := []AggregationConfig{}
	for rows.Next() {
		var config AggregationConfig
		err := rows.Scan(
			&config.ID,
			&config.Enabled,
			&config.Timeseries1MinInterval,
			&config.OneMin5MinInterval,
			&config.FiveMinHourlyInterval,
			&config.CreatedAt,
			&config.UpdatedAt,
			&config.UpdatedBy,
			&config.ChangeReason,
		)
		if err != nil {
			logger.Error("Failed to scan config row: %v", err)
			continue
		}
		configs = append(configs, config)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get aggregation config history: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get configuration history", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"history": configs,
	})
}
