package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// BrowserClient handles WebSocket connections from frontend browsers
type BrowserClient struct {
	conn          *websocket.Conn
	gateway       *Gateway
	authenticated bool
	clientID      string
}

// HandleBrowserWebSocket handles WebSocket connections from browsers
func (g *Gateway) HandleBrowserWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("DEBUG: Failed to upgrade browser WebSocket connection: %v", err)
		return
	}
	log.Printf("DEBUG: Browser WebSocket connection established from %s to %s", r.RemoteAddr, r.URL.Path)
	defer conn.Close()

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
	// Send initial status
	c.sendStatus()

	// Start periodic updates - more frequent to avoid UI fallback
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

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

			// Handle browser requests
			c.handleBrowserMessage(msg)
		}
	}()

	// Send periodic updates
	for {
		select {
		case <-ticker.C:
			c.sendMetricsUpdate()
		case <-done:
			return
		}
	}
}

// handleBrowserMessage processes messages from browser
func (c *BrowserClient) handleBrowserMessage(msg map[string]interface{}) {
	msgType, _ := msg["type"].(string)

	switch msgType {
	case "ping":
		// Respond to heartbeat ping with pong
		c.sendMessage("pong", map[string]interface{}{"timestamp": time.Now()})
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
	// FIRST: Send Gateway's own system metrics (from SystemMetricsChecker)
	c.sendGatewaySystemMetrics()
	
	// SECOND: Send Gateway's own latency metrics (from LatencyMonitor)
	c.sendGatewayLatencyMetrics()
	
	// THIRD: Get connected agents and their latest metrics
	c.gateway.agentsMutex.RLock()
	defer c.gateway.agentsMutex.RUnlock()

	// log.Printf("DEBUG: sendMetricsUpdate - checking %d agents", len(c.gateway.agents))

	for agentID, agent := range c.gateway.agents {
		// Send system metrics
		systemMetrics := agent.GetSystemMetrics()
		if systemMetrics != nil && len(systemMetrics) > 0 {
			// log.Printf("DEBUG: Sending system metrics for agent %s", agentID)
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
			// log.Printf("DEBUG: Sending VPN metrics for agent %s: %+v", agentID, vpnMetrics)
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
		metricsMsg := map[string]interface{}{
			"agent_id":      "privycs-server",
			"location":      "privycs-dev", 
			"timestamp":     time.Now(),
			"metric_type":   "system",
			"metric_category": "system_metrics",
			"data":          systemMetrics,
		}
		log.Printf("DEBUG: Sending Gateway system metrics to browser: %+v", systemMetrics)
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
			"agent_id":      "privycs-server",
			"location":      "privycs-dev",
			"timestamp":     time.Now(),
			"metric_type":   "system", 
			"metric_category": "system_metrics",
			"data":          latencyMetrics,
		}
		log.Printf("DEBUG: Sending Gateway latency metrics to browser: %d providers", len(latencyData))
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

	// log.Printf("DEBUG: Attempting to send message to browser - Type: %s, Data: %+v", msgType, data)

	if err := c.conn.WriteJSON(msg); err != nil {
		// log.Printf("Failed to send message to browser: %v", err)
	} else {
		// log.Printf("DEBUG: Successfully sent %s message to browser", msgType)
	}
}
