package main

import (
	"net/http"

	"github.com/gorilla/mux"
)

// ============================================================================
// IPSec API Routes Registration
// ============================================================================

// registerIPSecRoutes registers all IPSec-related API routes with the Gateway router.
// This function should be called during Gateway initialization in registerAllRoutes().
// All routes require JWT authentication middleware.
func (g *Gateway) registerIPSecRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Helper function to wrap handlers with full middleware chain
	wrap := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAuthentication(handler))))
	}

	// ========================================================================
	// Interface Management Routes
	// ========================================================================
	router.Handle("/api/v1/ipsec/interfaces", wrap(g.HandleGetIPSecInterfaces)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces", wrap(g.HandleCreateIPSecInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}", wrap(g.HandleGetIPSecInterface)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}", wrap(g.HandleUpdateIPSecInterface)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}", wrap(g.HandleDeleteIPSecInterface)).Methods("DELETE", "OPTIONS")

	// ========================================================================
	// Interface Control Routes
	// ========================================================================
	router.Handle("/api/v1/ipsec/interfaces/{id}/start", wrap(g.HandleStartIPSecInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}/stop", wrap(g.HandleStopIPSecInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}/restart", wrap(g.HandleRestartIPSecInterface)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}/status", wrap(g.HandleGetIPSecInterfaceStatus)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}/autostart", wrap(g.HandleSetIPSecAutostart)).Methods("PUT", "OPTIONS")

	// ========================================================================
	// Connection Management Routes (Child SAs / Peers)
	// ========================================================================
	router.Handle("/api/v1/ipsec/connections", wrap(g.HandleGetIPSecConnections)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/connections/{id}", wrap(g.HandleGetIPSecConnection)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}/connections", wrap(g.HandleCreateIPSecConnection)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/connections/{id}", wrap(g.HandleDeleteIPSecConnection)).Methods("DELETE", "OPTIONS")
	router.Handle("/api/v1/ipsec/connections/{id}/initiate", wrap(g.HandleInitiateIPSecConnection)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/connections/{id}/terminate", wrap(g.HandleTerminateIPSecConnection)).Methods("POST", "OPTIONS")

	// ========================================================================
	// Connection Templates Routes
	// ========================================================================
	router.Handle("/api/v1/ipsec/templates", wrap(g.HandleListIPSecTemplates)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/templates", wrap(g.HandleCreateIPSecTemplate)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/templates/{id}", wrap(g.HandleGetIPSecTemplate)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/templates/{id}", wrap(g.HandleUpdateIPSecTemplate)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/ipsec/templates/{id}", wrap(g.HandleDeleteIPSecTemplate)).Methods("DELETE", "OPTIONS")
	router.Handle("/api/v1/ipsec/interfaces/{id}/templates", wrap(g.HandleListIPSecTemplatesByInterface)).Methods("GET", "OPTIONS")

	// ========================================================================
	// Overlay Provider Routes
	// ========================================================================
	router.Handle("/api/v1/ipsec/overlay/providers", wrap(g.HandleGetIPSecOverlayProviders)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/providers", wrap(g.HandleCreateIPSecOverlayProvider)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/providers/{id}", wrap(g.HandleGetIPSecOverlayProvider)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/providers/{id}", wrap(g.HandleUpdateIPSecOverlayProvider)).Methods("PUT", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/providers/{id}", wrap(g.HandleDeleteIPSecOverlayProvider)).Methods("DELETE", "OPTIONS")

	// ========================================================================
	// Overlay Exit Routes
	// ========================================================================
	router.Handle("/api/v1/ipsec/overlay/exits", wrap(g.HandleGetIPSecOverlayExits)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/exits", wrap(g.HandleCreateIPSecOverlayExit)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/exits/{id}", wrap(g.HandleGetIPSecOverlayExit)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/exits/{id}", wrap(g.HandleDeleteIPSecOverlayExit)).Methods("DELETE", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/exits/{id}/connect", wrap(g.HandleConnectIPSecOverlayExit)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/overlay/exits/{id}/disconnect", wrap(g.HandleDisconnectIPSecOverlayExit)).Methods("POST", "OPTIONS")

	// ========================================================================
	// PKI Management Routes (Certificate Authorities)
	// ========================================================================
	router.Handle("/api/v1/ipsec/ca", wrap(g.HandleGetIPSecCAs)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/ca", wrap(g.HandleCreateIPSecCA)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/ca/{id}", wrap(g.HandleGetIPSecCA)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/ca/{id}", wrap(g.HandleDeleteIPSecCA)).Methods("DELETE", "OPTIONS")

	// ========================================================================
	// Certificate Management Routes
	// ========================================================================
	router.Handle("/api/v1/ipsec/ca/{id}/certificates", wrap(g.HandleGetIPSecCertificates)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/ca/{id}/certificates", wrap(g.HandleIssueIPSecCertificate)).Methods("POST", "OPTIONS")
	router.Handle("/api/v1/ipsec/certificates/{id}", wrap(g.HandleRevokeIPSecCertificate)).Methods("DELETE", "OPTIONS")
	router.Handle("/api/v1/ipsec/certificates/{id}/download", wrap(g.HandleDownloadIPSecCertificate)).Methods("GET", "OPTIONS")
	router.Handle("/api/v1/ipsec/ca/{id}/crl", wrap(g.HandleGetIPSecCRL)).Methods("GET", "OPTIONS")
}

// ============================================================================
// Route Summary
// ============================================================================
//
// INTERFACE MANAGEMENT (10 routes):
//   GET    /api/v1/ipsec/interfaces                        - List interfaces
//   POST   /api/v1/ipsec/interfaces                        - Create interface
//   GET    /api/v1/ipsec/interfaces/{id}                   - Get interface details
//   PUT    /api/v1/ipsec/interfaces/{id}                   - Update interface
//   DELETE /api/v1/ipsec/interfaces/{id}                   - Delete interface
//   POST   /api/v1/ipsec/interfaces/{id}/start             - Start interface (initiate IKE SA)
//   POST   /api/v1/ipsec/interfaces/{id}/stop              - Stop interface (terminate IKE SA)
//   POST   /api/v1/ipsec/interfaces/{id}/restart           - Restart interface
//   GET    /api/v1/ipsec/interfaces/{id}/status            - Get interface status
//   PUT    /api/v1/ipsec/interfaces/{id}/autostart         - Set autostart
//
// CONNECTION MANAGEMENT (6 routes):
//   GET    /api/v1/ipsec/connections                       - List connections
//   GET    /api/v1/ipsec/connections/{id}                  - Get connection details
//   POST   /api/v1/ipsec/interfaces/{id}/connections       - Create connection (child SA)
//   DELETE /api/v1/ipsec/connections/{id}                  - Delete connection
//   POST   /api/v1/ipsec/connections/{id}/initiate         - Initiate child SA
//   POST   /api/v1/ipsec/connections/{id}/terminate        - Terminate child SA
//
// OVERLAY PROVIDERS (5 routes):
//   GET    /api/v1/ipsec/overlay/providers                 - List providers (Mullvad, NordVPN, custom)
//   POST   /api/v1/ipsec/overlay/providers                 - Create provider
//   GET    /api/v1/ipsec/overlay/providers/{id}            - Get provider details
//   PUT    /api/v1/ipsec/overlay/providers/{id}            - Update provider
//   DELETE /api/v1/ipsec/overlay/providers/{id}            - Delete provider
//
// OVERLAY EXITS (6 routes):
//   GET    /api/v1/ipsec/overlay/exits                     - List exits
//   POST   /api/v1/ipsec/overlay/exits                     - Create exit (creates namespace)
//   GET    /api/v1/ipsec/overlay/exits/{id}                - Get exit details
//   DELETE /api/v1/ipsec/overlay/exits/{id}                - Delete exit (deletes namespace)
//   POST   /api/v1/ipsec/overlay/exits/{id}/connect        - Connect exit (establish IPSec tunnel)
//   POST   /api/v1/ipsec/overlay/exits/{id}/disconnect     - Disconnect exit (terminate tunnel)
//
// PKI MANAGEMENT (8 routes):
//   GET    /api/v1/ipsec/ca                                - List Certificate Authorities
//   POST   /api/v1/ipsec/ca                                - Create CA (generates real X.509)
//   GET    /api/v1/ipsec/ca/{id}                           - Get CA details
//   DELETE /api/v1/ipsec/ca/{id}                           - Delete CA
//   GET    /api/v1/ipsec/ca/{id}/certificates              - List certificates
//   POST   /api/v1/ipsec/ca/{id}/certificates              - Issue certificate (CA-signed X.509)
//   DELETE /api/v1/ipsec/certificates/{id}                 - Revoke certificate
//   GET    /api/v1/ipsec/certificates/{id}/download        - Download certificate bundle (PEM)
//   GET    /api/v1/ipsec/ca/{id}/crl                       - Get Certificate Revocation List
//
// TOTAL: 35 IPSec API routes
