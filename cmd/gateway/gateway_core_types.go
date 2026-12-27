package main

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/cmd/gateway/workers"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// Error variables for gateway operations
var (
	ErrAgentNotFound    = errors.New("agent not found")
	ErrCommandTimeout   = errors.New("command timeout")
	ErrNotAuthenticated = errors.New("not authenticated")
	// ErrConnectionClosed is returned by SendMessage when the agent
	// connection is being torn down (reconnect/shutdown). It is a benign
	// race outcome -- the agent reconnects -- so callers log it at Debug.
	ErrConnectionClosed = errors.New("connection closed")
	ErrCommandQueueFull = errors.New("command queue full")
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
	ipRulesSync          ipRulesSyncStates
	missingExits         chan struct{}     // asks MissingExitWorker for a pass now
	tunnelMoves          sync.Mutex        // one pass over the OpenVPN and IPSec devices at a time
	addressCountry       map[string]string // country by address, guarded by tunnelMoves
	accessSweep          chan struct{}     // asks PeerExpiryWorker for a sweep now
	assignedRoutes       assignedRouteStates
	domainRouting        siteStates[domainRoutingState]
	portForwards         siteStates[portForwardState]
	agentConns           agentConnTracker // running agent connection handlers, see Stop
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
	peerConnectionStates map[string]bool      // peerKey -> last known connected state
	lastBroadcastTimes   map[string]time.Time // eventKey -> last broadcast time (for deduplication)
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
	// Auto-update worker -- pushes new agent binary to connected agents
	// when AutoUpdateConfig.Enabled is true. See auto_update_worker.go.
	autoUpdateWorker *AutoUpdateWorker
	// Suricata installation progress streaming
	suricataSessionManager *SuricataSessionManager
	// Command response tracking for agent commands
	pendingCommands      map[string]chan *GatewayMessage
	pendingCommandsMutex sync.RWMutex
	// Interface control command tracking
	interfaceCommands      map[string]*InterfaceCommandContext
	interfaceCommandsMutex sync.RWMutex
	// Peer control command tracking
	peerCommands      map[string]*PeerCommandContext
	peerCommandsMutex sync.RWMutex
	// Config update tracking (Two-Phase Commit)
	pendingConfigUpdates      map[string]*ConfigUpdateContext
	pendingConfigUpdatesMutex sync.RWMutex
	// Data plane access control repositories
	networkAccessRepo *NetworkAccessRepository
	userGroupsRepo    *UserGroupsRepository
	vpnPeersRepo      *repository.VPNPeersRepository
	// Firewall management
	firewallService   *FirewallService
	firewallCacheRepo *FirewallRulesCacheRepository
	firewallGenerator *FirewallRuleGenerator
	// System agent management (local/hybrid deployment support)
	systemAgentManager *SystemAgentManager
	// Enterprise Command & Control (Task 6.1)
	commandTracker *CommandTracker
	// Server latency tracking and ranking
	latencyRepo *repository.SiteGatewayLatencyRepository
	// Frontend WebSocket connections for real-time updates
	frontendConnections map[*websocket.Conn]bool
	frontendConnMutex   sync.RWMutex
	// Batching for high-load scenarios
	peerEventBatcher *PeerEventBatcher // Peer connection state events
	metricsBatcher   *MetricsBatcher   // All metrics (network, system, VPN, health)
	// Round-Robin Rotation Worker
	roundRobinWorker *RoundRobinRotationWorker
	// Unified Routing Engine for cross-protocol overlay routing
	unifiedRoutingEngine *UnifiedRoutingEngine
	// Startup grace period - suppress peer connect events during initial sync
	startupTime        time.Time
	startupGracePeriod time.Duration // 60 seconds default
	// Peer state change debouncing (prevents flapping notifications)
	pendingPeerStateChanges map[string]*PendingPeerStateChange
	peerStateChangeMutex    sync.Mutex
	// External Threat Intelligence Service
	threatIntelService *ThreatIntelService
	// Notification, Health Monitoring, and Backup
	notificationDispatcher *NotificationDispatcher
	healthMonitor          *HealthMonitor
	failedLogins           failedLogins
	backupScheduler        *BackupScheduler
	// Notification thresholds
	thresholdService *NotificationThresholdService
	flappingDetector *FlappingDetector
	// System updates WebSocket listeners (for real-time update streaming to frontend)
	updateListeners      map[string]map[string]*safeWSConn
	updateListenersMutex sync.RWMutex
	agentUpdatesHandler  *AgentUpdatesAPIHandler
	// Overlay subnet allocator for collision-free veth subnet allocation
	subnetAllocator *OverlaySubnetAllocator
	// OpenVPN client sync debouncing - tracks consecutive missed syncs before marking disconnected
	// Key: "agentID:clientName", Value: count of consecutive syncs where client was missing
	openvpnAnnounced        sync.Map   // client id -> connected, as last announced to the UI
	openvpnEventMu          sync.Mutex // one connect or disconnect is stored at a time
	openvpnMissedSyncs      map[string]int
	openvpnMissedSyncsMutex sync.Mutex
	// Exit health rerouter for immediate client rerouting when exits become unhealthy
	exitHealthRerouter *workers.OverlayExitHealthRerouter
	// Unified VPN repository for protocol-agnostic interface/connection queries
	unifiedVPNRepo *UnifiedVPNRepository
	// Centralized peer status management (bulletproof health check system)
	peerStatusManager *PeerStatusManager
	// Web Access reverse proxy (browser-based access to internal resources)
	webAccessRepo          *repository.WebAccessRepository
	webAccessHealthChecker *WebAccessHealthChecker
	// MTU fragmentation warning handler
	mtuFragHandler *MTUFragmentationHandler
	// Direct namespace health checker - REAL ping tests through namespaces
	directHealthChecker *DirectHealthChecker
	// Auto-recovery worker for failed exit points
	exitRecoveryWorker *ExitRecoveryWorker
	// IPSec disconnect debouncing - delays routing teardown to survive reconnect cycles
	ipsecDisconnectTimers map[int]*ipsecPendingDisconnect // key: connectionID
	ipsecDisconnectMu     sync.Mutex
	// Client IP change rerouter - debounces border-crossing reroute evaluations
	ipChangeRerouter *ClientIPChangeRerouter
	// Service discovery health check scheduler
	serviceHealthScheduler *ServiceHealthScheduler
	// NAT Traversal STUN/TURN relay server
	natTraversalServer *NATTraversalServer
	// Device Posture and Traffic Flow (Zero Trust Verification)
	postureReportHandler *PostureReportHandler
	// CrowdSec deployment session manager (progress streaming)
	crowdsecSessionManager *CrowdSecDeploySessionManager
	// Interface migration/clone service
	migrationService *MigrationService
}

