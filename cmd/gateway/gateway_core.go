package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// Start starts the gateway server
// Refactored for reduced function length (<50 lines) - CLAUDE.md compliance
func (g *Gateway) Start() error {
	// Log gateway startup event
	g.LogGatewayStarted()

	// Start background services
	g.startBackgroundServices()

	// Setup HTTP router
	router := mux.NewRouter()

	// Global security middleware (applied to ALL routes).
	// RequestIDMiddleware runs first so the ID is available to every
	// subsequent middleware and handler, including any error paths
	// the earlier security layers take.
	router.Use(RequestIDMiddleware)       // X-Request-ID stamping for log correlation
	router.Use(ClientIPContextMiddleware) // record peer + claimed origin for audit logging
	router.Use(FinishChangesMiddleware)   // a change survives leaving the page
	router.Use(BodySizeLimitMiddleware)   // 10MB max request body
	router.Use(WriteRateLimitMiddleware)  // 60 writes/min per IP
	router.Use(CSRFMiddleware)            // CSRF token validation for browser requests
	router.Use(g.auditChanges(router))    // audit record of every change by a user

	authMiddleware := NewAuthMiddleware(g)

	// Register all API routes (sets webAccessRepo etc.)
	g.registerAllRoutes(router, authMiddleware)

	// Start web access health checker AFTER routes are registered (webAccessRepo is set in registerServiceRoutes)
	if g.webAccessRepo != nil {
		g.webAccessHealthChecker = NewWebAccessHealthChecker(g.webAccessRepo, g.connectionPool.GetDB())
		go g.webAccessHealthChecker.Start()
	}

	// Log registered endpoints
	logRegisteredEndpoints()

	// Start HTTP/HTTPS server
	return g.startHTTPServer(router)
}

