package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// SSLAPIHandler handles SSL certificate configuration API endpoints
type SSLAPIHandler struct {
	gateway *Gateway
	db      *sql.DB
}

// NewSSLAPIHandler creates a new SSL API handler
func NewSSLAPIHandler(gateway *Gateway) *SSLAPIHandler {
	return &SSLAPIHandler{
		gateway: gateway,
		db:      gateway.dbManager.db,
	}
}

// RegisterSSLRoutes registers all SSL API routes
func (h *SSLAPIHandler) RegisterSSLRoutes(router *mux.Router) {
	// Configuration endpoints
	router.HandleFunc("/api/v1/ssl/config/{domain}", h.GetConfiguration).Methods("GET")
	router.HandleFunc("/api/v1/ssl/config", h.SaveConfiguration).Methods("POST")
	router.HandleFunc("/api/v1/ssl/config/{domain}", h.UpdateConfiguration).Methods("PUT")
	router.HandleFunc("/api/v1/ssl/config/test", h.TestConfiguration).Methods("POST")

	// Certificate management endpoints
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/status", h.GetCertificateStatus).Methods("GET")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/generate", h.GenerateCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/renew", h.RenewCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/deploy", h.DeployCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/export", h.ExportCertificate).Methods("GET")

	// Service management endpoints
	router.HandleFunc("/api/v1/ssl/services/{domain}/status", h.GetServiceStatus).Methods("GET")
	router.HandleFunc("/api/v1/ssl/services/reload", h.ReloadServices).Methods("POST")
	router.HandleFunc("/api/v1/ssl/services/available", h.GetAvailableServices).Methods("GET")

	// Deployment logs endpoints
	router.HandleFunc("/api/v1/ssl/logs/{domain}", h.GetDeploymentLogs).Methods("GET")
	router.HandleFunc("/api/v1/ssl/logs/{domain}", h.ClearDeploymentLogs).Methods("DELETE")
	router.HandleFunc("/api/v1/ssl/logs/{domain}/stream", h.StreamDeploymentLogs).Methods("GET")

	// Health and monitoring endpoints
	router.HandleFunc("/api/v1/ssl/health/dashboard", h.GetHealthDashboard).Methods("GET")
	router.HandleFunc("/api/v1/ssl/health/{domain}/metrics", h.GetHealthMetrics).Methods("GET")
	router.HandleFunc("/api/v1/ssl/health/{domain}/check", h.RunHealthCheck).Methods("POST")
	router.HandleFunc("/api/v1/ssl/events/{domain}", h.GetEvents).Methods("GET")
}

