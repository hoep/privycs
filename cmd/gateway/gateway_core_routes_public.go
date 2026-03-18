package main

import (
	"log"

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

	// Prometheus metrics endpoint (no auth — standard for Prometheus scraping)
	prometheusHandler := NewPrometheusMetricsHandler(g)
	router.HandleFunc("/metrics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(prometheusHandler.HandleMetrics)))

	// Agent binary download (used by enrollment install script on fresh servers)
	router.HandleFunc("/downloads/privycs-agent-{arch}", g.handleAgentBinaryDownload)

	// Agent binary version check (agents poll this to discover available updates)
	router.HandleFunc("/api/v1/agent/version-check", g.handleAgentVersionCheck).Methods("GET")

	// Web Access reverse proxy catch-all (must be registered last)
	// The proxy handler validates Host against known domains and returns 404 for unknown hosts
	if g.webAccessRepo != nil {
		proxyHandler := NewWebAccessProxyHandler(g, g.webAccessRepo)
		router.PathPrefix("/").Handler(proxyHandler)
		log.Println("Web Access reverse proxy handler registered (catch-all)")
	}
}
