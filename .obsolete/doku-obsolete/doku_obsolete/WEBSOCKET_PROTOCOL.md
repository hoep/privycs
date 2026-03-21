# WebSocket Communication Protocol Documentation

**Version:** 1.0.0
**Date:** October 23, 2025
**Status:** Production Protocol Specification
**Compliance:** CLAUDE.md Enterprise Development Standards

---

## Executive Summary

Privycs 2.0 uses WebSocket for bidirectional real-time communication between the Gateway service and distributed Agents. This document specifies the complete protocol, message formats, security measures, and implementation patterns.

**Protocol Features:**
- Full-duplex bidirectional communication
- TLS 1.3 encrypted connections
- JSON message format
- Command and response pattern
- Real-time metrics streaming
- Automatic reconnection with backoff
- Connection heartbeat monitoring

**Related Documentation:**
- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [API Reference](API_REFERENCE.md) - HTTP REST API
- [Database Schema](DATABASE_SCHEMA.md) - Data persistence

---

## Architecture Overview

### Communication Flow

```
┌──────────────────────────────────────────────────────────┐
│             WebSocket Communication Flow                  │
└──────────────────────────────────────────────────────────┘

Frontend (Browser)          Gateway Service          Agent Service
      │                           │                        │
      │  WebSocket Connect        │                        │
      ├──────────────────────────>│                        │
      │  (wss://gateway:8081)     │                        │
      │                           │                        │
      │<──────────────────────────┤                        │
      │  Connection Accepted       │                        │
      │                           │                        │
      │                           │  WebSocket Connect     │
      │                           │<───────────────────────┤
      │                           │  Auth Message          │
      │                           │                        │
      │                           ├───────────────────────>│
      │                           │  Auth Success          │
      │                           │                        │
      │  Subscribe: Metrics       │                        │
      ├──────────────────────────>│                        │
      │                           │                        │
      │                           │  Request Metrics       │
      │                           ├───────────────────────>│
      │                           │                        │
      │                           │  Metrics Data          │
      │                           │<───────────────────────┤
      │                           │                        │
      │<──────────────────────────┤                        │
      │  Metrics Broadcast         │                        │
      │                           │                        │
      │  Command: Restart VPN     │                        │
      ├──────────────────────────>│                        │
      │                           │                        │
      │                           │  Command Forward       │
      │                           ├───────────────────────>│
      │                           │                        │
      │                           │  Command Response      │
      │                           │<───────────────────────┤
      │                           │                        │
      │<──────────────────────────┤                        │
      │  Response Forward          │                        │
      │                           │                        │
```

### Connection Types

**1. Gateway ↔ Agent Connection:**
- Protocol: WSS (WebSocket Secure)
- Port: 8081 (configurable)
- Authentication: JWT token
- Purpose: Command and control, metrics collection

**2. Gateway ↔ Frontend Connection:**
- Protocol: WSS (WebSocket Secure)
- Port: 8081 (configurable)
- Authentication: Session-based
- Purpose: Real-time UI updates, user commands

**File Locations:**
- Gateway: `cmd/gateway/websocket_connection_handler.go`, `cmd/gateway/message_protocol.go`
- Agent: `cmd/agent/websocket_agent_connection.go`, `cmd/agent/websocket_agent.go`

---

## Message Protocol

### Message Structure

**Base Message Format:**
```json
{
  "type": "string",              // Message type identifier
  "agent_id": "string",          // Source/target agent ID
  "timestamp": "2025-10-23T14:30:00Z",  // ISO 8601 timestamp
  "data": {                      // Type-specific payload
    "key": "value"
  },
  "request_id": "string"         // Optional correlation ID
}
```

### Message Types

**Complete Message Type Registry:**
```go
const (
    MessageTypeMetrics       = "metrics"         // System/VPN metrics
    MessageTypeCommand       = "command"         // Command to agent
    MessageTypeResponse      = "response"        // Command response
    MessageTypeHeartbeat     = "heartbeat"       // Connection keepalive
    MessageTypeAuth          = "auth"            // Authentication
    MessageTypeStatus        = "status"          // Agent status update
    MessageTypeConfig        = "config"          // Configuration sync
    MessageTypeLog           = "log"             // Log entry
    MessageTypeError         = "error"           // Error notification
    MessageTypeWireGuardSync = "wireguard_interface_sync"  // WG sync
    MessageTypePeerTraffic   = "peer_traffic"    // Peer metrics
    MessageTypeRoutingSync   = "routing_sync"    // Route sync
)
```