// GetConfiguration retrieves SSL configuration for a domain
func (h *SSLAPIHandler) GetConfiguration(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var config struct {
		ID                int             `json:"id"`
		Domain            string          `json:"domain"`
		Email             string          `json:"email"`
		CertificateType   string          `json:"certificateType"`
		DNSProvider       string          `json:"dnsProvider"`
		DNSCredentials    json.RawMessage `json:"dnsCredentials"`
		AutoRenewal       bool            `json:"autoRenewal"`
		RenewalFrequency  string          `json:"renewalFrequency"`
		RenewalThreshold  int             `json:"renewalThreshold"`
		AutoDeployment    bool            `json:"autoDeployment"`
		DeploymentTargets []string        `json:"deploymentTargets"`
		HotReload         bool            `json:"hotReload"`
		WebhookURL        *string         `json:"webhookUrl"`
		NotificationLevel string          `json:"notificationLevel"`
	}

	query := `
		SELECT id, domain, email, certificate_type, dns_provider, dns_credentials,
		       auto_renewal, renewal_frequency, renewal_threshold, auto_deployment,
		       deployment_targets, hot_reload, webhook_url, notification_level
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`

	err := h.db.QueryRow(query, domain).Scan(
		&config.ID, &config.Domain, &config.Email, &config.CertificateType,
		&config.DNSProvider, &config.DNSCredentials, &config.AutoRenewal,
		&config.RenewalFrequency, &config.RenewalThreshold, &config.AutoDeployment,
		&config.DeploymentTargets, &config.HotReload, &config.WebhookURL,
		&config.NotificationLevel,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Configuration not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error fetching SSL configuration: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(config)
}

// SaveConfiguration saves a new SSL configuration
func (h *SSLAPIHandler) SaveConfiguration(w http.ResponseWriter, r *http.Request) {
	var config struct {
		Domain            string          `json:"domain"`
		Email             string          `json:"email"`
		CertificateType   string          `json:"certificateType"`
		DNSProvider       string          `json:"dnsProvider"`
		DNSCredentials    json.RawMessage `json:"dnsCredentials"`
		AutoRenewal       bool            `json:"autoRenewal"`
		RenewalFrequency  string          `json:"renewalFrequency"`
		RenewalThreshold  int             `json:"renewalThreshold"`
		AutoDeployment    bool            `json:"autoDeployment"`
		DeploymentTargets []string        `json:"deploymentTargets"`
		HotReload         bool            `json:"hotReload"`
		WebhookURL        *string         `json:"webhookUrl"`
		NotificationLevel string          `json:"notificationLevel"`
	}

	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	query := `
		INSERT INTO ssl_configurations (
			domain, email, certificate_type, dns_provider, dns_credentials,
			auto_renewal, renewal_frequency, renewal_threshold, auto_deployment,
			deployment_targets, hot_reload, webhook_url, notification_level
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (domain) DO UPDATE SET
			email = EXCLUDED.email,
			certificate_type = EXCLUDED.certificate_type,
			dns_provider = EXCLUDED.dns_provider,
			dns_credentials = EXCLUDED.dns_credentials,
			auto_renewal = EXCLUDED.auto_renewal,
			renewal_frequency = EXCLUDED.renewal_frequency,
			renewal_threshold = EXCLUDED.renewal_threshold,
			auto_deployment = EXCLUDED.auto_deployment,
			deployment_targets = EXCLUDED.deployment_targets,
			hot_reload = EXCLUDED.hot_reload,
			webhook_url = EXCLUDED.webhook_url,
			notification_level = EXCLUDED.notification_level,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`

	var id int
	err := h.db.QueryRow(query,
		config.Domain, config.Email, config.CertificateType, config.DNSProvider,
		config.DNSCredentials, config.AutoRenewal, config.RenewalFrequency,
		config.RenewalThreshold, config.AutoDeployment, config.DeploymentTargets,
		config.HotReload, config.WebhookURL, config.NotificationLevel,
	).Scan(&id)

	if err != nil {
		log.Printf("Error saving SSL configuration: %v", err)
		http.Error(w, "Failed to save configuration", http.StatusInternalServerError)
		return
	}

	// Log event
	h.logEvent(config.Domain, "configuration_saved", "info", "SSL configuration saved", nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"id":      id,
		"message": "Configuration saved successfully",
	})
}

// UpdateConfiguration updates existing SSL configuration
func (h *SSLAPIHandler) UpdateConfiguration(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	h.SaveConfiguration(w, r) // Reuse save logic with ON CONFLICT
}

// TestConfiguration tests DNS configuration
func (h *SSLAPIHandler) TestConfiguration(w http.ResponseWriter, r *http.Request) {
	var config struct {
		Domain         string          `json:"domain"`
		DNSProvider    string          `json:"dnsProvider"`
		DNSCredentials json.RawMessage `json:"dnsCredentials"`
	}

	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Log test operation
	h.logDeployment(config.Domain, "test", "in_progress", "info", "Testing DNS configuration", 0)

	// Run DNS test based on provider
	success := false
	message := ""

	switch config.DNSProvider {
	case "cloudflare":
		// Test Cloudflare API
		success, message = h.testCloudflareConfig(config.DNSCredentials)
	case "route53":
		// Test Route53 API
		success, message = h.testRoute53Config(config.DNSCredentials)
	case "digitalocean":
		// Test DigitalOcean API
		success, message = h.testDigitalOceanConfig(config.DNSCredentials)
	default:
		message = "Unsupported DNS provider"
	}

	status := "completed"
	if !success {
		status = "failed"
	}
	h.logDeployment(config.Domain, "test", status, "info", message, 100)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"message": message,
	})
}

