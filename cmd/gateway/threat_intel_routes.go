package main

import (
	"github.com/gorilla/mux"
)

// registerThreatIntelRoutes registers all threat intelligence API routes
func (g *Gateway) registerThreatIntelRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Single IP Lookup
	// GET /api/v1/admin/threat-intel/lookup?ip={ip}
	router.HandleFunc("/api/v1/admin/threat-intel/lookup",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleThreatIntelLookup))))).Methods("GET", "OPTIONS")

	// Batch IP Lookup (max 10 IPs)
	// POST /api/v1/admin/threat-intel/batch-lookup
	router.HandleFunc("/api/v1/admin/threat-intel/batch-lookup",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleThreatIntelBatchLookup))))).Methods("POST", "OPTIONS")

	// Get Settings (with masked API keys)
	// GET /api/v1/admin/threat-intel/settings
	router.HandleFunc("/api/v1/admin/threat-intel/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetThreatIntelSettings))))).Methods("GET", "OPTIONS")

	// Update Settings
	// PUT /api/v1/admin/threat-intel/settings
	router.HandleFunc("/api/v1/admin/threat-intel/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUpdateThreatIntelSettings))))).Methods("PUT", "OPTIONS")

	// Get Service Status (rate limits, cache size, etc.)
	// GET /api/v1/admin/threat-intel/status
	router.HandleFunc("/api/v1/admin/threat-intel/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleThreatIntelStatus))))).Methods("GET", "OPTIONS")

	// Clear Cache
	// DELETE /api/v1/admin/threat-intel/cache
	router.HandleFunc("/api/v1/admin/threat-intel/cache",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleClearThreatIntelCache))))).Methods("DELETE", "OPTIONS")

	// Test Connection (queries test IP to verify API keys work)
	// POST /api/v1/admin/threat-intel/test
	router.HandleFunc("/api/v1/admin/threat-intel/test",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleTestThreatIntelConnection))))).Methods("POST", "OPTIONS")
}
