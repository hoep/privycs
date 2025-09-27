package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
	"github.com/hoep/privycs/pkg/logger"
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
	agentKeyManager      *AgentKeyManager
	// Throughput tracking for rate calculation
	throughputHistory map[string]*ThroughputData
	throughputMutex   sync.RWMutex
	// Peer connection state tracking
	peerConnectionStates map[string]bool // peerKey -> last known connected state
	peerStatesMutex      sync.RWMutex
	// Authentication system
	authManager      *AuthManager
	passkeyService   *PasskeyService
	// Security rotation components
	connectionPool   *ConnectionPoolManager
	jwtManager       *JWTManager
	shutdownCh       chan struct{}
}

// GatewayConfig holds gateway configuration
type GatewayConfig struct {
	Host                      string
	Port                      int
	CertFile                  string
	KeyFile                   string
	CAFile                    string
	DatabaseURL               string
	TLSEnabled                bool
	EnableMTLS                bool
	JWTSecret                 string
	HeartbeatInterval         time.Duration
	MetricsWriteBuffer        int
	EnableDebug               bool
	LatencyProviders          map[string]string
	AgentEncryptionMasterKey  string
	LogLevel                  string
}

// NewGateway creates a new gateway instance
func NewGateway(config *GatewayConfig) (*Gateway, error) {
	// Initialize connection pool manager first for centralized database access
	dbConfig, err := extractDatabaseConfigFromURL(config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract database config from URL: %w", err)
	}
	
	connectionPool, err := NewConnectionPoolManager(*dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize connection pool manager: %w", err)
	}
	log.Printf("SUCCESS: Connection pool manager initialized with user: %s", dbConfig.Username)

	// Initialize database manager using connection pool
	dbManager, err := NewDatabaseManager(connectionPool)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database manager: %w", err)
	}

	// Configure TLS
	tlsConfig := configureTLS(config)

	// Initialize agent key manager with master encryption key using connection pool
	masterKey := config.AgentEncryptionMasterKey
	if masterKey == "" {
		masterKey = "default-master-key-privycs-2024-production" // TODO: Load from secure config
	}
	agentKeyManager := NewAgentKeyManager(func() *sql.DB { return connectionPool.GetDB() }, masterKey)
	
	// Initialize JWT manager for JWT secret rotation
	jwtManager := NewJWTManager(config.JWTSecret, 15*time.Minute)
	
	gateway := &Gateway{
		agents:    make(map[string]*AgentConnection),
		dbManager: dbManager,
		config:    config,
		upgrader: websocket.Upgrader{
			CheckOrigin:     checkOrigin,
			ReadBufferSize:  16384,  // 16KB for large VPN metrics
			WriteBufferSize: 16384,  // 16KB for large VPN metrics
		},
		tlsConfig:            tlsConfig,
		browserClients:       make(map[*BrowserClient]bool),
		throughputHistory:    make(map[string]*ThroughputData),
		agentKeyManager:      agentKeyManager,
		peerConnectionStates: make(map[string]bool), // Track peer connection states
		connectionPool:       connectionPool,
		jwtManager:           jwtManager,
		shutdownCh:           make(chan struct{}),
	}

	gateway.apiHandlers = NewAPIHandlers(gateway)

	// Initialize SystemMetricsChecker for local Privycs server metrics
	gateway.systemMetricsChecker = NewSystemMetricsChecker(gateway)

	// Initialize LatencyMonitor for network latency monitoring
	gateway.latencyMonitor = NewLatencyMonitor(config)

	// Initialize AlertsGenerator for system alerts
	gateway.alertsGenerator = NewSystemAlertsGenerator(gateway)

	// Initialize authentication system
	if err := gateway.InitializeGatewayAuth(); err != nil {
		log.Printf("Warning: Failed to initialize authentication system: %v", err)
		// Don't fail gateway startup if auth initialization fails
	}

	// Start authentication maintenance scheduler
	gateway.StartAuthMaintenanceScheduler()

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
	
	// Enhanced event logging for agent registration
	logger.LogAgentConnected(agent.ID, agent.Location, "unknown")
	logger.Debug("Agent registered - ID=%s, Total agents=%d", agent.ID, len(g.agents))

	// Update SystemMetricsChecker with new agent count
	if g.systemMetricsChecker != nil {
		g.systemMetricsChecker.UpdateConnectedAgents(len(g.agents))
	}

	// Distribute encryption key to newly registered agent
	go g.distributeEncryptionKeyToAgent(agent)
}