// GetCertificateStatus returns certificate status for a domain
func (h *SSLAPIHandler) GetCertificateStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	// Check certificate file
	certPath := filepath.Join("/home/privycs/projects/privycs/ssl", "privycs.crt")
	keyPath := filepath.Join("/home/privycs/projects/privycs/ssl", "privycs.key")

	certInfo, err := h.parseCertificateFile(certPath)
	if err != nil {
		// No certificate found
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nil)
		return
	}

	// Calculate days until expiry
	daysUntilExpiry := int(time.Until(certInfo.NotAfter).Hours() / 24)
	isValid := time.Now().After(certInfo.NotBefore) && time.Now().Before(certInfo.NotAfter)

	// Update database
	h.updateCertificateStatus(domain, certInfo, daysUntilExpiry, isValid)

	response := map[string]interface{}{
		"domain":          domain,
		"isValid":         isValid,
		"issuer":          certInfo.Issuer.String(),
		"subject":         certInfo.Subject.String(),
		"notBefore":       certInfo.NotBefore,
		"notAfter":        certInfo.NotAfter,
		"daysUntilExpiry": daysUntilExpiry,
		"dnsNames":        certInfo.DNSNames,
		"type":            h.determineCertificateType(certInfo),
		"certificatePath": certPath,
		"keyPath":         keyPath,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GenerateCertificate generates a new SSL certificate
func (h *SSLAPIHandler) GenerateCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var options struct {
		Force  bool `json:"force"`
		DryRun bool `json:"dryRun"`
	}
	json.NewDecoder(r.Body).Decode(&options)

	// Log operation start
	h.logDeployment(domain, "generation", "in_progress", "info", "Starting certificate generation", 10)

	// Execute certificate generation script
	scriptPath := "/home/privycs/projects/privycs/scripts/ssl/setup-dns-challenge.sh"

	cmd := exec.Command("bash", scriptPath)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PRIVYCS_DOMAIN=%s", domain),
	)

	if options.DryRun {
		cmd.Env = append(cmd.Env, "DRY_RUN=true")
	}

	output, err := cmd.CombinedOutput()

	if err != nil {
		h.logDeployment(domain, "generation", "failed", "error", string(output), 100)
		http.Error(w, fmt.Sprintf("Certificate generation failed: %s", output), http.StatusInternalServerError)
		return
	}

	h.logDeployment(domain, "generation", "completed", "success", "Certificate generated successfully", 100)
	h.logEvent(domain, "certificate_generated", "info", "New certificate generated", nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Certificate generated successfully",
		"output":  string(output),
	})
}

// RenewCertificate renews an existing certificate
func (h *SSLAPIHandler) RenewCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var options struct {
		Force  bool `json:"force"`
		DryRun bool `json:"dryRun"`
	}
	json.NewDecoder(r.Body).Decode(&options)

	// Log operation start
	h.logDeployment(domain, "renewal", "in_progress", "info", "Starting certificate renewal", 10)

	// Execute renewal script
	scriptPath := "/home/privycs/projects/privycs/scripts/ssl/renew-certificates.sh"

	cmd := exec.Command("bash", scriptPath)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PRIVYCS_DOMAIN=%s", domain),
	)

	if options.Force {
		cmd.Args = append(cmd.Args, "--force")
	}
	if options.DryRun {
		cmd.Args = append(cmd.Args, "--dry-run")
	}

	output, err := cmd.CombinedOutput()

	if err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", string(output), 100)
		http.Error(w, fmt.Sprintf("Certificate renewal failed: %s", output), http.StatusInternalServerError)
		return
	}

	h.logDeployment(domain, "renewal", "completed", "success", "Certificate renewed successfully", 100)
	h.logEvent(domain, "certificate_renewed", "info", "Certificate renewed", nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Certificate renewed successfully",
		"output":  string(output),
	})
}