// startBackgroundServices initializes all background services and tasks
func (g *Gateway) startBackgroundServices() {
	// Start system alerts monitoring
	if g.alertsGenerator != nil {
		g.alertsGenerator.StartMonitoring()
	}

	// Initialize system agent detection (hybrid/standalone mode support)
	if g.systemAgentManager != nil {
		go func() {
			if err := g.systemAgentManager.InitializeSystemAgent(); err != nil {
				logger.Info("[Gateway] Warning: System agent initialization failed: %v", err)
			} else {
				logger.Info("[Gateway] System agent initialization completed")
			}
		}()
	}

	// Start CrowdSec decisions expiration background task
	go g.ExpireDecisionsPeriodically()

	// Keep trusted site-to-site peer endpoint IPs in each agent's CrowdSec whitelist so a
	// noisy Suricata signature (e.g. GPL ICMP PING) can never auto-ban a peer and silently
	// kill its WireGuard handshake. Runs immediately + periodically; link deploys also
	// trigger an immediate reconcile.
	go g.StartS2SWhitelistReconciler()

	// Same protection for live CLIENT endpoints (shielded/mobile/router): a shared
	// carrier-NAT IP that trips a Suricata false-positive must not get the connected
	// client banned. Whitelists active client endpoints and removes them on disconnect.
	go g.StartWGClientWhitelistReconciler()

	// Ensure every agent's OWN public IPs (v4+v6) are in its CrowdSec whitelist, so
	// CrowdSec never self-bans the box AND the value flows into Suricata HOME_NET
	// (the agent syncs whitelist -> HOME_NET). Without the public IP in HOME_NET the
	// inbound-to-HOME_NET ET rules never fire -- the cause of exit nodes showing
	// zero attack detections while still being scanned.
	go g.StartSelfIPWhitelistReconciler()

	// Coalesce security_alert_count_update broadcasts to max 1 Hz —
	// without this, ~17 Suricata events/s each trigger a full per-agent
	// alert-count query and frontend broadcast (~132 DB queries/s).
	go g.StartAlertCountBroadcastWorker()

	// Push DNS configs that are still 'pending'/'failed'. This worker existed but was
	// never started, so the ONLY thing that ever pushed a DNS config was an agent
	// (re)connect: an edit made in the UI sat at sync_status='pending' indefinitely and
	// only reached the host when the agent happened to reconnect or an operator clicked
	// sync by hand. Which is exactly what "the sync seems to fail" looked like — it did
	// not fail, it never ran.
	go g.StartDNSConfigSyncWorker()

	// Keep OpenVPN CRLs current: a server with crl-verify rejects clients
	// once its CRL has run out, and nothing renewed them.
	go g.startOpenVPNCRLRenewalWorker()
	go g.startDeviceCertRenewalWorker()

	// Geo routing must pick exits by the country geolocation databases see,
	// not only by the provider's label (exit_geo_refresh.go).
	go g.StartExitGeoRefresher()

	// Routes assigned to the gateway host itself.
	go g.startGatewayRouting()

	// Start batchers for efficient database writes under high load
	if g.peerEventBatcher != nil {
		g.peerEventBatcher.Start()
	}
	if g.metricsBatcher != nil {
		g.metricsBatcher.Start()
	}

	// DirectHealthChecker DISABLED - agents now report health via peer_health_report WebSocket message
	// Each agent checks its own local namespaces and reports results, fixing the bug where
	// the gateway could only check namespaces on its own machine (not remote agents)
	// if g.directHealthChecker != nil {
	// 	g.directHealthChecker.Start()
	// }

	// Start ExitRecoveryWorker - auto-recovery for failed WG/OVPN exits
	if g.exitRecoveryWorker != nil {
		g.exitRecoveryWorker.Start()
	}

	// Devices that connected to a shield while it had no healthy exit
	go g.assignMissingExitsLoop(context.Background(), time.Minute)

	// VPN interfaces that are down although they start by themselves
	go g.watchAutostartServers(context.Background(), time.Minute)

	// Start ProviderCatalogWorker - compares provider server lists with the
	// overlay exits of interfaces that have a catalog selected (opt-in)
	providerCatalog = NewProviderCatalogWorker(g)
	go providerCatalog.Start()

	// Start the daily disk cleanup at the configured hour
	g.startDiskCleanupScheduler()

	// Keep the GeoLite2 databases current (weekly)
	g.startGeoAutoUpdate()

	// Start PeerExpiryWorker - deactivates peers with expired TTL
	peerExpiryWorker := NewPeerExpiryWorker(g)
	go peerExpiryWorker.Start()

	// Re-sync access rules when a grant starts or expires
	go NewGrantScheduleWorker(g).Start()

	// Seal JWT secrets still stored in plain text (credential_secret_storage.go)
	go g.sealLegacyCredentialSecrets(context.Background())
	go g.ensureEAPClients(context.Background(), 0)

	// Start OverlayCleanupWorker — ADR-008 Phase A log-only
	// reconciliation of kernel-level overlay-client routing
	// artefacts against DB state. Kill-switch via
	// PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED env var. No cleanup
	// commands are sent in this phase; only WOULD-CLEANUP markers
	// are logged for later promotion to enforcement.
	overlayCleanupWorker := NewOverlayCleanupWorker(g)
	go overlayCleanupWorker.Start()

	// Start TwinBackstopWorker — periodic stale-only safety-net for the
	// event-driven digital-twin autosync engine. Add/update + flag only
	// (no deletes; Option 2). Hot-tunable + env kill-switch via
	// twin_autosync_settings / PRIVYCS_TWIN_BACKSTOP_ENABLED.
	twinBackstopWorker := NewTwinBackstopWorker(g)
	go twinBackstopWorker.Start()

	// One-shot: envelope any still-plaintext IPSec CA/cert private keys at
	// rest (idempotent — already-enveloped rows are skipped).
	go func() {
		if g.dbManager != nil {
			g.migrateIPSecKeysToEncrypted(context.Background(), g.dbManager.GetDB())
		}
	}()

	// Start service discovery health check scheduler
	if g.serviceHealthScheduler != nil {
		g.serviceHealthScheduler.Start()
	}

	// NOTE: Web access health checker starts in Start() after registerAllRoutes (webAccessRepo must be set first)

	// Start NAT traversal STUN/TURN server if configured
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cfg, err := g.GetNATTraversalConfig(ctx)
		if err != nil {
			logger.Info("[Gateway] Failed to load NAT traversal config: %v", err)
			return
		}
		if cfg.STUNEnabled || cfg.TURNEnabled {
			credSvc := NewNATTraversalCredentialService(g)
			server := NewNATTraversalServer(*cfg, credSvc)
			if err := server.Start(); err != nil {
				logger.Info("[Gateway] Failed to start NAT traversal server: %v", err)
				return
			}
			g.natTraversalServer = server
			logger.Info("[Gateway] NAT traversal STUN/TURN server started")
		}
	}()

	// Trigger missing routing for already-connected OpenVPN clients after startup
	// This handles cases where clients were connected before gateway restart
	go func() {
		// Wait for agents to reconnect after gateway restart
		// 30 seconds ensures agent WebSocket connection is fully established
		time.Sleep(30 * time.Second)
		triggered, err := g.TriggerMissingOpenVPNRouting()
		if err != nil {
			logger.Info("[Gateway] Failed to trigger missing OpenVPN routing: %v", err)
		} else if triggered > 0 {
			logger.Info("[Gateway] Triggered routing for %d already-connected OpenVPN client(s)", triggered)
		}

		// Also repair clients that have routing rules but empty kernel tables
		// This handles cases where routing was partially applied (ip rules exist but tables are empty)
		time.Sleep(10 * time.Second)
		repaired, err := g.RepairEmptyOpenVPNRoutingTables()
		if err != nil {
			logger.Info("[Gateway] Failed to repair empty OpenVPN routing tables: %v", err)
		} else if repaired > 0 {
			logger.Info("[Gateway] Repaired routing for %d OpenVPN client(s) with empty tables", repaired)
		}
	}()
}

