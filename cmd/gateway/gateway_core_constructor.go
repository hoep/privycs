package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
)

// NewGateway creates a new gateway instance
func NewGateway(config *GatewayConfig) (*Gateway, error) {
	// Initialize connection pool manager first for centralized database access
	dbConfig, err := extractDatabaseConfigFromURL(config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract database config from URL: %w", err)
	}

	connectionPool, err := NewConnectionPoolManager(*dbConfig, "./config/privycs.json")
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

	// Initialize data plane access control repositories
	db := connectionPool.GetDB()
	networkAccessRepo := NewNetworkAccessRepository(db)
	userGroupsRepo := NewUserGroupsRepository(db)
	vpnPeersRepo := NewVPNPeersRepository(db)
	accessControlRepo := NewAccessControlRepository(db) // NEW: Unified access control matrix repository

	// Initialize firewall management components
	firewallGenerator := NewFirewallRuleGenerator(networkAccessRepo, userGroupsRepo, vpnPeersRepo, accessControlRepo)
	firewallCacheRepo := NewFirewallRulesCacheRepository(db)
	firewallService := NewFirewallService(db, firewallGenerator, firewallCacheRepo)

	gateway := &Gateway{
		agents:    make(map[string]*AgentConnection),
		dbManager: dbManager,
		config:    config,
		upgrader: websocket.Upgrader{
			CheckOrigin:     checkOrigin,
			ReadBufferSize:  16384, // 16KB for large VPN metrics
			WriteBufferSize: 16384, // 16KB for large VPN metrics
		},
		tlsConfig:              tlsConfig,
		browserClients:         make(map[*BrowserClient]bool),
		throughputHistory:      make(map[string]*ThroughputData),
		agentKeyManager:        agentKeyManager,
		peerConnectionStates:   make(map[string]bool), // Track peer connection states
		connectionPool:         connectionPool,
		jwtManager:             jwtManager,
		oauthService:           oauthService,
		emailService:           emailService,
		shutdownCh:             make(chan struct{}),
		pendingCommands:        make(map[string]chan *GatewayMessage),
		interfaceCommands:      make(map[string]*InterfaceCommandContext),
		pendingConfigUpdates:   make(map[string]*ConfigUpdateContext), // Two-Phase Commit tracking
		suricataSessionManager: NewSuricataSessionManager(),           // Suricata installation progress streaming
		networkAccessRepo:      networkAccessRepo,
		userGroupsRepo:         userGroupsRepo,
		vpnPeersRepo:           vpnPeersRepo,
		firewallService:        firewallService,
		firewallCacheRepo:      firewallCacheRepo,
		firewallGenerator:      firewallGenerator,
	}

	// Initialize system agent manager for local/hybrid deployment support
	gateway.systemAgentManager = NewSystemAgentManager(gateway)

	// Initialize Enterprise Command & Control tracker (Task 6.1)
	gateway.commandTracker = NewCommandTracker(db)
	log.Printf("[INFO] Command tracker initialized for Enterprise C&C")

	// Initialize Server Latency Repository (Task 5.1)
	gateway.latencyRepo = NewSiteGatewayLatencyRepository(func() *sql.DB { return db })
	log.Printf("[INFO] Server latency repository initialized for intelligent server selection")

	// Initialize frontend WebSocket connections map
	gateway.frontendConnections = make(map[*websocket.Conn]bool)

	// Initialize batchers for high-load scenarios
	// Peer Event Batcher: 50 events, 500ms flush
	gateway.peerEventBatcher = NewPeerEventBatcher(gateway, 50, 500*time.Millisecond)
	// Metrics Batcher: 100 batches (could be 100s of metrics), 1s flush
	gateway.metricsBatcher = NewMetricsBatcher(gateway, 100, 1*time.Second)

	// Initialize Round-Robin Rotation Worker for automatic exit rotation
	gateway.roundRobinWorker = NewRoundRobinRotationWorker(gateway)
	log.Printf("[INFO] Round-Robin rotation worker initialized")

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
