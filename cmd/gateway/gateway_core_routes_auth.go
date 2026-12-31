package main

import (
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerAuthRoutes registers authentication and protected API endpoints
func (g *Gateway) registerAuthRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Authentication endpoints (public and protected)
	if g.authManager != nil {
		authEndpoints := NewAuthEndpoints(g)
		authEndpoints.RegisterAuthRoutes(router)
		logger.Info("Authentication endpoints registered")
	}

	// Protected API endpoints (authentication required)
	router.HandleFunc("/api/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleStatus)))))
	router.HandleFunc("/api/metrics",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleMetrics)))))
	router.HandleFunc("/api/command",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleCommand)))))
	router.HandleFunc("/api/agents",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleAgentList)))))
	// API v1 route for agents list (same handler as /api/agents)
	router.HandleFunc("/api/v1/agents",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleAgentList)))))
	router.HandleFunc("/api/dashboard/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleDashboardStats)))))
	router.HandleFunc("/api/v1/activity",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetActivity)))))
	router.HandleFunc("/api/servers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleServers)))))
	router.HandleFunc("/api/interfaces",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleInterfaces)))))
	router.HandleFunc("/api/v1/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleConfig))))).Methods("GET", "OPTIONS")

	// VPN Bulk Peer Operations (authentication required)
	router.HandleFunc("/api/v1/vpn/interfaces/{id}/peers/bulk",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleBulkPeerOperation))))).Methods("POST", "OPTIONS")

	// Bulk operation progress endpoint (authentication required)
	router.HandleFunc("/api/v1/vpn/bulk-operations/{operation_id}/progress",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetBulkOperationProgress))))).Methods("GET", "OPTIONS")

	// Peer Templates API (authentication required)
	router.HandleFunc("/api/v1/vpn/peer-templates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleListPeerTemplates))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peer-templates/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetPeerTemplate))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peer-templates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCreatePeerTemplate))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peer-templates/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleUpdatePeerTemplate))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/peer-templates/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDeletePeerTemplate))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/vpn/interfaces/{id}/templates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleListTemplatesByInterface))))).Methods("GET", "OPTIONS")

	// API Key Management endpoints (authentication required)
	router.HandleFunc("/api/v1/auth/api-keys",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAuthentication(g.HandleCreateAPIKey))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/auth/api-keys",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAuthentication(g.HandleListAPIKeys))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/auth/api-keys/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.RequireAuthentication(authMiddleware.SessionOnly(g.HandleRevokeAPIKey)))).Methods("DELETE", "OPTIONS")

	// OpenVPN Client Templates API (authentication required)
	router.HandleFunc("/api/v1/openvpn/client-templates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleListOpenVPNClientTemplates))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/openvpn/client-templates/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetOpenVPNClientTemplate))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/openvpn/client-templates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCreateOpenVPNClientTemplate))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/openvpn/client-templates/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleUpdateOpenVPNClientTemplate))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/openvpn/client-templates/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDeleteOpenVPNClientTemplate))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/openvpn/interfaces/{id}/templates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleListOpenVPNClientTemplatesByInterface))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/openvpn/client-templates/{id}/ccd",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGenerateCCDFromTemplate))))).Methods("GET", "OPTIONS")
}
