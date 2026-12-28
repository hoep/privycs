package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/cmd/gateway/workers"
	"github.com/hoep/privycs/pkg/logger"
)

// deriveMasterKeyFromMachineID creates a deterministic master key from /etc/machine-id.
// This key is stable across reboots (same machine = same key) and requires no config file.
// Falls back to hostname + random seed if machine-id is not available.
func deriveMasterKeyFromMachineID() string {
	key, fromMachineID := derivedMasterKey()
	if fromMachineID {
		logger.Info("INFO: Master encryption key derived from machine-id (stable across reboots)")
	} else {
		logger.Info("WARNING: /etc/machine-id not found. Using hostname for master key derivation. Agent keys will not survive hostname changes.")
	}
	return key
}

func derivedMasterKey() (key string, fromMachineID bool) {
	const salt = "privycs-agent-encryption-master-v1"

	machineID := ""
	// Try /etc/machine-id (systemd, most Linux distros)
	if data, err := os.ReadFile("/etc/machine-id"); err == nil {
		machineID = strings.TrimSpace(string(data))
	}
	// Fallback: /var/lib/dbus/machine-id
	if machineID == "" {
		if data, err := os.ReadFile("/var/lib/dbus/machine-id"); err == nil {
			machineID = strings.TrimSpace(string(data))
		}
	}

	fromMachineID = machineID != ""
	if !fromMachineID {
		// Last resort: use hostname (less stable but better than random)
		hostname, _ := os.Hostname()
		if hostname == "" {
			hostname = "privycs-unknown"
		}
		machineID = hostname
	}

	hash := sha256.Sum256([]byte(machineID + salt))
	return hex.EncodeToString(hash[:]), fromMachineID
}

// wsBufferPool is a shared buffer pool for WebSocket connections
// This reduces memory allocations and GC pressure when handling multiple agents
var wsBufferPool = &sync.Pool{
	New: func() interface{} {
		buf := make([]byte, 65536) // 64KB buffers
		return &buf
	},
}