// distributeEncryptionKeyToAgent sends the agent-specific encryption key via WebSocket
func (g *Gateway) distributeEncryptionKeyToAgent(agent *AgentConnection) {
	// Get or generate encryption key for this agent
	encryptionKey, err := g.agentKeyManager.GetOrGenerateAgentKey(agent.ID)
	if err != nil {
		log.Printf("ERROR: Failed to get encryption key for agent %s: %v", agent.ID, err)
		return
	}

	// Create encryption key distribution message
	keyMessage := GatewayMessage{
		Type:      "encryption_key",
		AgentID:   agent.ID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"encryption_key": encryptionKey,
			"distributed_at": time.Now().Unix(),
		},
	}

	// Send key to agent via WebSocket
	err = agent.SendMessage(keyMessage)
	if err != nil {
		log.Printf("ERROR: Failed to send encryption key to agent %s: %v", agent.ID, err)
		return
	}

	log.Printf("SUCCESS: Distributed encryption key to agent %s", agent.ID)
}

// UnregisterAgent removes an agent connection
func (g *Gateway) UnregisterAgent(agentID string) {
	g.agentsMutex.Lock()
	defer g.agentsMutex.Unlock()

	if agent, exists := g.agents[agentID]; exists {
		// Calculate connection duration
		connectedDuration := time.Since(agent.ConnectedAt)
		
		// Enhanced event logging for agent disconnection
		logger.LogAgentDisconnected(agent.ID, "unregistered", connectedDuration)
		logger.Debug("Agent unregistered - ID=%s, Total agents=%d", agentID, len(g.agents)-1)
		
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

	// GetConnectedAgents called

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
	// Returning connected agents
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

// GetServerList returns list of production servers (excludes test agents)
func (g *Gateway) GetServerList() []map[string]interface{} {
	allAgents := g.GetConnectedAgents()

	// Filter out test agents from production server list
	productionAgents := make([]map[string]interface{}, 0)
	for _, agent := range allAgents {
		if g.isProductionAgent(agent) {
			productionAgents = append(productionAgents, agent)
		}
	}


	return productionAgents
}

// isProductionAgent determines if an agent is a production agent (not a test agent)
func (g *Gateway) isProductionAgent(agent map[string]interface{}) bool {
	id, ok := agent["id"].(string)
	if !ok {
		return false
	}

	location, ok := agent["location"].(string)
	if !ok {
		return false
	}

	// Filter out test agents by ID patterns
	testIDPatterns := []string{
		"test-", "lifecycle-", "agent-00", "location-", "error-",
		"enterprise-location", "custom-location", "privycs-frontend-server",
	}

	for _, pattern := range testIDPatterns {
		if strings.Contains(id, pattern) {

			return false
		}
	}

	// Filter out test agents by location patterns
	testLocationPatterns := []string{
		"test-location", "location-1", "location-2", "custom-location",
		"privycs-frontend-server", "test-", "lifecycle-",
	}

	for _, pattern := range testLocationPatterns {
		if strings.Contains(location, pattern) {

			return false
		}
	}

	// Only allow agents with realistic production patterns
	// Allow: agent-<hostname>, <hostname>-agent, or direct hostname
	productionPatterns := []string{
		"agent-privycs", "privycs-", "-dev", "-prod", "-staging",
	}

	isProduction := false
	for _, pattern := range productionPatterns {
		if strings.Contains(id, pattern) || strings.Contains(location, pattern) {
			isProduction = true
			break
		}
	}

	if isProduction {

		return true
	}


	return false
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

	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(g)

	// WebSocket endpoint for agents
	router.HandleFunc("/ws/agent", g.HandleWebSocket)

	// WebSocket endpoint for browser frontend
	router.HandleFunc("/ws/metrics", g.HandleBrowserWebSocket)

	// Authentication endpoints (public and protected)
	if g.authManager != nil {
		authEndpoints := NewAuthEndpoints(g)
		authEndpoints.RegisterAuthRoutes(router)
		log.Println("Authentication endpoints registered")
	}

	// Public API endpoints (no authentication required)
	router.HandleFunc("/health", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(g.apiHandlers.HandleHealth)))
	router.HandleFunc("/api/health", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(g.apiHandlers.HandleHealth)))
	router.HandleFunc("/api/v1/latency", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.OptionalAuthentication(g.latencyMonitor.HandleLatencyAPI))))

	// Protected API endpoints (authentication required)
	router.HandleFunc("/api/status", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleStatus)))))
	router.HandleFunc("/api/metrics", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleMetrics)))))
	router.HandleFunc("/api/command", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.apiHandlers.HandleCommand)))))
	router.HandleFunc("/api/agents", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleAgentList)))))
	router.HandleFunc("/api/dashboard/stats", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleDashboardStats)))))
	router.HandleFunc("/api/servers", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleServers)))))
	router.HandleFunc("/api/interfaces", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleInterfaces)))))
	router.HandleFunc("/api/v1/config", 
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.apiHandlers.HandleConfig))))).Methods("GET", "OPTIONS")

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

	// Server metrics API endpoints
	serverMetricsAPI := NewServerMetricsAPIHandler(g)
	serverMetricsAPI.RegisterServerMetricsRoutes(router)

	// Agent metrics API endpoints
	agentMetricsAPI := NewAgentMetricsAPIHandler(g)
	agentMetricsAPI.RegisterAgentMetricsRoutes(router)

	// Alert system API endpoints

	if g.dbManager != nil && g.dbManager.GetDB() != nil {

		alertsHandler := NewAlertsHandler(func() *sql.DB { return g.connectionPool.GetDB() })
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

		// Agent metrics API endpoints
		agentMetricsAPI := NewAgentMetricsAPIHandler(g)
		agentMetricsAPI.RegisterAgentMetricsRoutes(router)
		log.Println("Agent metrics endpoints registered")

		// User Avatar API endpoints  
		avatarHandler := NewUserAvatarAPIHandler(func() *sql.DB { return g.connectionPool.GetDB() })
		avatarHandler.RegisterRoutes(router, authMiddleware)
		log.Println("User Avatar API endpoints registered")

		// User Settings API endpoints
		userSettingsAPI := NewUserSettingsAPI(func() *sql.DB { return g.connectionPool.GetDB() }, g)
		userSettingsAPI.RegisterUserSettingsRoutes(router)
		log.Println("User Settings API endpoints registered")
		
		// TOTP MFA API endpoints
		totpIntegration := NewTOTPIntegration(g)
		totpIntegration.RegisterTOTPRoutes(router, authMiddleware)
		log.Println("TOTP MFA API endpoints registered")

		// Passkey API endpoints
		if g.passkeyService != nil {
			passkeyAPI := NewPasskeyAPI(g, g.passkeyService)
			passkeyAPI.RegisterPasskeyEndpoints(router, authMiddleware)
			log.Println("Passkey API endpoints registered")
		} else {
			log.Println("Passkey service not available - skipping endpoint registration")
		}

		// Configuration API endpoints (protected) - using dedicated ConfigAPIHandler
		configAPIHandler := NewConfigAPIHandler()
		router.HandleFunc("/api/v1/config/privycs", 
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAuthentication(configAPIHandler.handleConfigPrivycs))))).Methods("GET", "OPTIONS")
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
		log.Println("Configuration API endpoints registered")
		
		// User Management API endpoints (admin only)
		userManagementAPI := NewUserManagementAPI(g)
		userManagementAPI.RegisterUserManagementEndpoints(router, authMiddleware)
		log.Println("User Management API endpoints registered")
		
		// Security Rotation API endpoints (protected)
		securityRotationAPI := NewSecurityRotationAPI(g.connectionPool.GetDB(), g, g.connectionPool, g.jwtManager, g.connectionPool.GetDB())
		securityRotationAPI.RegisterSecurityRotationRoutes(router)
		log.Println("Security rotation endpoints registered")

		// Peer activity API endpoints - disabled (agent doesn't provide individual peer data)
		// g.peerActivityHandler = NewPeerActivityHandler(g.dbManager.GetDB())
		// g.peerActivityHandler.RegisterRoutes(router)
		// log.Println("Peer activity endpoints registered")
	} else {
		log.Println("WARNING: Database is not available - SSL/Alert/Settings endpoints NOT registered")
	}

	// CORS is handled by nginx reverse proxy
	// No need for CORS middleware in the gateway
	handler := router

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
	if err := g.systemMetricsChecker.Start(); err != nil {
		log.Printf("Warning: Failed to start SystemMetricsChecker: %v", err)
	}

	// Start LatencyMonitor for network latency monitoring
	if err := g.latencyMonitor.Start(); err != nil {
		log.Printf("Warning: Failed to start LatencyMonitor: %v", err)
	}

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

	// Signal shutdown to auth maintenance scheduler
	close(g.shutdownCh)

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

