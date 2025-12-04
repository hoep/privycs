package main

import (
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// BrowserClient handles WebSocket connections from frontend browsers
type BrowserClient struct {
	conn          *websocket.Conn
	gateway       *Gateway
	authenticated bool
	clientID      string
	writeMutex    sync.Mutex // Protects concurrent writes to WebSocket
}

// HandleBrowserWebSocket handles WebSocket connections from browsers
func (g *Gateway) HandleBrowserWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {

		return
	}

	defer func() {
		if err := conn.Close(); err != nil {
			// Failed to close conn
		}
	}()

	client := &BrowserClient{
		conn:     conn,
		gateway:  g,
		clientID: r.Header.Get("X-Client-Id"),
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
		log.Printf("Warning: Failed to set initial read deadline for browser client: %v", err)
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
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					// log.Printf("Browser WebSocket error: %v", err)
				}
				done <- true
				return
			}

			// Reset read deadline on any message
			if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
				log.Printf("Warning: Failed to reset read deadline for browser client: %v", err)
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
			// Send WebSocket protocol-level ping
			if err := c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
				log.Printf("Warning: Failed to set write deadline for browser client: %v", err)
			}
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-done:
			return
		}
	}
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
				claims, err := c.gateway.authManager.authService.ValidateToken(token)
				if err == nil && claims != nil {
					c.authenticated = true
					c.clientID = claims.Email // Use email as client ID
					c.sendMessage("auth_success", map[string]interface{}{
						"authenticated": true,
						"user":          claims.Email,
						"timestamp":     time.Now(),
					})
					log.Printf("Browser client %s authenticated via WebSocket", claims.Email)
				} else {
					c.sendMessage("auth_failed", map[string]interface{}{
						"authenticated": false,
						"error":         "Invalid or expired token",
						"timestamp":     time.Now(),
					})
					log.Printf("Browser client authentication failed: %v", err)
				}
			} else {
				c.sendMessage("auth_failed", map[string]interface{}{
					"authenticated": false,
					"error":         "Authentication service not available",
					"timestamp":     time.Now(),
				})
				log.Printf("Browser client authentication failed: authManager not initialized")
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
		// log.Printf("Unknown browser message type: %s", msgType)
	}
}

// sendStatus sends current status to browser
func (c *BrowserClient) sendStatus() {
	status := c.gateway.GetDashboardStats()
	c.sendMessage("status", status)
}

// sendAgentList sends agent list to browser
func (c *BrowserClient) sendAgentList() {
	agents := c.gateway.GetConnectedAgents()
	c.sendMessage("agents", agents)
}

// sendMetricsUpdate sends latest metrics to browser
func (c *BrowserClient) sendMetricsUpdate() {
	// Send Gateway's own system metrics (with correct structure to avoid nesting)
	c.sendGatewaySystemMetrics()
	c.sendGatewayLatencyMetrics()

	// Get connected agents and their latest metrics
	c.gateway.agentsMutex.RLock()
	defer c.gateway.agentsMutex.RUnlock()

	for agentID, agent := range c.gateway.agents {
		// Send system metrics
		systemMetrics := agent.GetSystemMetrics()
		if systemMetrics != nil && len(systemMetrics) > 0 {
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
		if vpnMetrics != nil && len(vpnMetrics) > 0 {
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
	// log.Printf("Browser subscribed to metrics for agent: %s", agentID)
}

// sendGatewaySystemMetrics sends Gateway's own system metrics
func (c *BrowserClient) sendGatewaySystemMetrics() {
	if c.gateway.systemMetricsChecker == nil {
		return
	}

	// Get Gateway's current system metrics
	systemMetrics := c.gateway.systemMetricsChecker.GetCurrentMetrics()
	if systemMetrics != nil {
		// CRITICAL: Don't nest systemMetrics under "data" - sendMessage() already wraps it
		// Merge systemMetrics fields directly into message to avoid data.data nesting
		metricsMsg := map[string]interface{}{
			"agent_id":        "privycs-server",
			"location":        "privycs-dev",
			"timestamp":       time.Now(),
			"metric_type":     "system",
			"metric_category": "system_metrics",
			"source":          "system_metrics_checker",
		}
		// Merge all systemMetrics fields directly (avoid nesting)
		for k, v := range systemMetrics {
			metricsMsg[k] = v
		}
		// System metrics sent to browser
		c.sendMessage("metrics", metricsMsg)
	}
}

// sendGatewayLatencyMetrics sends Gateway's own latency metrics
func (c *BrowserClient) sendGatewayLatencyMetrics() {
	if c.gateway.latencyMonitor == nil {
		return
	}

	// Get Gateway's latency data
	latencyData := c.gateway.latencyMonitor.GetLatencyData()
	if latencyData != nil && len(latencyData) > 0 {

		// Format as system metrics with external_latency
		latencyMetrics := map[string]interface{}{
			"external_latency": latencyData,
		}

		metricsMsg := map[string]interface{}{
			"agent_id":        "privycs-server",
			"location":        "privycs-dev",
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
		log.Printf("Warning: Failed to set write deadline for browser client: %v", err)
	}

	if err := c.conn.WriteJSON(msg); err != nil {
		if websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
			// Connection already closed - this is normal during shutdown
			return
		}
		// Log unexpected write errors
		// log.Printf("Failed to send %s message to browser client %s: %v", msgType, c.clientID, err)
	}
}