**Additional Message Types:**
```go
// Suricata IDS
MessageTypeSuricataEvent    = "suricata_event"
MessageTypeSuricataAlert    = "suricata_alert"
MessageTypeSuricataStats    = "suricata_stats"

// CrowdSec
MessageTypeCrowdSecDecision = "crowdsec_decision"
MessageTypeCrowdSecAlert    = "crowdsec_alert"

// System Configuration
MessageTypeSystemConfig     = "system_config"
MessageTypeConfigUpdate     = "config_update"
MessageTypeConfigApplied    = "config_applied"

// Firewall
MessageTypeFirewallRules    = "get_active_firewall_rules"
MessageTypeRemoveFirewallRule = "remove_firewall_rule"
```

**File Locations:**
- Protocol definition: `cmd/gateway/message_protocol.go`
- Agent handlers: `cmd/agent/websocket_agent_handlers.go`

---

## Authentication Flow

### Agent Authentication

**Step 1: Connection Establishment**
```
Agent → Gateway: WebSocket connection request
        URL: wss://gateway.example.com:8081
        Headers:
          - Upgrade: websocket
          - Connection: Upgrade
```

**Step 2: Authentication Message**
```json
{
  "type": "auth",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "agent_id": "datacenter-01",
    "location": "US East Datacenter",
    "token": "eyJhbGciOiJIUzI1NiIs..."
  }
}
```

**Step 3: Gateway Validation**
```go
// JWT token validation
claims, err := validateJWT(authData.Token)
if err != nil {
    return sendError("Invalid authentication token")
}

// Agent ID verification
if claims.AgentID != authData.AgentID {
    return sendError("Agent ID mismatch")
}

// Register connection
connectionHub.Register(authData.AgentID, connection)
```

**Step 4: Authentication Response**
```json
{
  "type": "auth",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:01Z",
  "data": {
    "success": true,
    "message": "Authentication successful"
  }
}
```

### Frontend Authentication

**Step 1: Session-Based Auth**
```javascript
// Frontend establishes WebSocket after HTTP login
const ws = new WebSocket('wss://gateway.example.com:8081');
ws.onopen = () => {
  ws.send(JSON.stringify({
    type: 'auth',
    data: {
      session_token: sessionStorage.getItem('session_token')
    }
  }));
};
```

**Step 2: Subscribe to Updates**
```json
{
  "type": "subscribe",
  "data": {
    "topics": ["metrics", "alerts", "wireguard_sync"]
  }
}
```

**File Locations:**
- Gateway auth: `cmd/gateway/websocket_auth_handler.go`
- Agent auth: `cmd/agent/websocket_agent_connection.go` (authenticate function)
- Frontend: `frontend/src/services/websocketService.js`

---

## Message Categories

### 1. Metrics Messages

**System Metrics:**
```json
{
  "type": "metrics",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "metric_type": "system",
    "cpu_usage": 45.2,
    "memory_usage": 62.8,
    "disk_usage": 35.1,
    "uptime_seconds": 86400,
    "services": {
      "wireguard": "active",
      "suricata": "active",
      "crowdsec": "active"
    }
  }
}
```

**VPN Metrics:**
```json
{
  "type": "metrics",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "metric_type": "vpn",
    "interface_name": "wg0",
    "total_peers": 25,
    "connected_peers": 23,
    "total_rx_bytes": 1073741824,
    "total_tx_bytes": 2147483648
  }
}
```

**Peer Traffic Update:**
```json
{
  "type": "peer_traffic",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "interface_name": "wg0",
    "peer_public_key": "xTIBA...",
    "rx_bytes": 524288,
    "tx_bytes": 1048576,
    "connected_ip": "203.0.113.50",
    "last_handshake": "2025-10-23T14:29:45Z",
    "is_connected": true
  }
}
```

### 2. Command Messages

**Command Structure:**
```json
{
  "type": "command",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "request_id": "cmd-12345",
  "data": {
    "command": "restart_interface",
    "arguments": {
      "interface_name": "wg0"
    },
    "timeout": 30
  }
}
```