// NewGateway creates a new gateway instance
func NewGateway(config *GatewayConfig) (*Gateway, error) {
	// Set WebSocket allowed origins from config CORS origins
	if data, err := os.ReadFile(privycsConfigPath()); err == nil {
		var raw map[string]interface{}
		if json.Unmarshal(data, &raw) == nil {
			if gw, ok := raw["gateway"].(map[string]interface{}); ok {
				if origins, ok := gw["cors_origins"].([]interface{}); ok {
					for _, o := range origins {
						if s, ok := o.(string); ok {
							allowedWSOrigins = append(allowedWSOrigins, s)
						}
					}
				}
			}
		}
	}
	if len(allowedWSOrigins) == 0 {
		// Fallback: derive the allowed origin from the host, not a brand domain.
		allowedWSOrigins = []string{"https://" + getHostname()}
		logger.Info("WARNING: No CORS origins configured, using defaults for WebSocket origin check")
	}
	logger.Info("WebSocket allowed origins: %v", allowedWSOrigins)

	// Initialize connection pool manager first for centralized database access
	dbConfig, err := extractDatabaseConfigFromURL(config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract database config from URL: %w", err)
	}

	connectionPool, err := NewConnectionPoolManager(*dbConfig, privycsConfigPath())
	if err != nil {
		return nil, fmt.Errorf("failed to initialize connection pool manager: %w", err)
	}
	logger.Info("Connection pool manager initialized with user: %s", dbConfig.Username)

	// Initialize database manager using connection pool
	dbManager, err := NewDatabaseManager(connectionPool)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database manager: %w", err)
	}

	// NOTE: Exit health change callback is set later after gateway is fully constructed
	// See: gateway.registerExitHealthChangeCallback() called at the end of NewGateway

	// Configure TLS
	tlsConfig := configureTLS(config)

	// Initialize agent key manager with master encryption key using connection pool
	masterKey := config.AgentEncryptionMasterKey
	if masterKey == "" {
		// Derive master key from machine-id (stable across reboots, no config file needed)
		masterKey = deriveMasterKeyFromMachineID()
		// The backup of the gateway holds secrets.env, not the machine ID: without
		// the key in it, nothing encrypted can be read on a new server.
		if !testing.Testing() {
			if err := storeDerivedMasterKey(masterKey); err != nil {
				logger.Warning("The master key is missing in %s and thus in every backup: %v", agentSecretsFile, err)
			}
		}
	}
	agentKeyManager := NewAgentKeyManager(func() *sql.DB { return connectionPool.GetDB() }, masterKey)

	// Wire the master-key crypto into the transparent EncryptedString type
	// used for field encryption at rest (Production-Readiness Plan §0.1).
	InitFieldEncryption(agentKeyManager)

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
	vpnPeersRepo := repository.NewVPNPeersRepository(db)
	accessControlRepo := NewAccessControlRepository(db) // NEW: Unified access control matrix repository

	// Initialize firewall management components
	firewallGenerator := NewFirewallRuleGenerator(networkAccessRepo, userGroupsRepo, vpnPeersRepo, accessControlRepo)
	firewallCacheRepo := NewFirewallRulesCacheRepository(db)
	firewallService := NewFirewallService(db, firewallGenerator, firewallCacheRepo)

	// Initialize overlay subnet allocator for collision-free veth subnet allocation
	subnetAllocator := NewOverlaySubnetAllocator(func() *sql.DB { return connectionPool.GetDB() })

	// Initialize Unified VPN repository for protocol-agnostic queries
	unifiedVPNRepo := NewUnifiedVPNRepository(db)

	// Initialize PeerStatusManager for bulletproof health check system
	// This centralizes all peer status updates and eliminates flapping
	peerStatusManager := NewPeerStatusManager(db)
	logger.Info("PeerStatusManager initialized - centralized status handling enabled")

	// Initialize DirectHealthChecker - REAL namespace ping tests (replaces broken scoring)
	directHealthChecker := NewDirectHealthChecker(db, 30*time.Second)
	logger.Info("DirectHealthChecker initialized - REAL namespace ping tests every 30s")

	gateway := &Gateway{
		agents:         make(map[string]*AgentConnection),
		missingExits:   make(chan struct{}, 1),
		addressCountry: make(map[string]string),
		accessSweep:    make(chan struct{}, 1),
		dbManager:      dbManager,
		config:         config,
		upgrader: websocket.Upgrader{
			CheckOrigin:     checkOrigin,
			ReadBufferSize:  65536,        // 64KB for large VPN metrics (169+ interfaces)
			WriteBufferSize: 65536,        // 64KB for large VPN metrics (169+ interfaces)
			WriteBufferPool: wsBufferPool, // Reuse buffers across connections to reduce GC
		},
		tlsConfig:               tlsConfig,
		browserClients:          make(map[*BrowserClient]bool),
		throughputHistory:       make(map[string]*ThroughputData),
		agentKeyManager:         agentKeyManager,
		peerConnectionStates:    make(map[string]bool), // Track peer connection states
		connectionPool:          connectionPool,
		jwtManager:              jwtManager,
		oauthService:            oauthService,
		emailService:            emailService,
		shutdownCh:              make(chan struct{}),
		pendingCommands:         make(map[string]chan *GatewayMessage),
		interfaceCommands:       make(map[string]*InterfaceCommandContext),
		pendingConfigUpdates:    make(map[string]*ConfigUpdateContext), // Two-Phase Commit tracking
		suricataSessionManager:  NewSuricataSessionManager(),           // Suricata installation progress streaming
		networkAccessRepo:       networkAccessRepo,
		userGroupsRepo:          userGroupsRepo,
		vpnPeersRepo:            vpnPeersRepo,
		firewallService:         firewallService,
		firewallCacheRepo:       firewallCacheRepo,
		firewallGenerator:       firewallGenerator,
		startupTime:             time.Now(),
		startupGracePeriod:      StartupGracePeriodDuration,
		pendingPeerStateChanges: make(map[string]*PendingPeerStateChange),
		subnetAllocator:         subnetAllocator,
		openvpnMissedSyncs:      make(map[string]int),                  // OpenVPN client flapping prevention
		ipsecDisconnectTimers:   make(map[int]*ipsecPendingDisconnect), // IPSec disconnect debouncing
		ipChangeRerouter:        NewClientIPChangeRerouter(),           // Border-crossing reroute debouncing
		unifiedVPNRepo:          unifiedVPNRepo,                        // Protocol-agnostic VPN queries
		peerStatusManager:       peerStatusManager,                     // Bulletproof health check system
		directHealthChecker:     directHealthChecker,                   // REAL namespace ping tests
	}

	// Initialize ExitRecoveryWorker - auto-recovery for failed exits, done by the
	// agent of the site the exit runs on
	gateway.exitRecoveryWorker = NewExitRecoveryWorker(db, func(agentID, exitType, exitName string) error {
		_, err := gateway.SendCommandAndWait(agentID, "recover_overlay_exit",
			map[string]interface{}{"exit_type": exitType, "exit_name": exitName}, exitRecoveryTimeout)
		return err
	})
	directHealthChecker.SetRecoveryCallback(func(_, _, _ string) { gateway.exitRecoveryWorker.checkAndRecoverExits() })
	logger.Info("ExitRecoveryWorker initialized - auto-recovery for failed WG/OVPN exits")

	// Initialize system agent manager for local/hybrid deployment support
	gateway.systemAgentManager = NewSystemAgentManager(gateway)

	// Initialize service discovery health check scheduler (30s interval)
	gateway.serviceHealthScheduler = NewServiceHealthScheduler(gateway, 5*time.Second)

	// Initialize Enterprise Command & Control tracker (Task 6.1)
	gateway.commandTracker = NewCommandTracker(db)
	// Re-home every tracked command's finalizer onto the command-completion path.
	// Tracked commands complete keyed by command_id, so the legacy requestID-keyed
	// responders (handlePeerCommandResponse, handleInterfaceCommandResponse) never
	// fire for them; without these hooks a successfully-removed tracked peer would
	// sit pending_deletion forever and a started interface would never leave
	// 'inactive'.
	gateway.commandTracker.SetCompletionHook(gateway.finalizeTrackedCommand)
	gateway.commandTracker.SetTimeoutHook(gateway.handleTrackedCommandTimeout)
	logger.Info("Command tracker initialized for Enterprise C&C")

	// Initialize Server Latency Repository (Task 5.1)
	gateway.latencyRepo = repository.NewSiteGatewayLatencyRepository(func() *sql.DB { return db })
	logger.Info("Server latency repository initialized for intelligent server selection")

	// Initialize frontend WebSocket connections map
	gateway.frontendConnections = make(map[*websocket.Conn]bool)

	// Initialize batchers for high-load scenarios
	// Peer Event Batcher: 50 events, 500ms flush
	gateway.peerEventBatcher = NewPeerEventBatcher(gateway, 50, 500*time.Millisecond)
	// Metrics Batcher: 100 batches (could be 100s of metrics), 1s flush
	gateway.metricsBatcher = NewMetricsBatcher(gateway, 100, 1*time.Second)

	// Initialize Round-Robin Rotation Worker for automatic exit rotation
	gateway.roundRobinWorker = NewRoundRobinRotationWorker(gateway)
	logger.Info("Round-Robin rotation worker initialized")

	gateway.apiHandlers = NewAPIHandlers(gateway)

	// Initialize SystemMetricsChecker for local Privycs server metrics
	gateway.systemMetricsChecker = NewSystemMetricsChecker(gateway)

	// Initialize LatencyMonitor for network latency monitoring
	gateway.latencyMonitor = NewLatencyMonitor(config)

	// Initialize AlertsGenerator for system alerts
	gateway.alertsGenerator = NewSystemAlertsGenerator(gateway)

	// Initialize Threat Intelligence Service for external IP reputation lookups
	gateway.threatIntelService = NewThreatIntelService(func() *sql.DB { return connectionPool.GetDB() })
	// Pre-load cached threat intel data from database for instant lookups
	cachedCount := gateway.threatIntelService.LoadCacheFromDatabase()
	logger.Info("Threat Intelligence service initialized (AbuseIPDB, GreyNoise, OTX) - %d cached entries loaded", cachedCount)

	// Initialize Notification Dispatcher for unified alert notifications
	pushoverService := NewPushoverService(func() *sql.DB { return connectionPool.GetDB() }, agentKeyManager)
	telegramService := NewTelegramService(func() *sql.DB { return connectionPool.GetDB() }, agentKeyManager)
	webhookService := NewWebhookService(func() *sql.DB { return connectionPool.GetDB() })
	gateway.notificationDispatcher = NewNotificationDispatcher(
		func() *sql.DB { return connectionPool.GetDB() },
		pushoverService,
		emailService,
		telegramService,
		webhookService,
		agentKeyManager,
	)
	gateway.notificationDispatcher.Start()
	logger.Info("Notification dispatcher initialized (Pushover, Email, Telegram, Webhook)")

	// Initialize Backup Scheduler for automatic backups
	gateway.backupScheduler = NewBackupScheduler(gateway)
	gateway.backupScheduler.Start()
	logger.Info("Backup scheduler initialized")

	// Run backup mount schema migration and restore mount on boot
	ensureBackupMountSchema(connectionPool.GetDB())
	go gateway.ensureMountOnBoot()

	// Run API keys schema migration
	ensureAPIKeysSchema(connectionPool.GetDB())

	// Run disk cleanup schema migration
	ensureDiskCleanupSchema(connectionPool.GetDB())

	// Run LDAP sync schema migration
	ensureLDAPSyncSchema(connectionPool.GetDB())

	// Service templates for domain routing on a new installation
	ensureBuiltinDomainTemplates(connectionPool.GetDB())

	// Run DNS-only exit schema migration
	ensureDNSOnlyExitSchema(connectionPool.GetDB())

	// Run IPSec post-quantum safe schema migration (RFC 8784 PPK opt-in)
	ensureIPSecPQSafeSchema(connectionPool.GetDB())

	// Ensure the timestamp index for the unified security-events endpoint
	// (CONCURRENTLY; goroutine so a first build on a large suricata_alerts
	// table never blocks startup).
	go ensureSecurityEventsIndexes(connectionPool.GetDB())

	// Run OpenVPN extended schema migration (tun_mtu, description)
	ensureOpenVPNExtendedSchema(connectionPool.GetDB())

	// Add the configurable site-to-site tunnel-network pool column so the subnet
	// wizard reads an operator-settable /16 instead of a hardcoded 10.100.0.0/16.
	ensureS2STunnelPoolSchema(connectionPool.GetDB())

	// Backfill per-client IPv6 addresses for OpenVPN clients on IPv6-enabled
	// interfaces. The agent-side CCD push has been deriving IPv6 from the IPv4
	// last octet for some time; this writes the same value into
	// openvpn_clients.assigned_ip_ipv6 so the gateway DB matches the wire.
	ensureOpenVPNClientIPv6Backfill(connectionPool.GetDB())

	// Repair OpenVPN client rows cloned before 2026-07-14, when the twin's
	// INSERT ... SELECT did not yet copy certificate_fingerprint / _issued_at /
	// _expires_at. The values are derived from the certificate already stored in the
	// same row, so this needs no external data and is exact.
	ensureOpenVPNClientCertMetadataBackfill(connectionPool.GetDB())

	// Ensure unified VPN connections view is up-to-date
	ensureUnifiedVPNConnectionsView(connectionPool.GetDB())

	// Initialize Health Monitor for agent/VPN/certificate monitoring
	gateway.healthMonitor = NewHealthMonitor(
		func() *sql.DB { return connectionPool.GetDB() },
		gateway.notificationDispatcher,
		DefaultHealthMonitorConfig(),
	)
	gateway.healthMonitor.Start()
	logger.Info("Health monitor initialized (Agent connectivity, VPN metrics, Certificates)")

	// Initialize Notification Threshold Service for configurable alert thresholds
	gateway.thresholdService = NewNotificationThresholdService(func() *sql.DB { return connectionPool.GetDB() })
	gateway.flappingDetector = NewFlappingDetector(func() *sql.DB { return connectionPool.GetDB() }, gateway.thresholdService)
	logger.Info("Notification threshold service initialized (Presets, Flap Detection)")

	// Wire up threshold service to health monitor for user-configurable thresholds
	if gateway.healthMonitor != nil {
		gateway.healthMonitor.SetThresholdService(gateway.thresholdService, gateway.flappingDetector)
		gateway.healthMonitor.SetSiteHealthSource(gateway.siteHealthSamples)
	}
	// The dispatch follows the same system-wide thresholds (cooldowns,
	// minimum severity, escalation).
	if gateway.notificationDispatcher != nil {
		gateway.notificationDispatcher.SetThresholdSource(gateway.thresholdService.SystemThresholds)
	}

	// Initialize authentication system
	if err := gateway.InitializeGatewayAuth(); err != nil {
		logger.Warning("Failed to initialize authentication system: %v", err)
		// Don't fail gateway startup if auth initialization fails
	}

	// Start authentication maintenance scheduler
	gateway.StartAuthMaintenanceScheduler()

	// IPsec rows said autostart off although their sites started them at boot.
	if gateway.dbManager != nil {
		if err := applyIPSecAutostartTruthOnce(context.Background(), gateway.dbManager.GetDB()); err != nil {
			logger.Warning("IPsec autostart correction not applied: %v", err)
		}
	}

	// Register exit health change callback for live activity broadcasts
	gateway.registerExitHealthChangeCallback()

	// Connect PeerStatusManager to DatabaseManager for centralized status handling
	if gateway.peerStatusManager != nil && gateway.dbManager != nil {
		gateway.dbManager.SetPeerStatusManager(gateway.peerStatusManager)
		logger.Info("PeerStatusManager connected to DatabaseManager - bulletproof health check active")
	}

	return gateway, nil
}

