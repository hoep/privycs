package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

// DatabaseManager handles all database operations
type DatabaseManager struct {
	db *sql.DB
}

// NewDatabaseManager creates a new database manager
func NewDatabaseManager(connectionString string) (*DatabaseManager, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("Connected to PostgreSQL database")
	return &DatabaseManager{db: db}, nil
}

// WriteNetworkMetrics writes network metrics to database
func (dm *DatabaseManager) WriteNetworkMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	tx, err := dm.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO network_metrics_timeseries 
		(timestamp, server_id, interface_name, bytes_received, bytes_sent, 
		 packets_received, packets_sent, errors_in, errors_out, drop_in, drop_out)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "network" {
			continue
		}

		_, err = stmt.Exec(
			metric.Timestamp,
			agentID,
			metric.Data["interface_name"],
			metric.Data["bytes_received"],
			metric.Data["bytes_sent"],
			metric.Data["packets_received"],
			metric.Data["packets_sent"],
			metric.Data["errors_in"],
			metric.Data["errors_out"],
			metric.Data["drop_in"],
			metric.Data["drop_out"],
		)
		if err != nil {
			log.Printf("Failed to insert network metric: %v", err)
		}
	}

	return tx.Commit()
}

// WriteSystemMetrics writes system metrics to database
func (dm *DatabaseManager) WriteSystemMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	tx, err := dm.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO system_metrics_timeseries 
		(timestamp, server_id, cpu_usage, memory_usage, memory_total, 
		 disk_usage, disk_total, load_average, process_count, uptime_seconds)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, metric := range metrics {
		if metric.Data["metric_type"] != "system" {
			continue
		}

		_, err = stmt.Exec(
			metric.Timestamp,
			agentID,
			metric.Data["cpu_usage"],
			metric.Data["memory_usage"],
			metric.Data["memory_total"],
			metric.Data["disk_usage"],
			metric.Data["disk_total"],
			metric.Data["load_average"],
			metric.Data["process_count"],
			metric.Data["uptime_seconds"],
		)
		if err != nil {
			log.Printf("Failed to insert system metric: %v", err)
		}
	}

	return tx.Commit()
}

// GetLatestMetrics retrieves latest metrics from database
func (dm *DatabaseManager) GetLatestMetrics(agentID string, limit int) ([]map[string]interface{}, error) {
	query := `
		SELECT timestamp, server_id, cpu_usage, memory_usage, memory_total, 
		       disk_usage, disk_total, load_average, process_count, uptime_seconds
		FROM system_metrics_timeseries
		WHERE ($1 = '' OR server_id = $1)
		ORDER BY timestamp DESC
		LIMIT $2
	`

	rows, err := dm.db.Query(query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	metrics := make([]map[string]interface{}, 0)
	for rows.Next() {
		var timestamp time.Time
		var serverID string
		var cpuUsage, memoryUsage, diskUsage, loadAverage float64
		var memoryTotal, diskTotal, uptimeSeconds int64
		var processCount int

		err := rows.Scan(&timestamp, &serverID, &cpuUsage, &memoryUsage,
			&memoryTotal, &diskUsage, &diskTotal, &loadAverage,
			&processCount, &uptimeSeconds)
		if err != nil {
			continue
		}

		metrics = append(metrics, map[string]interface{}{
			"timestamp":      timestamp,
			"server_id":      serverID,
			"cpu_usage":      cpuUsage,
			"memory_usage":   memoryUsage,
			"memory_total":   memoryTotal,
			"disk_usage":     diskUsage,
			"disk_total":     diskTotal,
			"load_average":   loadAverage,
			"process_count":  processCount,
			"uptime_seconds": uptimeSeconds,
		})
	}

	return metrics, nil
}

// StoreAgentLog stores agent log messages
func (dm *DatabaseManager) StoreAgentLog(agentID string, level string, message string) error {
	query := `
		INSERT INTO agent_logs (timestamp, agent_id, level, message)
		VALUES (NOW(), $1, $2, $3)
	`
	_, err := dm.db.Exec(query, agentID, level, message)
	return err
}

// Close closes the database connection
func (dm *DatabaseManager) Close() error {
	if dm.db != nil {
		return dm.db.Close()
	}
	return nil
}

// HealthCheck performs a database health check
func (dm *DatabaseManager) HealthCheck() bool {
	return dm.db.Ping() == nil
}