**Available Commands:**
```yaml
Interface Management:
  - create_interface
  - update_interface
  - delete_interface
  - restart_interface
  - stop_interface

Peer Management:
  - add_peer
  - update_peer
  - remove_peer

Routing:
  - sync_routes
  - add_route
  - remove_route

Security:
  - update_firewall_rules
  - block_ip
  - unblock_ip

Configuration:
  - update_config
  - reload_config

Service Control:
  - restart_service
  - start_service
  - stop_service
```

### 3. Response Messages

**Success Response:**
```json
{
  "type": "response",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:05Z",
  "data": {
    "request_id": "cmd-12345",
    "success": true,
    "result": {
      "interface_name": "wg0",
      "status": "active",
      "peer_count": 25
    }
  }
}
```

**Error Response:**
```json
{
  "type": "response",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:05Z",
  "data": {
    "request_id": "cmd-12345",
    "success": false,
    "error": "Interface wg0 not found",
    "error_code": "INTERFACE_NOT_FOUND"
  }
}
```

### 4. Routing Sync Messages

**Routing Sync Request (Gateway → Agent):**
```json
{
  "type": "routing_sync",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "request_id": "sync-67890",
  "data": {
    "routes": [
      {
        "destination_cidr": "10.20.0.0/24",
        "gateway": "192.168.1.1",
        "interface_name": "eth0",
        "metric": 100,
        "template_id": "uuid-template-1",
        "template_name": "Branch Office Route",
        "assignment_id": "uuid-assignment-1"
      },
      {
        "destination_cidr": "10.30.0.0/24",
        "gateway": "192.168.1.1",
        "interface_name": null,
        "metric": 200,
        "template_id": "uuid-template-2",
        "template_name": "Cloud VPC Route",
        "assignment_id": "uuid-assignment-2"
      }
    ],
    "sync_time": 1729692600
  }
}
```

**Routing Sync Response (Agent → Gateway):**
```json
{
  "type": "response",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:10Z",
  "data": {
    "request_id": "sync-67890",
    "success": true,
    "applied_count": 2,
    "removed_count": 1,
    "failed_routes": []
  }
}
```

**Routing Sync Failure:**
```json
{
  "type": "response",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:10Z",
  "data": {
    "request_id": "sync-67890",
    "success": false,
    "applied_count": 1,
    "removed_count": 0,
    "failed_routes": [
      "10.30.0.0/24: gateway 192.168.1.1 unreachable"
    ],
    "error": "Failed to apply 1 route(s)"
  }
}
```

### 5. Heartbeat Messages

**Heartbeat (Bidirectional):**
```json
{
  "type": "heartbeat",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "sequence": 12345,
    "uptime_seconds": 86400
  }
}
```

**Heartbeat Response:**
```json
{
  "type": "heartbeat",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:01Z",
  "data": {
    "sequence": 12345,
    "latency_ms": 15
  }
}
```

**File Locations:**
- Message handlers: `cmd/agent/websocket_agent_handlers.go`
- Gateway broadcast: `cmd/gateway/gateway_broadcast.go`

---

## Connection Management

### Connection Lifecycle

**1. Initial Connection:**
```go
// Agent initiates connection
conn, _, err := websocket.DefaultDialer.Dial(gatewayURL, nil)
if err != nil {
    return fmt.Errorf("connection failed: %w", err)
}

// Send authentication
authMsg := GatewayMessage{
    Type: "auth",
    Data: map[string]interface{}{
        "agent_id": agentID,
        "token": authToken,
    },
}
conn.WriteJSON(authMsg)
```

**2. Message Handler Loop:**
```go
func (w *WebSocketAgent) messageHandler() {
    defer func() {
        w.reconnectCh <- true  // Trigger reconnect on exit
    }()

    for {
        var msg GatewayMessage
        err := w.conn.ReadJSON(&msg)
        if err != nil {
            log.Printf("ReadJSON error: %v", err)
            return
        }

        // Route message to appropriate handler
        switch msg.Type {
        case "command":
            w.handleCommand(msg)
        case "heartbeat":
            w.handleHeartbeat(msg)
        case "routing_sync":
            w.handleRoutingSync(msg)
        // ... additional handlers
        }
    }
}
```