// registerExitHealthChangeCallback sets up the callback for VPN exit health status changes
// This enables real-time broadcasting of health changes to frontend clients
// and CRITICAL: immediate client rerouting when an exit becomes unhealthy
func (g *Gateway) registerExitHealthChangeCallback() {
	// Define the unified health change handler
	healthChangeHandler := func(event ExitHealthChangeEvent) {
		// Broadcast health change event to all frontend clients
		g.broadcastExitHealthChange(event)

		// CRITICAL: Trigger immediate client rerouting when exit becomes unhealthy
		// This ensures clients are rerouted IMMEDIATELY, not waiting for the next check cycle
		if event.NewStatus == "unhealthy" || event.NewStatus == "offline" {
			if g.exitHealthRerouter != nil {
				logger.Info("[EXIT-HEALTH] CRITICAL: Exit %s became %s - triggering IMMEDIATE reroute!",
					event.PeerName, event.NewStatus)
				g.exitHealthRerouter.TriggerImmediateReroute(event.PeerName)
			} else {
				logger.Info("[EXIT-HEALTH] WARNING: Exit %s became %s but rerouter not yet initialized",
					event.PeerName, event.NewStatus)
			}
		}
	}

	// Initialize MTU fragmentation handler (used by metrics writer callback + API routes)
	g.mtuFragHandler = NewMTUFragmentationHandler(g)

	// Register on DatabaseManager (legacy path - for backward compatibility)
	if g.dbManager != nil {
		g.dbManager.SetExitHealthChangeCallback(healthChangeHandler)
		logger.Info("Exit health callback registered on DatabaseManager")

		// Register fragmentation stats callback (feeds MTU warning system + timeseries DB)
		g.dbManager.SetFragStatsCallback(func(agentID string, stats *AgentFragStats) {
			g.mtuFragHandler.UpdateFragStats(agentID, stats)
			// Write to timeseries for historical tracking
			go g.writeFragmentationTimeseries(agentID, stats)
		})
		logger.Info("Fragmentation stats callback registered on DatabaseManager")
	}

	// NOTE: PeerStatusManager HEALTH callback stays unregistered - it handles regular
	// peers, NOT VPN exits, so its health changes must not be broadcast as exit
	// health. Only its confirmed CONNECTION LOSS is used, and only after
	// handleExitConnectionLost has verified the interface is an overlay provider
	// exit: that marks the exit offline and reroutes minutes before the next
	// agent health report would (see exit_fast_failover.go).
	if g.peerStatusManager != nil {
		g.peerStatusManager.SetConnectionLostCallback(g.handleExitConnectionLost)
		logger.Info("Exit fast failover registered on PeerStatusManager (connection loss -> offline + reroute)")
	}

	// DirectHealthChecker callback DISABLED - agents now report health via peer_health_report
	// Health change broadcasting is handled by handlePeerHealthReport -> checkAndBroadcastHealthChange
	logger.Info("Exit health managed by agent-side PeerHealthReporter (replaces DirectHealthChecker)")

	logger.Info("Exit health change callbacks registered for live activity broadcasts and immediate rerouting")
}

