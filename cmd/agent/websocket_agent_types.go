package main

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hoep/privycs/pkg/logger"
)

// WebSocketAgent handles WebSocket connection to gateway
type WebSocketAgent struct {
	config *GatewayClientConfig
	conn   *websocket.Conn
	// replayGuard rejects (or, by default, reports) a state-changing gateway
	// message that repeats a request id or carries a stale timestamp. nil when
	// switched off via PRIVYCS_REPLAY_GUARD.
	replayGuard    *commandReplayGuard
	authenticated  bool
	encryptionKey  string    // Agent-specific encryption key (memory only)
	authResponseCh chan bool // Channel for authentication response (buffered, set during connect)
	assignedRoutes assignedRoutesState
	reconnectCh    chan bool
	stopCh         chan bool
	metricsCh      chan interface{}
	statusCh       chan interface{}
	prioritySendCh chan []byte // High-priority: system metrics, latency, heartbeat, commands
	bulkSendCh     chan []byte // Normal-priority: VPN metrics, CrowdSec sync, shield
	// inboundQueue decouples WS reading from handler dispatch. Without it,
	// heavy synchronous handlers (system_config, routing_sync, overlay_config_*)
	// could pin the read loop for seconds — pongs and other frames piled up
	// in the TCP recv buffer, gorilla's PongHandler never fired, and our
	// app-level liveness check tripped a needless reconnect every ~60s.
	inboundQueue             chan GatewayMessage
	mutex                    sync.RWMutex
	writeMutex               sync.Mutex
	connectMutex             sync.Mutex                // Prevents concurrent reconnection attempts
	lastMessageAt            time.Time                 // Timestamp of last received message (for liveness check)
	lastMessageMutex         sync.RWMutex              // Protects lastMessageAt
	lastFirewallAppliedState json.RawMessage           // Last applied firewall state for drift detection
	runtimeConfig            *AgentRuntimeConfig       // Runtime config received from Gateway
	runtimeConfigMutex       sync.RWMutex              // Protects runtimeConfig
	crowdsecReporter         *CrowdSecReporter         // CrowdSec metrics reporter (set after initialization)
	securityMetricsCollector *SecurityMetricsCollector // Security metrics collector (set after initialization)
	// remoteLogOutput is the WebSocket log output, kept so remote logging can
	// be switched on again after it was switched off (log_config_update).
	remoteLogOutput      logger.LogOutput
	remoteLogOutputMu    sync.Mutex
	metricsCollector     *WSMetricsCollector   // System + VPN metrics collector (set after initialization)
	whitelistFileWatcher *WhitelistFileWatcher // Whitelist file watcher for bidirectional sync
	commandHandler       *CommandHandler       // Enterprise Command & Control handler (Task 6.1)
	latencyMonitor       *LatencyMonitor       // Server latency monitor (Task 5.1)
	startTime            time.Time             // Agent start time for uptime tracking
	// Overlay namespace management (WireGuard)
	overlayState          *OverlayState          // Local overlay namespace state
	overlayStartup        *OverlayStartupManager // Overlay startup/lifecycle manager
	overlayHealthRecovery *OverlayHealthRecovery // Periodic health recovery for failed namespaces
	// OpenVPN overlay management
	ovpnOverlayState          *OvpnOverlayState          // OpenVPN overlay exit state
	ovpnOverlayStartup        *OvpnOverlayStartupManager // OpenVPN overlay startup/lifecycle manager
	ovpnOverlayHealthRecovery *OvpnOverlayHealthRecovery // Periodic health recovery for failed exits
	// IPSec overlay management
	// Unified peer health reporter (replaces gateway-side DirectHealthChecker)
	peerHealthReporter      *PeerHealthReporter
	ctx                     context.Context          // Agent context for cancellation
	ctxCancel               context.CancelFunc       // Context cancel function
	openvpnLogMonitor       *OpenVPNLogMonitor       // OpenVPN log monitor for client connection events
	openvpnMetricsCollector *OpenVPNMetricsCollector // OpenVPN metrics collector via management interface
	openvpnConfigMonitor    *OpenVPNConfigMonitor    // OpenVPN config file change monitor
	shieldMetricsCollector  *ShieldMetricsCollector  // Shield overlay client metrics collector
	postureCollector        *PostureCollector        // Device posture collector
	trafficFlowCollector    *TrafficFlowCollector    // Traffic flow collector
	// CoreDNS management
	coreDNSManager    *CoreDNSManager // CoreDNS service lifecycle manager
	dnsMetricsRunning bool            // Flag for DNS metrics collection
	dnsMetricsMutex   sync.Mutex      // Protects dnsMetricsRunning
	agentID           string          // Agent ID for metrics reporting
	stopChan          chan struct{}   // Stop channel for goroutines
	// IPSec SA monitor lifecycle
	ipsecSAMon      *ipsecSAMonitor // Current SA monitor instance (for cleanup on reconnect)
	ipsecSAMonMutex sync.Mutex      // Protects ipsecSAMon
	// TCP tunnel for WireGuard UDP-over-TCP (NAT traversal fallback)
	tcpTunnelServer  *TCPTunnelServer         // Legacy single TCP tunnel (backward compat)
	tcpTunnelServers map[int]*TCPTunnelServer // Multi-interface TCP tunnels keyed by TCP port
	tcpTunnelMutex   sync.Mutex               // Protects tcpTunnelServers map
	// Authoritative interface registry (name -> role/protocol/mtu), populated
	// from the gateway's config pushes. Consumers MUST query this instead of
	// matching on interface names. See docs/agent_interface_resolver_plan.md.
	interfaceRegistry *InterfaceRegistry
}

