package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// ============================================================================
// UNIFIED VPN API ROUTES - Protocol-agnostic VPN interface management
// ============================================================================
// Reference: Unified_Architecture.md, Unified_Architecture_TODO.md
// Compliance: CLAUDE.md - Proper auth middleware chain, no hardcoded values
// Architecture: Gateway REST API with JWT authentication
// ============================================================================

// registerUnifiedVPNRoutes registers all unified VPN API routes with the Gateway router.
// This function should be called during Gateway initialization in registerAllRoutes().
// All routes require JWT authentication with proper middleware chain.
func (g *Gateway) registerUnifiedVPNRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Helper function to wrap handlers with full middleware chain
	// Pattern matches openvpn_api_routes.go for consistency
	wrap := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAdmin(handler))))
	}

	// =========================================================================
	// UNIFIED INTERFACE ROUTES
	// =========================================================================

	// List all interfaces (all protocols)
	// GET /api/v1/vpn/interfaces?protocol=wireguard&agent_id=xxx&role=server&status=active&search=xxx&page=1&page_size=20
	router.Handle("/api/v1/vpn/interfaces",
		wrap(g.HandleListUnifiedInterfaces)).Methods("GET", "OPTIONS")

	// Create new interface (protocol dispatch)
	// POST /api/v1/vpn/interfaces
	router.Handle("/api/v1/vpn/interfaces",
		wrap(g.HandleCreateUnifiedInterface)).Methods("POST", "OPTIONS")

	// Get interface statistics
	// GET /api/v1/vpn/interfaces/stats
	router.Handle("/api/v1/vpn/interfaces/stats",
		wrap(g.HandleGetUnifiedInterfaceStats)).Methods("GET", "OPTIONS")

	// Get single interface
	// GET /api/v1/vpn/interfaces/{protocol}/{id}
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}",
		wrap(g.HandleGetUnifiedInterface)).Methods("GET", "OPTIONS")

	// Update interface
	// PUT /api/v1/vpn/interfaces/{protocol}/{id}
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}",
		wrap(g.HandleUpdateUnifiedInterface)).Methods("PUT", "OPTIONS")

	// Delete interface
	// DELETE /api/v1/vpn/interfaces/{protocol}/{id}
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}",
		wrap(g.HandleDeleteUnifiedInterface)).Methods("DELETE", "OPTIONS")

	// =========================================================================
	// INTERFACE CONTROL ROUTES
	// =========================================================================

	// Start interface
	// POST /api/v1/vpn/interfaces/{protocol}/{id}/start
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/start",
		wrap(g.HandleStartUnifiedInterface)).Methods("POST", "OPTIONS")

	// Stop interface
	// POST /api/v1/vpn/interfaces/{protocol}/{id}/stop
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/stop",
		wrap(g.HandleStopUnifiedInterface)).Methods("POST", "OPTIONS")

	// Restart interface
	// POST /api/v1/vpn/interfaces/{protocol}/{id}/restart
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/restart",
		wrap(g.HandleRestartUnifiedInterface)).Methods("POST", "OPTIONS")

	// Get interface status
	// GET /api/v1/vpn/interfaces/{protocol}/{id}/status
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/status",
		wrap(g.HandleGetUnifiedInterfaceStatus)).Methods("GET", "OPTIONS")

	// Set autostart
	// PUT /api/v1/vpn/interfaces/{protocol}/{id}/autostart
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/autostart",
		wrap(g.HandleSetUnifiedInterfaceAutostart)).Methods("PUT", "OPTIONS")

	// =========================================================================
	// UNIFIED CONNECTION ROUTES
	// =========================================================================

	// List all connections (all protocols)
	// GET /api/v1/vpn/connections?protocol=wireguard&interface_id=xxx&is_connected=true&search=xxx
	router.Handle("/api/v1/vpn/connections",
		wrap(g.HandleListUnifiedConnections)).Methods("GET", "OPTIONS")

	// Get connections for specific interface
	// GET /api/v1/vpn/interfaces/{protocol}/{id}/connections
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/connections",
		wrap(g.HandleGetInterfaceConnections)).Methods("GET", "OPTIONS")

	// Create connection for interface
	// POST /api/v1/vpn/interfaces/{protocol}/{id}/connections
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/connections",
		wrap(g.HandleCreateUnifiedConnection)).Methods("POST", "OPTIONS")

	// Get single connection
	// GET /api/v1/vpn/connections/{protocol}/{id}
	router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}",
		wrap(g.HandleGetUnifiedConnection)).Methods("GET", "OPTIONS")

	// Update connection
	// PUT /api/v1/vpn/connections/{protocol}/{id}
	router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}",
		wrap(g.HandleUpdateUnifiedConnection)).Methods("PUT", "OPTIONS")

	// Delete connection
	// DELETE /api/v1/vpn/connections/{protocol}/{id}
	router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}",
		wrap(g.HandleDeleteUnifiedConnection)).Methods("DELETE", "OPTIONS")

	// Bulk delete connections (supports orphan cleanup)
	// POST /api/v1/vpn/connections/bulk-delete
	router.Handle("/api/v1/vpn/connections/bulk-delete",
		wrap(g.HandleBulkDeleteUnifiedConnections)).Methods("POST", "OPTIONS")

	// Disconnect connection (OpenVPN only - WireGuard peers cannot be disconnected)
	// POST /api/v1/vpn/connections/{protocol}/{id}/disconnect
	router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}/disconnect",
		wrap(g.HandleDisconnectUnifiedConnection)).Methods("POST", "OPTIONS")

	// Download connection config
	// GET /api/v1/vpn/connections/{protocol}/{id}/config
	router.Handle("/api/v1/vpn/connections/{protocol}/{id:[0-9]+}/config",
		wrap(g.HandleDownloadUnifiedConnectionConfig)).Methods("GET", "OPTIONS")

	// =========================================================================
	// UNIFIED EXIT POINT ROUTES
	// =========================================================================

	// List all exit points (all protocols)
	// GET /api/v1/vpn/exits?protocol=openvpn&interface_id=xxx&health_status=healthy&country_code=US&search=xxx
	router.Handle("/api/v1/vpn/exits",
		wrap(g.HandleListUnifiedExitPoints)).Methods("GET", "OPTIONS")

	// Get exit point statistics
	// GET /api/v1/vpn/exits/stats
	router.Handle("/api/v1/vpn/exits/stats",
		wrap(g.HandleGetExitPointStats)).Methods("GET", "OPTIONS")

	// Get single exit point
	// GET /api/v1/vpn/exits/{protocol}/{id}
	router.Handle("/api/v1/vpn/exits/{protocol}/{id}",
		wrap(g.HandleGetUnifiedExitPoint)).Methods("GET", "OPTIONS")

	// Get exit points for specific provider interface
	// GET /api/v1/vpn/interfaces/{protocol}/{id}/exits
	router.Handle("/api/v1/vpn/interfaces/{protocol}/{id:[0-9]+}/exits",
		wrap(g.HandleGetInterfaceExitPoints)).Methods("GET", "OPTIONS")

	// =========================================================================
	// PROTOCOL-SPECIFIC ROUTES (delegate to existing handlers)
	// =========================================================================

	// WireGuard key generation
	// POST /api/v1/vpn/protocols/wireguard/keypair
	router.Handle("/api/v1/vpn/protocols/wireguard/keypair",
		wrap(g.HandleGenerateKeyPair)).Methods("POST", "OPTIONS")

	// OpenVPN PKI routes (delegates to existing handlers)
	// GET /api/v1/vpn/protocols/openvpn/cas
	router.Handle("/api/v1/vpn/protocols/openvpn/cas",
		wrap(g.HandleGetOpenVPNCAs)).Methods("GET", "OPTIONS")

	// POST /api/v1/vpn/protocols/openvpn/cas
	router.Handle("/api/v1/vpn/protocols/openvpn/cas",
		wrap(g.HandleCreateOpenVPNCA)).Methods("POST", "OPTIONS")

	// GET /api/v1/vpn/protocols/openvpn/cas/{id}
	router.Handle("/api/v1/vpn/protocols/openvpn/cas/{id:[0-9]+}",
		wrap(g.HandleGetOpenVPNCA)).Methods("GET", "OPTIONS")
}
