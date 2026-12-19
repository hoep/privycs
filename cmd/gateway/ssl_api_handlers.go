package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// SSLAPIHandler handles SSL certificate configuration API endpoints
type SSLAPIHandler struct {
	gateway *Gateway
	getDB   func() *sql.DB
}

// NewSSLAPIHandler creates a new SSL API handler
func NewSSLAPIHandler(gateway *Gateway) *SSLAPIHandler {
	return &SSLAPIHandler{
		gateway: gateway,
		getDB:   gateway.dbManager.GetDB,
	}
}

// RegisterSSLRoutes registers all SSL API routes
// respondJSON encodes and sends JSON response, logging any encoding errors
func (h *SSLAPIHandler) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (h *SSLAPIHandler) RegisterSSLRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Configuration endpoints (protected)
	router.HandleFunc("/api/v1/ssl/config/{domain}", authMiddleware.RequireAdmin(h.GetConfiguration)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config", authMiddleware.RequireAdmin(h.GetDefaultConfiguration)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config", authMiddleware.RequireAdmin(h.SaveConfiguration)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config/{domain}", authMiddleware.RequireAdmin(h.UpdateConfiguration)).Methods("PUT")
	router.HandleFunc("/api/v1/ssl/config/test", authMiddleware.RequireAdmin(h.TestConfiguration)).Methods("POST")

	// Certificate management endpoints (protected)
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/status", authMiddleware.RequireAPIAccess(h.GetCertificateStatus)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/generate", authMiddleware.RequireAdmin(h.GenerateCertificate)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/renew", authMiddleware.RequireAdmin(h.RenewCertificate)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/deploy", authMiddleware.RequireAdmin(h.DeployCertificate)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/export", authMiddleware.RequireAdmin(h.ExportCertificate)).Methods("GET")

	// Auto-renewal endpoints (protected)
	router.HandleFunc("/api/v1/ssl/auto-renewal/{domain}/status", authMiddleware.RequireAPIAccess(h.GetAutoRenewalStatus)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/auto-renewal/configure", authMiddleware.RequireAdmin(h.ConfigureAutoRenewal)).Methods("POST")

	// Service management endpoints (protected)
	router.HandleFunc("/api/v1/ssl/services/{domain}/status", authMiddleware.RequireAPIAccess(h.GetServiceStatus)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/services/reload", authMiddleware.RequireAdmin(h.ReloadServices)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/services/available", authMiddleware.RequireAdmin(h.GetAvailableServices)).Methods("GET")

	// Deployment logs endpoints (protected)
	router.HandleFunc("/api/v1/ssl/logs/{domain}", authMiddleware.RequireAdmin(h.GetDeploymentLogs)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/logs/{domain}", authMiddleware.RequireAdmin(h.ClearDeploymentLogs)).Methods("DELETE")
	router.HandleFunc("/api/v1/ssl/logs/{domain}/stream", authMiddleware.RequireAdmin(h.StreamDeploymentLogs)).Methods("GET")

	// Health and monitoring endpoints (protected)
	router.HandleFunc("/api/v1/ssl/health/dashboard", authMiddleware.RequireAPIAccess(h.GetHealthDashboard)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/health/{domain}/metrics", authMiddleware.RequireAPIAccess(h.GetHealthMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/health/{domain}/check", authMiddleware.RequireAdmin(h.RunHealthCheck)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/events/{domain}", authMiddleware.RequireAdmin(h.GetEvents)).Methods("GET")
}

// TestConfiguration tests DNS configuration
func (h *SSLAPIHandler) TestConfiguration(w http.ResponseWriter, r *http.Request) {
	var config struct {
		Domain         string          `json:"domain"`
		DNSProvider    string          `json:"dnsProvider"`
		DNSCredentials json.RawMessage `json:"dnsCredentials"`
	}

	if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Empty secret fields test the stored credentials: the form no longer
	// receives them, so it sends them empty unless a new token is entered.
	stored, serr := storedDNSCredentials(r.Context(), h.getDB(), config.Domain)
	if serr != nil {
		respondWithError(w, http.StatusInternalServerError, "Stored DNS credentials are unreadable; enter the API token again", nil)
		return
	}
	filled, ferr := fillStoredSecretsJSON(config.DNSCredentials, stored)
	if ferr != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid DNS credentials", nil)
		return
	}
	config.DNSCredentials = filled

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
	h.respondJSON(w, map[string]interface{}{
		"success": success,
		"message": message,
	})
}