// ipsecPendingDisconnect tracks a pending routing teardown with the VIPs that routing was set up for
type ipsecPendingDisconnect struct {
	Timer *time.Timer
	VIP   string // IPv4 VIP that current routing rules are configured for
	VIPv6 string // IPv6 VIP for dual-stack routing teardown
}

// PendingPeerStateChange tracks a peer connection state change waiting for stabilization
type PendingPeerStateChange struct {
	PeerPublicKey  string
	PeerName       string
	PeerType       string
	InterfaceName  string
	InterfaceRole  string
	AgentID        string
	PeerEndpoint   string
	OldState       bool // previous connection state
	NewState       bool // true = connected, false = disconnected
	DetectedAt     time.Time
	StabilizeTimer *time.Timer
	// Additional fields for DB write after stabilization
	AllowedIPs       string
	DisconnectReason string
	LastHandshake    *time.Time
}

// PeerStateStabilizationDuration is the time a peer state must remain stable before broadcasting
const PeerStateStabilizationDuration = 30 * time.Second

// StartupGracePeriodDuration is the time after gateway start during which peer events are suppressed
const StartupGracePeriodDuration = 60 * time.Second

// InterfaceCommandContext tracks interface control commands waiting for agent response
type InterfaceCommandContext struct {
	RequestID     string
	InterfaceID   int
	InterfaceName string
	AgentID       string
	CommandType   string // "start", "stop", "restart"
	UserEmail     string
	SentAt        time.Time
	ResponseChan  chan *CommandResponse
}

// PeerCommandContext tracks peer control commands waiting for agent response
type PeerCommandContext struct {
	RequestID     string
	PeerID        int
	InterfaceID   int
	InterfaceName string
	PublicKey     string
	AgentID       string
	CommandType   string // "delete", "add", "update", "delete_overlay", "rename_overlay"
	UserEmail     string
	SentAt        time.Time
	ExtraData     map[string]interface{} // Additional data for command-specific processing
}

// ConfigUpdateContext tracks config updates waiting for agent confirmation (Two-Phase Commit)
type ConfigUpdateContext struct {
	AgentID       string
	ModuleName    string
	ModuleVersion int
	DesiredState  json.RawMessage
	ChangeReason  string
	UserEmail     string
	RequestedAt   time.Time
	ResponseChan  chan *ConfigUpdateResponse
	// TimedOut is set (under pendingConfigUpdatesMutex) when the HTTP request
	// stopped waiting; a confirmation arriving later is committed then.
	TimedOut bool
	// onlyIfNewer makes commitConfigToDatabase refuse when the stored module
	// version is already this one or newer (a late confirmation).
	onlyIfNewer bool
}

// ConfigUpdateResponse represents agent config application result
type ConfigUpdateResponse struct {
	Success        bool
	Error          string
	ApplyStatus    string
	ActualState    json.RawMessage // Actual state from agent after applying config
	ChangesApplied map[string]interface{}
	DurationMS     int
}

// CommandResponse represents agent command execution result
type CommandResponse struct {
	Success bool
	Error   string
	Result  interface{}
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
