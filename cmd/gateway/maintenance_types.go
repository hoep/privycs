package main

import "time"

// WorkerStatus represents the health status of the AggregationWorker
type WorkerStatus struct {
	Enabled           bool                `json:"enabled"`
	LastChecked       time.Time           `json:"last_checked"`
	Configuration     WorkerConfiguration `json:"configuration"`
	TierStatuses      []TierStatus        `json:"tier_statuses"`
	OverallHealth     string              `json:"overall_health"` // "healthy", "degraded", "critical"
	RecommendedAction string              `json:"recommended_action,omitempty"`
}

type WorkerConfiguration struct {
	Timeseries1MinInterval int `json:"timeseries_1min_interval_minutes"`
	OneMin5MinInterval     int `json:"one_min_5min_interval_minutes"`
	FiveMinHourlyInterval  int `json:"five_min_hourly_interval_minutes"`
	DailyInterval          int `json:"daily_interval_hours"` // Always 24
}

type TierStatus struct {
	TierName          string    `json:"tier_name"`
	SourceTable       string    `json:"source_table"`
	TargetTable       string    `json:"target_table"`
	LastAggregation   time.Time `json:"last_aggregation"`
	ExpectedInterval  string    `json:"expected_interval"`
	TimeSinceLastRun  string    `json:"time_since_last_run"`
	Status            string    `json:"status"` // "healthy", "warning", "critical"
	DataCompleteness  float64   `json:"data_completeness_percent"`
	MissingDataPoints int       `json:"missing_data_points"`
}

// AggregationCompleteness represents gap analysis for all aggregation tables
type AggregationCompleteness struct {
	CheckedAt     time.Time               `json:"checked_at"`
	OverallHealth string                  `json:"overall_health"`
	Tables        []TableCompletenessInfo `json:"tables"`
}

type TableCompletenessInfo struct {
	TableName           string    `json:"table_name"`
	Granularity         string    `json:"granularity"`
	ExpectedDataPoints  int       `json:"expected_data_points"`
	ActualDataPoints    int       `json:"actual_data_points"`
	CompletenessPercent float64   `json:"completeness_percent"`
	FirstDataPoint      time.Time `json:"first_data_point"`
	LastDataPoint       time.Time `json:"last_data_point"`
	Gaps                []DataGap `json:"gaps"`
	Status              string    `json:"status"`
}

type DataGap struct {
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	MissingPoints    int       `json:"missing_points"`
	Duration         string    `json:"duration"`
	HasSourceData    bool      `json:"has_source_data"`     // True if raw data exists in source table
	SourceDataPoints int       `json:"source_data_points"`  // Number of data points in source table during gap
	IsBackfillable   bool      `json:"is_backfillable"`     // True if gap can be backfilled (has source data)
	GapReason        string    `json:"gap_reason"`          // "no_source_data", "aggregation_failed", "unknown"
}

type BackfillRequest struct {
	TableName string    `json:"table_name"`
	StartDate time.Time `json:"start_date"` // Used for general backfill
	EndDate   time.Time `json:"end_date"`   // Used for general backfill
	Force     bool      `json:"force"`      // Force re-aggregation of existing data
}

// GapBackfillRequest for backfilling a specific gap
type GapBackfillRequest struct {
	TableName string    `json:"table_name"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

type BackfillResponse struct {
	Success         bool      `json:"success"`
	TableName       string    `json:"table_name"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	RowsAggregated  int64     `json:"rows_aggregated"`
	ExecutionTimeMs float64   `json:"execution_time_ms"`
	Message         string    `json:"message"`
	Error           string    `json:"error,omitempty"`
}