**3. Automatic Reconnection:**
```go
func (w *WebSocketAgent) reconnectLoop() {
    backoff := 5 * time.Second
    maxBackoff := 5 * time.Minute

    for {
        select {
        case <-w.reconnectCh:
            time.Sleep(backoff)

            if err := w.connect(); err != nil {
                log.Printf("Reconnect failed: %v", err)
                backoff = min(backoff*2, maxBackoff)
                continue
            }

            log.Println("Reconnected successfully")
            backoff = 5 * time.Second  // Reset backoff
        }
    }
}
```

### Heartbeat Mechanism

**Configuration:**
```yaml
heartbeat:
  interval: 30s          # Send heartbeat every 30 seconds
  timeout: 60s           # Disconnect if no heartbeat for 60 seconds
  max_missed: 2          # Allow 2 missed heartbeats
```

**Gateway Heartbeat Monitor:**
```go
func (hub *ConnectionHub) monitorHeartbeats() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        hub.mu.Lock()
        for agentID, conn := range hub.connections {
            lastSeen := conn.lastHeartbeat

            if time.Since(lastSeen) > 60*time.Second {
                log.Printf("Agent %s heartbeat timeout, disconnecting", agentID)
                conn.Close()
                delete(hub.connections, agentID)
            }
        }
        hub.mu.Unlock()
    }
}
```

**File Locations:**
- Reconnection: `cmd/agent/websocket_agent_connection.go`
- Heartbeat: `cmd/gateway/agent_manager.go`

---

## Security Implementation

### TLS Configuration

**TLS 1.3 Enforcement:**
```go
tlsConfig := &tls.Config{
    MinVersion: tls.VersionTLS13,
    CipherSuites: []uint16{
        tls.TLS_AES_256_GCM_SHA384,
        tls.TLS_AES_128_GCM_SHA256,
        tls.TLS_CHACHA20_POLY1305_SHA256,
    },
    InsecureSkipVerify: false,  // Verify server certificates
}

dialer := &websocket.Dialer{
    TLSClientConfig:  tlsConfig,
    HandshakeTimeout: 45 * time.Second,
}
```

### JWT Authentication

**Token Structure:**
```json
{
  "header": {
    "alg": "HS256",
    "typ": "JWT"
  },
  "payload": {
    "agent_id": "datacenter-01",
    "location": "US East",
    "iat": 1729692600,
    "exp": 1729779000,
    "permissions": ["vpn.manage", "metrics.read", "routes.write"]
  }
}
```

**Token Validation:**
```go
func validateAgentToken(tokenString string) (*AgentClaims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &AgentClaims{},
        func(token *jwt.Token) (interface{}, error) {
            if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("unexpected signing method")
            }
            return []byte(jwtSecret), nil
        })

    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*AgentClaims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("invalid token")
    }

    return claims, nil
}
```

### Message Encryption (Optional)

**End-to-End Encryption:**
```go
// Encrypt sensitive message payloads
func (w *WebSocketAgent) encryptMessage(data []byte) ([]byte, error) {
    block, err := aes.NewCipher(w.encryptionKey)
    if err != nil {
        return nil, err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return nil, err
    }

    return gcm.Seal(nonce, nonce, data, nil), nil
}
```

**File Locations:**
- TLS config: `cmd/agent/websocket_agent_connection.go`
- JWT validation: `cmd/gateway/websocket_auth_handler.go`
- Encryption: `cmd/agent/websocket_agent_encryption.go`

---

## Error Handling

### Error Types

**Connection Errors:**
```go
const (
    ErrConnectionFailed     = "CONNECTION_FAILED"
    ErrAuthenticationFailed = "AUTHENTICATION_FAILED"
    ErrConnectionTimeout    = "CONNECTION_TIMEOUT"
    ErrConnectionClosed     = "CONNECTION_CLOSED"
)
```

**Command Errors:**
```go
const (
    ErrCommandInvalid       = "COMMAND_INVALID"
    ErrCommandFailed        = "COMMAND_FAILED"
    ErrCommandTimeout       = "COMMAND_TIMEOUT"
    ErrCommandUnauthorized  = "COMMAND_UNAUTHORIZED"
)
```

**Protocol Errors:**
```go
const (
    ErrMessageInvalid       = "MESSAGE_INVALID"
    ErrMessageTooLarge      = "MESSAGE_TOO_LARGE"
    ErrMessageTypeUnknown   = "MESSAGE_TYPE_UNKNOWN"
)
```

