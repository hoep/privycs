package main

import (
	"database/sql"

	"github.com/gorilla/mux"
)

// RegisterOverlayProviderRoutes registers all overlay provider API routes with authentication
func RegisterOverlayProviderRoutes(
	router *mux.Router,
	getDB func() *sql.DB,
	gateway *Gateway,
	authMiddleware *AuthMiddleware,
) {
	handler := NewOverlayProviderAPIHandler(getDB, gateway)

	// Import overlay provider from .conf file
	// POST /api/v1/overlay/providers/import
	router.HandleFunc("/api/v1/overlay/providers/import",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleImportProvider))))).Methods("POST", "OPTIONS")

	// List overlay providers with filters
	// GET /api/v1/overlay/providers?interface_id=1&country_code=DE&healthy_only=true
	router.HandleFunc("/api/v1/overlay/providers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleListProviders))))).Methods("GET", "OPTIONS")

	// Activate overlay provider (sends WebSocket command to agent)
	// POST /api/v1/overlay/providers/activate
	router.HandleFunc("/api/v1/overlay/providers/activate",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleActivateProvider))))).Methods("POST", "OPTIONS")

	// Health check overlay provider
	// POST /api/v1/overlay/providers/{provider_id}/health-check
	router.HandleFunc("/api/v1/overlay/providers/{provider_id}/health-check",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleHealthCheckProvider))))).Methods("POST", "OPTIONS")

	// Delete overlay provider
	// DELETE /api/v1/overlay/providers/{provider_id}
	router.HandleFunc("/api/v1/overlay/providers/{provider_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleDeleteProvider))))).Methods("DELETE", "OPTIONS")

	// Set routing policy for interface
	// POST /api/v1/overlay/routing-policy
	router.HandleFunc("/api/v1/overlay/routing-policy",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleSetRoutingPolicy))))).Methods("POST", "OPTIONS")

	// Get routing policy for interface
	// GET /api/v1/overlay/routing-policy?interface_id=X
	router.HandleFunc("/api/v1/overlay/routing-policy",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleGetRoutingPolicy))))).Methods("GET", "OPTIONS")

	// Select best endpoint based on policy
	// POST /api/v1/overlay/select-endpoint
	router.HandleFunc("/api/v1/overlay/select-endpoint",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(
						handler.HandleSelectBestEndpoint))))).Methods("POST", "OPTIONS")
}
