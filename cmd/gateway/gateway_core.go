package main

import (
	"log"

	"github.com/gorilla/mux"
)

// Start starts the gateway server
func (g *Gateway) Start() error {
	// Log gateway startup event
	g.LogGatewayStarted()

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

	router := mux.NewRouter()

	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(g)

	// Register all route groups
	g.registerPublicRoutes(router, authMiddleware)
	g.registerAuthRoutes(router, authMiddleware)
	g.registerAdminRoutes(router, authMiddleware)
	g.registerServiceRoutes(router, authMiddleware)
	g.registerAgentConfigRoutes(router, authMiddleware)
	g.registerCrowdSecRoutes(router, authMiddleware)
	g.registerWhitelistRoutes(router, authMiddleware)
	registerGeolocationRoutes(router, g, authMiddleware)
	g.registerSuricataRoutes(router, authMiddleware)
	RegisterTaxonomyRoutes(router, g.dbManager.GetDB)
	g.registerRoutingAPIRoutes(router, authMiddleware)
	g.registerNetworkAccessRoutes(router, authMiddleware)
	g.RegisterSecurityMetricsRoutes(router)
	g.RegisterAnalyticsRoutes(router)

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

	// CORS is handled by nginx reverse proxy
	// No need for CORS middleware in the gateway
	handler := router

	// Start HTTP/HTTPS server
	return g.startHTTPServer(handler)
}
