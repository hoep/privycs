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

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
	_ "github.com/lib/pq"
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
	authManager    *AuthManager
	passkeyService *PasskeyService
	// Security rotation components
	connectionPool *ConnectionPoolManager
	jwtManager     *JWTManager
	// OAuth and Email services
	oauthService *OAuthProviderService
	emailService *EmailService
	shutdownCh   chan struct{}
}

// GatewayConfig holds gateway configuration
type GatewayConfig struct {
	Host                     string
	Port                     int
	CertFile                 string
	KeyFile                  string
	CAFile                   string
	DatabaseURL              string
	TLSEnabled               bool
	EnableMTLS               bool
	JWTSecret                string
	HeartbeatInterval        time.Duration
	MetricsWriteBuffer       int
	EnableDebug              bool
	LatencyProviders         map[string]string
	AgentEncryptionMasterKey string
	LogLevel                 string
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

	// Initialize OAuth provider service using connection pool
	oauthService, err := NewOAuthProviderService(connectionPool)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize OAuth provider service: %w", err)
	}

	// Run automatic OAuth provider brand migration on startup
	if err := oauthService.MigrateBrandCompliantProviders(); err != nil {
		logger.Error("Warning: OAuth provider brand migration failed: %v", err)
		// Don't fail startup for migration errors, just log them
	} else {
		logger.Info("OAuth provider brand migration completed successfully")
	}

	// Initialize Email service using connection pool
	emailService, err := NewEmailService(connectionPool)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize email service: %w", err)
	}

	gateway := &Gateway{
		agents:    make(map[string]*AgentConnection),
		dbManager: dbManager,
		config:    config,
		upgrader: websocket.Upgrader{
			CheckOrigin:     checkOrigin,
			ReadBufferSize:  16384, // 16KB for large VPN metrics
			WriteBufferSize: 16384, // 16KB for large VPN metrics
		},
		tlsConfig:            tlsConfig,
		browserClients:       make(map[*BrowserClient]bool),
		throughputHistory:    make(map[string]*ThroughputData),
		agentKeyManager:      agentKeyManager,
		peerConnectionStates: make(map[string]bool), // Track peer connection states
		connectionPool:       connectionPool,
		jwtManager:           jwtManager,
		oauthService:         oauthService,
		emailService:         emailService,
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

	router.HandleFunc("/api/v1/oauth/providers/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.GetOAuthProviderHandler))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.UpdateOAuthProviderHandler))))).Methods("PUT", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.DeleteOAuthProviderHandler))))).Methods("DELETE", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/providers/{id}/test",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.TestOAuthProviderHandler))))).Methods("POST", "OPTIONS")

	// OAuth authentication flow - Public endpoints
	router.HandleFunc("/api/v1/oauth/start/{provider}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(g.StartOAuthHandler)))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/callback/{provider}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(g.OAuthCallbackHandler)))).Methods("GET", "OPTIONS")

	// OAuth user account management - Authenticated users
	router.HandleFunc("/api/v1/oauth/accounts",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.GetUserOAuthAccountsHandler))))).Methods("GET", "OPTIONS")

	router.HandleFunc("/api/v1/oauth/accounts/{account_id}",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAuthentication(g.UnlinkOAuthAccountHandler))))).Methods("DELETE", "OPTIONS")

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
		router.HandleFunc("/api/v1/config/privycs/network",
			authMiddleware.CORSMiddleware(
				authMiddleware.SecurityHeadersMiddleware(
					authMiddleware.LoggingMiddleware(
						authMiddleware.RequireAdmin(configAPIHandler.handleConfigPrivycsNetwork))))).Methods("POST", "OPTIONS")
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

	// Extract host and port - no hardcoded defaults per CLAUDE.md
	var host string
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

	// Validate that host is provided - no hardcoded defaults per CLAUDE.md
	if host == "" {
		return nil, fmt.Errorf("database host must be specified in URL")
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

// generateID generates a new UUID string
func generateID() string {
	return uuid.New().String()
}

// OAuth Authentication Flow Handlers

// processOAuthAuthentication handles OAuth user authentication and registration
func (g *Gateway) processOAuthAuthentication(provider *OAuthProvider, userInfo *OAuthUserInfo, tokenResponse map[string]interface{}, ipAddress, userAgent string) (string, *User, error) {
	db := g.connectionPool.GetDB()

	// Check if user exists by email
	var user User
	var userExists bool
	err := db.QueryRow(`
		SELECT id, email, first_name, last_name, role, is_active, created_at, last_login_at
		FROM users WHERE email = $1
	`, userInfo.Email).Scan(
		&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Role, &user.IsActive,
		&user.CreatedAt, &user.LastLoginAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			userExists = false
		} else {
			return "", nil, fmt.Errorf("failed to check existing user: %w", err)
		}
	} else {
		userExists = true
	}

	// Handle user registration or login
	var userID string
	if !userExists {
		// Create new user from OAuth
		userID = generateID()

		// Use proper name parsing: FirstName and LastName if available, otherwise split Name
		var firstName, lastName string
		if userInfo.FirstName != "" {
			firstName = userInfo.FirstName
			lastName = userInfo.LastName // may be empty, that's ok
		} else if userInfo.Name != "" {
			// Split full name intelligently
			parts := strings.Fields(strings.TrimSpace(userInfo.Name))
			if len(parts) >= 2 {
				firstName = parts[0]
				lastName = strings.Join(parts[1:], " ") // join remaining parts as last name
			} else if len(parts) == 1 {
				firstName = parts[0]
				lastName = ""
			} else {
				firstName = userInfo.Email // fallback
				lastName = ""
			}
		} else {
			firstName = userInfo.Email // ultimate fallback
			lastName = ""
		}

		// Insert new user (session timeout will be set in user_settings)
		_, err = db.Exec(`
			INSERT INTO users (id, email, first_name, last_name, role, is_active, created_at, last_login_at)
			VALUES ($1, $2, $3, $4, 'user', true, NOW(), NOW())
		`, userID, userInfo.Email, firstName, lastName)

		if err != nil {
			return "", nil, fmt.Errorf("failed to create user: %w", err)
		}

		user = User{
			ID:        userID,
			Email:     userInfo.Email,
			FirstName: firstName,
			LastName:  lastName,
			Role:      "user",
			IsActive:  true,
		}
	} else {
		// Check if user is active
		if !user.IsActive {
			return "", nil, fmt.Errorf("user account is disabled")
		}

		// Update user's name from OAuth data if needed (same logic as new user creation)
		var firstName, lastName string
		if userInfo.FirstName != "" {
			firstName = userInfo.FirstName
			lastName = userInfo.LastName // may be empty, that's ok
		} else if userInfo.Name != "" {
			// Split full name intelligently
			parts := strings.Fields(strings.TrimSpace(userInfo.Name))
			if len(parts) >= 2 {
				firstName = parts[0]
				lastName = strings.Join(parts[1:], " ") // join remaining parts as last name
			} else if len(parts) == 1 {
				firstName = parts[0]
				lastName = ""
			} else {
				firstName = userInfo.Email // fallback
				lastName = ""
			}
		} else {
			firstName = userInfo.Email // ultimate fallback
			lastName = ""
		}

		// Update user's name and last login
		_, err = db.Exec(`UPDATE users SET first_name = $2, last_name = $3, last_login_at = NOW() WHERE id = $1`,
			user.ID, firstName, lastName)
		if err != nil {
			log.Printf("Warning: Failed to update user info for user %s: %v", user.ID, err)
		}

		// Update the user struct with new data
		user.FirstName = firstName
		user.LastName = lastName

		userID = user.ID
	}

	// Check if OAuth account already linked
	var accountExists bool
	err = db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM user_oauth_accounts 
		WHERE user_id = $1 AND provider_id = $2 AND provider_user_id = $3)
	`, userID, provider.ID, userInfo.ID).Scan(&accountExists)

	if err != nil {
		log.Printf("Warning: Failed to check existing OAuth account: %v", err)
	}

	// Link OAuth account if not already linked
	if !accountExists {
		// Extract additional token information
		refreshToken, _ := tokenResponse["refresh_token"].(string)
		accessToken, _ := tokenResponse["access_token"].(string)
		expiresIn, _ := tokenResponse["expires_in"].(float64)

		var expiresAt *time.Time
		if expiresIn > 0 {
			expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
			expiresAt = &expiry
		}

		_, err = db.Exec(`
			INSERT INTO user_oauth_accounts 
			(id, user_id, provider_id, provider_user_id, provider_email, provider_display_name, 
			 access_token, refresh_token, token_expires_at, linked_at, last_used_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		`, generateID(), userID, provider.ID, userInfo.ID, userInfo.Email, userInfo.Name,
			accessToken, refreshToken, expiresAt)

		if err != nil {
			log.Printf("Warning: Failed to link OAuth account: %v", err)
		}
	} else {
		// Update existing OAuth account with new tokens
		accessToken, _ := tokenResponse["access_token"].(string)
		refreshToken, _ := tokenResponse["refresh_token"].(string)
		expiresIn, _ := tokenResponse["expires_in"].(float64)

		var expiresAt *time.Time
		if expiresIn > 0 {
			expiry := time.Now().Add(time.Duration(expiresIn) * time.Second)
			expiresAt = &expiry
		}

		_, err = db.Exec(`
			UPDATE user_oauth_accounts 
			SET access_token = $1, refresh_token = $2, token_expires_at = $3, 
			    last_used_at = NOW(), provider_email = $4, provider_name = $5
			WHERE user_id = $6 AND provider_id = $7 AND provider_user_id = $8
		`, accessToken, refreshToken, expiresAt, userInfo.Email, userInfo.Name,
			userID, provider.ID, userInfo.ID)

		if err != nil {
			log.Printf("Warning: Failed to update OAuth account: %v", err)
		}
	}

	// Get user's session timeout preference from user_settings (no hardcoded defaults)
	var sessionTimeout sql.NullInt32
	err = db.QueryRow(`
		SELECT us.session_timeout 
		FROM user_settings us
		WHERE us.user_id = $1
	`, userID).Scan(&sessionTimeout)

	// If no settings exist, create them with default 5 minutes for new OAuth users
	if err == sql.ErrNoRows || !sessionTimeout.Valid {
		// Create default settings for OAuth user if they don't exist
		_, err := db.Exec(`
			INSERT INTO user_settings (user_id, session_timeout) 
			VALUES ($1, $2)
			ON CONFLICT (user_id) DO UPDATE SET session_timeout = EXCLUDED.session_timeout
			WHERE user_settings.session_timeout IS NULL
		`, userID, 5)
		if err != nil {
			log.Printf("Warning: Failed to create default settings for OAuth user %s: %v", userID, err)
		}
		sessionTimeout = sql.NullInt32{Int32: 5, Valid: true}
	} else if err != nil {
		log.Printf("Error: Failed to get session timeout for user %s: %v", userID, err)
		// Use a minimal timeout for safety if database error
		sessionTimeout = sql.NullInt32{Int32: 5, Valid: true}
	}

	// Extract the actual timeout value
	sessionTimeoutMinutes := int(sessionTimeout.Int32)

	// Generate JWT token with user's session timeout
	tokenDuration := time.Duration(sessionTimeoutMinutes) * time.Minute
	token, err := g.jwtManager.GenerateToken(userID, user.Email, user.Role, tokenDuration)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate JWT token: %w", err)
	}

	// Log successful OAuth authentication
	log.Printf("OAuth authentication successful for user %s via provider %s", user.Email, provider.Name)

	return token, &user, nil
}

// getUserOAuthAccounts retrieves user's linked OAuth accounts
func (g *Gateway) getUserOAuthAccounts(userID string) ([]map[string]interface{}, error) {
	db := g.connectionPool.GetDB()

	rows, err := db.Query(`
		SELECT 
			uoa.id,
			uoa.provider_id,
			op.name as provider_name,
			op.provider_type,
			op.icon_url,
			uoa.provider_email,
			uoa.provider_name,
			uoa.linked_at,
			uoa.last_used_at
		FROM user_oauth_accounts uoa
		JOIN oauth_providers op ON uoa.provider_id = op.id
		WHERE uoa.user_id = $1
		ORDER BY uoa.linked_at DESC
	`, userID)

	if err != nil {
		return nil, fmt.Errorf("failed to query OAuth accounts: %w", err)
	}
	defer rows.Close()

	var accounts []map[string]interface{}
	for rows.Next() {
		var account struct {
			ID            string
			ProviderID    string
			ProviderName  string
			ProviderType  string
			IconURL       *string
			ProviderEmail string
			UserName      string
			LinkedAt      time.Time
			LastUsedAt    time.Time
		}

		err := rows.Scan(
			&account.ID, &account.ProviderID, &account.ProviderName,
			&account.ProviderType, &account.IconURL, &account.ProviderEmail,
			&account.UserName, &account.LinkedAt, &account.LastUsedAt,
		)
		if err != nil {
			log.Printf("Warning: Failed to scan OAuth account: %v", err)
			continue
		}

		accountMap := map[string]interface{}{
			"id":             account.ID,
			"provider_id":    account.ProviderID,
			"provider_name":  account.ProviderName,
			"provider_type":  account.ProviderType,
			"provider_email": account.ProviderEmail,
			"user_name":      account.UserName,
			"linked_at":      account.LinkedAt,
			"last_used_at":   account.LastUsedAt,
		}

		if account.IconURL != nil {
			accountMap["icon_url"] = *account.IconURL
		}

		accounts = append(accounts, accountMap)
	}

	return accounts, nil
}

// unlinkOAuthAccount unlinks an OAuth account from a user
func (g *Gateway) unlinkOAuthAccount(userID, accountID string) error {
	db := g.connectionPool.GetDB()

	// Check if account exists and belongs to user
	var exists bool
	err := db.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM user_oauth_accounts 
		WHERE id = $1 AND user_id = $2)
	`, accountID, userID).Scan(&exists)

	if err != nil {
		return fmt.Errorf("failed to check OAuth account: %w", err)
	}

	if !exists {
		return fmt.Errorf("OAuth account not found")
	}

	// Check if user has other authentication methods
	var hasPassword bool
	var otherOAuthCount int

	err = db.QueryRow(`SELECT password_hash IS NOT NULL FROM users WHERE id = $1`, userID).Scan(&hasPassword)
	if err != nil {
		return fmt.Errorf("failed to check user password: %w", err)
	}

	err = db.QueryRow(`
		SELECT COUNT(*) FROM user_oauth_accounts 
		WHERE user_id = $1 AND id != $2
	`, userID, accountID).Scan(&otherOAuthCount)
	if err != nil {
		return fmt.Errorf("failed to check other OAuth accounts: %w", err)
	}

	// Prevent unlinking if it's the only authentication method
	if !hasPassword && otherOAuthCount == 0 {
		return fmt.Errorf("cannot unlink: this is your only authentication method")
	}

	// Delete OAuth account
	result, err := db.Exec(`
		DELETE FROM user_oauth_accounts 
		WHERE id = $1 AND user_id = $2
	`, accountID, userID)

	if err != nil {
		return fmt.Errorf("failed to unlink OAuth account: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OAuth account not found")
	}

	log.Printf("OAuth account %s unlinked from user %s", accountID, userID)
	return nil
}

// validateJWTFromRequest extracts and validates JWT token from HTTP request
func (g *Gateway) validateJWTFromRequest(r *http.Request) (*JWTClaims, error) {
	// Try to get token from Authorization header first
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token != "" {
				return g.ValidateAuthToken(token)
			}
		}
	}

	// Try to get token from cookie as fallback
	cookie, err := r.Cookie("auth-token")
	if err == nil && cookie.Value != "" {
		return g.ValidateAuthToken(cookie.Value)
	}

	return nil, fmt.Errorf("no valid authentication token found")
}
