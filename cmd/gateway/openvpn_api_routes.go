package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN API Routes Registration
// ============================================================================

// registerOpenVPNRoutes registers all OpenVPN-related API routes with the Gateway router.
// This function should be called during Gateway initialization in setupAPIRoutes().
// All routes require JWT authentication middleware.
func (g *Gateway) registerOpenVPNRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Helper function to wrap handlers with full middleware chain
	wrap := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAdmin(handler))))
	}

	// ========================================================================
	// Interface Management Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/interfaces", wrap(g.HandleGetOpenVPNInterfaces)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces", wrap(g.HandleCreateOpenVPNInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/import", wrap(g.HandleImportOpenVPNInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}", wrap(g.HandleGetOpenVPNInterface)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}", wrap(g.HandleUpdateOpenVPNInterface)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}", wrap(g.HandleDeleteOpenVPNInterface)).Methods("DELETE", "OPTIONS")

	// ========================================================================
	// Interface Control Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/interfaces/{id}/start", wrap(g.HandleStartOpenVPNInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/stop", wrap(g.HandleStopOpenVPNInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/restart", wrap(g.HandleRestartOpenVPNInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/reload", wrap(g.HandleReloadOpenVPNInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/status", wrap(g.HandleGetOpenVPNInterfaceStatus)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/autostart", wrap(g.HandleSetOpenVPNAutostart)).Methods("PUT", "OPTIONS")

	// ========================================================================
	// Client Management Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/clients", wrap(g.HandleGetOpenVPNClients)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}", wrap(g.HandleGetOpenVPNClient)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/clients", wrap(g.HandleGetOpenVPNInterfaceClients)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/clients", wrap(g.HandleCreateOpenVPNClient)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}", wrap(g.HandleUpdateOpenVPNClient)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}", wrap(g.HandleDeleteOpenVPNClient)).Methods("DELETE", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/disconnect", wrap(g.HandleDisconnectOpenVPNClient)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/regenerate-cert", wrap(g.HandleRegenerateOpenVPNClientCert)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/revoke", wrap(g.HandleRevokeOpenVPNClientCert)).Methods("POST", "OPTIONS")

	// ========================================================================
	// Client Configuration Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/clients/{id}/config", wrap(g.HandleDownloadOpenVPNClientConfig)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/config/preview", wrap(g.HandlePreviewOpenVPNClientConfig)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/config/metadata", wrap(g.HandleGetOpenVPNClientConfigMetadata)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/qrcode", wrap(g.HandleGetOpenVPNClientQRCode)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/users/{user_id}/configs", wrap(g.HandleGetUserOpenVPNConfig)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/regenerate-configs", wrap(g.HandleRegenerateOpenVPNInterfaceConfigs)).Methods("POST", "OPTIONS")

	// ========================================================================
	// PKI Management Routes
	// ========================================================================
	// Alias route for frontend compatibility
	router.Handle("/api/v1/openvpn/pki", wrap(g.HandleGetOpenVPNCAs)).Methods("GET", "OPTIONS")

	router.Handle("/api/v1/openvpn/cas", wrap(g.HandleGetOpenVPNCAs)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas", wrap(g.HandleCreateOpenVPNCA)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}", wrap(g.HandleGetOpenVPNCA)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}", wrap(g.HandleDeleteOpenVPNCA)).Methods("DELETE", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}/rename", wrap(g.HandleRenameOpenVPNCA)).Methods("PATCH", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}/update-crl", wrap(g.HandleUpdateOpenVPNCRL)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}/crl", wrap(g.HandleGetOpenVPNCRL)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}/generate-dh", wrap(g.HandleGenerateDHParams)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/cas/{id}/generate-tls-auth", wrap(g.HandleGenerateTLSAuth)).Methods("POST", "OPTIONS")

	// ========================================================================
	// Hooks Management Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/interfaces/{interface_id}/hooks", wrap(g.HandleGetOpenVPNHooks)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{interface_id}/hooks/{hook_type}", wrap(g.HandleUpdateOpenVPNHook)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/openvpn/hooks/auth", wrap(g.HandleOpenVPNAuthHook)).Methods("POST", "OPTIONS")

	// ========================================================================
	// Analytics Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/metrics", wrap(g.HandleGetOpenVPNMetrics)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/clients/{id}/stats", wrap(g.HandleGetOpenVPNClientStats)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/stats", wrap(g.HandleGetOpenVPNInterfaceStats)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/top-clients", wrap(g.HandleGetOpenVPNTopClients)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/openvpn/interfaces/{id}/connection-history", wrap(g.HandleGetOpenVPNConnectionHistory)).Methods("GET", "OPTIONS")

	// ========================================================================
	// Overlay Routing Routes
	// ========================================================================
	router.Handle("/api/v1/openvpn/routing/trigger-missing", wrap(g.HandleTriggerMissingOpenVPNRouting)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/openvpn/routing/repair-empty", wrap(g.HandleRepairEmptyOpenVPNRouting)).Methods("POST", "OPTIONS")
}

