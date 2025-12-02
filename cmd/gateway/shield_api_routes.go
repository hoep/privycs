package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// registerShieldRoutes registers shield visualization API routes
// All routes require JWT authentication via middleware
func (g *Gateway) registerShieldRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Shield visualization routes (all require JWT auth via middleware)
	// GET /api/v1/vpn/overlay/active-shields - Get all active shield connections
	// Query params: interface, policy, max_latency (optional filters)
	router.HandleFunc("/api/v1/vpn/overlay/active-shields",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(http.HandlerFunc(g.HandleGetActiveShields)))))).Methods("GET", "OPTIONS")

	// GET /api/v1/vpn/overlay/shields/{peer_id} - Get specific shield details
	router.HandleFunc("/api/v1/vpn/overlay/shields/{peer_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(http.HandlerFunc(g.HandleGetShieldDetails)))))).Methods("GET", "OPTIONS")

	// POST /api/v1/vpn/overlay/shields/{peer_id}/change-exit - Change exit point
	// Body: { "new_exit_peer_id": int, "reason": string }
	router.HandleFunc("/api/v1/vpn/overlay/shields/{peer_id}/change-exit",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(http.HandlerFunc(g.HandleChangeShieldExit)))))).Methods("POST", "OPTIONS")

	// GET /api/v1/vpn/overlay/exit-points - Get available exit points
	router.HandleFunc("/api/v1/vpn/overlay/exit-points",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(http.HandlerFunc(g.HandleGetExitPoints)))))).Methods("GET", "OPTIONS")

	// GET /api/v1/vpn/overlay/shield-stats - Get shield statistics
	router.HandleFunc("/api/v1/vpn/overlay/shield-stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(http.HandlerFunc(g.HandleGetShieldStats)))))).Methods("GET", "OPTIONS")
}
