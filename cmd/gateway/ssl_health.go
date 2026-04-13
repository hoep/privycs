package main

import (
	"context"
	"fmt"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/security"
)

// GetHealthDashboard returns SSL health dashboard data

func (h *SSLAPIHandler) GetHealthDashboard(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT domain, auto_renewal, renewal_threshold, certificate_id,
		       is_valid, days_until_expiry, expires_at, issuer, certificate_status,
		       deployed_services, renewals_last_30_days, last_config_update, last_validated
		FROM ssl_dashboard
	`

	rows, err := h.getDB().QueryContext(r.Context(), query)
	if err != nil {
		logger.Info("Error fetching SSL dashboard: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	var dashboard []map[string]interface{}
	for rows.Next() {
		var item struct {
			Domain             string     `json:"domain"`
			AutoRenewal        bool       `json:"autoRenewal"`
			RenewalThreshold   int        `json:"renewalThreshold"`
			CertificateID      *int       `json:"certificateId"`
			IsValid            *bool      `json:"isValid"`
			DaysUntilExpiry    *int       `json:"daysUntilExpiry"`
			ExpiresAt          *time.Time `json:"expiresAt"`
			Issuer             *string    `json:"issuer"`
			CertificateStatus  string     `json:"certificateStatus"`
			DeployedServices   int        `json:"deployedServices"`
			RenewalsLast30Days int        `json:"renewalsLast30Days"`
			LastConfigUpdate   time.Time  `json:"lastConfigUpdate"`
			LastValidated      *time.Time `json:"lastValidated"`
		}

		err := rows.Scan(&item.Domain, &item.AutoRenewal, &item.RenewalThreshold,
			&item.CertificateID, &item.IsValid, &item.DaysUntilExpiry, &item.ExpiresAt,
			&item.Issuer, &item.CertificateStatus, &item.DeployedServices,
			&item.RenewalsLast30Days, &item.LastConfigUpdate, &item.LastValidated)
		if err != nil {
			continue
		}

		dashboard = append(dashboard, map[string]interface{}{
			"domain":             item.Domain,
			"autoRenewal":        item.AutoRenewal,
			"renewalThreshold":   item.RenewalThreshold,
			"certificateId":      item.CertificateID,
			"isValid":            item.IsValid,
			"daysUntilExpiry":    item.DaysUntilExpiry,
			"expiresAt":          item.ExpiresAt,
			"issuer":             item.Issuer,
			"certificateStatus":  item.CertificateStatus,
			"deployedServices":   item.DeployedServices,
			"renewalsLast30Days": item.RenewalsLast30Days,
			"lastConfigUpdate":   item.LastConfigUpdate,
			"lastValidated":      item.LastValidated,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, dashboard)
}

// GetHealthMetrics returns SSL health metrics
func (h *SSLAPIHandler) GetHealthMetrics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]
	timeRange := r.URL.Query().Get("timeRange")
	if timeRange == "" {
		timeRange = "24h"
	}

	var interval string
	switch timeRange {
	case "1h":
		interval = "1 hour"
	case "24h":
		interval = "24 hours"
	case "7d":
		interval = "7 days"
	case "30d":
		interval = "30 days"
	default:
		interval = "24 hours"
	}

	query := `
		SELECT metric_name, metric_value, metric_unit, metric_status, check_timestamp
		FROM ssl_health_metrics
		WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
		  AND check_timestamp > CURRENT_TIMESTAMP - INTERVAL '%s'
		ORDER BY check_timestamp DESC
	`

	rows, err := h.getDB().QueryContext(r.Context(), fmt.Sprintf(query, interval), domain)
	if err != nil {
		logger.Info("Error fetching health metrics: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Internal server error", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			// Failed to close rows
		}
	}()

	metrics := []map[string]interface{}{}
	for rows.Next() {
		var metric struct {
			Name      string    `json:"name"`
			Value     float64   `json:"value"`
			Unit      string    `json:"unit"`
			Status    string    `json:"status"`
			Timestamp time.Time `json:"timestamp"`
		}

		err := rows.Scan(&metric.Name, &metric.Value, &metric.Unit,
			&metric.Status, &metric.Timestamp)
		if err != nil {
			continue
		}

		metrics = append(metrics, map[string]interface{}{
			"name":      metric.Name,
			"value":     metric.Value,
			"unit":      metric.Unit,
			"status":    metric.Status,
			"timestamp": metric.Timestamp,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, metrics)
}

// RunHealthCheck runs a health check for SSL configuration
func (h *SSLAPIHandler) RunHealthCheck(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	// Run health check script using dynamic path
	config, _ := loadPrivycsConfig()
	scriptPath := config.SSL.Scripts.HealthMonitor

	// Validate command and path
	if err := security.ValidateCommand("bash"); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Command validation failed", err)
		return
	}

	if err := security.ValidatePathWithBase(scriptPath, config.SSL.ScriptsPath); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid script path", nil)
		return
	}

	bashArgs := []string{scriptPath}
	if err := security.ValidateArguments(bashArgs); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Argument validation failed", nil)
		return
	}

	cmd := exec.Command("bash", bashArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PRIVYCS_DOMAIN=%s", domain),
	)

	output, err := cmd.CombinedOutput()

	success := err == nil
	status := "healthy"
	if !success {
		status = "critical"
	}

	// Store health metrics
	h.storeHealthMetric(domain, "health_check", 1.0, "boolean", status)

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, map[string]interface{}{
		"success": success,
		"status":  status,
		"output":  string(output),
	})
}

func (h *SSLAPIHandler) storeHealthMetric(domain, metricName string, metricValue float64, metricUnit, metricStatus string) {
	configID := h.getConfigID(domain)
	if configID == 0 {
		return
	}

	query := `
		INSERT INTO ssl_health_metrics (
			configuration_id, metric_name, metric_value, metric_unit, metric_status
		) VALUES ($1, $2, $3, $4, $5)
	`

	_, _ = h.getDB().ExecContext(context.Background(), query, configID, metricName, metricValue, metricUnit, metricStatus)
}
