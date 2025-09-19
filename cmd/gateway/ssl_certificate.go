package main

import (
	"bufio"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// GenerateCertificate generates a new SSL certificate
func (h *SSLAPIHandler) GenerateCertificate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	var request struct {
		Email       string `json:"email"`
		DNSProvider string `json:"dns_provider"`
		APIToken    string `json:"api_token"`
		Force       bool   `json:"force"`
		DryRun      bool   `json:"dryRun"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %s", err), http.StatusBadRequest)
		return
	}

	// Validate required fields
	if request.Email == "" || request.DNSProvider == "" || request.APIToken == "" {
		http.Error(w, "Missing required fields: email, dns_provider, api_token", http.StatusBadRequest)
		return
	}

	// Log operation start
	h.logDeployment(domain, "generation", "in_progress", "info", "Starting certificate generation", 10)

	// Use helper to create cloudflare configuration
	helper := &SSLCertificateHelper{}
	cloudflareIniPath, err := helper.createCloudflareConfig(request.APIToken)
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
	cmdArgs := helper.buildCertbotCommand(domain, request.Email, cloudflareIniPath,
		certbotConfigDir, certbotWorkDir, certbotLogsDir, request.Force, request.DryRun)

	cmd := exec.Command("sudo", cmdArgs...)
	h.logDeployment(domain, "generation", "in_progress", "info", "Executing certbot command", 50)

	// Execute certificate generation with streaming output
	h.executeWithStreaming(w, cmd, domain)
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

	// Execute renewal script - get path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		h.logDeployment(domain, "renewal", "failed", "error", fmt.Sprintf("Failed to load config: %s", err), 100)
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}
	scriptPath := config.SSL.Scripts.RenewCertificates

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

	// Execute deployment script - get path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		h.logDeployment(domain, "deployment", "failed", "error", fmt.Sprintf("Failed to load config: %s", err), 100)
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}
	scriptPath := config.SSL.Scripts.DeployCertificates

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

	// Get certificate path from config
	config, err := loadPrivycsConfig()
	if err != nil {
		http.Error(w, "Failed to load configuration", http.StatusInternalServerError)
		return
	}
	certPath := filepath.Join(config.SSL.BasePath, "ssl", "privycs.crt")

	certData, err := os.ReadFile(certPath)
	if err != nil {
		http.Error(w, "Certificate not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/x-pem-file")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.crt", domain))
	w.Write(certData)
}

// GetCertificateStatus returns certificate status for a domain
func (h *SSLAPIHandler) GetCertificateStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	helper := &SSLCertificateHelper{}
	certPath := helper.getCertificatePath(domain)

	certInfo, err := helper.parseCertificateFile(certPath)
	if err != nil {
		// No certificate found
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"exists":   false,
			"valid":    false,
			"expires":  nil,
			"daysLeft": 0,
			"issuer":   "",
			"wildcard": false,
			"error":    fmt.Sprintf("Certificate not found: %s", err.Error()),
		})
		return
	}

	// Calculate certificate information using helper
	response := helper.calculateCertificateInfo(certInfo, domain)
	response["certificatePath"] = certPath

	// Update database (placeholder)
	// h.updateCertificateStatus(domain, certInfo, response["daysUntilExpiry"].(int), response["isValid"].(bool))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// executeWithStreaming executes a command with real-time output streaming
func (h *SSLAPIHandler) executeWithStreaming(w http.ResponseWriter, cmd *exec.Cmd, domain string) {
	// Set up real-time output streaming
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Transfer-Encoding", "chunked")

	// Send progress messages immediately with proper flushing
	w.Write([]byte(`{"type":"progress","message":"Starting certificate generation..."}` + "\n"))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	w.Write([]byte(`{"type":"progress","message":"Validating domain ownership via DNS challenge..."}` + "\n"))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	// Execute the certbot command with real-time output streaming
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Failed to create stdout pipe: %s"}`+"\n", err.Error())))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Failed to create stderr pipe: %s"}`+"\n", err.Error())))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Failed to start certbot: %s"}`+"\n", err.Error())))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		return
	}

	// Create channels for streaming output and collect all output
	outputChan := make(chan string, 100)
	var allOutput []string

	// Read stdout in goroutine
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			outputChan <- line
		}
	}()

	// Read stderr in goroutine
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			line := scanner.Text()
			outputChan <- line
		}
	}()

	// Stream output in real-time and collect for analysis
	go func() {
		for line := range outputChan {
			allOutput = append(allOutput, line)
			// Send raw certbot output to frontend
			escapedLine := strings.ReplaceAll(line, `"`, `\"`)
			w.Write([]byte(fmt.Sprintf(`{"type":"output","message":"%s"}`+"\n", escapedLine)))
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}()

	// Wait for command to complete
	cmdErr := cmd.Wait()
	close(outputChan)

	// Small delay to let all output get processed
	time.Sleep(100 * time.Millisecond)

	// Analyze the full output to determine what actually happened
	fullOutput := strings.Join(allOutput, "\n")
	isRenewalNotDue := strings.Contains(fullOutput, "Certificate not yet due for renewal") || 
					  strings.Contains(fullOutput, "no action taken")
	
	if cmdErr != nil {
		h.logDeployment(domain, "generation", "failed", "error", cmdErr.Error(), 100)

		w.Write([]byte(`{"type":"progress","message":"Certificate generation failed"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Certificate generation failed: %s"}`+"\n",
			cmdErr.Error())))
	} else if isRenewalNotDue {
		// Certificate exists and is not due for renewal
		h.logDeployment(domain, "generation", "skipped", "info", "Certificate not yet due for renewal", 100)

		w.Write([]byte(`{"type":"progress","message":"Certificate not yet due for renewal"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(`{"type":"info","success":true,"message":"Certificate not yet due for renewal - no action taken"}` + "\n"))
	} else {
		// New certificate was generated
		h.logDeployment(domain, "generation", "completed", "success", "Certificate generated successfully", 100)
		h.logEvent(domain, "certificate_generated", "info", "New certificate generated", nil)

		w.Write([]byte(`{"type":"progress","message":"Certificate generated successfully!"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		// Automatically configure Nginx after successful certificate generation
		w.Write([]byte(`{"type":"progress","message":"Configuring Nginx SSL termination..."}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		nginxConfigured := h.autoConfigureNginx(domain)
		if nginxConfigured {
			w.Write([]byte(`{"type":"progress","message":"Nginx configuration updated successfully!"}` + "\n"))
			h.logDeployment(domain, "nginx", "completed", "success", "Nginx configuration automated", 100)
		} else {
			w.Write([]byte(`{"type":"progress","message":"Warning: Nginx configuration failed, manual setup required"}` + "\n"))
			h.logDeployment(domain, "nginx", "failed", "warning", "Nginx configuration automation failed", 100)
		}

		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(`{"type":"success","success":true,"message":"Certificate generated and SSL termination configured successfully"}` + "\n"))
	}

	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// ConfigureAutoRenewal configures automatic SSL certificate renewal
func (h *SSLAPIHandler) ConfigureAutoRenewal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain      string `json:"domain"`
		Enabled     bool   `json:"enabled"`
		Schedule    string `json:"schedule,omitempty"` // cron schedule, default: "0 2 * * *" (2 AM daily)
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Domain == "" {
		http.Error(w, "Domain is required", http.StatusBadRequest)
		return
	}

	// Default schedule: 2 AM daily
	if req.Schedule == "" {
		req.Schedule = "0 2 * * *"
	}

	response := map[string]interface{}{
		"success": false,
		"message": "",
	}

	if req.Enabled {
		// Enable auto-renewal by adding cron job
		if err := h.addAutoRenewalCronJob(req.Domain, req.Schedule); err != nil {
			response["message"] = fmt.Sprintf("Failed to enable auto-renewal: %s", err.Error())
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(response)
			return
		}
		response["message"] = "Auto-renewal enabled successfully"
		h.logEvent(req.Domain, "auto_renewal_enabled", "info", "Auto-renewal configured", map[string]interface{}{
			"schedule": req.Schedule,
		})
	} else {
		// Disable auto-renewal by removing cron job
		if err := h.removeAutoRenewalCronJob(req.Domain); err != nil {
			response["message"] = fmt.Sprintf("Failed to disable auto-renewal: %s", err.Error())
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(response)
			return
		}
		response["message"] = "Auto-renewal disabled successfully"
		h.logEvent(req.Domain, "auto_renewal_disabled", "info", "Auto-renewal disabled", nil)
	}

	response["success"] = true
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAutoRenewalStatus returns the current auto-renewal configuration
func (h *SSLAPIHandler) GetAutoRenewalStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	if domain == "" {
		http.Error(w, "Domain is required", http.StatusBadRequest)
		return
	}

	enabled, schedule, err := h.checkAutoRenewalStatus(domain)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to check auto-renewal status: %s", err.Error()), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":  true,
		"enabled":  enabled,
		"schedule": schedule,
		"domain":   domain,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// addAutoRenewalCronJob adds a cron job for SSL auto-renewal
func (h *SSLAPIHandler) addAutoRenewalCronJob(domain, schedule string) error {
	// Create cron entry for the specific domain
	cronEntry := fmt.Sprintf("%s /home/privycs/projects/privycs/scripts/ssl/auto-renew.sh %s", schedule, domain)
	cronComment := fmt.Sprintf("# Privycs SSL Auto-Renewal for %s", domain)
	
	// Read current crontab
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		// If no crontab exists, create empty one
		output = []byte("")
	}
	
	currentCrontab := string(output)
	
	// Check if entry already exists
	if strings.Contains(currentCrontab, fmt.Sprintf("auto-renew.sh %s", domain)) {
		return fmt.Errorf("auto-renewal already configured for domain %s", domain)
	}
	
	// Add new cron entry
	newCrontab := currentCrontab
	if newCrontab != "" && !strings.HasSuffix(newCrontab, "\n") {
		newCrontab += "\n"
	}
	newCrontab += cronComment + "\n"
	newCrontab += cronEntry + "\n"
	
	// Write updated crontab
	cmd = exec.Command("crontab", "-")
	cmd.Stdin = strings.NewReader(newCrontab)
	return cmd.Run()
}

// removeAutoRenewalCronJob removes the cron job for SSL auto-renewal
func (h *SSLAPIHandler) removeAutoRenewalCronJob(domain string) error {
	// Read current crontab
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("no crontab found")
	}
	
	currentCrontab := string(output)
	lines := strings.Split(currentCrontab, "\n")
	
	// Filter out lines related to this domain
	var filteredLines []string
	skipNext := false
	
	for _, line := range lines {
		if strings.Contains(line, fmt.Sprintf("# Privycs SSL Auto-Renewal for %s", domain)) {
			skipNext = true
			continue
		}
		if skipNext && strings.Contains(line, fmt.Sprintf("auto-renew.sh %s", domain)) {
			skipNext = false
			continue
		}
		if line != "" {
			filteredLines = append(filteredLines, line)
		}
	}
	
	// Write updated crontab
	newCrontab := strings.Join(filteredLines, "\n")
	if newCrontab != "" {
		newCrontab += "\n"
	}
	
	cmd = exec.Command("crontab", "-")
	cmd.Stdin = strings.NewReader(newCrontab)
	return cmd.Run()
}

// checkAutoRenewalStatus checks if auto-renewal is configured for a domain
func (h *SSLAPIHandler) checkAutoRenewalStatus(domain string) (bool, string, error) {
	cmd := exec.Command("crontab", "-l")
	output, err := cmd.Output()
	if err != nil {
		return false, "", nil // No crontab means not enabled
	}
	
	currentCrontab := string(output)
	lines := strings.Split(currentCrontab, "\n")
	
	for _, line := range lines {
		if strings.Contains(line, fmt.Sprintf("auto-renew.sh %s", domain)) {
			// Extract schedule from cron line
			parts := strings.Fields(line)
			if len(parts) >= 5 {
				schedule := strings.Join(parts[:5], " ")
				return true, schedule, nil
			}
		}
	}
	
	return false, "", nil
}
