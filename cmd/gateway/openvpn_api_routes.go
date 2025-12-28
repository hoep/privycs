package main

import (
	"github.com/gorilla/mux"
)

// ============================================================================
// OpenVPN API Routes Registration
// ============================================================================

// registerOpenVPNRoutes registers all OpenVPN-related API routes with the Gateway router.
// This function should be called during Gateway initialization in setupAPIRoutes().
// All routes require JWT authentication middleware.
func (g *Gateway) registerOpenVPNRoutes(router *mux.Router) {
	// Create OpenVPN subrouter
	ovpn := router.PathPrefix("/api/v1/openvpn").Subrouter()

	// ========================================================================
	// Interface Management Routes
	// ========================================================================
	ovpn.HandleFunc("/interfaces", g.HandleGetOpenVPNInterfaces).Methods("GET")
	ovpn.HandleFunc("/interfaces", g.HandleCreateOpenVPNInterface).Methods("POST")
	ovpn.HandleFunc("/interfaces/import", g.HandleImportOpenVPNInterface).Methods("POST") // Import existing interface from agent
	ovpn.HandleFunc("/interfaces/{id}", g.HandleGetOpenVPNInterface).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}", g.HandleUpdateOpenVPNInterface).Methods("PUT")
	ovpn.HandleFunc("/interfaces/{id}", g.HandleDeleteOpenVPNInterface).Methods("DELETE")

	// ========================================================================
	// Interface Control Routes
	// ========================================================================
	ovpn.HandleFunc("/interfaces/{id}/start", g.HandleStartOpenVPNInterface).Methods("POST")
	ovpn.HandleFunc("/interfaces/{id}/stop", g.HandleStopOpenVPNInterface).Methods("POST")
	ovpn.HandleFunc("/interfaces/{id}/restart", g.HandleRestartOpenVPNInterface).Methods("POST")
	ovpn.HandleFunc("/interfaces/{id}/reload", g.HandleReloadOpenVPNInterface).Methods("POST")
	ovpn.HandleFunc("/interfaces/{id}/status", g.HandleGetOpenVPNInterfaceStatus).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}/autostart", g.HandleSetOpenVPNAutostart).Methods("PUT")

	// ========================================================================
	// Client Management Routes
	// ========================================================================
	ovpn.HandleFunc("/clients", g.HandleGetOpenVPNClients).Methods("GET")
	ovpn.HandleFunc("/clients/{id}", g.HandleGetOpenVPNClient).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}/clients", g.HandleCreateOpenVPNClient).Methods("POST")
	ovpn.HandleFunc("/clients/{id}", g.HandleUpdateOpenVPNClient).Methods("PUT")
	ovpn.HandleFunc("/clients/{id}", g.HandleDeleteOpenVPNClient).Methods("DELETE")
	ovpn.HandleFunc("/clients/{id}/disconnect", g.HandleDisconnectOpenVPNClient).Methods("POST")
	ovpn.HandleFunc("/clients/{id}/regenerate-cert", g.HandleRegenerateOpenVPNClientCert).Methods("POST")
	ovpn.HandleFunc("/clients/{id}/revoke", g.HandleRevokeOpenVPNClientCert).Methods("POST")

	// ========================================================================
	// Client Configuration Routes
	// ========================================================================
	ovpn.HandleFunc("/clients/{id}/config", g.HandleDownloadOpenVPNClientConfig).Methods("GET")
	ovpn.HandleFunc("/clients/{id}/config/preview", g.HandlePreviewOpenVPNClientConfig).Methods("GET")
	ovpn.HandleFunc("/clients/{id}/config/metadata", g.HandleGetOpenVPNClientConfigMetadata).Methods("GET")
	ovpn.HandleFunc("/clients/{id}/qrcode", g.HandleGetOpenVPNClientQRCode).Methods("GET")
	ovpn.HandleFunc("/users/{user_id}/configs", g.HandleGetUserOpenVPNConfig).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}/regenerate-configs", g.HandleRegenerateOpenVPNInterfaceConfigs).Methods("POST")

	// ========================================================================
	// PKI Management Routes
	// ========================================================================
	// Alias route for frontend compatibility
	ovpn.HandleFunc("/pki", g.HandleGetOpenVPNCAs).Methods("GET")

	ovpn.HandleFunc("/cas", g.HandleGetOpenVPNCAs).Methods("GET")
	ovpn.HandleFunc("/cas", g.HandleCreateOpenVPNCA).Methods("POST")
	ovpn.HandleFunc("/cas/{id}", g.HandleGetOpenVPNCA).Methods("GET")
	ovpn.HandleFunc("/cas/{id}", g.HandleDeleteOpenVPNCA).Methods("DELETE")
	ovpn.HandleFunc("/cas/{id}/update-crl", g.HandleUpdateOpenVPNCRL).Methods("POST")
	ovpn.HandleFunc("/cas/{id}/crl", g.HandleGetOpenVPNCRL).Methods("GET")
	ovpn.HandleFunc("/cas/{id}/generate-dh", g.HandleGenerateDHParams).Methods("POST")
	ovpn.HandleFunc("/cas/{id}/generate-tls-auth", g.HandleGenerateTLSAuth).Methods("POST")

	// ========================================================================
	// Hooks Management Routes
	// ========================================================================
	ovpn.HandleFunc("/interfaces/{interface_id}/hooks", g.HandleGetOpenVPNHooks).Methods("GET")
	ovpn.HandleFunc("/interfaces/{interface_id}/hooks/{hook_type}", g.HandleUpdateOpenVPNHook).Methods("PUT")
	ovpn.HandleFunc("/hooks/auth", g.HandleOpenVPNAuthHook).Methods("POST")

	// ========================================================================
	// Analytics Routes
	// ========================================================================
	ovpn.HandleFunc("/metrics", g.HandleGetOpenVPNMetrics).Methods("GET")
	ovpn.HandleFunc("/clients/{id}/stats", g.HandleGetOpenVPNClientStats).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}/stats", g.HandleGetOpenVPNInterfaceStats).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}/top-clients", g.HandleGetOpenVPNTopClients).Methods("GET")
	ovpn.HandleFunc("/interfaces/{id}/connection-history", g.HandleGetOpenVPNConnectionHistory).Methods("GET")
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
// PKI MANAGEMENT (7 routes):
//   GET    /api/v1/openvpn/cas                               - List CAs
//   POST   /api/v1/openvpn/cas                               - Create CA
//   GET    /api/v1/openvpn/cas/{id}                          - Get CA details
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
// TOTAL: 40 OpenVPN API routes
