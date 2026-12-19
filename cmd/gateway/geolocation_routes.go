package main

import (
	"github.com/gorilla/mux"
)

// registerGeolocationRoutes registers all geolocation database management routes
func registerGeolocationRoutes(router *mux.Router, g *Gateway, authMiddleware *AuthMiddleware) {
	// Geolocation database management (admin only)
	router.HandleFunc("/api/v1/admin/geolocation/status",
		authMiddleware.RequireAdmin(g.handleGetGeolocationStatus)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/admin/geolocation/deploy",
		authMiddleware.RequireAdmin(g.handleDeployGeolocation)).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/geolocation/check-update",
		authMiddleware.RequireAdmin(g.handleCheckGeolocationUpdate)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/admin/geolocation/download-update",
		authMiddleware.RequireAdmin(g.handleDownloadGeolocationUpdate)).Methods("POST", "OPTIONS")

	// MaxMind credentials for the official download (license key write-only)
	router.HandleFunc("/api/v1/admin/geolocation/maxmind",
		authMiddleware.RequireAdmin(g.handleGetGeoMaxMind)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/admin/geolocation/maxmind",
		authMiddleware.RequireAdmin(g.handleSetGeoMaxMind)).Methods("PUT")

	// Geolocation IP lookup (authenticated users - no admin required)
	router.HandleFunc("/api/v1/geolocation/lookup",
		authMiddleware.RequireAdmin(g.handleGeolocationLookup)).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/geolocation/batch-lookup",
		authMiddleware.RequireAdmin(g.handleBatchGeolocationLookup)).Methods("POST", "OPTIONS")
}