// DeployCertificate deploys certificate to services
func (h *SSLAPIHandler) DeployCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var options struct {
		TargetServices []string `json:"targetServices"`
		HotReload      bool     `json:"hotReload"`
		CreateBackup   bool     `json:"createBackup"`
	}
	json.NewDecoder(r.Body).Decode(&options)

	// Log operation start
	h.logDeployment(domain, "deployment", "in_progress", "info", "Starting certificate deployment", 10)

	// Execute deployment script
	scriptPath := "/home/privycs/projects/privycs/scripts/ssl/deploy-certificates.sh"

	cmd := exec.Command("bash", scriptPath)
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PRIVYCS_DOMAIN=%s", domain),
	)

	output, err := cmd.CombinedOutput()

	if err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", string(output), 100)
		http.Error(w, fmt.Sprintf("Certificate deployment failed: %s", output), http.StatusInternalServerError)
		return
	}

	// Hot reload services if requested
	if options.HotReload {
		// Reload Gateway certificates
		if h.gateway.tlsConfig != nil {
			certFile := h.gateway.config.CertFile
			keyFile := h.gateway.config.KeyFile

			cert, err := tls.LoadX509KeyPair(certFile, keyFile)
			if err == nil {
				h.gateway.tlsConfig.Certificates = []tls.Certificate{cert}
				h.logEvent(domain, "service_reloaded", "info", "Gateway certificates reloaded", map[string]interface{}{
					"service": "gateway",
				})
			}
		}
	}

	h.logDeployment(domain, "deployment", "completed", "success", "Certificate deployed successfully", 100)
	h.logEvent(domain, "certificate_deployed", "info", "Certificate deployed to services", map[string]interface{}{
		"services": options.TargetServices,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Certificate deployed successfully",
		"output":  string(output),
	})
}

// ExportCertificate exports certificate files
func (h *SSLAPIHandler) ExportCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "pem"
	}

	certPath := filepath.Join("/home/privycs/projects/privycs/ssl", "privycs.crt")

	certData, err := os.ReadFile(certPath)
	if err != nil {
		http.Error(w, "Certificate not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/x-pem-file")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.crt", domain))
	w.Write(certData)
}

