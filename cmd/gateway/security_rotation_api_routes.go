package main

import (
	"github.com/gorilla/mux"
)

// RegisterSecurityRotationRoutes registers security rotation API routes
func (api *SecurityRotationAPI) RegisterSecurityRotationRoutes(router *mux.Router) {
	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(api.gateway)

	// Database password rotation endpoint
	router.HandleFunc("/api/v1/security/rotate/database-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.RotateDatabasePassword))))).Methods("POST", "OPTIONS")

	// JWT secret rotation endpoint
	router.HandleFunc("/api/v1/security/rotate/jwt-secret",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.RotateJWTSecret))))).Methods("POST", "OPTIONS")

	// Password validation endpoint
	router.HandleFunc("/api/v1/security/validate-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.ValidatePassword))))).Methods("POST", "OPTIONS")

	// Password generation endpoint
	router.HandleFunc("/api/v1/security/generate-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(api.GeneratePassword))))).Methods("POST", "OPTIONS")
}
