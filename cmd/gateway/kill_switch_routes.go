package main

import (
	"log"

	"github.com/gorilla/mux"
)

// ============================================================================
// KILL SWITCH API ROUTES REGISTRATION
// ============================================================================
//
// This file handles route registration for kill switch API endpoints.
//
// COMPLIANCE: CLAUDE.md
// - ALL endpoints require admin authentication (RequireAdmin middleware)
// - Full middleware chain: CORS + SecurityHeaders + Logging + Admin Authentication
// - Separated from handlers for Clean Architecture compliance

// RegisterKillSwitchRoutes registers kill switch API routes
func (g *Gateway) RegisterKillSwitchRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Create kill switch configuration
	router.HandleFunc("/api/v1/kill-switch",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleCreateKillSwitch))))).Methods("POST", "OPTIONS")

	// Get kill switch configuration by interface ID (for initial load)
	router.HandleFunc("/api/v1/kill-switch/interface/{interface_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetKillSwitchByInterface))))).Methods("GET", "OPTIONS")

	// Get kill switch configuration by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetKillSwitchByID))))).Methods("GET", "OPTIONS")

	// Update kill switch configuration by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUpdateKillSwitch))))).Methods("PUT", "OPTIONS")

	// Delete kill switch configuration by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleDeleteKillSwitch))))).Methods("DELETE", "OPTIONS")

	// List all kill switch configurations
	router.HandleFunc("/api/v1/kill-switch",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleListKillSwitch))))).Methods("GET", "OPTIONS")

	// Enable kill switch by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}/enable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleEnableKillSwitch))))).Methods("POST", "OPTIONS")

	// Disable kill switch by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}/disable",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleDisableKillSwitch))))).Methods("POST", "OPTIONS")

	// Whitelist management by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}/whitelist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAddWhitelistSubnet))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/kill-switch/{id}/whitelist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleRemoveWhitelistSubnet))))).Methods("DELETE", "OPTIONS")

	// Blacklist management by config ID
	router.HandleFunc("/api/v1/kill-switch/{id}/blacklist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAddBlacklistSubnet))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/kill-switch/{id}/blacklist/subnet",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleRemoveBlacklistSubnet))))).Methods("DELETE", "OPTIONS")

	log.Printf("[INFO] Registered kill switch API routes with admin authentication (11 endpoints)")
}
