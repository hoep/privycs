package main

import (
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	lineage, err := consoleLineage(domain)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Load configuration from database. The credentials arrive as one opaque
	// string -- ciphertext, or legacy plaintext JSON for a row the backfill has
	// not reached. decodeDNSCredentials resolves both.
	var config struct {
		Email          string
		DNSProvider    string
		DNSCredentials string
		Wildcard       bool
		KeySize        int
		AutoRenewal    bool
	}
	err = repository.NewSSLConfigSQL(h.getDB()).GetSSLIssueConfigByDomainRow(r.Context(), domain).Scan(
		&config.Email, &config.DNSProvider, &config.DNSCredentials,
		&config.Wildcard, &config.KeySize, &config.AutoRenewal,
	)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "SSL configuration not found for this domain. Please save the SSL settings first.", nil)
		return
	}
	if err != nil {
		logger.Error("ssl: cannot load the configuration of %s: %v", domain, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load SSL configuration", nil)
		return
	}

	// Validate required fields
	if config.Email == "" || config.DNSProvider == "" {
		respondWithError(w, http.StatusBadRequest, "Incomplete SSL configuration. Please update your SSL settings.", nil)
		return
	}
	if config.DNSProvider != "cloudflare" {
		respondWithError(w, http.StatusBadRequest, unsupportedDNSProviderMessage(config.DNSProvider), nil)
		return
	}

	// Extract API token from DNS credentials
	dnsCredentials, err := decodeDNSCredentials(config.DNSCredentials)
	if err != nil {
		logger.Error("ssl: DNS credentials of %s are unreadable: %v", domain, err)
		respondWithError(w, http.StatusInternalServerError, "Stored DNS credentials are unreadable; enter the API token again", nil)
		return
	}
	apiToken := dnsCredentials["apiToken"]
	if apiToken == "" {
		respondWithError(w, http.StatusBadRequest, "API token not found in DNS credentials", nil)
		return
	}

	operation := "generation"
	if request.DryRun {
		operation = "test"
	}
	fail := func(status int, message string) {
		h.logDeployment(domain, operation, "failed", "error", message, 100)
		respondWithError(w, status, message, nil)
	}
	h.logDeployment(domain, operation, "in_progress", "info", "Starting certificate "+operation, 10)

	helper := &SSLCertificateHelper{}
	cloudflareIniPath, err := helper.createCloudflareConfig(apiToken)
	if err != nil {
		fail(http.StatusInternalServerError, err.Error())
		return
	}
	certbot := getDefaultSSLConfig().Certbot

	cmdArgs := helper.buildCertbotCommand(certbotIssue{
		domain: domain, email: config.Email, credentials: cloudflareIniPath,
		configDir: certbot.ConfigDir, workDir: certbot.WorkDir, logsDir: certbot.LogsDir,
		wildcard: config.Wildcard, keySize: config.KeySize,
		force: request.Force, dryRun: request.DryRun,
	})
	if err := security.ValidateCommand("sudo"); err != nil {
		fail(http.StatusInternalServerError, "Command validation failed")
		return
	}
	if err := security.ValidateArguments(cmdArgs); err != nil {
		fail(http.StatusBadRequest, "Invalid SSL settings: "+err.Error())
		return
	}

	h.logDeployment(domain, operation, "in_progress", "info", "Executing certbot command", 50)
	output, err := execCommand("sudo", cmdArgs...).CombinedOutput() // #nosec G204 -- arguments validated by security.ValidateArguments
	if err != nil {
		logger.Error("ssl: certificate %s for %s failed: %v\nOutput: %s", operation, domain, err, string(output))
		h.logDeployment(domain, operation, "failed", "error", fmt.Sprintf("Certbot failed: %v", err), 100)
		message := "Certificate generation failed"
		if request.DryRun {
			message = "Test failed: the certificate could not be issued"
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		h.respondJSON(w, map[string]interface{}{
			"success": false,
			"message": message,
			"error":   message,
			"output":  string(output),
		})
		return
	}

	response := map[string]interface{}{"success": true, "output": string(output)}
	switch {
	case request.DryRun:
		response["message"] = "Test successful: the certificate can be issued with these settings"
	case strings.Contains(string(output), "not yet due for renewal"):
		response["type"] = "info"
		response["message"] = "Certificate not yet due for renewal - the existing certificate was kept"
	default:
		response["message"] = "Certificate generated successfully"
	}
	if !request.DryRun {
		h.finishIssuedCertificate(lineage, config.AutoRenewal, response)
	}
	h.logDeployment(domain, operation, "completed", "info", fmt.Sprint(response["message"]), 100)

	w.Header().Set("Content-Type", "application/json")
	h.respondJSON(w, response)
}

// finishIssuedCertificate puts an issued certificate to use. The certificate
// exists at this point, so a problem is a warning, not a failure.
func (h *SSLAPIHandler) finishIssuedCertificate(lineage string, autoRenew bool, response map[string]interface{}) {
	warnings := []string{}
	if err := activateConsoleCertificate(lineage); err != nil {
		warnings = append(warnings, "nginx does not serve the certificate yet: "+err.Error())
	}
	if err := setLineageAutoRenew(lineage, autoRenew); err != nil {
		warnings = append(warnings, "the auto-renewal setting was not applied: "+err.Error())
	} else if autoRenew {
		if err := ensureCertbotTimer(); err != nil {
			warnings = append(warnings, err.Error())
		}
	}
	helper := &SSLCertificateHelper{}
	if cert, err := helper.parseCertificateFile(helper.getCertificatePath(lineage)); err == nil {
		response["notAfter"] = cert.NotAfter.UTC().Format("2006-01-02T15:04:05Z")
	}
	if len(warnings) > 0 {
		response["warning"] = strings.Join(warnings, "; ")
		logger.Warning("ssl: certificate of %s issued, but %s", lineage, response["warning"])
	}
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
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}
	scriptPath := config.SSL.Scripts.RenewCertificates

	// Validate command and path
	if err := security.ValidateCommand("bash"); err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Command validation failed: %v", err), 100)
		respondWithError(w, http.StatusInternalServerError, "Command validation failed", nil)
		return
	}

	if err := security.ValidatePathWithBase(scriptPath, config.SSL.ScriptsPath); err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Script path validation failed: %v", err), 100)
		respondWithError(w, http.StatusBadRequest, "Invalid script path", nil)
		return
	}

	bashArgs := []string{scriptPath}
	if err := security.ValidateArguments(bashArgs); err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Argument validation failed: %v", err), 100)
		respondWithError(w, http.StatusInternalServerError, "Argument validation failed", nil)
		return
	}

	cmd := execCommand("bash", bashArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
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
		respondWithError(w, http.StatusInternalServerError, "Certificate renewal failed: "+string(output), nil)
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
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}
	scriptPath := config.SSL.Scripts.DeployCertificates

	// Validate command and path
	if err := security.ValidateCommand("bash"); err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Command validation failed: %v", err), 100)
		respondWithError(w, http.StatusInternalServerError, "Command validation failed", nil)
		return
	}

	if err := security.ValidatePathWithBase(scriptPath, config.SSL.ScriptsPath); err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Script path validation failed: %v", err), 100)
		respondWithError(w, http.StatusBadRequest, "Invalid script path", nil)
		return
	}

	deployArgs := []string{scriptPath}
	if err := security.ValidateArguments(deployArgs); err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Argument validation failed: %v", err), 100)
		respondWithError(w, http.StatusInternalServerError, "Argument validation failed", nil)
		return
	}

	cmd := execCommand("bash", deployArgs...) // #nosec G204 -- arguments validated by security.ValidateArguments
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("PRIVYCS_DOMAIN=%s", domain),
	)

	output, err := cmd.CombinedOutput()

	if err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", string(output), 100)
		respondWithError(w, http.StatusInternalServerError, "Certificate deployment failed: "+string(output), nil)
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

	// Get certificate path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to load configuration", nil)
		return
	}
	certPath := filepath.Join(config.SSL.BasePath, "ssl", "privycs.crt")

	// Validate path to prevent directory traversal
	if err := security.ValidatePathWithBase(certPath, config.SSL.BasePath); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid certificate path", nil)
		return
	}

	certData, err := os.ReadFile(certPath) // #nosec G304 -- path validated by security.ValidatePathWithBase above
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Certificate not found", nil)
		return
	}

	w.Header().Set("Content-Type", "application/x-pem-file")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.crt", domain))
	if _, err := w.Write(certData); err != nil {
		logger.Warning("Failed to write certificate data: %v", err)
	}
}