// registerAllRoutes registers all API route groups with authentication middleware
func (g *Gateway) registerAllRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	g.registerPublicRoutes(router, authMiddleware)
	g.registerAuthRoutes(router, authMiddleware)
	g.registerAdminRoutes(router, authMiddleware)
	g.registerServiceRoutes(router, authMiddleware)
	g.registerAgentConfigRoutes(router, authMiddleware)
	g.registerCrowdSecRoutes(router, authMiddleware)
	g.registerWhitelistRoutes(router, authMiddleware)
	registerGeolocationRoutes(router, g, authMiddleware)
	g.registerSuricataRoutes(router, authMiddleware)
	g.registerThreatIntelRoutes(router, authMiddleware)
	RegisterTaxonomyRoutes(router, g.dbManager.GetDB, authMiddleware)
	RegisterDNSAPIRoutes(router, g.dbManager.GetDB, authMiddleware, g)
	RegisterGlobalDNSSettingsRoutes(router, g.dbManager.GetDB, authMiddleware, g)
	RegisterWebPKIRoutes(router, g.dbManager.GetDB, authMiddleware)
	RegisterLogRotationAPIRoutes(router, g.dbManager.GetDB, authMiddleware, g)
	g.registerRoutingAPIRoutes(router, authMiddleware)
	g.registerNetworkAccessRoutes(router, authMiddleware)
	g.RegisterSecurityMetricsRoutes(router, authMiddleware)

	// WireGuard API routes (peer sync, status, hooks - authenticated)
	if g.vpnPeersRepo != nil {
		wgIntegration := NewWireGuardIntegration(g.vpnPeersRepo, g.networkAccessRepo, g.firewallService)
		wgAPIHandler := NewWireGuardAPIHandler(wgIntegration, g.vpnPeersRepo)
		wgAPIHandler.RegisterWireGuardRoutes(router, authMiddleware)
		logger.Info("WireGuard API routes registered (authenticated)")
	}

	// Firewall API routes (per-user sync, rules, test, status, clear - admin only)
	if g.firewallService != nil && g.firewallCacheRepo != nil {
		fwAPIHandler := NewFirewallAPIHandler(g.firewallService, g.firewallCacheRepo)
		fwAPIHandler.syncAgents = g.syncNetworkAccessToAllAgents
		fwAPIHandler.RegisterFirewallRoutes(router, authMiddleware)
		logger.Info("Firewall API routes registered (authenticated)")
	}

	g.RegisterAnalyticsRoutes(router)
	g.RegisterSiteGatewayLatencyRoutes(router)
	g.RegisterPeersGeoRoutes(router, authMiddleware)
	g.RegisterOpenVPNGeoRoutes(router, authMiddleware)
	g.RegisterIPSecGeoRoutes(router, authMiddleware)
	g.RegisterCommandTrackingRoutes(router, authMiddleware)
	g.RegisterWireGuardClientConfigRoutes(router, authMiddleware)
	g.RegisterPeerKeyImportRoutes(router, authMiddleware)
	g.RegisterWireGuardPeerCreateRoutes(router, authMiddleware)
	g.RegisterStaticMapsRoutes(router)
	g.registerToolsRoutes(router, authMiddleware)
	// Overlay provider API with exit assignment routes
	RegisterOverlayProviderRoutes(router, g.dbManager.GetDB, g, authMiddleware)
	// Overlay namespace routes for VPN exit node management
	RegisterOverlayNamespaceRoutes(router, g.dbManager.GetDB, g, authMiddleware)

	// Overlay client routing API (policy-based routing through VPN exits)
	g.RegisterOverlayClientRoutingRoutes(router)

	// Clients still owed their routing/access rules (dashboard widget)
	g.RegisterRoutingIntentsRoutes(router, authMiddleware)

	// New simplified overlay provider API
	simplifiedOverlayAPI := NewSimplifiedOverlayProviderAPI(g)
	simplifiedOverlayAPI.RegisterRoutes(router, authMiddleware)

	// OpenVPN management API (Phase 3 complete)
	g.registerOpenVPNRoutes(router, authMiddleware)

	// Active Shields Visualization API (Overlay Client Connections)
	g.registerShieldRoutes(router, authMiddleware)

	// OpenVPN Overlay API (v0.7.4 - OpenVPN exits for unified overlay routing)
	RegisterOpenVPNOverlayRoutes(router, g, authMiddleware)

	// Bulk exit-point import (ZIP of homogeneous VPN profiles -> sequential exits)
	RegisterBulkExitImportRoutes(router, g, authMiddleware)

	// Shield-Provider Link API (v0.7.5 - Universal shield-to-provider routing)
	g.RegisterShieldProviderLinkRoutes(router)

	// Unified Routing API (v0.7.4 - Cross-protocol routing engine)
	g.RegisterUnifiedRoutingRoutes(router, authMiddleware)

	// Unified VPN API (Protocol-agnostic interface and connection management)
	g.registerUnifiedVPNRoutes(router, authMiddleware)

	// IPSec/IKEv2 management API (Phase 5 - Enterprise VPN with strongSwan)
	g.registerIPSecRoutes(router, authMiddleware)

	// VPN Software management API (Install/Enable WireGuard, OpenVPN, strongSwan)
	g.RegisterVPNSoftwareRoutes(router, authMiddleware)

	// Domain Routing API (domain-based VPN routing via dnsmasq/ipset)
	g.RegisterDomainRoutingRoutes(router, authMiddleware)

	// DoH provider management API (/api/v1/domain-routing/doh-providers).
	// These handlers, their repository and the doh_providers table all existed,
	// and the Domain Routing view calls them, but the registration was never
	// wired up -- only a unit test called RegisterDohProviderRoutes directly, so
	// CI stayed green while every request 404'd in production.
	g.RegisterDohProviderRoutes(router, authMiddleware)

	// Custom DNS record sync API (pull from per-agent AdGuard Home / Pi-hole)
	g.RegisterDNSSyncRoutes(router, authMiddleware)

	// Agent Enrollment API (zero-config agent enrollment with time-limited tokens)
	g.registerEnrollmentRoutes(router, authMiddleware)

	// Service Discovery API (service catalog with health checks and split-DNS)
	g.registerServiceDiscoveryRoutes(router, authMiddleware)

	// Connect client enrollment API (token-based auto-provisioning for privycs-connect)
	g.registerConnectEnrollmentRoutes(router, authMiddleware)

	// User self-service config download API (JWT or API Key authentication)
	g.registerMyConfigsRoutes(router, authMiddleware)

	// TV device-code enrollment ("Link a TV") -- RFC 8628 device grant
	g.registerTVDeviceRoutes(router, authMiddleware)

	// NAT Traversal STUN/TURN relay API
	g.registerNATTraversalRoutes(router, authMiddleware)

	// Web Access reverse proxy catch-all (MUST be registered LAST after all API routes)
	// webAccessRepo is set in registerServiceRoutes, so this must come after that call
	if g.webAccessRepo != nil {
		proxyHandler := NewWebAccessProxyHandler(g, g.webAccessRepo)
		router.PathPrefix("/").Handler(proxyHandler)
		logger.Info("Web Access reverse proxy handler registered (catch-all)")
	}
}

