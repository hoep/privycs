package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// RetentionPolicyAPIHandler handles data retention policy management
type RetentionPolicyAPIHandler struct {
	getDB func() *sql.DB
}

// NewRetentionPolicyAPIHandler creates a new handler
func NewRetentionPolicyAPIHandler(getDB func() *sql.DB) *RetentionPolicyAPIHandler {
	return &RetentionPolicyAPIHandler{getDB: getDB}
}

// RetentionPolicy represents a data retention configuration
type RetentionPolicy struct {
	ID              int        `json:"id"`
	TableName       string     `json:"table_name"`
	RetentionDays   int        `json:"retention_days"`
	AggregationTier string     `json:"aggregation_tier"`
	Enabled         bool       `json:"enabled"`
	Description     string     `json:"description"`
	LastCleanupAt   *time.Time `json:"last_cleanup_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// StorageUsage represents database storage usage statistics
type StorageUsage struct {
	SchemaName   string `json:"schema_name"`
	TableName    string `json:"table_name"`
	TotalSize    string `json:"total_size"`
	TotalBytes   int64  `json:"total_bytes"`
	TableSize    string `json:"table_size"`
	TableBytes   int64  `json:"table_bytes"`
	IndexesSize  string `json:"indexes_size"`
	IndexesBytes int64  `json:"indexes_bytes"`
}

// RetentionCompliance represents retention policy compliance status
type RetentionCompliance struct {
	TableName         string     `json:"table_name"`
	RetentionDays     int        `json:"retention_days"`
	AggregationTier   string     `json:"aggregation_tier"`
	TotalRows         int64      `json:"total_rows"`
	RowsToCleanup     int64      `json:"rows_to_cleanup"`
	CleanupPercentage float64    `json:"cleanup_percentage"`
	OldestRecord      *time.Time `json:"oldest_record,omitempty"`
	NewestRecord      *time.Time `json:"newest_record,omitempty"`
	LastCleanupAt     *time.Time `json:"last_cleanup_at,omitempty"`
	Enabled           bool       `json:"enabled"`
}

// StorageOverview provides high-level storage statistics
type StorageOverview struct {
	TotalDatabaseSize      string                `json:"total_database_size"`
	TotalDatabaseBytes     int64                 `json:"total_database_bytes"`
	TotalTables            int                   `json:"total_tables"`
	TimeSeriesTables       int                   `json:"timeseries_tables"`
	TopTablesBySize        []StorageUsage        `json:"top_tables_by_size"`
	RetentionCompliance    []RetentionCompliance `json:"retention_compliance"`
	CleanupOpportunityRows int64                 `json:"cleanup_opportunity_rows"`
	CleanupOpportunitySize string                `json:"cleanup_opportunity_size"`
}

// HandleGetRetentionPolicies returns all retention policies
func (h *RetentionPolicyAPIHandler) HandleGetRetentionPolicies(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()

	query := `
		SELECT
			id,
			table_name,
			retention_days,
			aggregation_tier,
			enabled,
			COALESCE(description, ''),
			last_cleanup_at,
			created_at,
			updated_at
		FROM data_retention_policies
		ORDER BY
			CASE aggregation_tier
				WHEN 'raw' THEN 1
				WHEN '1min' THEN 2
				WHEN '5min' THEN 3
				WHEN 'hourly' THEN 4
				WHEN 'daily' THEN 5
				WHEN 'weekly' THEN 6
				WHEN 'monthly' THEN 7
			END,
			table_name ASC
	`

	rows, err := db.QueryContext(r.Context(), query)
	if err != nil {
		log.Printf("[ERROR] Failed to query retention policies: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve retention policies", nil)
		return
	}
	defer rows.Close()

	policies := []RetentionPolicy{}
	for rows.Next() {
		var policy RetentionPolicy
		err := rows.Scan(
			&policy.ID,
			&policy.TableName,
			&policy.RetentionDays,
			&policy.AggregationTier,
			&policy.Enabled,
			&policy.Description,
			&policy.LastCleanupAt,
			&policy.CreatedAt,
			&policy.UpdatedAt,
		)
		if err != nil {
			log.Printf("[WARNING] Failed to scan retention policy row: %v", err)
			continue
		}
		policies = append(policies, policy)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(policies); err != nil {
		log.Printf("[ERROR] Failed to encode retention policies: %v", err)
	}
}

// HandleUpdateRetentionPolicy updates a retention policy
func (h *RetentionPolicyAPIHandler) HandleUpdateRetentionPolicy(w http.ResponseWriter, r *http.Request) {
	var policy RetentionPolicy
	if err := json.NewDecoder(r.Body).Decode(&policy); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validation
	if policy.RetentionDays < 1 {
		respondWithError(w, http.StatusBadRequest, "retention_days must be greater than 0", nil)
		return
	}

	validTiers := map[string]bool{"raw": true, "1min": true, "5min": true, "hourly": true, "daily": true, "weekly": true, "monthly": true}
	if !validTiers[policy.AggregationTier] {
		respondWithError(w, http.StatusBadRequest, "invalid aggregation_tier", nil)
		return
	}

	db := h.getDB()

	query := `
		UPDATE data_retention_policies
		SET
			retention_days = $1,
			enabled = $2,
			description = $3,
			updated_at = NOW()
		WHERE table_name = $4
		RETURNING id, created_at, updated_at
	`

	err := db.QueryRowContext(r.Context(), query,
		policy.RetentionDays,
		policy.Enabled,
		policy.Description,
		policy.TableName,
	).Scan(&policy.ID, &policy.CreatedAt, &policy.UpdatedAt)

	if err != nil {
		log.Printf("[ERROR] Failed to update retention policy for %s: %v", policy.TableName, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update retention policy", nil)
		return
	}

	log.Printf("[INFO] Updated retention policy for %s: %d days (enabled: %v)", policy.TableName, policy.RetentionDays, policy.Enabled)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(policy); err != nil {
		log.Printf("[ERROR] Failed to encode updated policy: %v", err)
	}
}

// HandleGetStorageUsage returns database storage usage statistics
func (h *RetentionPolicyAPIHandler) HandleGetStorageUsage(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()

	query := `
		SELECT
			schemaname,
			tablename,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)),
			pg_total_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)),
			pg_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)),
			(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename))
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC
		LIMIT 50
	`

	rows, err := db.QueryContext(r.Context(), query)
	if err != nil {
		log.Printf("[ERROR] Failed to query storage usage: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve storage usage", nil)
		return
	}
	defer rows.Close()

	usage := []StorageUsage{}
	for rows.Next() {
		var u StorageUsage
		err := rows.Scan(
			&u.SchemaName,
			&u.TableName,
			&u.TotalSize,
			&u.TotalBytes,
			&u.TableSize,
			&u.TableBytes,
			&u.IndexesSize,
			&u.IndexesBytes,
		)
		if err != nil {
			log.Printf("[WARNING] Failed to scan storage usage row: %v", err)
			continue
		}
		usage = append(usage, u)
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(usage); err != nil {
		log.Printf("[ERROR] Failed to encode storage usage: %v", err)
	}
}

// HandleGetStorageOverview returns comprehensive storage statistics
func (h *RetentionPolicyAPIHandler) HandleGetStorageOverview(w http.ResponseWriter, r *http.Request) {
	db := h.getDB()

	overview := StorageOverview{}

	// Get total database size
	var totalSize string
	var totalBytes int64
	err := db.QueryRowContext(r.Context(), `SELECT pg_size_pretty(pg_database_size(current_database())), pg_database_size(current_database())`).Scan(&totalSize, &totalBytes)
	if err != nil {
		log.Printf("[ERROR] Failed to get database size: %v", err)
	} else {
		overview.TotalDatabaseSize = totalSize
		overview.TotalDatabaseBytes = totalBytes
	}

	// Get table counts
	err = db.QueryRowContext(r.Context(), `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE tablename LIKE '%_timeseries' OR tablename LIKE '%_1min' OR tablename LIKE '%_5min' OR tablename LIKE '%_hourly' OR tablename LIKE '%_daily')
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
	`).Scan(&overview.TotalTables, &overview.TimeSeriesTables)
	if err != nil {
		log.Printf("[ERROR] Failed to get table counts: %v", err)
	}

	// Get top 10 tables by size
	rows, err := db.QueryContext(r.Context(), `
		SELECT
			schemaname,
			tablename,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)),
			pg_total_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)),
			pg_relation_size(schemaname||'.'||tablename),
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename)),
			(pg_total_relation_size(schemaname||'.'||tablename) - pg_relation_size(schemaname||'.'||tablename))
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC
		LIMIT 10
	`)
	if err != nil {
		log.Printf("[ERROR] Failed to query top tables: %v", err)
	} else {
		defer rows.Close()
		for rows.Next() {
			var u StorageUsage
			_ = rows.Scan(&u.SchemaName, &u.TableName, &u.TotalSize, &u.TotalBytes, &u.TableSize, &u.TableBytes, &u.IndexesSize, &u.IndexesBytes)
			overview.TopTablesBySize = append(overview.TopTablesBySize, u)
		}
	}

	// Get retention compliance
	log.Printf("[DEBUG] Querying v_retention_policy_compliance view...")
	complianceRows, err := db.QueryContext(r.Context(), `
		SELECT
			table_name,
			retention_days,
			aggregation_tier,
			total_rows,
			rows_to_cleanup,
			cleanup_percentage,
			oldest_record,
			newest_record,
			last_cleanup_at,
			enabled
		FROM v_retention_policy_compliance
		ORDER BY rows_to_cleanup DESC
	`)
	if err != nil {
		log.Printf("[ERROR] Failed to query retention compliance: %v", err)
	} else {
		log.Printf("[DEBUG] Retention compliance query successful, processing rows...")
		rowCount := 0
		defer complianceRows.Close()
		for complianceRows.Next() {
			var c RetentionCompliance
			err := complianceRows.Scan(
				&c.TableName,
				&c.RetentionDays,
				&c.AggregationTier,
				&c.TotalRows,
				&c.RowsToCleanup,
				&c.CleanupPercentage,
				&c.OldestRecord,
				&c.NewestRecord,
				&c.LastCleanupAt,
				&c.Enabled,
			)
			if err != nil {
				log.Printf("[ERROR] Failed to scan retention compliance row: %v", err)
				continue
			}
			rowCount++
			log.Printf("[DEBUG] Scanned row %d: %s (%s, %d rows)", rowCount, c.TableName, c.AggregationTier, c.TotalRows)
			overview.RetentionCompliance = append(overview.RetentionCompliance, c)
			overview.CleanupOpportunityRows += c.RowsToCleanup
		}
		log.Printf("[DEBUG] Total retention compliance rows processed: %d", rowCount)
	}

	// Estimate cleanup size (rough calculation based on average row size)
	if overview.CleanupOpportunityRows > 0 {
		// Assume average 500 bytes per row for estimation
		estimatedBytes := overview.CleanupOpportunityRows * 500
		if estimatedBytes > 1024*1024*1024 {
			overview.CleanupOpportunitySize = fmt.Sprintf("~%.1f GB", float64(estimatedBytes)/(1024*1024*1024))
		} else if estimatedBytes > 1024*1024 {
			overview.CleanupOpportunitySize = fmt.Sprintf("~%.1f MB", float64(estimatedBytes)/(1024*1024))
		} else if estimatedBytes > 1024 {
			overview.CleanupOpportunitySize = fmt.Sprintf("~%.1f KB", float64(estimatedBytes)/1024)
		} else {
			overview.CleanupOpportunitySize = fmt.Sprintf("%d bytes", estimatedBytes)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(overview); err != nil {
		log.Printf("[ERROR] Failed to encode storage overview: %v", err)
	}
}
