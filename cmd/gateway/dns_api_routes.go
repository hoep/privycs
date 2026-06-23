package main

import (
	"database/sql"

	"github.com/gorilla/mux"
)

// =============================================================================
// DNS API ROUTES REGISTRATION
// =============================================================================
//
// Registers DNS configuration API endpoints with the router.
// All endpoints require admin authentication.
//
// ENDPOINTS:
// GET    /api/v1/sites/{agent_id}/dns         - Get DNS config
// POST   /api/v1/sites/{agent_id}/dns         - Create DNS config
// PUT    /api/v1/sites/{agent_id}/dns         - Update DNS config
// DELETE /api/v1/sites/{agent_id}/dns         - Delete DNS config
// POST   /api/v1/sites/{agent_id}/dns/sync    - Trigger sync
// GET    /api/v1/dns/configs                  - List all configs
// GET    /api/v1/dns/metrics                  - Get all metrics
// GET    /api/v1/sites/{agent_id}/dns/metrics - Get agent metrics
// GET    /api/v1/sites/{agent_id}/dns/audit   - Get agent audit log

// RegisterDNSAPIRoutes registers all DNS configuration API routes
func RegisterDNSAPIRoutes(router *mux.Router, getDB func() *sql.DB, authMiddleware *AuthMiddleware, gateway *Gateway) {
	handler := NewDNSAPIHandler(getDB, gateway)

	// Per-Agent DNS configuration endpoints
	// GET /api/v1/sites/{agent_id}/dns
	router.HandleFunc("/api/v1/sites/{agent_id}/dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetDNSConfig))))).Methods("GET", "OPTIONS")

	// POST /api/v1/sites/{agent_id}/dns
	router.HandleFunc("/api/v1/sites/{agent_id}/dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleCreateDNSConfig))))).Methods("POST", "OPTIONS")

	// PUT /api/v1/sites/{agent_id}/dns
	router.HandleFunc("/api/v1/sites/{agent_id}/dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleUpdateDNSConfig))))).Methods("PUT", "OPTIONS")

	// DELETE /api/v1/sites/{agent_id}/dns
	router.HandleFunc("/api/v1/sites/{agent_id}/dns",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleDeleteDNSConfig))))).Methods("DELETE", "OPTIONS")

	// POST /api/v1/sites/{agent_id}/dns/sync
	router.HandleFunc("/api/v1/sites/{agent_id}/dns/sync",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleSyncDNSConfig))))).Methods("POST", "OPTIONS")

	// POST /api/v1/sites/{agent_id}/dns/test - DNS resolution test
	router.HandleFunc("/api/v1/sites/{agent_id}/dns/test",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleDNSTest))))).Methods("POST", "OPTIONS")

	// GET /api/v1/sites/{agent_id}/dns/blocklist
	router.HandleFunc("/api/v1/sites/{agent_id}/dns/blocklist",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetDNSBlocklist))))).Methods("GET", "OPTIONS")

	// PUT /api/v1/sites/{agent_id}/dns/blocklist
	router.HandleFunc("/api/v1/sites/{agent_id}/dns/blocklist",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleUpdateDNSBlocklist))))).Methods("PUT", "OPTIONS")

	// GET /api/v1/sites/{agent_id}/dns/metrics
	router.HandleFunc("/api/v1/sites/{agent_id}/dns/metrics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetAgentDNSMetrics))))).Methods("GET", "OPTIONS")

	// GET /api/v1/sites/{agent_id}/dns/audit
	router.HandleFunc("/api/v1/sites/{agent_id}/dns/audit",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetAgentDNSAudit))))).Methods("GET", "OPTIONS")

	// Global DNS endpoints
	// GET /api/v1/dns/configs
	router.HandleFunc("/api/v1/dns/configs",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleListDNSConfigs))))).Methods("GET", "OPTIONS")

	// GET /api/v1/dns/metrics
	router.HandleFunc("/api/v1/dns/metrics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(handler.HandleGetAllDNSMetrics))))).Methods("GET", "OPTIONS")
}