// logRegisteredEndpoints logs all registered API endpoint groups
func logRegisteredEndpoints() {
	logger.Info("Configuration API endpoints registered")
	logger.Info("CrowdSec API endpoints registered")
	logger.Info("Whitelist API endpoints registered")
	logger.Info("Geolocation API endpoints registered")
	logger.Info("Suricata IDS/IPS API endpoints registered")
	logger.Info("Threat Taxonomy API endpoints registered")
	logger.Info("Routing Architecture API endpoints registered")
	logger.Info("Network Access Control API endpoints registered")
	logger.Info("Security Metrics API endpoints registered")
	logger.Info("Analytics API endpoints registered (Network & VPN)")
	logger.Info("Command Tracking API endpoints registered (Enterprise C&C)")
	logger.Info("Overlay Provider API endpoints registered (Multi-Hop VPN)")
	logger.Info("Overlay Client Routing API endpoints registered (Policy-Based Routing)")
	logger.Info("OpenVPN API endpoints registered (37 endpoints - Interface/Client/PKI/Analytics)")
	logger.Info("Active Shields API endpoints registered (Overlay Client Visualization)")
	logger.Info("Shield-Provider Link API endpoints registered (Universal Shield-to-Provider Routing)")
	logger.Info("Unified Routing API endpoints registered (Cross-Protocol Routing)")
	logger.Info("Unified VPN API endpoints registered (Protocol-agnostic Interface/Connection Management)")
	logger.Info("IPSec/IKEv2 API endpoints registered (34 endpoints - Interface/Connection/Overlay/PKI)")
	logger.Info("VPN Software API endpoints registered (Install/Enable WireGuard, OpenVPN, strongSwan)")
	logger.Info("Web Access API endpoints registered (Browser-based Reverse Proxy)")
}