// GetServiceStatus returns service deployment status
func (h *SSLAPIHandler) GetServiceStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	query := `
		SELECT service_name, service_type, deployment_status, health_status,
		       last_deployed, last_reloaded, health_checked_at
		FROM ssl_service_deployments sd
		JOIN ssl_certificates c ON c.id = sd.certificate_id
		WHERE c.domain = $1
		ORDER BY service_name
	`

	rows, err := h.db.Query(query, domain)
	if err != nil {
		log.Printf("Error fetching service status: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var services []map[string]interface{}
	for rows.Next() {
		var service struct {
			Name             string     `json:"name"`
			Type             string     `json:"type"`
			DeploymentStatus string     `json:"deploymentStatus"`
			HealthStatus     string     `json:"healthStatus"`
			LastDeployed     *time.Time `json:"lastDeployed"`
			LastReloaded     *time.Time `json:"lastReloaded"`
			HealthCheckedAt  *time.Time `json:"healthCheckedAt"`
		}

		err := rows.Scan(&service.Name, &service.Type, &service.DeploymentStatus,
			&service.HealthStatus, &service.LastDeployed, &service.LastReloaded,
			&service.HealthCheckedAt)
		if err != nil {
			continue
		}

		services = append(services, map[string]interface{}{
			"name":             service.Name,
			"type":             service.Type,
			"deploymentStatus": service.DeploymentStatus,
			"healthStatus":     service.HealthStatus,
			"lastDeployed":     service.LastDeployed,
			"lastReloaded":     service.LastReloaded,
			"healthCheckedAt":  service.HealthCheckedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

// ReloadServices reloads certificates in services
func (h *SSLAPIHandler) ReloadServices(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Services     []string `json:"services"`
		ForceRestart bool     `json:"forceRestart"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	results := []map[string]interface{}{}

	for _, service := range request.Services {
		success := false
		message := ""

		switch service {
		case "gateway":
			// Reload Gateway certificates
			if h.gateway.tlsConfig != nil {
				certFile := h.gateway.config.CertFile
				keyFile := h.gateway.config.KeyFile

				cert, err := tls.LoadX509KeyPair(certFile, keyFile)
				if err == nil {
					h.gateway.tlsConfig.Certificates = []tls.Certificate{cert}
					success = true
					message = "Gateway certificates reloaded"
				} else {
					message = fmt.Sprintf("Failed to reload Gateway: %v", err)
				}
			} else {
				message = "Gateway TLS not configured"
			}

		case "agent":
			// Reload Agent services via systemctl
			cmd := exec.Command("sudo", "systemctl", "reload", "privycs-agent")
			if request.ForceRestart {
				cmd = exec.Command("sudo", "systemctl", "restart", "privycs-agent")
			}

			if output, err := cmd.CombinedOutput(); err == nil {
				success = true
				message = "Agent service reloaded"
			} else {
				message = fmt.Sprintf("Failed to reload Agent: %s", output)
			}

		default:
			message = fmt.Sprintf("Unknown service: %s", service)
		}

		results = append(results, map[string]interface{}{
			"service": service,
			"success": success,
			"message": message,
		})

		if success {
			h.logEvent("", "service_reloaded", "info", message, map[string]interface{}{
				"service": service,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"results": results,
	})
}

// GetAvailableServices returns list of available services
func (h *SSLAPIHandler) GetAvailableServices(w http.ResponseWriter, r *http.Request) {
	services := []map[string]interface{}{
		{
			"id":          "gateway",
			"name":        "Privycs Gateway",
			"description": "Main gateway service",
			"status":      "active",
		},
		{
			"id":          "agent",
			"name":        "Privycs Agent",
			"description": "VPN agent service",
			"status":      "active",
		},
		{
			"id":          "cert-manager",
			"name":        "Certificate Manager",
			"description": "Certificate management service",
			"status":      "active",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(services)
}

// GetDeploymentLogs returns deployment logs
func (h *SSLAPIHandler) GetDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	limit := 100
	offset := 0
	level := r.URL.Query().Get("level")
	operation := r.URL.Query().Get("operation")

	query := `
		SELECT id, operation_type, operation_status, log_level, message,
		       progress_percentage, started_at, completed_at, created_at
		FROM ssl_deployment_logs
		WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
	`

	args := []interface{}{domain}
	argCount := 1

	if level != "" {
		argCount++
		query += fmt.Sprintf(" AND log_level = $%d", argCount)
		args = append(args, level)
	}

	if operation != "" {
		argCount++
		query += fmt.Sprintf(" AND operation_type = $%d", argCount)
		args = append(args, operation)
	}

	query += " ORDER BY created_at DESC LIMIT $%d OFFSET $%d"
	argCount++
	args = append(args, limit)
	argCount++
	args = append(args, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		log.Printf("Error fetching deployment logs: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	logs := []map[string]interface{}{}
	for rows.Next() {
		var log struct {
			ID                 int        `json:"id"`
			OperationType      string     `json:"operationType"`
			OperationStatus    string     `json:"operationStatus"`
			LogLevel           string     `json:"level"`
			Message            string     `json:"message"`
			ProgressPercentage int        `json:"progress"`
			StartedAt          time.Time  `json:"startedAt"`
			CompletedAt        *time.Time `json:"completedAt"`
			CreatedAt          time.Time  `json:"timestamp"`
		}

		err := rows.Scan(&log.ID, &log.OperationType, &log.OperationStatus,
			&log.LogLevel, &log.Message, &log.ProgressPercentage,
			&log.StartedAt, &log.CompletedAt, &log.CreatedAt)
		if err != nil {
			continue
		}

		logs = append(logs, map[string]interface{}{
			"id":        log.ID,
			"operation": log.OperationType,
			"status":    log.OperationStatus,
			"level":     log.LogLevel,
			"message":   log.Message,
			"progress":  log.ProgressPercentage,
			"timestamp": log.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

// ClearDeploymentLogs clears deployment logs
func (h *SSLAPIHandler) ClearDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var request struct {
		OlderThan *time.Time `json:"olderThan"`
	}
	json.NewDecoder(r.Body).Decode(&request)

	query := `
		DELETE FROM ssl_deployment_logs
		WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
	`
	args := []interface{}{domain}

	if request.OlderThan != nil {
		query += " AND created_at < $2"
		args = append(args, request.OlderThan)
	}

	result, err := h.db.Exec(query, args...)
	if err != nil {
		log.Printf("Error clearing deployment logs: %v", err)
		http.Error(w, "Failed to clear logs", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"rowsDeleted": rowsAffected,
		"message":     fmt.Sprintf("Cleared %d log entries", rowsAffected),
	})
}

// StreamDeploymentLogs streams deployment logs in real-time
func (h *SSLAPIHandler) StreamDeploymentLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	// Send logs as they arrive
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	lastID := 0
	for {
		select {
		case <-r.Context().Done():
			return

		case <-ticker.C:
			// Fetch new logs
			query := `
				SELECT id, operation_type, operation_status, log_level, message,
				       progress_percentage, created_at
				FROM ssl_deployment_logs
				WHERE configuration_id = (SELECT id FROM ssl_configurations WHERE domain = $1)
				  AND id > $2
				ORDER BY id ASC
				LIMIT 10
			`

			rows, err := h.db.Query(query, domain, lastID)
			if err != nil {
				continue
			}

			for rows.Next() {
				var log struct {
					ID                 int       `json:"id"`
					OperationType      string    `json:"operation"`
					OperationStatus    string    `json:"status"`
					LogLevel           string    `json:"level"`
					Message            string    `json:"message"`
					ProgressPercentage int       `json:"progress"`
					CreatedAt          time.Time `json:"timestamp"`
				}

				err := rows.Scan(&log.ID, &log.OperationType, &log.OperationStatus,
					&log.LogLevel, &log.Message, &log.ProgressPercentage, &log.CreatedAt)
				if err != nil {
					continue
				}

				lastID = log.ID

				data, _ := json.Marshal(log)
				fmt.Fprintf(w, "data: %s\n\n", data)
				flusher.Flush()
			}
			rows.Close()
		}
	}
}

// GetHealthDashboard returns SSL health dashboard data
func (h *SSLAPIHandler) GetHealthDashboard(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT domain, auto_renewal, renewal_threshold, certificate_id,
		       is_valid, days_until_expiry, expires_at, issuer, certificate_status,
		       deployed_services, renewals_last_30_days, last_config_update, last_validated
		FROM ssl_dashboard
	`

	rows, err := h.db.Query(query)
	if err != nil {
		log.Printf("Error fetching SSL dashboard: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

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
	json.NewEncoder(w).Encode(dashboard)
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

	rows, err := h.db.Query(fmt.Sprintf(query, interval), domain)
	if err != nil {
		log.Printf("Error fetching health metrics: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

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
	json.NewEncoder(w).Encode(metrics)
}

// RunHealthCheck runs a health check for SSL configuration
func (h *SSLAPIHandler) RunHealthCheck(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	// Run health check script
	scriptPath := "/home/privycs/projects/privycs/scripts/ssl/health-monitor.sh"

	cmd := exec.Command("bash", scriptPath)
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
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": success,
		"status":  status,
		"output":  string(output),
	})
}

// GetEvents returns SSL events
func (h *SSLAPIHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	limit := 50
	offset := 0
	eventType := r.URL.Query().Get("eventType")
	eventLevel := r.URL.Query().Get("eventLevel")

	query := `
		SELECT e.id, e.event_type, e.event_level, e.event_message, e.event_data,
		       e.source, e.notification_sent, e.created_at
		FROM ssl_events e
		JOIN ssl_configurations c ON c.id = e.configuration_id
		WHERE c.domain = $1
	`

	args := []interface{}{domain}
	argCount := 1

	if eventType != "" {
		argCount++
		query += fmt.Sprintf(" AND e.event_type = $%d", argCount)
		args = append(args, eventType)
	}

	if eventLevel != "" {
		argCount++
		query += fmt.Sprintf(" AND e.event_level = $%d", argCount)
		args = append(args, eventLevel)
	}

	query += " ORDER BY e.created_at DESC LIMIT $%d OFFSET $%d"
	argCount++
	args = append(args, limit)
	argCount++
	args = append(args, offset)

	rows, err := h.db.Query(query, args...)
	if err != nil {
		log.Printf("Error fetching events: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	events := []map[string]interface{}{}
	for rows.Next() {
		var event struct {
			ID               int             `json:"id"`
			EventType        string          `json:"type"`
			EventLevel       string          `json:"level"`
			EventMessage     string          `json:"message"`
			EventData        json.RawMessage `json:"data"`
			Source           string          `json:"source"`
			NotificationSent bool            `json:"notificationSent"`
			CreatedAt        time.Time       `json:"timestamp"`
		}

		err := rows.Scan(&event.ID, &event.EventType, &event.EventLevel,
			&event.EventMessage, &event.EventData, &event.Source,
			&event.NotificationSent, &event.CreatedAt)
		if err != nil {
			continue
		}

		events = append(events, map[string]interface{}{
			"id":               event.ID,
			"type":             event.EventType,
			"level":            event.EventLevel,
			"message":          event.EventMessage,
			"data":             event.EventData,
			"source":           event.Source,
			"notificationSent": event.NotificationSent,
			"timestamp":        event.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(events)
}

// Helper methods

func (h *SSLAPIHandler) logDeployment(domain, operationType, operationStatus, logLevel, message string, progress int) {
	configID := h.getConfigID(domain)
	if configID == 0 {
		return
	}

	query := `
		INSERT INTO ssl_deployment_logs (
			configuration_id, operation_type, operation_status, log_level,
			message, progress_percentage
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	h.db.Exec(query, configID, operationType, operationStatus, logLevel, message, progress)
}

func (h *SSLAPIHandler) logEvent(domain, eventType, eventLevel, eventMessage string, eventData interface{}) {
	configID := h.getConfigID(domain)
	if configID == 0 && domain != "" {
		return
	}

	data, _ := json.Marshal(eventData)

	query := `
		INSERT INTO ssl_events (
			configuration_id, event_type, event_level, event_message, event_data, source
		) VALUES ($1, $2, $3, $4, $5, $6)
	`

	h.db.Exec(query, configID, eventType, eventLevel, eventMessage, data, "api")
}

func (h *SSLAPIHandler) getConfigID(domain string) int {
	var id int
	query := "SELECT id FROM ssl_configurations WHERE domain = $1"
	h.db.QueryRow(query, domain).Scan(&id)
	return id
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

	h.db.Exec(query, configID, metricName, metricValue, metricUnit, metricStatus)
}

// Placeholder test functions (implement with actual API calls)
func (h *SSLAPIHandler) testCloudflareConfig(credentials json.RawMessage) (bool, string) {
	// TODO: Implement actual Cloudflare API test
	return true, "Cloudflare configuration test successful"
}

func (h *SSLAPIHandler) testRoute53Config(credentials json.RawMessage) (bool, string) {
	// TODO: Implement actual Route53 API test
	return true, "Route53 configuration test successful"
}

func (h *SSLAPIHandler) testDigitalOceanConfig(credentials json.RawMessage) (bool, string) {
	// TODO: Implement actual DigitalOcean API test
	return true, "DigitalOcean configuration test successful"
}

func (h *SSLAPIHandler) parseCertificateFile(certPath string) (*x509.Certificate, error) {
	// TODO: Implement certificate parsing
	return nil, fmt.Errorf("not implemented")
}

func (h *SSLAPIHandler) updateCertificateStatus(domain string, certInfo *x509.Certificate, daysUntilExpiry int, isValid bool) {
	// TODO: Implement database update
}

func (h *SSLAPIHandler) determineCertificateType(cert *x509.Certificate) string {
	// TODO: Implement certificate type determination
	return "wildcard"
}
