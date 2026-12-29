package main

import (
	"database/sql"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// registerServiceRoutes registers service API endpoints (alerts, SSL, metrics, settings, etc.)
func (g *Gateway) registerServiceRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	// Server metrics API endpoints (protected by auth middleware)
	serverMetricsAPI := NewServerMetricsAPIHandler(g)
	serverMetricsAPI.RegisterServerMetricsRoutes(router, authMiddleware)

	// Agent metrics API endpoints (protected by auth middleware)
	agentMetricsAPI := NewAgentMetricsAPIHandler(g)
	agentMetricsAPI.RegisterAgentMetricsRoutes(router, authMiddleware)

	// Alert system API endpoints
	if g.dbManager != nil && g.dbManager.GetDB() != nil {

		alertsHandler := NewAlertsHandler(func() *sql.DB { return g.connectionPool.GetDB() })
		alertsHandler.RegisterRoutes(router, authMiddleware)
		logger.Info("Alert system endpoints registered")

		// SSL configuration API endpoints
		sslHandler := NewSSLAPIHandler(g)
		sslHandler.RegisterSSLRoutes(router, authMiddleware)
		logger.Info("SSL configuration endpoints registered")

		// Server settings API endpoints
		serverSettingsHandler := NewServerSettingsAPIHandler(g)
		serverSettingsHandler.RegisterServerSettingsRoutes(router, authMiddleware)
		logger.Info("Server settings endpoints registered")

		// User Avatar API endpoints
		avatarHandler := NewUserAvatarAPIHandler(func() *sql.DB { return g.connectionPool.GetDB() })
		avatarHandler.RegisterRoutes(router, authMiddleware)
		logger.Info("User Avatar API endpoints registered")

		// User Settings API endpoints
		userSettingsAPI := NewUserSettingsAPI(func() *sql.DB { return g.connectionPool.GetDB() }, g)
		userSettingsAPI.RegisterUserSettingsRoutes(router)
		logger.Info("User Settings API endpoints registered")

		// TOTP MFA API endpoints
		totpIntegration := NewTOTPIntegration(g)
		totpIntegration.RegisterTOTPRoutes(router, authMiddleware)
		logger.Info("TOTP MFA API endpoints registered")

		// Passkey API endpoints
		if g.passkeyService != nil {
			passkeyAPI := NewPasskeyAPI(g, g.passkeyService)
			passkeyAPI.RegisterPasskeyEndpoints(router, authMiddleware)
			logger.Info("Passkey API endpoints registered")
		} else {
			logger.Info("Passkey service not available - skipping endpoint registration")
		}

		// User Management API endpoints (admin only)
		userManagementAPI := NewUserManagementAPI(g)
		userManagementAPI.RegisterUserManagementEndpoints(router, authMiddleware)
		logger.Info("User Management API endpoints registered")

		// Security Rotation API endpoints (protected)
		securityRotationAPI := NewSecurityRotationAPI(g.connectionPool.GetDB(), g, g.connectionPool, g.jwtManager, g.connectionPool.GetDB())
		securityRotationAPI.RegisterSecurityRotationRoutes(router)
		logger.Info("Security rotation endpoints registered")

		// Data Retention API endpoints (protected)
		dataRetentionHandler := NewDataRetentionAPIHandler(g)
		dataRetentionHandler.RegisterDataRetentionRoutes(router, authMiddleware)
		logger.Info("Data retention endpoints registered")

		// Dead Letter Queue API endpoints (admin only) - makes the failed-command
		// queue observable: list/get/retry/cancel entries, statistics, cleanup.
		dlqDB := g.connectionPool.GetDB()
		dlqAPI := NewDLQAPIHandlers(
			NewDeadLetterQueueManager(dlqDB),
			authMiddleware,
			NewAuditLogger(dlqDB),
		)
		dlqAPI.RegisterRoutes(router)
		logger.Info("Dead Letter Queue API endpoints registered")

		// Start the DLQ retry worker. It lives here, next to the API it belongs
		// to, because this is the gateway's startup path and both of its
		// dependencies are already constructed by now (commandTracker and
		// notificationDispatcher are set in the constructor, which runs before any
		// route registration).
		//
		// Without this call the queue is a facade: entries would be enqueued and
		// then sit in the table forever, retried by nobody -- a second place for
		// work to disappear, which is the exact failure this queue exists to fix.
		// StartDeadLetterQueueRetryWorker is nil-safe and self-disables when there
		// is no database or no command tracker.
		//
		// The handle is intentionally not retained: the Gateway struct is not this
		// file's to extend, and the worker matches the lifetime of the process
		// exactly like the other gateway workers started at boot (the S2S
		// whitelist reconciler, the DNS config sync worker, ...), none of which are
		// stopped either. Stop() exists and is used by the worker's tests.
		g.StartDeadLetterQueueRetryWorker()

		// Pushover Notification API endpoints (protected)
		pushoverAPI := NewPushoverAPI(g)
		pushoverAPI.RegisterPushoverRoutes(router)
		logger.Info("Pushover notification endpoints registered")

		// Notification Threshold API endpoints (configurable alert thresholds)
		if g.thresholdService != nil {
			thresholdAPI := NewNotificationThresholdAPI(g.thresholdService, g.flappingDetector)
			thresholdAPI.RegisterRoutes(router, authMiddleware)
			logger.Info("Notification threshold endpoints registered")
		}

		// Exit Pool API endpoints (overlay exit routing management)
		exitPoolHandler := NewExitPoolHandler(func() *sql.DB { return g.connectionPool.GetDB() })
		exitPoolHandler.RegisterRoutes(router, authMiddleware)
		logger.Info("Exit Pool API endpoints registered")

		// Backup/Restore API endpoints (admin only)
		backupHandler := NewBackupRestoreHandler(g)
		backupHandler.RegisterBackupRestoreRoutes(router, authMiddleware)
		logger.Info("Backup/Restore API endpoints registered")

		// Kill Switch API endpoints (admin for enable/disable, authenticated for status)
		killSwitchHandler := NewKillSwitchHandler(g)
		killSwitchHandler.RegisterKillSwitchRoutes(router, authMiddleware)
		logger.Info("Kill Switch API endpoints registered")

		// Agent Config Backup API endpoints (admin only)
		agentBackupHandler := NewAgentBackupHandler(g)
		agentBackupHandler.RegisterAgentBackupRoutes(router, authMiddleware)
		logger.Info("Agent Config Backup API endpoints registered")

		// Gateway Config Backup API endpoints (admin only)
		gatewayBackupHandler := NewGatewayBackupHandler(g)
		gatewayBackupHandler.RegisterGatewayBackupRoutes(router, authMiddleware)
		logger.Info("Gateway Config Backup API endpoints registered")

		// Peer activity API endpoints - disabled (agent doesn't provide individual peer data)
		// g.peerActivityHandler = NewPeerActivityHandler(g.dbManager.GetDB())
		// g.peerActivityHandler.RegisterRoutes(router)
		// logger.Info("Peer activity endpoints registered")
		// MTU fragmentation warning endpoints (handler created in constructor)
		if g.mtuFragHandler != nil {
			g.mtuFragHandler.RegisterMTUFragmentationRoutes(router, authMiddleware)
		}

		// Web Access (browser-based reverse proxy) API endpoints
		webAccessRepo := repository.NewWebAccessRepository(g.connectionPool.GetDB())
		g.webAccessRepo = webAccessRepo
		// Register with the CSRF middleware so it can skip validation on
		// proxy traffic - third-party apps (n8n, Grafana, Symcon ...)
		// have their own CSRF scheme and do not know about our double-
		// submit cookie, so applying ours to their POST requests was
		// breaking every form submit in the proxied UI.
		SetCSRFWebAccessRepo(webAccessRepo)
		webAccessAPI := NewWebAccessAPIHandler(g, webAccessRepo)
		webAccessAPI.RegisterWebAccessRoutes(router, authMiddleware)
		logger.Info("Web Access API endpoints registered")

		// Site-to-Site Quick Link Wizard endpoints
		s2sWizard := NewSiteToSiteWizardHandler(g)
		s2sWizard.RegisterSiteToSiteRoutes(router, authMiddleware)

		// CrowdSec deployment progress streaming endpoints
		g.crowdsecSessionManager = NewCrowdSecDeploySessionManager()
		g.RegisterCrowdSecDeployRoutes(router, authMiddleware)

		// Device Posture Policy API endpoints (Zero Trust verification)
		posturePolicyAPI := NewPosturePolicyAPIHandler(g)
		posturePolicyAPI.RegisterPosturePolicyRoutes(router, authMiddleware)

		// Initialize posture report handler for WebSocket message processing
		g.postureReportHandler = NewPostureReportHandler(g)
		logger.Info("Posture report handler initialized")

		// Traffic Flow API endpoints (network flow logging)
		trafficFlowAPI := NewTrafficFlowAPIHandler(g)
		trafficFlowAPI.RegisterTrafficFlowRoutes(router, authMiddleware)

		// Live dashboard funnels (traffic and attacks, read only)
		NewLiveFunnelAPI(func() *sql.DB { return g.connectionPool.GetDB() }).RegisterLiveFunnelRoutes(router, authMiddleware)

		// Validity of VPN device certificates
		router.HandleFunc("/api/v1/settings/device-certificates",
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(g.HandleGetDeviceCertSettings))))).Methods("GET", "OPTIONS")
		router.HandleFunc("/api/v1/settings/device-certificates",
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(g.HandleUpdateDeviceCertSettings))))).Methods("PUT", "OPTIONS")

		// Gateway Log Rotation settings endpoints
		router.HandleFunc("/api/v1/settings/log-rotation",
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(g.HandleGetGatewayLogRotation))))).Methods("GET", "OPTIONS")
		router.HandleFunc("/api/v1/settings/log-rotation",
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(g.HandleUpdateGatewayLogRotation))))).Methods("PUT", "OPTIONS")
		logger.Info("Gateway log rotation settings endpoints registered")

		// Apply logrotate config from DB on startup
		g.EnsureLogRotationOnStartup()

	} else {
		logger.Info("WARNING: Database is not available - SSL/Alert/Settings endpoints NOT registered")
	}

	// Agent log config endpoints (works without DB - sends via WebSocket)
	router.HandleFunc("/api/v1/admin/agent/log-config",
		authMiddleware.RequireAdmin(g.handleLogConfigUpdate)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/admin/agent/log-config",
		authMiddleware.RequireAdmin(g.handleGetLogConfig)).Methods("GET")
	logger.Info("Agent log config endpoints registered")

	// Interface migration/clone API endpoints
	g.migrationService = NewMigrationService(g)
	g.registerMigrationRoutes(router, authMiddleware)
	logger.Info("Interface migration API endpoints registered")

	// Peer-level clone/move API endpoints
	g.registerPeerCloneMoveRoutes(router, authMiddleware)
	logger.Info("Peer clone/move API endpoints registered")

	// Per-peer digital-twin synchronizer endpoint
	g.registerPeerSyncRoutes(router, authMiddleware)
	logger.Info("Peer sync API endpoint registered")

	// Interface digital-twin create endpoint
	g.registerInterfaceTwinRoutes(router, authMiddleware)
	logger.Info("Interface twin API endpoint registered")

	// Backup Schedule API endpoints
	router.HandleFunc("/api/v1/backup/schedule",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleGetBackupSchedule))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/backup/schedule",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleUpdateBackupSchedule))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/backup/schedule/run-now",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleTriggerBackupNow))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/backup/schedule/retention-now",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleRunRetentionNow))).Methods("POST", "OPTIONS")
	logger.Info("Backup schedule API endpoints registered")

	// Backup mount API endpoints (remote storage)
	router.HandleFunc("/api/v1/backup/mount",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleGetBackupMount))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleUpdateBackupMount))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount/test",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleTestBackupMount))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount/mount",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleMountBackup))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount/unmount",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleUnmountBackup))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount/status",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleGetMountStatus))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount/migrate",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleMigrateBackups))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/backup/mount/remote-files",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleListRemoteBackups))).Methods("GET", "OPTIONS")
	logger.Info("Backup mount API endpoints registered")

	// Disk Cleanup API endpoints
	router.HandleFunc("/api/v1/settings/disk-cleanup",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleGetDiskCleanup))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/settings/disk-cleanup",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleUpdateDiskCleanup))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/settings/disk-cleanup/run-now",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleRunDiskCleanup))).Methods("POST", "OPTIONS")
	logger.Info("Disk cleanup API endpoints registered")

	// LDAP Sync API endpoints
	router.HandleFunc("/api/v1/settings/ldap",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleGetLDAPConfig))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/settings/ldap",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleUpdateLDAPConfig))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/settings/ldap/test",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleTestLDAPConnection))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/settings/ldap/sync",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleTriggerLDAPSync))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/settings/ldap/status",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleGetLDAPSyncStatus))).Methods("GET", "OPTIONS")
	logger.Info("LDAP sync API endpoints registered")

	// Dashboard API endpoints
	router.HandleFunc("/api/v1/metrics/bandwidth/history",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAuthentication(g.HandleBandwidthHistory))).Methods("GET", "OPTIONS")
	// Alias without /metrics/ for the dashboard; see RegisterAgentMetricsRoutes.
	router.HandleFunc("/api/v1/dashboard/bandwidth/history",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAuthentication(g.HandleBandwidthHistory))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/dashboard/geo",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAuthentication(g.HandleDashboardGeo))).Methods("GET", "OPTIONS")
	logger.Info("Dashboard API endpoints registered")

	// Notification Channel API endpoints (Telegram + Webhook)
	router.HandleFunc("/api/v1/user/notifications/telegram",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleGetTelegramConfig))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/telegram",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleSaveTelegramConfig))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/telegram/test",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleTestTelegram))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/admin/notifications/test",
		authMiddleware.CORSMiddleware(authMiddleware.RequireAdmin(g.HandleTestNotification))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/test",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleSelfTestNotification))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/telegram/validate",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleValidateTelegramBot))).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/webhook",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleGetWebhookConfig))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/webhook",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleSaveWebhookConfig))).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/user/notifications/webhook/test",
		authMiddleware.CORSMiddleware(authMiddleware.RequireUserOrAdmin(g.HandleTestWebhook))).Methods("POST", "OPTIONS")
	logger.Info("Notification channel API endpoints registered (Telegram, Webhook)")

	// Audit Log API endpoints
	router.HandleFunc("/api/v1/audit/log",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleListAuditLog))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/audit/stats",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleGetAuditStats))))).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/audit/export",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.HandleExportAuditLog))))).Methods("GET", "OPTIONS")
	logger.Info("Audit log API endpoints registered")

	// User self-service API endpoints (accessible by 'user' and 'admin' roles)
	g.registerSelfServiceRoutes(router, authMiddleware)
}
