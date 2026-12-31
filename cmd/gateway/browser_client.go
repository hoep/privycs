package main

import (
	"context"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/websocket"
)

// BrowserClient handles WebSocket connections from frontend browsers
type BrowserClient struct {
	conn          *websocket.Conn
	gateway       *Gateway
	authenticated bool
	clientID      string
	ip            string     // client IP (from X-Forwarded-For / RemoteAddr), for the admin diagnostic
	connectedAt   time.Time  // handshake time, for the admin diagnostic
	token         string     // session of the handshake; checked again while connected
	writeMutex    sync.Mutex // Protects concurrent writes to WebSocket
}

// mayWatchLiveFeed reports whether a role may receive the live feed. It carries
// logs, attacks, names and addresses of all sites, which the API gives to
// administrators only.
func mayWatchLiveFeed(role string) bool { return role == "admin" }

// authenticateBrowserFromCookie validates the httpOnly auth-token cookie carried
// on the WebSocket upgrade request. The browser attaches this cookie automatically
// on the same-origin handshake, so realtime auth no longer depends on a JS-readable
// token (which would be exposed to XSS). Returns the user's email and true on success; see
// mayWatchLiveFeed for who may connect.
func (g *Gateway) authenticateBrowserFromCookie(r *http.Request) (string, bool) {
	cookie, err := r.Cookie("auth-token")
	if err != nil || cookie.Value == "" {
		return "", false
	}
	claims, err := g.ValidateSessionToken(r.Context(), cookie.Value)
	if err != nil || claims == nil || !mayWatchLiveFeed(claims.Role) {
		return "", false
	}
	return claims.Email, true
}

// HandleBrowserWebSocket handles WebSocket connections from browsers
func (g *Gateway) HandleBrowserWebSocket(w http.ResponseWriter, r *http.Request) {
	// Authenticate at the handshake via the httpOnly auth-token cookie. The browser
	// sends it automatically on the same-origin upgrade; cross-site origins are already
	// rejected by the upgrader's checkOrigin. The in-band "auth" message remains a
	// transitional fallback. Until a client is authenticated, no data is broadcast to it.
	email, authed := g.authenticateBrowserFromCookie(r)

	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {

		return
	}

	defer func() {
		_ = conn.Close()
	}()

	clientID := r.Header.Get("X-Client-Id")
	token := ""
	if authed {
		clientID = email
		if cookie, err := r.Cookie("auth-token"); err == nil {
			token = cookie.Value
		}
	}

	// Client IP for the admin diagnostic: prefer the first X-Forwarded-For hop
	// (nginx sits in front), fall back to the direct RemoteAddr.
	clientIP := r.RemoteAddr
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		clientIP = strings.TrimSpace(strings.Split(fwd, ",")[0])
	}

	client := &BrowserClient{
		conn:          conn,
		gateway:       g,
		authenticated: authed,
		clientID:      clientID,
		token:         token,
		ip:            clientIP,
		connectedAt:   time.Now(),
	}

	// Register client for broadcasts
	g.registerBrowserClient(client)
	defer g.unregisterBrowserClient(client)

	client.handleConnection()
}

// handleConnection manages browser WebSocket connection
func (c *BrowserClient) handleConnection() {
	// Configure WebSocket keepalive
	if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
		logger.Warning("Failed to set initial read deadline for browser client: %v", err)
	}
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	})

	// Send initial status
	c.sendStatus()

	// Start periodic updates - more frequent to avoid UI fallback
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	// Ping ticker for WebSocket protocol-level keepalive
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	done := make(chan bool)

	// Read messages from browser
	go func() {
		for {
			var msg map[string]interface{}
			err := c.conn.ReadJSON(&msg)
			if err != nil {
				done <- true
				return
			}

			// Reset read deadline on any message
			if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
				logger.Warning("Failed to reset read deadline for browser client: %v", err)
			}

			// Handle browser requests
			c.handleBrowserMessage(msg)
		}
	}()

	// Send periodic updates and keepalive pings
	for {
		select {
		case <-ticker.C:
			c.sendMetricsUpdate()
		case <-pingTicker.C:
			if !c.sessionStillValid() {
				return // the console reconnects with its current session, if any
			}
			// Send WebSocket protocol-level ping (protected by mutex)
			c.writeMutex.Lock()
			if err := c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
				c.writeMutex.Unlock()
				logger.Warning("Failed to set write deadline for browser client: %v", err)
				continue
			}
			err := c.conn.WriteMessage(websocket.PingMessage, nil)
			c.writeMutex.Unlock()
			if err != nil {
				return
			}
		case <-done:
			return
		}
	}
}

