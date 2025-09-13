package main

import (
	"log"
	"sync"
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

	log.Printf("Browser client registered, total clients: %d", len(g.browserClients))
}

// unregisterBrowserClient removes a browser client from broadcasts
func (g *Gateway) unregisterBrowserClient(client *BrowserClient) {
	g.browserClientsMutex.Lock()
	defer g.browserClientsMutex.Unlock()

	delete(g.browserClients, client)
	log.Printf("Browser client unregistered, remaining clients: %d", len(g.browserClients))
}

// BroadcastToFrontendClients sends a message to all connected browser clients
func (g *Gateway) BroadcastToFrontendClients(message map[string]interface{}) {
	g.browserClientsMutex.RLock()
	clients := make([]*BrowserClient, 0, len(g.browserClients))
	for client := range g.browserClients {
		clients = append(clients, client)
	}
	g.browserClientsMutex.RUnlock()

	// Send to all clients concurrently
	var wg sync.WaitGroup
	for _, client := range clients {
		wg.Add(1)
		go func(c *BrowserClient) {
			defer wg.Done()
			c.SendMessage(message)
		}(client)
	}
	wg.Wait()

	if len(clients) > 0 {
		log.Printf("Broadcasted message to %d frontend clients", len(clients))
	}
}

// SendMessage sends a message to the browser client
func (c *BrowserClient) SendMessage(message map[string]interface{}) {
	if err := c.conn.WriteJSON(message); err != nil {
		log.Printf("Failed to send message to browser client: %v", err)
		// Remove client on error
		c.gateway.unregisterBrowserClient(c)
	}
}