### Error Handling Pattern

**Agent Side:**
```go
func (w *WebSocketAgent) handleCommand(msg GatewayMessage) {
    // Extract command
    cmdData, ok := msg.Data["command"].(string)
    if !ok {
        w.sendError(msg.RequestID, ErrMessageInvalid,
            "Invalid command format")
        return
    }

    // Execute command with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    result, err := w.executeCommand(ctx, cmdData, msg.Data["arguments"])
    if err != nil {
        w.sendError(msg.RequestID, ErrCommandFailed, err.Error())
        return
    }

    // Send success response
    w.sendResponse(msg.RequestID, true, result)
}
```

**Gateway Side:**
```go
func (h *ConnectionHandler) forwardCommandToAgent(
    agentID string,
    command Command,
) (*Response, error) {
    conn, exists := h.hub.GetConnection(agentID)
    if !exists {
        return nil, fmt.Errorf("%s: agent not connected", ErrConnectionFailed)
    }

    // Set command timeout
    responseCh := make(chan *Response, 1)
    h.registerPendingCommand(command.RequestID, responseCh)
    defer h.unregisterPendingCommand(command.RequestID)

    // Send command
    if err := conn.WriteJSON(command); err != nil {
        return nil, fmt.Errorf("%s: %w", ErrConnectionClosed, err)
    }

    // Wait for response with timeout
    select {
    case response := <-responseCh:
        return response, nil
    case <-time.After(30 * time.Second):
        return nil, fmt.Errorf("%s: command timeout", ErrCommandTimeout)
    }
}
```

**File Locations:**
- Error types: `cmd/gateway/websocket_errors.go`
- Error handling: `cmd/agent/websocket_agent_handlers.go`

---

## Performance Optimization

### Connection Pooling

**Gateway Connection Hub:**
```go
type ConnectionHub struct {
    connections    map[string]*AgentConnection
    mu             sync.RWMutex
    maxConnections int
}

func (hub *ConnectionHub) Register(agentID string, conn *websocket.Conn) error {
    hub.mu.Lock()
    defer hub.mu.Unlock()

    if len(hub.connections) >= hub.maxConnections {
        return fmt.Errorf("connection limit reached")
    }

    hub.connections[agentID] = &AgentConnection{
        Conn:          conn,
        LastHeartbeat: time.Now(),
        Metrics:       make(chan *Metrics, 100),
    }

    return nil
}
```

### Message Buffering

**Buffered Channels:**
```go
type AgentConnection struct {
    Conn          *websocket.Conn
    Metrics       chan *Metrics  // Buffered channel (100 messages)
    Commands      chan *Command  // Buffered channel (50 messages)
    mu            sync.Mutex
}

func (ac *AgentConnection) SendMetrics(metrics *Metrics) error {
    select {
    case ac.Metrics <- metrics:
        return nil
    default:
        return fmt.Errorf("metrics buffer full, dropping message")
    }
}
```

### Compression

**Per-Message Deflate:**
```go
dialer := &websocket.Dialer{
    EnableCompression: true,
    CompressionLevel:  6,  // 1-9, higher = more compression
}

conn, _, err := dialer.Dial(url, nil)
```

### Rate Limiting

**Per-Agent Rate Limiting:**
```go
type RateLimiter struct {
    limiter map[string]*rate.Limiter
    mu      sync.RWMutex
}

func (rl *RateLimiter) Allow(agentID string) bool {
    rl.mu.RLock()
    limiter, exists := rl.limiter[agentID]
    rl.mu.RUnlock()

    if !exists {
        rl.mu.Lock()
        limiter = rate.NewLimiter(rate.Limit(100), 200)  // 100 msg/s, burst 200
        rl.limiter[agentID] = limiter
        rl.mu.Unlock()
    }

    return limiter.Allow()
}
```

**File Locations:**
- Connection hub: `cmd/gateway/agent_manager.go`
- Rate limiting: `cmd/gateway/websocket_rate_limiter.go`

---

## Monitoring and Debugging

### Connection Statistics

