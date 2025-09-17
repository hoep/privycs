package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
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

	// Create cloudflare.ini with the provided API token
	configDir := "/home/privycs/projects/privycs/scripts/ssl/config"
	cloudflareIniPath := filepath.Join(configDir, "cloudflare.ini")

	// Ensure config directory exists
	if err := os.MkdirAll(configDir, 0700); err != nil {
		h.logDeployment(domain, "generation", "failed", "error", fmt.Sprintf("Failed to create config directory: %s", err), 100)
		http.Error(w, fmt.Sprintf("Could not create config directory: %s", err), http.StatusInternalServerError)
		return
	}

	// Write cloudflare configuration
	cloudflareConfig := fmt.Sprintf("# Cloudflare API credentials for DNS challenge\n# Get your API token from: https://dash.cloudflare.com/profile/api-tokens\n# Required permissions: Zone:Read, DNS:Edit for all zones\n\ndns_cloudflare_api_token = %s\n", request.APIToken)
	if err := os.WriteFile(cloudflareIniPath, []byte(cloudflareConfig), 0600); err != nil {
		h.logDeployment(domain, "generation", "failed", "error", fmt.Sprintf("Failed to write cloudflare config: %s", err), 100)
		http.Error(w, fmt.Sprintf("Could not write cloudflare config: %s", err), http.StatusInternalServerError)
		return
	}

	h.logDeployment(domain, "generation", "in_progress", "info", "Cloudflare configuration created", 25)

	// Create working directories for certbot (to avoid permission issues)
	certbotWorkDir := "/home/privycs/projects/privycs/scripts/ssl/certbot"
	certbotConfigDir := filepath.Join(certbotWorkDir, "config")
	certbotLogsDir := filepath.Join(certbotWorkDir, "logs")

	// Ensure working directories exist
	for _, dir := range []string{certbotWorkDir, certbotConfigDir, certbotLogsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			h.logDeployment(domain, "generation", "failed", "error", fmt.Sprintf("Failed to create directory %s: %s", dir, err), 100)
			http.Error(w, fmt.Sprintf("Could not create working directory: %s", err), http.StatusInternalServerError)
			return
		}
	}

	// Execute certificate generation with real-time output using sudo
	// Always generate wildcard certificate for maximum flexibility
	certDomains := []string{"-d", domain, "-d", fmt.Sprintf("*.%s", domain)}

	cmdArgs := []string{"certbot", "certonly",
		"--dns-cloudflare",
		"--dns-cloudflare-credentials", cloudflareIniPath,
		"--email", request.Email,
		"--agree-tos",
		"--non-interactive",
		"--force-renewal", // Force renewal even if certificate exists
		"--config-dir", certbotConfigDir,
		"--work-dir", certbotWorkDir,
		"--logs-dir", certbotLogsDir}

	// Add domain and wildcard
	cmdArgs = append(cmdArgs, certDomains...)

	cmd := exec.Command("sudo", cmdArgs...)

	if request.DryRun {
		cmd.Args = append(cmd.Args, "--dry-run")
	}

	h.logDeployment(domain, "generation", "in_progress", "info", "Executing certbot command", 50)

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

	// Create channels for streaming output
	outputChan := make(chan string, 100)

	// Read stdout in goroutine
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			outputChan <- scanner.Text()
		}
	}()

	// Read stderr in goroutine
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			outputChan <- scanner.Text()
		}
	}()

	// Stream output in real-time
	go func() {
		for line := range outputChan {
			// Send raw certbot output
			w.Write([]byte(fmt.Sprintf(`{"type":"output","message":"%s"}`+"\n", line)))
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

	if cmdErr != nil {
		h.logDeployment(domain, "generation", "failed", "error", cmdErr.Error(), 100)

		w.Write([]byte(`{"type":"progress","message":"Certificate generation failed"}` + "\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}

		w.Write([]byte(fmt.Sprintf(`{"type":"error","success":false,"message":"Certificate generation failed: %s"}`+"\n",
			cmdErr.Error())))
	} else {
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

// GetCertificateStatus returns certificate status for a domain
func (h *SSLAPIHandler) GetCertificateStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domain := vars["domain"]

	// Check certificate file from our Let's Encrypt directory
	certPath := fmt.Sprintf("/home/privycs/projects/privycs/scripts/ssl/certbot/config/live/%s/cert.pem", domain)

	certInfo, err := h.parseCertificateFile(certPath)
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

	// Calculate days until expiry
	daysUntilExpiry := int(time.Until(certInfo.NotAfter).Hours() / 24)
	isValid := time.Now().After(certInfo.NotBefore) && time.Now().Before(certInfo.NotAfter)

	// Update database
	h.updateCertificateStatus(domain, certInfo, daysUntilExpiry, isValid)

	// Check if it's a wildcard certificate
	isWildcard := false
	for _, name := range certInfo.DNSNames {
		if strings.HasPrefix(name, "*.") {
			isWildcard = true
			break
		}
	}

	response := map[string]interface{}{
		"domain":          domain,
		"exists":          true,
		"isValid":         isValid,
		"issuer":          certInfo.Issuer.CommonName,
		"subject":         certInfo.Subject.CommonName,
		"notBefore":       certInfo.NotBefore.Format("2006-01-02 15:04:05"),
		"notAfter":        certInfo.NotAfter.Format("2006-01-02 15:04:05"),
		"daysUntilExpiry": daysUntilExpiry,
		"daysLeft":        daysUntilExpiry, // For frontend compatibility
		"dnsNames":        certInfo.DNSNames,
		"wildcard":        isWildcard,
		"type":            h.determineCertificateType(certInfo),
		"certificatePath": certPath,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *SSLAPIHandler) parseCertificateFile(certPath string) (*x509.Certificate, error) {
	// Read the certificate file
	certData, err := os.ReadFile(certPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read certificate file: %w", err)
	}

	// Decode PEM block
	block, _ := pem.Decode(certData)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// Parse the certificate
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate: %w", err)
	}

	return cert, nil
}

func (h *SSLAPIHandler) updateCertificateStatus(domain string, certInfo *x509.Certificate, daysUntilExpiry int, isValid bool) {
	// TODO: Implement database update
}

func (h *SSLAPIHandler) determineCertificateType(cert *x509.Certificate) string {
	// Check if any DNS name is a wildcard
	for _, name := range cert.DNSNames {
		if strings.HasPrefix(name, "*.") {
			return "wildcard"
		}
	}

	// Check if it's a multi-domain certificate
	if len(cert.DNSNames) > 1 {
		return "multi-domain"
	}

	// Single domain certificate
	return "single-domain"
}
