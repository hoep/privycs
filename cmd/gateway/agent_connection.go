package main

import (
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/google/uuid"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/websocket"
)

// isClosedConnErr reports whether err is the expected "connection is going
// away" class -- a closed websocket/TCP conn during an agent reconnect or a
// gateway shutdown. These are benign races (the agent reconnects right after),
// so writers log them at Debug, not Error, to avoid log noise.
func isClosedConnErr(err error) bool {
	return errors.Is(err, ErrConnectionClosed) ||
		errors.Is(err, net.ErrClosed) ||
		errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, syscall.ECONNRESET)
}

// AgentConnection represents a connected agent
type AgentConnection struct {
	ID            string
	Location      string
	Conn          *websocket.Conn
	Authenticated bool
	LastHeartbeat time.Time
	Certificate   string
	RemoteAddr    string
	// ClientIP is the agent's address as seen by the gateway (trusted
	// X-Forwarded-For behind nginx, else the TCP peer). Used to fill in the
	// public IPv4 of agents behind NAT.
	ClientIP       string
	ConnectedAt    time.Time
	MetricsBuffer  []GatewayMessage
	LatestMetrics  map[string]interface{}
	SystemMetrics  map[string]interface{}
	VPNMetrics     map[string]interface{}
	mutex          sync.RWMutex        // Protects fields (LastHeartbeat, MetricsBuffer, etc.)
	writeMutex     sync.Mutex          // Dedicated mutex for WebSocket write operations (gorilla/websocket is not thread-safe)
	commandChannel chan GatewayMessage // Outgoing commands to agent (buffer: 100)
	done           chan struct{}       // closed by Close(); ends the command writer
	messageQueue   chan GatewayMessage // Incoming messages from agent for async processing (buffer: 10000)
	closeOnce      sync.Once
	closed         atomic.Bool  // set by Close(); writers skip a connection being torn down (reconnect race)
	registered     atomic.Bool  // set once RegisterAgent put this connection in the registry
	loggedIn       atomic.Bool  // set once ID is proven; until then only a login is processed
	postureSent    atomic.Value // string: the posture enforcement last sent on this connection
	// System Agent fields
	IsSystemAgent  bool   // true if this agent runs on gateway server (local or virtual)
	DeploymentMode string // "local" (standalone gateway), "hybrid" (gateway+agent), "remote" (separate server)
	Hostname       string // hostname of the agent server
	// Version information
	Version     string // semantic version (e.g., "0.6.3.75")
	BuildNumber string // build number (e.g., "dev" or "163")
	// Logging configuration (set via log_config_update, default: info)
	LogLevel      string // current log level (debug/info/warning/error)
	RemoteLogging bool   // whether remote logging is enabled
	// PinnedAgentSigningPubKeyHex: the gateway-signing pubkey this agent
	// was built with (sent in the auth payload as of v0.9.0.4). Empty for
	// legacy agents that pre-date the embed. Used by the auto-update worker
	// to skip pushes that would fail signature-verify on the agent side.
	PinnedAgentSigningPubKeyHex string
}

// isVirtualSystemAgent reports whether this is the standalone virtual pseudo-agent
// (privycs-system): a system agent with no live WebSocket. It cannot receive
// commands and is not a real, selectable site -- callers building agent lists or
// picking a command target should skip it.
func (a *AgentConnection) isVirtualSystemAgent() bool {
	return a != nil && a.IsSystemAgent && a.Conn == nil
}

// NewAgentConnection creates a new agent connection
func NewAgentConnection(conn *websocket.Conn, remoteAddr string) *AgentConnection {
	return &AgentConnection{
		Conn:           conn,
		RemoteAddr:     remoteAddr,
		ConnectedAt:    time.Now(),
		LastHeartbeat:  time.Now(),
		commandChannel: make(chan GatewayMessage, 100), // Increased buffer: 10 -> 100 for high-load scenarios
		done:           make(chan struct{}),
		messageQueue:   make(chan GatewayMessage, 10000), // Increased: 1000 -> 10000 for high peer traffic
		MetricsBuffer:  make([]GatewayMessage, 0),
		LatestMetrics:  make(map[string]interface{}),
		SystemMetrics:  make(map[string]interface{}),
		VPNMetrics:     make(map[string]interface{}),
	}
}

// acceptIncoming reports whether a message of this connection may be processed,
// and binds an accepted one to the identity the connection has proven. Before
// the login only a login is accepted: everything else would run without any
// proof of who sent it, and be stored under an empty agent ID.
func (a *AgentConnection) acceptIncoming(msg *GatewayMessage) bool {
	if msg.Type == MessageTypeAuth || msg.Type == messageTypeEnrollAuth {
		return true
	}
	if !a.loggedIn.Load() {
		return false
	}
	msg.AgentID = a.ID
	return true
}

// UpdateHeartbeat updates the last heartbeat time
func (a *AgentConnection) UpdateHeartbeat() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.LastHeartbeat = time.Now()
}

// GetLastHeartbeat returns the last heartbeat time
func (a *AgentConnection) GetLastHeartbeat() time.Time {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.LastHeartbeat
}

// AddMetric adds a metric to the buffer
func (a *AgentConnection) AddMetric(metric GatewayMessage) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.MetricsBuffer = append(a.MetricsBuffer, metric)
}

// GetAndClearMetrics returns all buffered metrics and clears the buffer
func (a *AgentConnection) GetAndClearMetrics() []GatewayMessage {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	metrics := a.MetricsBuffer
	a.MetricsBuffer = make([]GatewayMessage, 0)
	return metrics
}

