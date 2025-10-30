package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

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
		log.Printf("ERROR: Failed to encode JSON response: %v", err)
	}
}

func (h *SSLAPIHandler) RegisterSSLRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Configuration endpoints (protected)
	router.HandleFunc("/api/v1/ssl/config/{domain}", authMiddleware.RequireAuthentication(h.GetConfiguration)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config", authMiddleware.RequireAuthentication(h.GetDefaultConfiguration)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config", authMiddleware.RequireAuthentication(h.SaveConfiguration)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config/{domain}", authMiddleware.RequireAuthentication(h.UpdateConfiguration)).Methods("PUT")
	router.HandleFunc("/api/v1/ssl/config/test", authMiddleware.RequireAuthentication(h.TestConfiguration)).Methods("POST")

	// Certificate management endpoints (protected)
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/status", authMiddleware.RequireAuthentication(h.GetCertificateStatus)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/generate", authMiddleware.RequireAuthentication(h.GenerateCertificate)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/renew", authMiddleware.RequireAuthentication(h.RenewCertificate)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/deploy", authMiddleware.RequireAuthentication(h.DeployCertificate)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/export", authMiddleware.RequireAuthentication(h.ExportCertificate)).Methods("GET")

	// Auto-renewal endpoints (protected)
	router.HandleFunc("/api/v1/ssl/auto-renewal/{domain}/status", authMiddleware.RequireAuthentication(h.GetAutoRenewalStatus)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/auto-renewal/configure", authMiddleware.RequireAuthentication(h.ConfigureAutoRenewal)).Methods("POST")

	// Service management endpoints (protected)
	router.HandleFunc("/api/v1/ssl/services/{domain}/status", authMiddleware.RequireAuthentication(h.GetServiceStatus)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/services/reload", authMiddleware.RequireAuthentication(h.ReloadServices)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/services/available", authMiddleware.RequireAuthentication(h.GetAvailableServices)).Methods("GET")

	// Deployment logs endpoints (protected)
	router.HandleFunc("/api/v1/ssl/logs/{domain}", authMiddleware.RequireAuthentication(h.GetDeploymentLogs)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/logs/{domain}", authMiddleware.RequireAuthentication(h.ClearDeploymentLogs)).Methods("DELETE")
	router.HandleFunc("/api/v1/ssl/logs/{domain}/stream", authMiddleware.RequireAuthentication(h.StreamDeploymentLogs)).Methods("GET")

	// Health and monitoring endpoints (protected)
	router.HandleFunc("/api/v1/ssl/health/dashboard", authMiddleware.RequireAuthentication(h.GetHealthDashboard)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/health/{domain}/metrics", authMiddleware.RequireAuthentication(h.GetHealthMetrics)).Methods("GET")
	router.HandleFunc("/api/v1/ssl/health/{domain}/check", authMiddleware.RequireAuthentication(h.RunHealthCheck)).Methods("POST")
	router.HandleFunc("/api/v1/ssl/events/{domain}", authMiddleware.RequireAuthentication(h.GetEvents)).Methods("GET")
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
	h.respondJSON(w, map[string]interface{}{
		"success": success,
		"message": message,
	})
}
