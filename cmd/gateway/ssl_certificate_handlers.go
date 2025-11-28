package main

import (
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/security"
)

// GenerateCertificate generates a new SSL certificate

func (h *SSLAPIHandler) GenerateCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var request struct {
		Force  bool `json:"force"`
		DryRun bool `json:"dryRun"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %s", err), http.StatusBadRequest)
		return
	}

	// Load configuration from database
	var config struct {
		Email          string          `db:"email"`
		DNSProvider    string          `db:"dns_provider"`
		DNSCredentials json.RawMessage `db:"dns_credentials"`
	}

	query := `
		SELECT email, dns_provider, dns_credentials
		FROM ssl_configurations
		WHERE domain = $1 AND is_active = true
	`

	err := h.getDB().QueryRow(query, domain).Scan(
		&config.Email, &config.DNSProvider, &config.DNSCredentials,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "SSL configuration not found for this domain. Please configure SSL settings first.", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Error loading SSL configuration: %v", err)
		http.Error(w, "Failed to load SSL configuration", http.StatusInternalServerError)
		return
	}

	// Extract API token from DNS credentials
	var dnsCredentials map[string]string
	if err := json.Unmarshal(config.DNSCredentials, &dnsCredentials); err != nil {
		log.Printf("Error parsing DNS credentials: %v", err)
		http.Error(w, "Invalid DNS credentials format", http.StatusInternalServerError)
		return
	}

	apiToken, ok := dnsCredentials["apiToken"]
	if !ok || apiToken == "" {
		http.Error(w, "API token not found in DNS credentials", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if config.Email == "" || config.DNSProvider == "" {
		http.Error(w, "Incomplete SSL configuration. Please update your SSL settings.", http.StatusBadRequest)
		return
	}

	// Log operation start
	h.logDeployment(domain, "generation", "in_progress", "info", "Starting certificate generation", 10)

	// Use helper to create cloudflare configuration
	helper := &SSLCertificateHelper{}
	cloudflareIniPath, err := helper.createCloudflareConfig(apiToken)
	if err != nil {
		h.logDeployment(domain, "generation", "failed", "error", err.Error(), 100)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.logDeployment(domain, "generation", "in_progress", "info", "Cloudflare configuration created", 25)

	// Create working directories using helper
	certbotWorkDir, certbotConfigDir, certbotLogsDir, err := helper.createWorkingDirectories()
	if err != nil {
		h.logDeployment(domain, "generation", "failed", "error", err.Error(), 100)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Build certbot command using helper
	cmdArgs := helper.buildCertbotCommand(domain, config.Email, cloudflareIniPath,
		certbotConfigDir, certbotWorkDir, certbotLogsDir, request.Force, request.DryRun)

	// Validate command and arguments
	if err := security.ValidateCommand("sudo"); err != nil {
		h.logDeployment(domain, "generation", "failed", "error", fmt.Sprintf("Command validation failed: %v", err), 100)
		http.Error(w, "Command validation failed", http.StatusInternalServerError)
		return
	}

	if err := security.ValidateArguments(cmdArgs); err != nil {
		h.logDeployment(domain, "generation", "failed", "error", fmt.Sprintf("Argument validation failed: %v", err), 100)
		http.Error(w, "Argument validation failed", http.StatusInternalServerError)
		return
	}

	cmd := exec.Command("sudo", cmdArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	h.logDeployment(domain, "generation", "in_progress", "info", "Executing certbot command", 50)

	// Execute certificate generation
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("Certificate generation failed: %v\nOutput: %s", err, string(output))
		h.logDeployment(domain, "generation", "failed", "error", fmt.Sprintf("Certbot failed: %v", err), 100)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Certificate generation failed",
			"error":   err.Error(),
			"output":  string(output),
		})
		return
	}

	// Success
	h.logDeployment(domain, "generation", "completed", "info", "Certificate generated successfully", 100)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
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
	_ = json.NewDecoder(r.Body).Decode(&options)

	// Log operation start
	h.logDeployment(domain, "renewal", "in_progress", "info", "Starting certificate renewal", 10)

	// Execute renewal script - get path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Failed to load config: %s", err), 100)
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}
	scriptPath := config.SSL.Scripts.RenewCertificates

	// Validate command and path
	if err := security.ValidateCommand("bash"); err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Command validation failed: %v", err), 100)
		http.Error(w, "Command validation failed", http.StatusInternalServerError)
		return
	}

	if err := security.ValidatePathWithBase(scriptPath, config.SSL.ScriptsPath); err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Script path validation failed: %v", err), 100)
		http.Error(w, "Invalid script path", http.StatusBadRequest)
		return
	}

	bashArgs := []string{scriptPath}
	if err := security.ValidateArguments(bashArgs); err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Argument validation failed: %v", err), 100)
		http.Error(w, "Argument validation failed", http.StatusInternalServerError)
		return
	}

	cmd := exec.Command("bash", bashArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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
	h.respondJSON(w, map[string]interface{}{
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
	_ = json.NewDecoder(r.Body).Decode(&options)

	// Log operation start
	h.logDeployment(domain, "deployment", "in_progress", "info", "Starting certificate deployment", 10)

	// Execute deployment script - get path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Failed to load config: %s", err), 100)
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}
	scriptPath := config.SSL.Scripts.DeployCertificates

	// Validate command and path
	if err := security.ValidateCommand("bash"); err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Command validation failed: %v", err), 100)
		http.Error(w, "Command validation failed", http.StatusInternalServerError)
		return
	}

	if err := security.ValidatePathWithBase(scriptPath, config.SSL.ScriptsPath); err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Script path validation failed: %v", err), 100)
		http.Error(w, "Invalid script path", http.StatusBadRequest)
		return
	}

	deployArgs := []string{scriptPath}
	if err := security.ValidateArguments(deployArgs); err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Argument validation failed: %v", err), 100)
		http.Error(w, "Argument validation failed", http.StatusInternalServerError)
		return
	}

	cmd := exec.Command("bash", deployArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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
	h.respondJSON(w, map[string]interface{}{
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

	// Get certificate path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}
	certPath := filepath.Join(config.SSL.BasePath, "ssl", "privycs.crt")

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(certPath, config.SSL.BasePath); err != nil {
		http.Error(w, "Invalid certificate path", http.StatusBadRequest)
		return
	}

	certData, err := os.ReadFile(certPath) // #nosec G304 -- path validated by security.ValidatePathWithBase above
	if err != nil {
		http.Error(w, "Certificate not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/x-pem-file")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.crt", domain))
	if _, err := w.Write(certData); err != nil {
		log.Printf("Warning: Failed to write certificate data: %v", err)
	}
}
