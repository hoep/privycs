package main

import (
	"log"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/hoep/privycs/internal/version"
	"github.com/hoep/privycs/pkg/security"
)

// APIHandlers contains all HTTP API handlers
type APIHandlers struct {
	gateway *Gateway
}

// NewAPIHandlers creates new API handlers
func NewAPIHandlers(gateway *Gateway) *APIHandlers {
	return &APIHandlers{gateway: gateway}
}

// HandleConfig returns the runtime configuration for frontend
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *APIHandlers) respondJSON(w http.ResponseWriter, data interface{}) {
 if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}


func (h *APIHandlers) HandleConfig(w http.ResponseWriter, r *http.Request) {
	// CORS headers are handled by nginx reverse proxy
	// Only set Vary header to indicate that response varies by origin
	w.Header().Set("Vary", "Origin")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Load and return the privycs.json configuration
	configData, err := os.ReadFile("config/privycs.json")
	if err != nil {
		http.Error(w, "Configuration not found", http.StatusNotFound)
		return
	}

	var config map[string]interface{}
 if err := json.Unmarshal(configData, &config); err != nil {
		http.Error(w, "Invalid configuration", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	h.respondJSON(w, config)
}

// HandleStatus returns gateway and agents status
func (h *APIHandlers) HandleStatus(w http.ResponseWriter, r *http.Request) {
	agents := h.gateway.GetConnectedAgents()

	response := map[string]interface{}{
		"gateway_status": "operational",
		"agents_count":   len(agents),
		"agents":         agents,
		"database":       h.gateway.dbManager.HealthCheck(),
		"timestamp":      time.Now(),
	}

	h.sendJSON(w, response)
}

// HandleMetrics returns latest metrics from database
func (h *APIHandlers) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	limitStr := r.URL.Query().Get("limit")

	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	metrics, err := h.gateway.dbManager.GetLatestMetrics(agentID, limit)
	if err != nil {
		h.sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.sendJSON(w, metrics)
}

// HandleCommand sends command to agent
func (h *APIHandlers) HandleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var cmd struct {
		AgentID string                 `json:"agent_id"`
		Command map[string]interface{} `json:"command"`
	}

 if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

 if err := h.gateway.SendCommandToAgent(cmd.AgentID, cmd.Command); err != nil {
		h.sendError(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.sendJSON(w, map[string]string{
		"status":   "command sent",
		"agent_id": cmd.AgentID,
	})
}

// HandleAgentList returns list of connected agents
func (h *APIHandlers) HandleAgentList(w http.ResponseWriter, r *http.Request) {
	agents := h.gateway.GetConnectedAgents()
	h.sendJSON(w, agents)
}

// HandleHealth returns health status
func (h *APIHandlers) HandleHealth(w http.ResponseWriter, r *http.Request) {
	// Return version information in health check
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := map[string]interface{}{
		"status":  "healthy",
		"service": "privycs-gateway",
		"version": version.GetInfo(),
	}

	h.respondJSON(w, response)
}

// HandleDashboardStats returns dashboard statistics
func (h *APIHandlers) HandleDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats := h.gateway.GetDashboardStats()
	h.sendJSON(w, stats)
}

// HandleServers returns server information
func (h *APIHandlers) HandleServers(w http.ResponseWriter, r *http.Request) {
	servers := h.gateway.GetServerList()
	h.sendJSON(w, servers)
}

// HandleInterfaces returns network interfaces
func (h *APIHandlers) HandleInterfaces(w http.ResponseWriter, r *http.Request) {
	interfaces := h.gateway.GetNetworkInterfaces()
	h.sendJSON(w, interfaces)
}

// sendJSON sends JSON response
func (h *APIHandlers) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
 if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

// sendError sends error response
func (h *APIHandlers) sendError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	h.respondJSON(w, map[string]string{
		"error": message,
	})
}

// HandleReloadCertificates reloads TLS certificates without restarting the server
func (h *APIHandlers) HandleReloadCertificates(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get certificate paths from gateway config
	certFile := h.gateway.config.CertFile
	keyFile := h.gateway.config.KeyFile

	if certFile == "" || keyFile == "" {
		h.sendError(w, "TLS not configured - certificate paths not set", http.StatusBadRequest)
		return
	}

	// Check if certificate files exist
	if _, err := os.Stat(certFile); os.IsNotExist(err) {
		h.sendError(w, fmt.Sprintf("Certificate file not found: %s", certFile), http.StatusNotFound)
		return
	}

	if _, err := os.Stat(keyFile); os.IsNotExist(err) {
		h.sendError(w, fmt.Sprintf("Private key file not found: %s", keyFile), http.StatusNotFound)
		return
	}

	// Load new certificate
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		h.sendError(w, fmt.Sprintf("Failed to load certificate: %v", err), http.StatusInternalServerError)
		return
	}

	// Update TLS config with new certificate
	if h.gateway.tlsConfig != nil {
		h.gateway.tlsConfig.Certificates = []tls.Certificate{cert}

		// Also update the HTTP server's TLS config if it exists
		if h.gateway.httpServer != nil && h.gateway.httpServer.TLSConfig != nil {
			h.gateway.httpServer.TLSConfig.Certificates = []tls.Certificate{cert}
		}
	}

	response := map[string]interface{}{
		"status":    "success",
		"message":   "TLS certificates reloaded successfully",
		"timestamp": time.Now(),
		"cert_file": certFile,
		"key_file":  keyFile,
	}

	h.sendJSON(w, response)
}

