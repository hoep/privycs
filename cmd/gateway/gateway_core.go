package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
	"github.com/rs/cors"
)

var (
	ErrAgentNotFound    = errors.New("agent not found")
	ErrCommandTimeout   = errors.New("command timeout")
	ErrNotAuthenticated = errors.New("not authenticated")
)

// ThroughputData tracks previous traffic values for rate calculation
type ThroughputData struct {
	TotalRxBytes uint64
	TotalTxBytes uint64
	Timestamp    time.Time
}

// Gateway represents the C&C gateway server
type Gateway struct {
	agents               map[string]*AgentConnection
	agentsMutex          sync.RWMutex
	dbManager            *DatabaseManager
	config               *GatewayConfig
	upgrader             websocket.Upgrader
	httpServer           *http.Server
	tlsConfig            *tls.Config
	apiHandlers          *APIHandlers
	systemMetricsChecker *SystemMetricsChecker
	alertsGenerator      *SystemAlertsGenerator
	latencyMonitor       *LatencyMonitor
	browserClients       map[*BrowserClient]bool
	browserClientsMutex  sync.RWMutex
	// Throughput tracking for rate calculation
	throughputHistory map[string]*ThroughputData
	throughputMutex   sync.RWMutex
}

// GatewayConfig holds gateway configuration
type GatewayConfig struct {
	Host               string
	Port               int
	CertFile           string
	KeyFile            string
	CAFile             string
	DatabaseURL        string
	TLSEnabled         bool
	EnableMTLS         bool
	JWTSecret          string
	HeartbeatInterval  time.Duration
	MetricsWriteBuffer int
	EnableDebug        bool
	LatencyProviders   map[string]string
}

// NewGateway creates a new gateway instance
func NewGateway(config *GatewayConfig) (*Gateway, error) {
	// Initialize database manager
	dbManager, err := NewDatabaseManager(config.DatabaseURL)
	if err != nil {
		return nil, err
	}

	// Configure TLS
	tlsConfig := configureTLS(config)

	gateway := &Gateway{
		agents:    make(map[string]*AgentConnection),
		dbManager: dbManager,
		config:    config,
		upgrader: websocket.Upgrader{
			CheckOrigin:     checkOrigin,
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		tlsConfig:         tlsConfig,
		browserClients:    make(map[*BrowserClient]bool),
		throughputHistory: make(map[string]*ThroughputData),
	}

	gateway.apiHandlers = NewAPIHandlers(gateway)

	// Initialize SystemMetricsChecker for local Privycs server metrics
	gateway.systemMetricsChecker = NewSystemMetricsChecker(gateway)

	// Initialize LatencyMonitor for network latency monitoring
	gateway.latencyMonitor = NewLatencyMonitor(config)

	// Initialize AlertsGenerator for system alerts
	gateway.alertsGenerator = NewSystemAlertsGenerator(gateway)

	return gateway, nil
}

// configureTLS sets up TLS configuration
func configureTLS(config *GatewayConfig) *tls.Config {
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	if config.EnableMTLS && config.CAFile != "" {
		tlsConfig.ClientAuth = tls.RequireAndVerifyClientCert
	}

	return tlsConfig
}

// checkOrigin validates WebSocket origin
func checkOrigin(r *http.Request) bool {
	// TODO: Implement proper origin checking
	return true
}

// RegisterAgent adds a new agent connection
func (g *Gateway) RegisterAgent(agent *AgentConnection) {
	g.agentsMutex.Lock()
	defer g.agentsMutex.Unlock()
	g.agents[agent.ID] = agent
	log.Printf("DEBUG: Agent registered - ID=%s, Total agents=%d", agent.ID, len(g.agents))

	// Update SystemMetricsChecker with new agent count
	if g.systemMetricsChecker != nil {
		g.systemMetricsChecker.UpdateConnectedAgents(len(g.agents))
	}
}

// UnregisterAgent removes an agent connection
func (g *Gateway) UnregisterAgent(agentID string) {
	g.agentsMutex.Lock()
	defer g.agentsMutex.Unlock()

	if agent, exists := g.agents[agentID]; exists {
		// Flush any remaining metrics
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agentID, metrics)
		delete(g.agents, agentID)

		// Update SystemMetricsChecker with new agent count
		if g.systemMetricsChecker != nil {
			g.systemMetricsChecker.UpdateConnectedAgents(len(g.agents))
		}
	}
}

