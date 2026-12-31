package main

import (
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerSelfServiceRoutes registers user self-service API endpoints
// These endpoints are accessible by both 'user' and 'admin' roles
// and are scoped to the authenticated user's own data
func (g *Gateway) registerSelfServiceRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Profile
	router.HandleFunc("/api/v1/self/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfProfile))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/self/profile",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(g.HandleSelfUpdateProfile)))).Methods("PUT", "OPTIONS")

	// Password
	router.HandleFunc("/api/v1/self/password",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(authMiddleware.SessionOnly(g.HandleSelfChangePassword)))).Methods("PUT", "OPTIONS")

	// Devices (own VPN peers/connections)
	router.HandleFunc("/api/v1/self/devices",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfDevices))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/self/devices/{id}/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfDeviceConfig))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/self/devices/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfDeleteDevice))).Methods("DELETE", "OPTIONS")

	// Activity (own recent auth-audit events)
	router.HandleFunc("/api/v1/self/activity",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfActivity))).Methods("GET", "OPTIONS")

	// Sessions
	router.HandleFunc("/api/v1/self/sessions",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfSessions))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/self/sessions/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfRevokeSession))).Methods("DELETE", "OPTIONS")

	// Linked TVs
	router.HandleFunc("/api/v1/self/tvs",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfTVs))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/self/tvs/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireUserOrAdmin(g.HandleSelfUnlinkTV))).Methods("DELETE", "OPTIONS")

	logger.Info("User self-service API endpoints registered")
}
