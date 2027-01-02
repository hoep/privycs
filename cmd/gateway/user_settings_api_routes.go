package main

import (
	"github.com/gorilla/mux"
)

// RegisterUserSettingsRoutes registers user settings API routes
func (api *UserSettingsAPI) RegisterUserSettingsRoutes(router *mux.Router) {
	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(api.gateway)

	// User Settings endpoints - require authentication
	router.HandleFunc("/api/v1/user/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.GetUserSettings))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.UpdateUserSettings))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/user/settings",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.PatchUserSettings))))).Methods("PATCH", "OPTIONS")

	// User Profile endpoints - require authentication
	router.HandleFunc("/api/v1/user/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(api.GetUserProfile))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/user/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(api.UpdateUserProfile)))))).Methods("PUT", "OPTIONS")

	// Change Password endpoint - require authentication
	router.HandleFunc("/api/v1/user/change-password",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(api.ChangePassword)))))).Methods("POST", "OPTIONS")

}
