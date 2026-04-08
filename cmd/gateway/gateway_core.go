package main

import (
	"context"
	"log"
	"time"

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

	// Global security middleware (applied to ALL routes)
	router.Use(BodySizeLimitMiddleware)  // 10MB max request body
	router.Use(WriteRateLimitMiddleware) // 60 writes/min per IP
	router.Use(CSRFMiddleware)           // CSRF token validation for browser requests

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
				log.Printf("[Gateway] Warning: System agent initialization failed: %v", err)
			} else {
				log.Printf("[Gateway] System agent initialization completed")
			}
		}()
	}

	// Start CrowdSec decisions expiration background task
	go g.ExpireDecisionsPeriodically()

	// Apply gateway local routing on startup
	go func() {
		if err := g.applyGatewayRouting("gateway"); err != nil {
			log.Printf("[Gateway] Failed to apply local routes on startup: %v", err)
		} else {
			log.Printf("[Gateway] Successfully applied local routes on startup")
		}
	}()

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

	// Start PeerExpiryWorker - deactivates peers with expired TTL
	peerExpiryWorker := NewPeerExpiryWorker(g)
	go peerExpiryWorker.Start()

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
			log.Printf("[Gateway] Failed to load NAT traversal config: %v", err)
			return
		}
		if cfg.STUNEnabled || cfg.TURNEnabled {
			credSvc := NewNATTraversalCredentialService(g)
			server := NewNATTraversalServer(*cfg, credSvc)
			if err := server.Start(); err != nil {
				log.Printf("[Gateway] Failed to start NAT traversal server: %v", err)
				return
			}
			g.natTraversalServer = server
			log.Printf("[Gateway] NAT traversal STUN/TURN server started")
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
			log.Printf("[Gateway] Failed to trigger missing OpenVPN routing: %v", err)
		} else if triggered > 0 {
			log.Printf("[Gateway] Triggered routing for %d already-connected OpenVPN client(s)", triggered)
		}

		// Also repair clients that have routing rules but empty kernel tables
		// This handles cases where routing was partially applied (ip rules exist but tables are empty)
		time.Sleep(10 * time.Second)
		repaired, err := g.RepairEmptyOpenVPNRoutingTables()
		if err != nil {
			log.Printf("[Gateway] Failed to repair empty OpenVPN routing tables: %v", err)
		} else if repaired > 0 {
			log.Printf("[Gateway] Repaired routing for %d OpenVPN client(s) with empty tables", repaired)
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
		log.Println("WireGuard API routes registered (authenticated)")
	}

	// Firewall API routes (per-user sync, rules, test, status, clear - admin only)
	if g.firewallService != nil && g.firewallCacheRepo != nil {
		fwAPIHandler := NewFirewallAPIHandler(g.firewallService, g.firewallCacheRepo)
		fwAPIHandler.RegisterFirewallRoutes(router, authMiddleware)
		log.Println("Firewall API routes registered (authenticated)")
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

	// New simplified overlay provider API
	simplifiedOverlayAPI := NewSimplifiedOverlayProviderAPI(g)
	simplifiedOverlayAPI.RegisterRoutes(router, authMiddleware)

	// OpenVPN management API (Phase 3 complete)
	g.registerOpenVPNRoutes(router, authMiddleware)

	// Active Shields Visualization API (Overlay Client Connections)
	g.registerShieldRoutes(router, authMiddleware)

	// OpenVPN Overlay API (v0.7.4 - OpenVPN exits for unified overlay routing)
	RegisterOpenVPNOverlayRoutes(router, g, authMiddleware)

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

	// Agent Enrollment API (zero-config agent enrollment with time-limited tokens)
	g.registerEnrollmentRoutes(router, authMiddleware)

	// Service Discovery API (service catalog with health checks and split-DNS)
	g.registerServiceDiscoveryRoutes(router, authMiddleware)

	// Connect client enrollment API (token-based auto-provisioning for privycs-connect)
	g.registerConnectEnrollmentRoutes(router, authMiddleware)

	// NAT Traversal STUN/TURN relay API
	g.registerNATTraversalRoutes(router, authMiddleware)

	// Web Access reverse proxy catch-all (MUST be registered LAST after all API routes)
	// webAccessRepo is set in registerServiceRoutes, so this must come after that call
	if g.webAccessRepo != nil {
		proxyHandler := NewWebAccessProxyHandler(g, g.webAccessRepo)
		router.PathPrefix("/").Handler(proxyHandler)
		log.Println("Web Access reverse proxy handler registered (catch-all)")
	}
}

// logRegisteredEndpoints logs all registered API endpoint groups
func logRegisteredEndpoints() {
	log.Println("Configuration API endpoints registered")
	log.Println("CrowdSec API endpoints registered")
	log.Println("Whitelist API endpoints registered")
	log.Println("Geolocation API endpoints registered")
	log.Println("Suricata IDS/IPS API endpoints registered")
	log.Println("Threat Taxonomy API endpoints registered")
	log.Println("Routing Architecture API endpoints registered")
	log.Println("Network Access Control API endpoints registered")
	log.Println("Security Metrics API endpoints registered")
	log.Println("Analytics API endpoints registered (Network & VPN)")
	log.Println("Command Tracking API endpoints registered (Enterprise C&C)")
	log.Println("Overlay Provider API endpoints registered (Multi-Hop VPN)")
	log.Println("Overlay Client Routing API endpoints registered (Policy-Based Routing)")
	log.Println("OpenVPN API endpoints registered (37 endpoints - Interface/Client/PKI/Analytics)")
	log.Println("Active Shields API endpoints registered (Overlay Client Visualization)")
	log.Println("Shield-Provider Link API endpoints registered (Universal Shield-to-Provider Routing)")
	log.Println("Unified Routing API endpoints registered (Cross-Protocol Routing)")
	log.Println("Unified VPN API endpoints registered (Protocol-agnostic Interface/Connection Management)")
	log.Println("IPSec/IKEv2 API endpoints registered (34 endpoints - Interface/Connection/Overlay/PKI)")
	log.Println("VPN Software API endpoints registered (Install/Enable WireGuard, OpenVPN, strongSwan)")
	log.Println("Web Access API endpoints registered (Browser-based Reverse Proxy)")
}
