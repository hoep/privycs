package main

import (
	"github.com/gorilla/mux"
)

// registerPublicRoutes registers public API endpoints (no authentication required)
func (g *Gateway) registerPublicRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// WebSocket endpoint for agents
	router.HandleFunc("/ws/agent", g.HandleWebSocket)

	// WebSocket endpoint for browser frontend
	router.HandleFunc("/ws/metrics", g.HandleBrowserWebSocket)

	// Health endpoints
	router.HandleFunc("/health",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(g.apiHandlers.HandleHealth)))
	router.HandleFunc("/api/health",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(g.apiHandlers.HandleHealth)))

	// Latency API endpoint (optional authentication)
	router.HandleFunc("/api/v1/latency",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.OptionalAuthentication(g.latencyMonitor.HandleLatencyAPI))))

	// Prometheus metrics endpoint: open to a Prometheus on this host, with an API
	// key from anywhere else. See LocalOrAPIAccess.
	prometheusHandler := NewPrometheusMetricsHandler(g)
	router.HandleFunc("/metrics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LocalOrAPIAccess(prometheusHandler.HandleMetrics))))

	// Agent binary download (used by enrollment install script on fresh servers)
	router.HandleFunc("/downloads/privycs-agent-{arch}", g.handleAgentBinaryDownload)

	// Agent binary version check (agents poll this to discover available updates)
	router.HandleFunc("/api/v1/agent/version-check", g.handleAgentVersionCheck).Methods("GET")

	// Branded error-page config, read-only, for the SPA NotFoundView. A 404 has
	// nothing to hide and can occur before login.
	router.HandleFunc("/api/v1/branding/error-page",
		authMiddleware.CORSMiddleware(g.handlePublicErrorPageConfig)).Methods("GET", "OPTIONS")

	// nginx error_page proxy target: nginx maps its own 404s here. Internal by
	// virtue of the :8090 bind being localhost-only; nginx reaches it, the world
	// does not.
	router.HandleFunc("/internal/error/404", g.HandleNginxErrorPage).Methods("GET")
}