// extractDatabaseConfigFromURL parses a PostgreSQL connection URL and returns DatabaseConfig
func extractDatabaseConfigFromURL(databaseURL string) (*DatabaseConfig, error) {
	if databaseURL == "" {
		return nil, fmt.Errorf("database URL is empty")
	}

	// Parse the URL (format: postgres://user:password@host:port/dbname?params)
	// Example: postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable
	
	// Remove postgres:// prefix
	if !strings.HasPrefix(databaseURL, "postgres://") {
		return nil, fmt.Errorf("invalid database URL format - must start with postgres://")
	}
	
	urlPart := strings.TrimPrefix(databaseURL, "postgres://")
	
	// Split into auth@host and params
	parts := strings.SplitN(urlPart, "?", 2)
	mainPart := parts[0]
	
	// Extract SSL mode from params
	sslMode := "disable" // default
	if len(parts) > 1 {
		params := parts[1]
		if strings.Contains(params, "sslmode=") {
			for _, param := range strings.Split(params, "&") {
				if strings.HasPrefix(param, "sslmode=") {
					sslMode = strings.TrimPrefix(param, "sslmode=")
					break
				}
			}
		}
	}
	
	// Split user:pass@host:port/dbname
	atParts := strings.SplitN(mainPart, "@", 2)
	if len(atParts) != 2 {
		return nil, fmt.Errorf("invalid database URL format - missing @ separator")
	}
	
	// Extract user:password
	auth := atParts[0]
	userPassParts := strings.SplitN(auth, ":", 2)
	if len(userPassParts) != 2 {
		return nil, fmt.Errorf("invalid database URL format - missing password")
	}
	username := userPassParts[0]
	password := userPassParts[1]
	
	// Extract host:port/dbname
	hostDbPart := atParts[1]
	slashParts := strings.SplitN(hostDbPart, "/", 2)
	if len(slashParts) != 2 {
		return nil, fmt.Errorf("invalid database URL format - missing database name")
	}
	
	hostPort := slashParts[0]
	dbName := slashParts[1]
	
	// Extract host and port
	host := "localhost"
	port := 5432
	
	if colonIdx := strings.LastIndex(hostPort, ":"); colonIdx != -1 {
		host = hostPort[:colonIdx]
		portStr := hostPort[colonIdx+1:]
		if p, err := strconv.Atoi(portStr); err == nil {
			port = p
		}
	} else {
		host = hostPort
	}
	
	// Create and return DatabaseConfig
	config := &DatabaseConfig{
		Host:            host,
		Port:            port,
		Name:            dbName,
		Username:        username,
		Password:        password,
		SSLMode:         sslMode,
		MaxConnections:  25,
		ConnectTimeout:  10 * time.Second,
		MaxIdleConns:    5,
		MaxOpenConns:    25,
		ConnMaxLifetime: time.Hour,
	}
	
	log.Printf("INFO: Extracted database config - Host: %s, Port: %d, User: %s, DB: %s, SSL: %s", 
		config.Host, config.Port, config.Username, config.Name, config.SSLMode)
	
	return config, nil
}