// SetExitHealthRerouter sets the exit health rerouter reference for immediate client rerouting
// This is called from main.go after the rerouter is created
func (g *Gateway) SetExitHealthRerouter(rerouter interface{}) {
	if r, ok := rerouter.(*workers.OverlayExitHealthRerouter); ok {
		g.exitHealthRerouter = r
		logger.Info("Exit health rerouter connected - immediate client rerouting enabled")
	}
}

// broadcastExitHealthChange broadcasts a VPN exit health status change to frontend clients
// and logs the event to overlay_endpoint_history for audit trail
func (g *Gateway) broadcastExitHealthChange(event ExitHealthChangeEvent) {
	// Build activity message similar to peer_activity_update
	updateMessage := map[string]interface{}{
		"type": "peer_activity_update",
		"data": map[string]interface{}{
			"event_type":     "exit_health_change",
			"peer_name":      event.PeerName,
			"peer_type":      "vpn_provider", // VPN exit points are provider peers
			"old_status":     event.OldStatus,
			"new_status":     event.NewStatus,
			"latency_ms":     event.LatencyMs,
			"interface_role": "vpn_providers",
			"timestamp":      event.Timestamp.Unix(),
		},
	}

	// Use existing broadcast mechanism
	g.BroadcastToFrontendClients(updateMessage)

	logger.Info("[BROADCAST] Exit health change: %s %s -> %s (latency: %.1fms)",
		event.PeerName, event.OldStatus, event.NewStatus, event.LatencyMs)

	// Log health change event to database for audit trail
	g.logExitHealthChangeEvent(event)
}

