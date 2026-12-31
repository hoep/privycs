package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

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
		logger.Error("Failed to encode JSON response: %v", err)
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
	configData, err := os.ReadFile(privycsConfigPath())
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Configuration not found", nil)
		return
	}

	var config map[string]interface{}
	if err := json.Unmarshal(configData, &config); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Invalid configuration", nil)
		return
	}

	// Without its secrets: database password, JWT signing secret and agent
	// token used to be returned in clear.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	h.respondJSON(w, redactSecretConfig(config))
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

// healthDBTimeout is how long the health check waits for the database.
const healthDBTimeout = 2 * time.Second

// databaseAnswers reports whether the database answers a ping in time.
func (h *APIHandlers) databaseAnswers(ctx context.Context) bool {
	if h.gateway == nil || h.gateway.dbManager == nil {
		return false
	}
	db := h.gateway.dbManager.GetDB()
	if db == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, healthDBTimeout)
	defer cancel()
	return db.PingContext(ctx) == nil
}

// HandleHealth answers 200 "healthy", or 503 "unhealthy" while the database
// does not answer: without it the gateway can do next to nothing.
func (h *APIHandlers) HandleHealth(w http.ResponseWriter, r *http.Request) {
	status, code := "healthy", http.StatusOK
	if !h.databaseAnswers(r.Context()) {
		status, code = "unhealthy", http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	response := map[string]interface{}{
		"status":  status,
		"service": "privycs-gateway",
		"version": version.GetInfo(),
	}

	h.respondJSON(w, response)
}

// HandleDashboardStats returns dashboard statistics
func (h *APIHandlers) HandleDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats := h.gateway.GetDashboardStats(r.Context())
	h.sendJSON(w, stats)
}

// HandleServers returns server information
func (h *APIHandlers) HandleServers(w http.ResponseWriter, r *http.Request) {
	servers := h.gateway.GetServerList(r.Context())
	h.sendJSON(w, servers)
}

// HandleInterfaces returns network interfaces
func (h *APIHandlers) HandleInterfaces(w http.ResponseWriter, r *http.Request) {
	interfaces := h.gateway.GetNetworkInterfaces(r.Context())
	h.sendJSON(w, interfaces)
}

// sendJSON sends JSON response
func (h *APIHandlers) sendJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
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
			// #nosec G304 -- Path validated by security.ValidatePath above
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

// Configuration handlers moved to gateway_handlers_config.go for better code organization
// - HandleConfigPrivycs: Reads and returns the entire Privycs configuration
// - HandleConfigPrivycsSystem: Updates system configuration
// - saveConfig: Saves configuration to file with backup and atomic write