// AgentRuntimeConfig holds configuration values sent by Gateway at runtime
// This allows centralized config management without agents reading config files
type AgentRuntimeConfig struct {
	MetricsCollectionInterval  time.Duration
	VPNMonitorInterval         time.Duration // Renamed from WireguardMonitorInterval - now covers WG+OVPN
	CrowdSecReportInterval     time.Duration
	FirewallDriftCheckInterval time.Duration
	VPNTrafficMetricsInterval  time.Duration // NEW: Shield + OpenVPN traffic collection
	OverlayHealthCheckInterval time.Duration // NEW: WG + OVPN overlay health check
	// Overlay namespace configuration
	OverlayVethBaseSubnet   string // Base subnet for veth pairs (e.g., "10.200.0.0/16")
	OverlayVethPrefixLength int    // Prefix length for individual veth subnets (e.g., 28 for /28)
	// DNS networks that need to be routed back to host from namespaces
	DNSNetworks []string // e.g., ["10.100.10.0/24", "10.100.11.0/24"]
}

// GatewayClientConfig configuration for gateway connection
type GatewayClientConfig struct {
	GatewayURL        string
	AgentID           string
	Location          string
	Token             string
	CACertFile        string
	ClientCertFile    string
	ClientKeyFile     string
	SkipTLSVerify     bool
	ReconnectInterval time.Duration
	HeartbeatInterval time.Duration
	EndpointConfig    map[string]interface{} // Stores endpoint configuration from gateway
}

