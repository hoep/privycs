package main

import (
	"log"
	"database/sql"
	"encoding/json"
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


func (h *SSLAPIHandler) RegisterSSLRoutes(router *mux.Router) {
	// Configuration endpoints with CORS support
	router.HandleFunc("/api/v1/ssl/config/{domain}", h.GetConfiguration).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config", h.GetDefaultConfiguration).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config", h.SaveConfiguration).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/ssl/config/{domain}", h.UpdateConfiguration).Methods("PUT")
	router.HandleFunc("/api/v1/ssl/config/test", h.TestConfiguration).Methods("POST")

	// Certificate management endpoints
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/status", h.GetCertificateStatus).Methods("GET")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/generate", h.GenerateCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/renew", h.RenewCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/deploy", h.DeployCertificate).Methods("POST")
	router.HandleFunc("/api/v1/ssl/certificate/{domain}/export", h.ExportCertificate).Methods("GET")

	// Auto-renewal endpoints
	router.HandleFunc("/api/v1/ssl/auto-renewal/{domain}/status", h.GetAutoRenewalStatus).Methods("GET")
	router.HandleFunc("/api/v1/ssl/auto-renewal/configure", h.ConfigureAutoRenewal).Methods("POST")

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