// ============================================================================
// Route Summary
// ============================================================================
//
// INTERFACE MANAGEMENT (11 routes):
//   GET    /api/v1/openvpn/interfaces                        - List interfaces
//   POST   /api/v1/openvpn/interfaces                        - Create interface
//   GET    /api/v1/openvpn/interfaces/{id}                   - Get interface details
//   PUT    /api/v1/openvpn/interfaces/{id}                   - Update interface
//   DELETE /api/v1/openvpn/interfaces/{id}                   - Delete interface
//   POST   /api/v1/openvpn/interfaces/{id}/start             - Start interface
//   POST   /api/v1/openvpn/interfaces/{id}/stop              - Stop interface
//   POST   /api/v1/openvpn/interfaces/{id}/restart           - Restart interface
//   POST   /api/v1/openvpn/interfaces/{id}/reload            - Reload config
//   GET    /api/v1/openvpn/interfaces/{id}/status            - Get interface status
//   PUT    /api/v1/openvpn/interfaces/{id}/autostart         - Set autostart
//
// CLIENT MANAGEMENT (14 routes):
//   GET    /api/v1/openvpn/clients                           - List clients
//   GET    /api/v1/openvpn/clients/{id}                      - Get client details
//   POST   /api/v1/openvpn/interfaces/{id}/clients           - Create client
//   PUT    /api/v1/openvpn/clients/{id}                      - Update client
//   DELETE /api/v1/openvpn/clients/{id}                      - Delete client
//   POST   /api/v1/openvpn/clients/{id}/disconnect           - Disconnect client
//   POST   /api/v1/openvpn/clients/{id}/regenerate-cert      - Regenerate certificate
//   POST   /api/v1/openvpn/clients/{id}/revoke               - Revoke certificate
//   GET    /api/v1/openvpn/clients/{id}/config               - Download .ovpn config file
//   GET    /api/v1/openvpn/clients/{id}/config/preview       - Preview config as JSON
//   GET    /api/v1/openvpn/clients/{id}/config/metadata      - Get config metadata
//   GET    /api/v1/openvpn/clients/{id}/qrcode               - Get QR code (format=png|base64)
//   GET    /api/v1/openvpn/users/{user_id}/configs           - Get user configs
//   POST   /api/v1/openvpn/interfaces/{id}/regenerate-configs - Regenerate all client configs
//
// PKI MANAGEMENT (8 routes):
//   GET    /api/v1/openvpn/cas                               - List CAs
//   POST   /api/v1/openvpn/cas                               - Create CA
//   GET    /api/v1/openvpn/cas/{id}                          - Get CA details
//   DELETE /api/v1/openvpn/cas/{id}                          - Delete CA
//   PATCH  /api/v1/openvpn/cas/{id}/rename                   - Rename CA
//   POST   /api/v1/openvpn/cas/{id}/update-crl               - Update CRL
//   GET    /api/v1/openvpn/cas/{id}/crl                      - Get CRL
//   POST   /api/v1/openvpn/cas/{id}/generate-dh              - Generate DH params
//   POST   /api/v1/openvpn/cas/{id}/generate-tls-auth        - Generate TLS auth key
//
// HOOKS MANAGEMENT (3 routes):
//   GET    /api/v1/openvpn/interfaces/{interface_id}/hooks   - List hooks
//   PUT    /api/v1/openvpn/interfaces/{interface_id}/hooks/{hook_type} - Update hook
//   POST   /api/v1/openvpn/hooks/auth                        - Auth hook callback
//
// ANALYTICS (5 routes):
//   GET    /api/v1/openvpn/metrics                           - Get aggregated metrics
//   GET    /api/v1/openvpn/clients/{id}/stats                - Get client statistics
//   GET    /api/v1/openvpn/interfaces/{id}/stats             - Get interface statistics
//   GET    /api/v1/openvpn/interfaces/{id}/top-clients       - Get top clients by usage
//   GET    /api/v1/openvpn/interfaces/{id}/connection-history - Get connection history
//
// TOTAL: 41 OpenVPN API routes