// GatewayMessage represents messages sent to/from gateway
type GatewayMessage struct {
	Type      string                 `json:"type"`
	AgentID   string                 `json:"agent_id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	RequestID string                 `json:"request_id,omitempty"`
}

// CommandResult represents command execution result
type CommandResult struct {
	Success bool
	Result  interface{}
	Error   string
}

// SetCrowdSecReporter sets the CrowdSec reporter for this agent
func (w *WebSocketAgent) SetCrowdSecReporter(reporter *CrowdSecReporter) {
	w.crowdsecReporter = reporter
}

// SetSecurityMetricsCollector sets the security metrics collector for this agent
func (w *WebSocketAgent) SetSecurityMetricsCollector(collector *SecurityMetricsCollector) {
	w.securityMetricsCollector = collector
}

// SetMetricsCollector sets the system + VPN metrics collector for this agent
func (w *WebSocketAgent) SetMetricsCollector(collector *WSMetricsCollector) {
	w.metricsCollector = collector
}

// SetShieldMetricsCollector sets the shield metrics collector for this agent
func (w *WebSocketAgent) SetShieldMetricsCollector(collector *ShieldMetricsCollector) {
	w.shieldMetricsCollector = collector
}

// SetPostureCollector sets the posture collector for this agent
func (w *WebSocketAgent) SetPostureCollector(collector *PostureCollector) {
	w.postureCollector = collector
}

// SetTrafficFlowCollector sets the traffic flow collector for this agent
func (w *WebSocketAgent) SetTrafficFlowCollector(collector *TrafficFlowCollector) {
	w.trafficFlowCollector = collector
}

// UpdateSecurityMetricsInterval updates the security metrics collection interval
func (w *WebSocketAgent) UpdateSecurityMetricsInterval(intervalSec int) {
	if w.securityMetricsCollector != nil {
		w.securityMetricsCollector.UpdateInterval(intervalSec)
	}
}

// UpdateSecurityMetricsEnabled applies security_metrics_config.enabled.
func (w *WebSocketAgent) UpdateSecurityMetricsEnabled(enabled bool) {
	if w.securityMetricsCollector != nil {
		w.securityMetricsCollector.SetEnabled(enabled)
	}
}

// IsConnected returns true if the agent is connected and authenticated with the gateway
func (w *WebSocketAgent) IsConnected() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.conn != nil && w.authenticated
}

// loggedInConn returns the connection the agent is logged in on, nil without one.
func (w *WebSocketAgent) loggedInConn() *websocket.Conn {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	if !w.authenticated {
		return nil
	}
	return w.conn
}

// UpdateOverlayConfig updates the overlay namespace configuration
func (w *WebSocketAgent) UpdateOverlayConfig(baseSubnet string, prefixLength int) {
	w.runtimeConfigMutex.Lock()
	defer w.runtimeConfigMutex.Unlock()

	if w.runtimeConfig == nil {
		w.runtimeConfig = &AgentRuntimeConfig{}
	}

	// Set defaults if not provided
	if baseSubnet == "" {
		baseSubnet = "10.200.0.0/16"
	}
	if prefixLength == 0 {
		prefixLength = 30
	}

	w.runtimeConfig.OverlayVethBaseSubnet = baseSubnet
	w.runtimeConfig.OverlayVethPrefixLength = prefixLength

	// Update global overlay network config for use by all overlay functions
	SetOverlayNetworkConfig(baseSubnet, prefixLength)
}

// GetOverlayConfig returns the current overlay configuration
func (w *WebSocketAgent) GetOverlayConfig() (string, int) {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()

	if w.runtimeConfig == nil {
		return "10.200.0.0/16", 28 // Defaults - /28 is the new standard
	}

	baseSubnet := w.runtimeConfig.OverlayVethBaseSubnet
	prefixLength := w.runtimeConfig.OverlayVethPrefixLength

	// Return defaults if not set
	if baseSubnet == "" {
		baseSubnet = "10.200.0.0/16"
	}
	if prefixLength == 0 {
		prefixLength = 28 // Default to /28
	}

	return baseSubnet, prefixLength
}

// SetDNSNetworks updates the DNS networks configuration
// These networks need to be routed back to host from exit namespaces
func (w *WebSocketAgent) SetDNSNetworks(networks []string) {
	w.runtimeConfigMutex.Lock()
	defer w.runtimeConfigMutex.Unlock()

	if w.runtimeConfig == nil {
		w.runtimeConfig = &AgentRuntimeConfig{}
	}

	w.runtimeConfig.DNSNetworks = networks
}

// GetDNSNetworks returns the configured DNS networks from Gateway config
// Returns empty slice if not configured - DNS networks are sent from Gateway database
func (w *WebSocketAgent) GetDNSNetworks() []string {
	w.runtimeConfigMutex.RLock()
	defer w.runtimeConfigMutex.RUnlock()

	if w.runtimeConfig == nil || len(w.runtimeConfig.DNSNetworks) == 0 {
		// No DNS networks configured - Gateway should send these from database
		// Return empty slice, namespace routes will be skipped
		return []string{}
	}

	return w.runtimeConfig.DNSNetworks
}