// SendCommandToAgent sends a command to a specific agent
func (g *Gateway) SendCommandToAgent(agentID string, command map[string]interface{}) error {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists {
		return ErrAgentNotFound
	}

	msg := GatewayMessage{
		Type:      MessageTypeCommand,
		Timestamp: time.Now(),
		Data:      command,
		RequestID: fmt.Sprintf("cmd-%d", time.Now().UnixNano()),
	}

	return agent.SendCommand(msg)
}

// GetConnectedAgents returns list of connected agents
func (g *Gateway) GetConnectedAgents() []map[string]interface{} {
	g.agentsMutex.RLock()
	defer g.agentsMutex.RUnlock()

	log.Printf("DEBUG: GetConnectedAgents called - Total agents in map: %d", len(g.agents))
	for id, agent := range g.agents {
		log.Printf("DEBUG: Agent in map - ID=%s, Authenticated=%v, LastHeartbeat=%v", id, agent.Authenticated, agent.LastHeartbeat)
	}

	agents := make([]map[string]interface{}, 0, len(g.agents))
	for _, agent := range g.agents {
		agents = append(agents, map[string]interface{}{
			"id":             agent.ID,
			"location":       agent.Location,
			"connected_at":   agent.ConnectedAt,
			"last_heartbeat": agent.LastHeartbeat,
			"authenticated":  agent.Authenticated,
			"remote_addr":    agent.RemoteAddr,
		})
	}
	log.Printf("DEBUG: Returning %d agents from GetConnectedAgents", len(agents))
	return agents
}

// GetDashboardStats returns dashboard statistics
func (g *Gateway) GetDashboardStats() map[string]interface{} {
	g.agentsMutex.RLock()
	activeAgents := len(g.agents)
	g.agentsMutex.RUnlock()

	dbStatus := false
	if g.dbManager != nil {
		dbStatus = g.dbManager.HealthCheck()
	}

	return map[string]interface{}{
		"active_agents":   activeAgents,
		"total_servers":   activeAgents,
		"active_vpns":     0, // TODO: Implement VPN tracking
		"total_users":     0, // TODO: Implement user tracking
		"gateway_status":  "operational",
		"database_status": dbStatus,
	}
}

// GetServerList returns list of servers
func (g *Gateway) GetServerList() []map[string]interface{} {
	return g.GetConnectedAgents()
}

// GetNetworkInterfaces returns network interfaces
func (g *Gateway) GetNetworkInterfaces() []map[string]interface{} {
	// TODO: Implement interface tracking
	return []map[string]interface{}{}
}

// flushMetrics writes metrics to database
func (g *Gateway) flushMetrics(agentID string, metrics []GatewayMessage) {
	if len(metrics) == 0 {
		return
	}

	// Skip database writes if database is not available
	if g.dbManager == nil {
		log.Printf("Database not available, skipping metrics storage for agent %s", agentID)
		return
	}

	// Separate metrics by type
	var networkMetrics, systemMetrics, vpnMetrics []GatewayMessage
	for _, m := range metrics {
		switch m.Data["metric_type"] {
		case "network":
			networkMetrics = append(networkMetrics, m)
		case "system":
			systemMetrics = append(systemMetrics, m)
		case "vpn", "agent_metrics", "":
			// Most current agent metrics come without explicit type or as "vpn"
			vpnMetrics = append(vpnMetrics, m)
		default:
			// Unknown type - treat as VPN metrics (current agent behavior)
			vpnMetrics = append(vpnMetrics, m)
		}
	}

	// Write to database
	if err := g.dbManager.WriteNetworkMetrics(agentID, networkMetrics); err != nil {
		log.Printf("Failed to write network metrics: %v", err)
	}
	if err := g.dbManager.WriteSystemMetrics(agentID, systemMetrics); err != nil {
		log.Printf("Failed to write system metrics: %v", err)
	}
	if err := g.dbManager.WriteVPNMetrics(agentID, vpnMetrics); err != nil {
		log.Printf("Failed to write VPN metrics: %v", err)
	}
}

