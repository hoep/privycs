package main

import (
	"github.com/gorilla/mux"
)

// registerAdminRoutes registers admin-only API endpoints
func (g *Gateway) registerAdminRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Admin endpoints for certificate management (require admin role)
	router.HandleFunc("/api/v1/admin/reload-certs",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleReloadCertificates))))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/admin/cert-status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleCertificateStatus))))).Methods("GET", "OPTIONS")

	// Email API endpoints
	router.HandleFunc("/api/v1/email/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.GetEmailConfigHandler))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/email/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.SaveEmailConfigHandler))))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/email/test",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.TestEmailConfigHandler))))).Methods("POST", "OPTIONS")

	// OAuth API endpoints - Public endpoint for login page
	router.HandleFunc("/api/v1/oauth/providers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(g.GetOAuthProvidersHandler)))).Methods("GET", "OPTIONS")

	// OAuth configuration endpoint - Admin only for settings page
	router.HandleFunc("/api/v1/oauth/providers/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.GetOAuthProviderConfigHandler))))).Methods("GET", "OPTIONS")

	// OAuth provider CRUD endpoints - Admin only
	router.HandleFunc("/api/v1/oauth/providers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.CreateOAuthProviderHandler))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id:[0-9a-fA-F-]{8,}}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.GetOAuthProviderHandler))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id:[0-9a-fA-F-]{8,}}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.UpdateOAuthProviderHandler))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id:[0-9a-fA-F-]{8,}}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.DeleteOAuthProviderHandler))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id:[0-9a-fA-F-]{8,}}/test",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.TestOAuthProviderHandler))))).Methods("POST", "OPTIONS")

	// OAuth authentication flow - Public endpoints
	// Both OAuth entry points are unauthenticated by necessity -- the caller has
	// not logged in yet -- so they carry the same per-IP rate limit as the other
	// public auth endpoints. /oauth/start in particular inserts an oauth_states
	// row on every call, which means an unauthenticated caller could otherwise
	// mint database rows in a loop at the cost of one GET each.
	router.HandleFunc("/api/v1/oauth/start/{provider}",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(g.StartOAuthHandler))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/callback/{provider}",
		authMiddleware.CORSMiddleware(
			authMiddleware.AuthRateLimitMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(g.OAuthCallbackHandler))))).Methods("GET", "OPTIONS")

	// OAuth user account management - Authenticated users
	router.HandleFunc("/api/v1/oauth/accounts",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.GetUserOAuthAccountsHandler))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/accounts/{account_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.UnlinkOAuthAccountHandler))))).Methods("DELETE", "OPTIONS")

	// Configuration API endpoints (protected) - using dedicated ConfigAPIHandler
	configAPIHandler := NewConfigAPIHandler()
	if g.connectionPool != nil {
		rotation := NewSecurityRotationAPI(g.connectionPool.GetDB(), g, g.connectionPool, g.jwtManager, g.connectionPool.GetDB())
		configAPIHandler.dbControl = &configDBControl{
			rotate:  rotation.rotateDatabasePasswordSafely,
			current: g.connectionPool.CurrentConfig,
			test:    g.connectionPool.TestConfig,
		}
	}
	router.HandleFunc("/api/v1/config/privycs",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(configAPIHandler.handleConfigPrivycs))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/config/privycs/system",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(configAPIHandler.handleConfigPrivycsSystem))))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/config/privycs/database",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(configAPIHandler.handleConfigPrivycsDatabase))))).Methods("POST", "OPTIONS")

	// DNS Lookup API endpoint (authenticated)
	router.HandleFunc("/api/v1/dns/lookup",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDNSLookup))))).Methods("GET", "OPTIONS")

	// WireGuard Interface Management API endpoints (authenticated)
	router.HandleFunc("/api/v1/interfaces",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetInterfaces))))).Methods("GET", "OPTIONS")

	// GET /api/v1/interfaces/{id} — protocol-agnostic unified lookup across
	// wireguard/openvpn/ipsec tables. Frontend holds only interface_id from
	// unified connections list and does not know the protocol. The previous
	// handler queried only wireguard_interfaces and returned 404 for any
	// OpenVPN or IPSec interface — broke UnifiedConnectionsView routing.
	// For WG-specific fields (peers etc.) use /api/v1/wireguard/interfaces/{id}.
	router.HandleFunc("/api/v1/interfaces/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetInterfaceByID))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleCreateInterface))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleUpdateInterface))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDeleteInterface))))).Methods("DELETE", "OPTIONS")

	// Interface Control endpoints (Start/Stop/Restart)
	router.HandleFunc("/api/v1/interfaces/{id}/start",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleStartInterface))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/stop",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleStopInterface))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/restart",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleRestartInterface))))).Methods("POST", "OPTIONS")

	// Rename a WireGuard / AmneziaWG interface (site + references)
	router.HandleFunc("/api/v1/interfaces/{id}/rename",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleRenameInterface))))).Methods("POST", "OPTIONS")

	// Interface Autostart endpoint
	router.HandleFunc("/api/v1/interfaces/{id}/autostart",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleSetInterfaceAutostart))))).Methods("PUT", "OPTIONS")

	// Get all autostart interfaces for an agent
	router.HandleFunc("/api/v1/interfaces/autostart",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetAutostartInterfaces))))).Methods("GET", "OPTIONS")

	// Interface Role+Mode API endpoints (NEW: v0.7.1.2)
	router.HandleFunc("/api/v1/interfaces/role-mode-combinations",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetRoleModeCombinations))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/detect-mode",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDetectInterfaceMode))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/{id}/detect-mode",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDetectInterfaceModeByID))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/interfaces/backfill-role-mode",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleBackfillRoleMode))))).Methods("POST", "OPTIONS")

	// Peers API endpoints (authenticated).
	//
	// The LIST is readable by the api role. BuildPeerBaseResponse emits 28 fields --
	// names, addresses, connection state, transfer counters and the peer's PUBLIC
	// key. The preshared key is scanned from the row and deliberately not serialised,
	// which is what makes this safe to widen; check that again before adding fields.
	// Everything that mutates a peer stays admin-only.
	router.HandleFunc("/api/v1/peers",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAPIAccess(g.HandleGetPeers))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/peers/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAPIAccess(g.HandleGetPeer))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/peers/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleUpdatePeer))))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/peers/{id:[0-9]+}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleDeletePeer))))).Methods("DELETE", "OPTIONS")

	// Peer Rename API endpoint (authenticated - renames overlay/vpn-exit peer including namespace and config)
	router.HandleFunc("/api/v1/peers/{id:[0-9]+}/rename",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleRenamePeer))))).Methods("PUT", "OPTIONS")

	// Peer Creation API endpoint (authenticated - creates peer on interface)
	g.RegisterPeerCreationRoutes(router, authMiddleware)

	// WireGuard Key Generation API endpoints (authenticated)
	g.RegisterWireGuardKeyGenRoutes(router, authMiddleware)

	// AmneziaWG (DPI-bypass) helper endpoints — recommended-values
	// generator for the obfuscation form. Authenticated, admin-only.
	g.RegisterAmneziaWGRoutes(router, authMiddleware)

	router.HandleFunc("/api/v1/config/privycs/network",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(configAPIHandler.handleConfigPrivycsNetwork))))).Methods("POST", "OPTIONS")

	// Maintenance API endpoints (admin only)
	router.HandleFunc("/api/v1/maintenance/workers/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetWorkerStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/aggregations/completeness",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetAggregationCompleteness))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/aggregations/backfill",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleBackfillAggregations))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/aggregations/gaps/backfill",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleBackfillGap))))).Methods("POST", "OPTIONS")

	// Data Retention Policy Management endpoints (admin only)
	retentionHandler := NewRetentionPolicyAPIHandler(g.dbManager.GetDB)

	router.HandleFunc("/api/v1/retention/policies",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(retentionHandler.HandleGetRetentionPolicies))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/retention/policies",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(retentionHandler.HandleUpdateRetentionPolicy))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/retention/storage",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(retentionHandler.HandleGetStorageUsage))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/retention/overview",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(retentionHandler.HandleGetStorageOverview))))).Methods("GET", "OPTIONS")

	// Agent Logs API endpoint (authenticated users can view logs)
	router.HandleFunc("/api/v1/agents/logs",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetAgentLogs))))).Methods("GET", "OPTIONS")

	// Database Maintenance API endpoints (admin only)
	dbMaintenanceHandler := NewDBMaintenanceAPIHandler(g.dbManager.GetDB)

	router.HandleFunc("/api/v1/maintenance/db/health",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleGetDBHealth))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/autovacuum",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleGetAutovacuumConfig))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/autovacuum",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleUpdateAutovacuumConfig))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/vacuum",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleRunVacuum))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/repack",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleRunRepack))))).Methods("POST", "OPTIONS")

	// Maintenance operations status endpoint (for async operations like pg_repack)
	router.HandleFunc("/api/v1/maintenance/db/operations",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleGetMaintenanceOperations))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/reindex",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleRunReindex))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/analyze",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleRunAnalyze))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/pg-repack/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleGetPgRepackStatus))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/pg-repack/install",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleInstallPgRepack))))).Methods("POST", "OPTIONS")

	// Scheduled maintenance configuration
	router.HandleFunc("/api/v1/maintenance/db/scheduled",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleGetScheduledConfig))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/scheduled",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleUpdateScheduledConfig))))).Methods("POST", "PUT", "OPTIONS")

	router.HandleFunc("/api/v1/maintenance/db/scheduled/run",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(dbMaintenanceHandler.HandleRunScheduledNow))))).Methods("POST", "OPTIONS")

	// Initialize scheduled maintenance worker (starts automatically if enabled)
	worker := GetScheduledMaintenanceWorker(g.dbManager.GetDB())
	if worker.GetConfig().Enabled {
		worker.Start()
	}

	// System Updates API endpoints (local gateway updates - admin only)
	systemUpdatesHandler := NewSystemUpdatesAPIHandler(g)
	router.HandleFunc("/api/v1/system/updates/check",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(systemUpdatesHandler.HandleCheckUpdates))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/system/updates/upgrade",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(systemUpdatesHandler.HandleUpgrade))))).Methods("POST", "OPTIONS")

	// Dashboard Updates Summary API (aggregated update counts for dashboard card)
	router.HandleFunc("/api/v1/dashboard/updates",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAPIAccess(g.HandleDashboardUpdates))))).Methods("GET", "OPTIONS")

	// Release-update banner: is a newer Privycs release available in the downloads
	// folder? Cheap local read of release.json + version compare (admin only).
	router.HandleFunc("/api/v1/system/release-update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleReleaseUpdate))))).Methods("GET", "OPTIONS")

	// Read-only diagnostic: ask any connected agent for its live overlay
	// routing inventory (ip rules + tables). Useful when SSH to the agent
	// host is blocked but the WebSocket is up — see
	// HandleGetAgentOverlayInventory for the rationale.
	router.HandleFunc("/api/v1/admin/agents/{agent_id}/overlay-inventory",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetAgentOverlayInventory))))).Methods("GET", "OPTIONS")

	// Agent Binary Self-Update API endpoints (admin triggers binary replacement on remote agents)
	router.HandleFunc("/api/v1/admin/agents/{agentId}/binary-update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleTriggerAgentBinaryUpdate))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/agents/binary-update",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleTriggerBulkAgentBinaryUpdate))))).Methods("POST", "OPTIONS")

	router.HandleFunc("/api/v1/admin/agents/binary-update/status",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleAllAgentsBinaryUpdateStatus))))).Methods("GET", "OPTIONS")

	// Agent auto-update worker config + manual trigger (v0.9.0.5).
	router.HandleFunc("/api/v1/admin/auto-update/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetAutoUpdateConfig))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/admin/auto-update/config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUpdateAutoUpdateConfig))))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/admin/auto-update/trigger",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleTriggerAutoUpdateRollout))))).Methods("POST", "OPTIONS")

	// Configurable branded error (404) page (global).
	router.HandleFunc("/api/v1/admin/branding/error-page",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetErrorPageConfig))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/admin/branding/error-page",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUpdateErrorPageConfig))))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/admin/branding/error-page/image",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleUploadErrorPageImage))))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/admin/branding/error-page/preview",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handlePreviewErrorPage))))).Methods("POST", "OPTIONS")

	// Agent Updates API endpoints (remote agent updates via WebSocket - admin only)
	g.InitAgentUpdatesHandler()
	agentUpdatesHandler := g.GetAgentUpdatesHandler()
	agentUpdatesHandler.RegisterAgentUpdatesRoutes(router, authMiddleware)
}