**Metrics Collection:**
```go
type ConnectionMetrics struct {
    TotalConnections    int64
    ActiveConnections   int64
    FailedConnections   int64
    MessagesReceived    int64
    MessagesSent        int64
    BytesReceived       int64
    BytesSent           int64
    AverageLatency      time.Duration
    ReconnectCount      int64
}

func (hub *ConnectionHub) GetMetrics() *ConnectionMetrics {
    hub.mu.RLock()
    defer hub.mu.RUnlock()

    return &ConnectionMetrics{
        ActiveConnections: int64(len(hub.connections)),
        // ... other metrics
    }
}
```

### Debug Logging

**Structured Logging:**
```go
func (w *WebSocketAgent) sendMessage(msg GatewayMessage) error {
    log.Printf("DEBUG: Sending message type=%s agent_id=%s request_id=%s",
        msg.Type, msg.AgentID, msg.RequestID)

    w.mutex.Lock()
    err := w.conn.WriteJSON(msg)
    w.mutex.Unlock()

    if err != nil {
        log.Printf("ERROR: Failed to send message: %v", err)
        return err
    }

    log.Printf("DEBUG: Message sent successfully")
    return nil
}
```

### Performance Profiling

**Message Latency Tracking:**
```go
type LatencyTracker struct {
    sentTime map[string]time.Time
    mu       sync.RWMutex
}

func (lt *LatencyTracker) RecordSent(requestID string) {
    lt.mu.Lock()
    lt.sentTime[requestID] = time.Now()
    lt.mu.Unlock()
}

func (lt *LatencyTracker) RecordReceived(requestID string) time.Duration {
    lt.mu.Lock()
    defer lt.mu.Unlock()

    sentTime, exists := lt.sentTime[requestID]
    if !exists {
        return 0
    }

    latency := time.Since(sentTime)
    delete(lt.sentTime, requestID)

    return latency
}
```

**File Locations:**
- Metrics: `cmd/gateway/websocket_metrics.go`
- Logging: `cmd/agent/websocket_agent.go`

---

## Best Practices

### Message Design

**1. Use Request IDs:**
```go
// Always include request ID for command-response correlation
requestID := uuid.New().String()
command := GatewayMessage{
    Type:      "command",
    RequestID: requestID,
    Data: map[string]interface{}{
        "command": "restart_interface",
    },
}
```

**2. Validate Messages:**
```go
func validateMessage(msg *GatewayMessage) error {
    if msg.Type == "" {
        return fmt.Errorf("message type is required")
    }
    if msg.AgentID == "" {
        return fmt.Errorf("agent_id is required")
    }
    if msg.Timestamp.IsZero() {
        return fmt.Errorf("timestamp is required")
    }
    return nil
}
```

**3. Handle Timeouts:**
```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

select {
case response := <-responseCh:
    return response, nil
case <-ctx.Done():
    return nil, fmt.Errorf("command timeout")
}
```

### Connection Management

**1. Graceful Shutdown:**
```go
func (w *WebSocketAgent) Close() error {
    // Send disconnect message
    w.sendMessage(GatewayMessage{
        Type: "disconnect",
        Data: map[string]interface{}{
            "reason": "graceful_shutdown",
        },
    })

    // Close WebSocket connection
    if w.conn != nil {
        w.conn.WriteControl(
            websocket.CloseMessage,
            websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
            time.Now().Add(5*time.Second),
        )
        return w.conn.Close()
    }

    return nil
}
```

**2. Connection State Tracking:**
```go
type ConnectionState int

const (
    StateDisconnected ConnectionState = iota
    StateConnecting
    StateAuthenticating
    StateConnected
    StateReconnecting
)

func (w *WebSocketAgent) GetState() ConnectionState {
    w.stateMu.RLock()
    defer w.stateMu.RUnlock()
    return w.state
}
```

### Error Recovery

**1. Retry with Exponential Backoff:**
```go
func (w *WebSocketAgent) connectWithRetry() error {
    backoff := 5 * time.Second
    maxBackoff := 5 * time.Minute
    attempts := 0
    maxAttempts := 10

    for attempts < maxAttempts {
        err := w.connect()
        if err == nil {
            return nil
        }

        attempts++
        log.Printf("Connection attempt %d failed: %v", attempts, err)

        if attempts >= maxAttempts {
            return fmt.Errorf("max connection attempts reached")
        }

        time.Sleep(backoff)
        backoff = min(backoff*2, maxBackoff)
    }

    return fmt.Errorf("failed to connect after %d attempts", maxAttempts)
}
```