// logExitHealthChangeEvent logs a health change event to overlay_endpoint_history
func (g *Gateway) logExitHealthChangeEvent(event ExitHealthChangeEvent) {
	if g.dbManager == nil {
		return
	}

	db := g.dbManager.GetDB()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exitPeerID sql.NullInt64
	var exitEndpoint sql.NullString
	var exitCountry sql.NullString
	var agentID sql.NullString

	// First try WireGuard peers
	err := repository.NewOverlayEndpointHistorySQL(db).GetWireGuardExitDetailsRow(ctx, event.PeerName).Scan(&exitPeerID, &exitEndpoint, &exitCountry, &agentID)

	if err == sql.ErrNoRows {
		// Not found in WireGuard - try OpenVPN exits
		err = repository.NewOverlayEndpointHistorySQL(db).GetOpenVPNExitDetailsRow(ctx, event.PeerName).Scan(&exitPeerID, &exitEndpoint, &exitCountry, &agentID)
		// exit_peer_id references wireguard_peers; an OpenVPN exit id is not
		// a WireGuard peer id. Storing it failed the insert (FK violation) or,
		// when the number happened to exist, linked the event to an unrelated
		// WireGuard peer. The exit stays identified by exit_peer_name.
		exitPeerID.Valid = false
	}

	if err != nil && err != sql.ErrNoRows {
		logger.Warning("Failed to look up exit peer details for %s: %v", event.PeerName, err)
	}

	// If still no country, try to extract from peer name (e.g., "NL-PR-OVN-472" -> "NL")
	if !exitCountry.Valid || exitCountry.String == "" {
		if len(event.PeerName) >= 2 {
			// Extract first 2 characters as country code
			countryCode := event.PeerName[:2]
			// Validate it looks like a country code (uppercase letters)
			if countryCode[0] >= 'A' && countryCode[0] <= 'Z' && countryCode[1] >= 'A' && countryCode[1] <= 'Z' {
				exitCountry = sql.NullString{String: countryCode, Valid: true}
			}
		}
	}

	// Insert health change event
	err = repository.NewOverlayEndpointHistorySQL(db).InsertHealthChangeEvent(ctx,
		"health_change",
		exitPeerID,
		event.PeerName,
		exitEndpoint,
		exitCountry,
		event.OldStatus,
		event.NewStatus,
		event.LatencyMs,
		"direct_health_checker",
		agentID,
	)

	if err != nil {
		logger.Warning("Failed to log exit health change event: %v", err)
	} else {
		logger.Info("[DB] Logged health_change event: %s %s -> %s", event.PeerName, event.OldStatus, event.NewStatus)
	}
}