// Start starts the gateway server
func (g *Gateway) Start() error {
	// Start system alerts monitoring
	if g.alertsGenerator != nil {
		g.alertsGenerator.StartMonitoring()
	}

	router := mux.NewRouter()

	// WebSocket endpoint for agents
	router.HandleFunc("/ws/agent", g.HandleWebSocket)

	// WebSocket endpoint for browser frontend
	router.HandleFunc("/ws/metrics", g.HandleBrowserWebSocket)

	// API endpoints
	router.HandleFunc("/api/status", g.apiHandlers.HandleStatus)
	router.HandleFunc("/api/metrics", g.apiHandlers.HandleMetrics)
	router.HandleFunc("/api/command", g.apiHandlers.HandleCommand)
	router.HandleFunc("/api/agents", g.apiHandlers.HandleAgentList)
	router.HandleFunc("/api/dashboard/stats", g.apiHandlers.HandleDashboardStats)
	router.HandleFunc("/api/servers", g.apiHandlers.HandleServers)
	router.HandleFunc("/api/interfaces", g.apiHandlers.HandleInterfaces)
	router.HandleFunc("/api/v1/latency", g.latencyMonitor.HandleLatencyAPI)
	router.HandleFunc("/health", g.apiHandlers.HandleHealth)

	// Admin endpoints for certificate management
	router.HandleFunc("/api/v1/admin/reload-certs", g.apiHandlers.HandleReloadCertificates).Methods("POST")
	router.HandleFunc("/api/v1/admin/cert-status", g.apiHandlers.HandleCertificateStatus).Methods("GET")

	// Server metrics API endpoints
	serverMetricsAPI := NewServerMetricsAPIHandler(g)
	serverMetricsAPI.RegisterServerMetricsRoutes(router)

	// Alert system API endpoints
	log.Printf("DEBUG: Checking dbManager for route registration - dbManager=%v, db=%v",
		g.dbManager != nil, g.dbManager != nil && g.dbManager.db != nil)

	if g.dbManager != nil && g.dbManager.db != nil {
		log.Println("DEBUG: Database is available, registering API endpoints")

		alertsHandler := NewAlertsHandler(g.dbManager.db)
		alertsHandler.RegisterRoutes(router)
		log.Println("Alert system endpoints registered")

		// SSL configuration API endpoints
		sslHandler := NewSSLAPIHandler(g)
		sslHandler.RegisterSSLRoutes(router)
		log.Println("SSL configuration endpoints registered")

		// Server settings API endpoints
		serverSettingsHandler := NewServerSettingsAPIHandler(g)
		serverSettingsHandler.RegisterServerSettingsRoutes(router)
		log.Println("Server settings endpoints registered")

		// Peer activity API endpoints - disabled (agent doesn't provide individual peer data)
		// g.peerActivityHandler = NewPeerActivityHandler(g.dbManager.db)
		// g.peerActivityHandler.RegisterRoutes(router)
		// log.Println("Peer activity endpoints registered")
	} else {
		log.Println("WARNING: Database is not available - SSL/Alert/Settings endpoints NOT registered")
	}

	// Configure CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3002", "http://10.100.10.150:3000", "http://10.100.10.150:3002", "https://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})

	handler := c.Handler(router)

	// Configure HTTPS server
	g.httpServer = &http.Server{
		Addr:         fmt.Sprintf("%s:%d", g.config.Host, g.config.Port),
		Handler:      handler,
		TLSConfig:    g.tlsConfig,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start SystemMetricsChecker for local Privycs server metrics
	log.Printf("DEBUG: Starting SystemMetricsChecker...")
	if err := g.systemMetricsChecker.Start(); err != nil {
		log.Printf("Warning: Failed to start SystemMetricsChecker: %v", err)
	} else {
		log.Printf("DEBUG: SystemMetricsChecker started successfully")
	}

	// Start LatencyMonitor for network latency monitoring
	log.Printf("DEBUG: Starting LatencyMonitor...")
	if err := g.latencyMonitor.Start(); err != nil {
		log.Printf("Warning: Failed to start LatencyMonitor: %v", err)
	} else {
		log.Printf("DEBUG: LatencyMonitor started successfully")
	}

	log.Printf("DEBUG: About to configure and start HTTP server...")

	// Start HTTP server
	log.Printf("Starting HTTP server on %s:%d (TLS: %v)", g.config.Host, g.config.Port, g.config.TLSEnabled)

	if g.config.TLSEnabled {
		log.Printf("Starting HTTPS server with cert: %s, key: %s", g.config.CertFile, g.config.KeyFile)
		return g.httpServer.ListenAndServeTLS(g.config.CertFile, g.config.KeyFile)
	} else {
		log.Printf("Starting HTTP server on http://%s:%d", g.config.Host, g.config.Port)
		return g.httpServer.ListenAndServe()
	}
}

// Stop gracefully stops the gateway
func (g *Gateway) Stop() error {

	// Close all agent connections
	g.agentsMutex.Lock()
	for _, agent := range g.agents {
		metrics := agent.GetAndClearMetrics()
		g.flushMetrics(agent.ID, metrics)
		agent.Close()
	}
	g.agentsMutex.Unlock()

	// Close database
	if g.dbManager != nil {
		g.dbManager.Close()
	}

	// Shutdown HTTP server
	if g.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return g.httpServer.Shutdown(ctx)
	}

	return nil
}