// sessionStillValid checks the session of the handshake again: after a sign-out,
// a revoked session or a disabled account the feed must end as well.
func (c *BrowserClient) sessionStillValid() bool {
	if c.token == "" {
		return true // nothing is sent to this client, or it signed in by message
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	claims, err := c.gateway.ValidateSessionToken(ctx, c.token)
	return err == nil && claims != nil && mayWatchLiveFeed(claims.Role)
}

// handleBrowserMessage processes messages from browser
func (c *BrowserClient) handleBrowserMessage(msg map[string]interface{}) {
	msgType, _ := msg["type"].(string)

	switch msgType {
	case "auth":
		// Handle authentication from message payload
		token, _ := msg["token"].(string)
		if token != "" {
			// Validate JWT token using AuthManager
			if c.gateway.authManager != nil && c.gateway.authManager.authService != nil {
				claims, err := c.gateway.authManager.authService.ValidateToken(context.Background(), token)
				if err == nil && claims != nil && claims.SecurityLevel != securityLevelIntermediate && mayWatchLiveFeed(claims.Role) {
					c.authenticated = true
					c.clientID = claims.Email // Use email as client ID
					c.sendMessage("auth_success", map[string]interface{}{
						"authenticated": true,
						"user":          claims.Email,
						"timestamp":     time.Now(),
					})
					logger.Info("Browser client %s authenticated via WebSocket", claims.Email)
					// Push initial data immediately now that the client is authenticated,
					// rather than waiting for the next periodic metrics tick.
					c.sendStatus()
				} else {
					c.sendMessage("auth_failed", map[string]interface{}{
						"authenticated": false,
						"error":         "Invalid or expired token",
						"timestamp":     time.Now(),
					})
					logger.Info("Browser client authentication failed: %v", err)
				}
			} else {
				c.sendMessage("auth_failed", map[string]interface{}{
					"authenticated": false,
					"error":         "Authentication service not available",
					"timestamp":     time.Now(),
				})
				logger.Info("Browser client authentication failed: authManager not initialized")
			}
		} else {
			c.sendMessage("auth_failed", map[string]interface{}{
				"authenticated": false,
				"error":         "No token provided",
				"timestamp":     time.Now(),
			})
		}
	case "ping":
		// Respond to heartbeat ping with pong - keep connection alive
		c.sendMessage("pong", map[string]interface{}{
			"timestamp": time.Now(),
			"client_id": c.clientID,
		})
	case "subscribe_metrics":
		agentID, _ := msg["agent_id"].(string)
		c.subscribeToMetrics(agentID)
	case "get_status":
		c.sendStatus()
	case "get_agents":
		c.sendAgentList()
	default:
		// logger.Info("Unknown browser message type: %s", msgType)
	}
}

// sendStatus sends current status to browser
func (c *BrowserClient) sendStatus() {
	if !c.authenticated {
		return
	}
	status := c.gateway.GetDashboardStats(context.Background())
	c.sendMessage("status", status)
}

// sendAgentList sends agent list to browser
func (c *BrowserClient) sendAgentList() {
	if !c.authenticated {
		return
	}
	agents := c.gateway.GetConnectedAgents()
	c.sendMessage("agents", agents)
}

// sendMetricsUpdate sends latest metrics to browser
func (c *BrowserClient) sendMetricsUpdate() {
	if !c.authenticated {
		return
	}
	// Send Gateway's own system metrics (with correct structure to avoid nesting)
	c.sendGatewaySystemMetrics()
	c.sendGatewayLatencyMetrics()

	// Get connected agents and their latest metrics
	c.gateway.agentsMutex.RLock()
	defer c.gateway.agentsMutex.RUnlock()

	for agentID, agent := range c.gateway.agents {
		// Send system metrics
		systemMetrics := agent.GetSystemMetrics()
		if len(systemMetrics) > 0 {
			metricsMsg := map[string]interface{}{
				"agent_id":  agentID,
				"location":  agent.Location,
				"timestamp": time.Now(),
				"data":      systemMetrics,
			}
			c.sendMessage("metrics", metricsMsg)
		}

		// Send VPN metrics separately
		vpnMetrics := agent.GetVPNMetrics()
		if len(vpnMetrics) > 0 {
			vpnMsg := map[string]interface{}{
				"agent_id":  agentID,
				"location":  agent.Location,
				"timestamp": time.Now(),
				"data":      vpnMetrics,
			}
			c.sendMessage("metrics", vpnMsg)
		}
	}
}

// subscribeToMetrics subscribes browser to agent metrics
func (c *BrowserClient) subscribeToMetrics(agentID string) {
	// TODO: Implement real-time metrics subscription
	// logger.Info("Browser subscribed to metrics for agent: %s", agentID)
}

// sendGatewaySystemMetrics sends Gateway's own system metrics
func (c *BrowserClient) sendGatewaySystemMetrics() {
	if c.gateway.systemMetricsChecker == nil {
		return
	}

	// Get Gateway's current system metrics
	systemMetrics := c.gateway.systemMetricsChecker.GetCurrentMetrics()
	if systemMetrics != nil {
		agentID, location := c.gatewayIdentity()
		metricsMsg := map[string]interface{}{
			"agent_id":        agentID,
			"location":        location,
			"timestamp":       time.Now(),
			"metric_type":     "system",
			"metric_category": "system_metrics",
			"data":            systemMetrics,
		}
		c.sendMessage("metrics", metricsMsg)
	}
}

// gatewayIdentity returns the gateway host's own metrics identity — the system
// agent id and hostname — derived dynamically instead of hardcoded dev values.
func (c *BrowserClient) gatewayIdentity() (agentID, location string) {
	location, _ = os.Hostname()
	agentID = location
	if c.gateway != nil && c.gateway.systemAgentManager != nil {
		if id := c.gateway.systemAgentManager.GetSystemAgentID(); id != "" {
			agentID = id
		}
	}
	return agentID, location
}

// sendGatewayLatencyMetrics sends Gateway's own latency metrics
func (c *BrowserClient) sendGatewayLatencyMetrics() {
	if c.gateway.latencyMonitor == nil {
		return
	}

	// Get Gateway's latency data
	latencyData := c.gateway.latencyMonitor.GetLatencyData()
	if len(latencyData) > 0 {

		// Format as system metrics with external_latency
		latencyMetrics := map[string]interface{}{
			"external_latency": latencyData,
		}

		agentID, location := c.gatewayIdentity()
		metricsMsg := map[string]interface{}{
			"agent_id":        agentID,
			"location":        location,
			"timestamp":       time.Now(),
			"metric_type":     "system",
			"metric_category": "system_metrics",
			"data":            latencyMetrics,
		}
		// Latency metrics sent to browser
		c.sendMessage("metrics", metricsMsg)
	}
}

// sendMessage sends a message to browser
func (c *BrowserClient) sendMessage(msgType string, data interface{}) {
	msg := map[string]interface{}{
		"type":      msgType,
		"timestamp": time.Now(),
		"data":      data,
	}

	// Protect against concurrent writes to the same WebSocket connection
	c.writeMutex.Lock()
	defer c.writeMutex.Unlock()

	// Set write deadline to prevent hanging
	if err := c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
		logger.Warning("Failed to set write deadline for browser client: %v", err)
	}

	if err := c.conn.WriteJSON(msg); err != nil {
		if websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
			// Connection already closed - this is normal during shutdown
			return
		}
		// Log unexpected write errors
		// logger.Info("Failed to send %s message to browser client %s: %v", msgType, c.clientID, err)
	}
}