**2. State Synchronization on Reconnect:**
```go
func (w *WebSocketAgent) onReconnect() {
    // Re-send authentication
    w.authenticate()

    // Resync state with gateway
    w.sendCurrentState()

    // Resume metrics collection
    w.startMetricsCollection()

    // Discover and report routes
    w.discoverAndSendRoutes()
}
```

**File Locations:**
- Best practices examples: Throughout `cmd/agent/` and `cmd/gateway/`

---

## Troubleshooting

### Common Issues

**1. Connection Refused:**
```
Error: dial tcp [::1]:8081: connect: connection refused

Solution:
- Check if Gateway service is running
- Verify port 8081 is open
- Check firewall rules
- Verify TLS certificates
```

**2. Authentication Failed:**
```
Error: AUTHENTICATION_FAILED: Invalid token

Solution:
- Check JWT token expiration
- Verify agent_id in token matches configuration
- Regenerate token if compromised
- Check JWT secret key consistency
```

**3. Message Timeout:**
```
Error: COMMAND_TIMEOUT: command timeout after 30s

Solution:
- Increase timeout duration for slow operations
- Check agent system load
- Verify network latency
- Review agent logs for command execution errors
```

**4. Frequent Reconnections:**
```
Symptom: Agent reconnects every few minutes

Solution:
- Check network stability
- Verify heartbeat configuration
- Review firewall connection tracking timeout
- Check for memory/CPU exhaustion
```

### Debug Tools

**WebSocket Client Testing:**
```bash
# wscat - WebSocket client
npm install -g wscat

# Connect to Gateway
wscat -c wss://gateway.example.com:8081

# Send authentication
> {"type":"auth","data":{"agent_id":"test","token":"..."}}
```

**Network Analysis:**
```bash
# Capture WebSocket traffic
sudo tcpdump -i any -s 0 -w websocket.pcap port 8081

# Analyze with Wireshark
wireshark websocket.pcap
```

**Connection Testing:**
```bash
# Test TLS connection
openssl s_client -connect gateway.example.com:8081 -showcerts

# Check certificate validity
openssl x509 -in cert.pem -text -noout
```

**File Locations:**
- Troubleshooting logs: `/var/log/privycs/websocket.log`
- Debug scripts: `scripts/debug_websocket.sh`

---

## Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [API Reference](API_REFERENCE.md) - HTTP REST API
- [Database Schema](DATABASE_SCHEMA.md) - Data persistence
- [Routing Architecture](ROUTING_CONCEPTS.md) - Routing sync protocol
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - VPN operations

---

## Appendix: Complete Message Examples

### WireGuard Interface Sync

**Request:**
```json
{
  "type": "wireguard_interface_sync",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "request_id": "sync-interfaces-001",
  "data": {
    "interfaces": [
      {
        "interface_name": "wg0",
        "listen_port": 51820,
        "addresses": ["10.8.0.1/24"],
        "peers": [
          {
            "public_key": "xTIBA...",
            "allowed_ips": ["10.8.0.2/32"],
            "endpoint": "203.0.113.50:51820"
          }
        ]
      }
    ]
  }
}
```

### Suricata Alert

**Event:**
```json
{
  "type": "suricata_alert",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "alert_id": "alert-789",
    "severity": 1,
    "signature": "ET SCAN Potential SSH Scan",
    "category": "Attempted Information Leak",
    "src_ip": "203.0.113.100",
    "src_port": 45678,
    "dest_ip": "10.0.1.50",
    "dest_port": 22,
    "protocol": "TCP"
  }
}
```

### CrowdSec Decision

**Event:**
```json
{
  "type": "crowdsec_decision",
  "agent_id": "datacenter-01",
  "timestamp": "2025-10-23T14:30:00Z",
  "data": {
    "decision_id": "dec-456",
    "scenario": "crowdsecurity/ssh-bf",
    "ip_address": "203.0.113.100",
    "decision_type": "ban",
    "duration": "4h",
    "origin": "crowdsec"
  }
}
```

---

**Version:** 1.0.0
**Last Updated:** October 23, 2025
**Status:** Production Documentation

For development standards, see [CLAUDE.md](../CLAUDE.md) (MANDATORY compliance).