// SendCommand queues a command to be sent to the agent
func (a *AgentConnection) SendCommand(command GatewayMessage) error {
	if a.closed.Load() {
		return ErrConnectionClosed
	}

	a.mutex.Lock()
	if a.commandChannel == nil {
		a.mutex.Unlock()
		return ErrCommandTimeout
	}
	ch := a.commandChannel
	a.mutex.Unlock()

	select {
	case ch <- command:
		return nil
	case <-a.done:
		return ErrConnectionClosed
	case <-time.After(5 * time.Second):
		return ErrCommandTimeout
	}
}

// TrySendCommand queues a command unless the connection is closed or its queue
// is full.
func (a *AgentConnection) TrySendCommand(command GatewayMessage) error {
	if a.closed.Load() {
		return ErrConnectionClosed
	}
	select {
	case a.commandChannel <- command:
		return nil
	default:
		return ErrCommandQueueFull
	}
}

// SendMessage sends a message directly via WebSocket connection
// Uses dedicated writeMutex to prevent concurrent writes (gorilla/websocket is not thread-safe)
func (a *AgentConnection) SendMessage(message GatewayMessage) error {
	// Skip a connection that Close() has already claimed (reconnect/shutdown
	// race): a stale periodic writer (health check / broadcast) must not touch
	// a Conn that is being torn down. The agent reconnects on a fresh
	// AgentConnection, so this is a no-op miss, not a lost message.
	if a.closed.Load() {
		return ErrConnectionClosed
	}

	// Check if connection exists (use RLock for read check)
	a.mutex.RLock()
	conn := a.Conn
	a.mutex.RUnlock()

	if conn == nil {
		logger.Debug("SendMessage: Connection is nil for agent %s", a.ID)
		return ErrAgentNotFound
	}

	// Stamp the fields the agent's replay check needs. Doing it here, at the one
	// place every message is written, is what makes the guarantee complete: the
	// individual senders set these inconsistently -- SendCommandAndWait supplies a
	// RequestID but no Timestamp, and several senders set neither -- so validating
	// on the agent without stamping here would reject legitimate commands.
	//
	// Existing values are never overwritten. A RequestID is a correlation key the
	// caller waits on, and replacing it would strand that caller.
	if message.RequestID == "" {
		message.RequestID = uuid.New().String()
	}
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}

	// Serialize WebSocket writes with dedicated mutex
	a.writeMutex.Lock()
	defer a.writeMutex.Unlock()

	// Re-check after acquiring the write lock: Close() may have fired while we
	// waited, so bail before writing into a connection that is now closing.
	if a.closed.Load() {
		return ErrConnectionClosed
	}

	// Debug: log message type before sending
	cmdName, _ := message.Data["command"].(string)
	if cmdName != "" {
		logger.Debug("SendMessage: Writing to WebSocket for agent %s, type=%s, command=%s, requestID=%s", a.ID, message.Type, cmdName, message.RequestID)
	}

	err := conn.WriteJSON(message)
	if err != nil {
		// A closed-connection write during reconnect/shutdown is an expected
		// benign race -- log it at Debug to avoid noise. Real write failures
		// (encode errors, unexpected I/O) still log at Error.
		if isClosedConnErr(err) {
			logger.Debug("SendMessage: write to closing connection for agent %s: %v", a.ID, err)
		} else {
			logger.Error("SendMessage: WriteJSON failed for agent %s: %v", a.ID, err)
		}
	}
	return err
}

// IsClosed reports whether this connection has been torn down.
//
// Needed by observers that must distinguish a LIVE connection from one that is
// merely draining: Close() closes messageQueue, but the four queue workers keep
// processing whatever was already buffered -- on 2026-09-19 for 68 seconds after
// the socket closed. A check that only asks "is this agent registered" cannot tell
// those apart. See noteAgentConnectionIfOrphaned.
func (a *AgentConnection) IsClosed() bool {
	return a.closed.Load()
}

// Close closes the agent connection
func (a *AgentConnection) Close() {
	a.closeOnce.Do(func() {
		// Claim the connection first so concurrent writers bail before
		// touching the Conn we are about to close (silences the reconnect race).
		a.closed.Store(true)
		if a.Conn != nil {
			if err := a.Conn.Close(); err != nil {
				logger.Warning("Failed to close agent connection: %v", err)
			}
		}
		// commandChannel stays open: handlers and the setup after an enrollment
		// still send to it, and a send on a closed channel ends the whole gateway.
		if a.done != nil {
			close(a.done)
		}
		if a.messageQueue != nil {
			close(a.messageQueue)
		}
	})
}

// IsAlive checks if the connection is still alive
func (a *AgentConnection) IsAlive(timeout time.Duration) bool {
	return time.Since(a.GetLastHeartbeat()) < timeout
}

// UpdateLatestMetrics updates the latest metrics data
func (a *AgentConnection) UpdateLatestMetrics(metrics map[string]interface{}) {
	a.mutex.Lock()
	defer a.mutex.Unlock()

	// Initialize if nil
	if a.LatestMetrics == nil {
		a.LatestMetrics = make(map[string]interface{})
	}

	// Store in appropriate bucket based on metric_category
	metricCategory, _ := metrics["metric_category"].(string)
	switch metricCategory {
	case "system_metrics":
		a.SystemMetrics = metrics
	case "vpn_metrics":
		a.VPNMetrics = metrics
	default:
		// Fallback: merge all metrics
		for key, value := range metrics {
			a.LatestMetrics[key] = value
		}
	}
}

// GetLatestMetrics returns the latest metrics
func (a *AgentConnection) GetLatestMetrics() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.LatestMetrics
}

// GetSystemMetrics returns system metrics only
func (a *AgentConnection) GetSystemMetrics() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.SystemMetrics
}

// GetVPNMetrics returns VPN metrics only
func (a *AgentConnection) GetVPNMetrics() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return a.VPNMetrics
}
