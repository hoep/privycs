package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// registerNATTraversalRoutes registers all NAT traversal API routes.
// Called from registerAllRoutes() during gateway initialization.
func (g *Gateway) registerNATTraversalRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	wrap := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(handler))))
	}

	// Global STUN/TURN config
	router.Handle("/api/v1/nat-traversal/config", wrap(g.HandleGetNATTraversalConfig)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/nat-traversal/config", wrap(g.HandleUpdateNATTraversalConfig)).Methods("PUT", "OPTIONS")

	// Server status
	router.Handle("/api/v1/nat-traversal/status", wrap(g.HandleGetNATTraversalStatus)).Methods("GET", "OPTIONS")

	// TURN credentials
	router.Handle("/api/v1/nat-traversal/credentials", wrap(g.HandleGenerateTURNCredential)).Methods("POST", "OPTIONS")

	// Relay sessions
	router.Handle("/api/v1/nat-traversal/sessions", wrap(g.HandleGetNATTraversalSessions)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/nat-traversal/sessions/{id}", wrap(g.HandleDeleteNATTraversalSession)).Methods("DELETE", "OPTIONS")

	// Per-agent TCP tunnel config (legacy single-tunnel)
	router.Handle("/api/v1/agents/{agent_id}/tcp-tunnel", wrap(g.HandleGetAgentTCPTunnelConfig)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/agents/{agent_id}/tcp-tunnel", wrap(g.HandleUpdateAgentTCPTunnelConfig)).Methods("PUT", "OPTIONS")

	// Multi-interface TCP tunnels
	router.Handle("/api/v1/agents/{agent_id}/tcp-tunnels", wrap(g.HandleGetTCPTunnels)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/agents/{agent_id}/tcp-tunnels", wrap(g.HandleCreateTCPTunnel)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/tcp-tunnels/{id}", wrap(g.HandleUpdateTCPTunnel)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/tcp-tunnels/{id}", wrap(g.HandleDeleteTCPTunnel)).Methods("DELETE", "OPTIONS")
}
