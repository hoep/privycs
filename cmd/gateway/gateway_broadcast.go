package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/websocket"
)

// registerBrowserClient registers a browser client for broadcasts
func (g *Gateway) registerBrowserClient(client *BrowserClient) {
	g.browserClientsMutex.Lock()
	defer g.browserClientsMutex.Unlock()

	g.browserClients[client] = true

	// Update connected agents count in SystemMetricsChecker
	if g.systemMetricsChecker != nil {
		g.systemMetricsChecker.UpdateConnectedAgents(len(g.agents))
	}
}

// unregisterBrowserClient removes a browser client from broadcasts
func (g *Gateway) unregisterBrowserClient(client *BrowserClient) {
	g.browserClientsMutex.Lock()
	defer g.browserClientsMutex.Unlock()

	delete(g.browserClients, client)
}

// BroadcastToFrontendClients sends a message to all connected browser clients
// NON-BLOCKING: Does not wait for all clients to receive the message
// This prevents slow clients from blocking the metrics flow under high CPU load
func (g *Gateway) BroadcastToFrontendClients(message map[string]interface{}) {
	g.browserClientsMutex.RLock()
	clients := make([]*BrowserClient, 0, len(g.browserClients))
	for client := range g.browserClients {
		clients = append(clients, client)
	}
	g.browserClientsMutex.RUnlock()

	// NON-BLOCKING: Send to all clients concurrently without waiting
	// Each client has its own writeMutex and write deadline for protection
	for _, client := range clients {
		go func(c *BrowserClient) {
			c.SendMessage(message)
		}(client)
	}
}

// SendMessage sends a message to the browser client
func (c *BrowserClient) SendMessage(message map[string]interface{}) {
	// Do not push broadcast data (metrics, logs, security events) to a client that
	// has not authenticated via the auth-token cookie or the in-band auth message.
	// This is the single choke point for every hub broadcast to browser clients.
	if !c.authenticated {
		return
	}

	// Protect against concurrent writes to the same WebSocket connection
	c.writeMutex.Lock()
	defer c.writeMutex.Unlock()

	// Set write deadline to prevent hanging (10 second timeout)
	if err := c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
		// Connection might already be closed, skip this client
		return
	}

	if err := c.conn.WriteJSON(message); err != nil {
		// Only log non-close errors
		if !websocket.IsCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
			logger.Info("Failed to send message to browser client: %v", err)
		}
		// Don't call unregisterBrowserClient here to avoid potential deadlock
		// The client will be cleaned up when the connection handler exits
	}
}
