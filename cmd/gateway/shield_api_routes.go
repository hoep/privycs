package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// registerShieldRoutes registers shield visualization API routes
// All routes require JWT authentication via middleware
func (g *Gateway) registerShieldRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Create authentication chain
	authChain := func(handler func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(handler))))
	}

	// Shield visualization routes (all require JWT auth via middleware)
	shield := router.PathPrefix("/api/v1/vpn/overlay").Subrouter()

	// GET /api/v1/vpn/overlay/active-shields - Get all active shield connections
	// Query params: interface, policy, max_latency (optional filters)
	shield.HandleFunc("/active-shields", authChain(g.HandleGetActiveShields)).Methods("GET", "OPTIONS")

	// GET /api/v1/vpn/overlay/shields/{peer_id} - Get specific shield details
	shield.HandleFunc("/shields/{peer_id}", authChain(g.HandleGetShieldDetails)).Methods("GET", "OPTIONS")

	// POST /api/v1/vpn/overlay/shields/{peer_id}/change-exit - Change exit point
	// Body: { "new_exit_peer_id": int, "reason": string }
	shield.HandleFunc("/shields/{peer_id}/change-exit", authChain(g.HandleChangeShieldExit)).Methods("POST", "OPTIONS")

	// GET /api/v1/vpn/overlay/exit-points - Get available exit points
	shield.HandleFunc("/exit-points", authChain(g.HandleGetExitPoints)).Methods("GET", "OPTIONS")

	// GET /api/v1/vpn/overlay/shield-stats - Get shield statistics
	shield.HandleFunc("/shield-stats", authChain(g.HandleGetShieldStats)).Methods("GET", "OPTIONS")
}