// HandleCertificateStatus returns information about the current TLS certificate
func (h *APIHandlers) HandleCertificateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	certFile := h.gateway.config.CertFile
	keyFile := h.gateway.config.KeyFile

	response := map[string]interface{}{
		"tls_enabled": h.gateway.config.TLSEnabled,
		"cert_file":   certFile,
		"key_file":    keyFile,
		"timestamp":   time.Now(),
	}

	// If TLS is enabled and certificate file exists, get certificate details
	if h.gateway.config.TLSEnabled && certFile != "" {
		// Validate cert file path
		if err := security.ValidatePath(certFile); err == nil {
			if certData, err := os.ReadFile(certFile); err == nil {
				if block, _ := tls.X509KeyPair(certData, nil); len(block.Certificate) > 0 {
					if cert, err := x509.ParseCertificate(block.Certificate[0]); err == nil {
						response["certificate"] = map[string]interface{}{
							"subject":         cert.Subject.String(),
							"issuer":          cert.Issuer.String(),
							"not_before":      cert.NotBefore,
							"not_after":       cert.NotAfter,
							"dns_names":       cert.DNSNames,
							"valid":           time.Now().Before(cert.NotAfter) && time.Now().After(cert.NotBefore),
							"expires_in_days": int(time.Until(cert.NotAfter).Hours() / 24),
						}
					}
				}
			}
		}
	}

	h.sendJSON(w, response)
}

// enableCORS sets CORS headers for API responses
func (h *APIHandlers) enableCORS(w http.ResponseWriter) {
	// CORS is handled by nginx - don't add duplicate headers
	// Only set Content-Type for JSON responses
	w.Header().Set("Content-Type", "application/json")
}

// HandleConfigPrivycs returns the full privycs.json configuration
func (h *APIHandlers) HandleConfigPrivycs(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Read the configuration file
	configPath := "/home/privycs/projects/privycs/config/privycs.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	// Parse the configuration
	var config map[string]interface{}
 if err := json.Unmarshal(data, &config); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	h.sendJSON(w, map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// HandleConfigPrivycsSystem saves system configuration
func (h *APIHandlers) HandleConfigPrivycsSystem(w http.ResponseWriter, r *http.Request) {
	h.enableCORS(w)
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Read the request body
	var updates map[string]interface{}
 if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Invalid request body: %v", err),
		})
		return
	}

	// Read existing configuration
	configPath := "/home/privycs/projects/privycs/config/privycs.json"
	data, err := os.ReadFile(configPath)
	if err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to read configuration: %v", err),
		})
		return
	}

	var config map[string]interface{}
 if err := json.Unmarshal(data, &config); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to parse configuration: %v", err),
		})
		return
	}

	// Update system configuration
	if env, ok := updates["environment"]; ok {
		config["environment"] = env
	}
	if sysConfig, ok := updates["system_config"]; ok {
		config["system_config"] = sysConfig
	}
	if logging, ok := updates["logging"]; ok {
		config["logging"] = logging
	}

	// Save the updated configuration
 if err := h.saveConfig(configPath, config); err != nil {
		h.sendJSON(w, map[string]interface{}{
			"success": false,
			"error":   fmt.Sprintf("Failed to save configuration: %v", err),
		})
		return
	}

	h.sendJSON(w, map[string]interface{}{
		"success": true,
		"message": "System configuration saved successfully",
	})
}

// saveConfig saves configuration to file
func (h *APIHandlers) saveConfig(configPath string, config map[string]interface{}) error {
	// Validate config path
 if err := security.ValidatePath(configPath); err != nil {
		return fmt.Errorf("config path validation failed for '%s': %w", configPath, err)
	}

	// Create a backup
	backupPath := configPath + ".backup"
	if data, err := os.ReadFile(configPath); err == nil {
		// Configuration backup - owner only for security
		os.WriteFile(backupPath, data, 0600)
	}

	// Marshal the configuration with indentation
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal configuration: %v", err)
	}

	// Write to a temporary file first
	tempFile := configPath + ".tmp"
	// Temporary configuration file - owner only for security
 if err := os.WriteFile(tempFile, data, 0600); err != nil {
		return fmt.Errorf("failed to write temporary file: %v", err)
	}

	// Rename the temporary file to the actual configuration file
 if err := os.Rename(tempFile, configPath); err != nil {
		// Try to restore from backup if rename fails
		// Validate backup path (it's derived from configPath, so should be safe, but validate anyway)
		if verr := security.ValidatePath(backupPath); verr == nil {
			if backupData, berr := os.ReadFile(backupPath); berr == nil {
				// Configuration restore - owner only for security
				os.WriteFile(configPath, backupData, 0600)
			}
		}
		return fmt.Errorf("failed to save configuration: %v", err)
	}

	return nil
}
