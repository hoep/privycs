package main

import (
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// UserManagementAPI handles all user management endpoints with Clean Architecture
type UserManagementAPI struct {
	gateway  *Gateway
	service  *UserManagementService
	handlers *UserManagementHandlers
}

// NewUserManagementAPI creates a new user management API handler with Clean Architecture
func NewUserManagementAPI(gateway *Gateway) *UserManagementAPI {
	// Initialize service layer with dependencies
	service := NewUserManagementService(
		gateway.connectionPool.GetDB(),
		gateway.authManager,
		gateway.jwtManager,
	)

	// Initialize handlers layer
	handlers := NewUserManagementHandlers(service)
	handlers.gateway = gateway

	return &UserManagementAPI{
		gateway:  gateway,
		service:  service,
		handlers: handlers,
	}
}

// All types and DTOs have been extracted to user_management_types.go

// RegisterUserManagementEndpoints registers all user management API endpoints with Clean Architecture
func (api *UserManagementAPI) RegisterUserManagementEndpoints(router *mux.Router, authMiddleware *AuthMiddleware) {
	logger.Info("Registering User Management API endpoints with Clean Architecture...")

	// All endpoints require authentication and admin role
	adminOnly := authMiddleware.RequireRole("admin")

	// User statistics - MUST BE BEFORE /api/v1/users/{id} to avoid routing conflict
	router.HandleFunc("/api/v1/users/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.GetUserStats))))).Methods("GET", "OPTIONS")

	// User list and search
	router.HandleFunc("/api/v1/users",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.GetUsers))))).Methods("GET", "OPTIONS")

	// Single user details
	router.HandleFunc("/api/v1/users/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.GetUser))))).Methods("GET", "OPTIONS")

	// Update user (general update)
	router.HandleFunc("/api/v1/users/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.UpdateUser))))).Methods("PUT", "OPTIONS")

	// Update user role
	router.HandleFunc("/api/v1/users/{id}/role",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.UpdateUserRole))))).Methods("PUT", "OPTIONS")

	// Set a user's password (administrator action). Every other password
	// endpoint is self-service and needs the current password or a mail
	// round-trip, which leaves a locked-out account unreachable.
	router.HandleFunc("/api/v1/users/{id}/password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.SetUserPassword))))).Methods("PUT", "OPTIONS")

	// Toggle user active status
	router.HandleFunc("/api/v1/users/{id}/toggle-active",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.ToggleUserActive))))).Methods("POST", "OPTIONS")

	// Create new user
	router.HandleFunc("/api/v1/users",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.CreateUser))))).Methods("POST", "OPTIONS")

	// Delete user
	router.HandleFunc("/api/v1/users/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				adminOnly(
					authMiddleware.LoggingMiddleware(api.handlers.DeleteUser))))).Methods("DELETE", "OPTIONS")

	logger.Info("User Management API endpoints registered successfully with Clean Architecture")
}

// All handler methods have been extracted to user_management_handlers.go
// The API now delegates to the handlers layer following Clean Architecture principles

// All helper methods have been extracted to user_management_service.go and user_management_handlers.go
// following Clean Architecture separation of concerns
