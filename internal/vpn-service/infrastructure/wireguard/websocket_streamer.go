package wireguard

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketStreamer handles real-time statistics streaming via WebSocket
type WebSocketStreamer struct {
	upgrader            websocket.Upgrader
	statisticsCollector *StatisticsCollector
	clients             map[*websocket.Conn]*Client
	clientsMux          sync.RWMutex
	updateInterval      time.Duration
	ctx                 context.Context
	cancel              context.CancelFunc
}

// Client represents a connected WebSocket client
type Client struct {
	conn             *websocket.Conn
	interfaceName    string
	subscriptions    []string
	lastPingSent     time.Time
	lastPongReceived time.Time
	authenticated    bool
}

// StatisticsMessage represents a message sent to WebSocket clients
type StatisticsMessage struct {
	Type      string                          `json:"type"`
	Timestamp time.Time                       `json:"timestamp"`
	Interface string                          `json:"interface,omitempty"`
	Data      *InterfaceStatistics            `json:"data,omitempty"`
	AllData   map[string]*InterfaceStatistics `json:"all_data,omitempty"`
	Error     string                          `json:"error,omitempty"`
}

// ClientMessage represents messages received from WebSocket clients
type ClientMessage struct {
	Type      string   `json:"type"`
	Interface string   `json:"interface,omitempty"`
	Subscribe []string `json:"subscribe,omitempty"`
	Token     string   `json:"token,omitempty"`
}

// NewWebSocketStreamer creates a new WebSocket streamer
func NewWebSocketStreamer(statisticsCollector *StatisticsCollector, updateInterval time.Duration) *WebSocketStreamer {
	ctx, cancel := context.WithCancel(context.Background())

	return &WebSocketStreamer{
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				// In production, implement proper CORS checking
				return true
			},
		},
		statisticsCollector: statisticsCollector,
		clients:             make(map[*websocket.Conn]*Client),
		updateInterval:      updateInterval,
		ctx:                 ctx,
		cancel:              cancel,
	}
}

// HandleWebSocket handles WebSocket connections
func (ws *WebSocketStreamer) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := ws.createClient(conn)
	ws.registerClient(conn, client)
	defer ws.cleanupClient(conn)

	ws.setupClientHandlers(conn, client)
	go ws.pingRoutine(client)

	ws.handleClientMessages(client)
}

// createClient creates a new WebSocket client
func (ws *WebSocketStreamer) createClient(conn *websocket.Conn) *Client {
	return &Client{
		conn:             conn,
		subscriptions:    make([]string, 0),
		lastPingSent:     time.Now(),
		lastPongReceived: time.Now(),
		authenticated:    false, // In production, require authentication
	}
}

// registerClient adds client to the connections map
func (ws *WebSocketStreamer) registerClient(conn *websocket.Conn, client *Client) {
	ws.clientsMux.Lock()
	ws.clients[conn] = client
	ws.clientsMux.Unlock()
}

// cleanupClient removes client and closes connection
func (ws *WebSocketStreamer) cleanupClient(conn *websocket.Conn) {
	ws.clientsMux.Lock()
	delete(ws.clients, conn)
	ws.clientsMux.Unlock()
	_ = conn.Close()
}

// setupClientHandlers configures WebSocket event handlers.
// Safe to call with a nil conn (handlers are then a no-op for that client).
func (ws *WebSocketStreamer) setupClientHandlers(conn *websocket.Conn, client *Client) {
	if conn == nil {
		return
	}
	conn.SetPongHandler(func(appData string) error {
		client.lastPongReceived = time.Now()
		return nil
	})
}

// handleClientMessages processes incoming WebSocket messages
func (ws *WebSocketStreamer) handleClientMessages(client *Client) {
	for {
		select {
		case <-ws.ctx.Done():
			return
		default:
			var msg ClientMessage
			err := client.conn.ReadJSON(&msg)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("WebSocket error: %v", err)
				}
				return
			}

			if err := ws.handleClientMessage(client, &msg); err != nil {
				log.Printf("Error handling client message: %v", err)
				_ = ws.sendError(client, err.Error())
			}
		}
	}
}

// handleClientMessage processes messages from WebSocket clients
func (ws *WebSocketStreamer) handleClientMessage(client *Client, msg *ClientMessage) error {
	switch msg.Type {
	case "authenticate":
		// In production, validate the token
		if msg.Token != "" {
			client.authenticated = true
			return ws.sendMessage(client, &StatisticsMessage{
				Type:      "auth_success",
				Timestamp: time.Now(),
			})
		}
		return fmt.Errorf("authentication failed")

	case "subscribe_interface":
		if msg.Interface == "" {
			return fmt.Errorf("interface name required for subscription")
		}
		client.interfaceName = msg.Interface
		client.subscriptions = append(client.subscriptions, msg.Interface)
		return ws.sendMessage(client, &StatisticsMessage{
			Type:      "subscribed",
			Timestamp: time.Now(),
			Interface: msg.Interface,
		})

	case "subscribe_all":
		client.subscriptions = []string{"all"}
		return ws.sendMessage(client, &StatisticsMessage{
			Type:      "subscribed_all",
			Timestamp: time.Now(),
		})

	case "unsubscribe":
		client.subscriptions = make([]string, 0)
		client.interfaceName = ""
		return ws.sendMessage(client, &StatisticsMessage{
			Type:      "unsubscribed",
			Timestamp: time.Now(),
		})

	case "get_current_stats":
		return ws.sendCurrentStats(client, msg.Interface)

	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

// sendCurrentStats sends current statistics for requested interface
func (ws *WebSocketStreamer) sendCurrentStats(client *Client, interfaceName string) error {
	if interfaceName != "" {
		// Send specific interface statistics
		stats, err := ws.statisticsCollector.CollectInterfaceStatistics(interfaceName)
		if err != nil {
			return ws.sendError(client, fmt.Sprintf("Failed to collect stats for %s: %v", interfaceName, err))
		}
		return ws.sendMessage(client, &StatisticsMessage{
			Type:      "interface_stats",
			Timestamp: time.Now(),
			Interface: interfaceName,
			Data:      stats,
		})
	} else {
		// Send all interfaces statistics
		allStats, err := ws.statisticsCollector.CollectAllStatistics()
		if err != nil {
			return ws.sendError(client, fmt.Sprintf("Failed to collect all stats: %v", err))
		}
		return ws.sendMessage(client, &StatisticsMessage{
			Type:      "all_stats",
			Timestamp: time.Now(),
			AllData:   allStats,
		})
	}
}

// sendMessage sends a message to a WebSocket client
func (ws *WebSocketStreamer) sendMessage(client *Client, msg *StatisticsMessage) error {
	if client.conn == nil {
		// For testing purposes, return nil when no connection exists
		return nil
	}
	return client.conn.WriteJSON(msg)
}

// sendError sends an error message to a WebSocket client
func (ws *WebSocketStreamer) sendError(client *Client, errorMsg string) error {
	return ws.sendMessage(client, &StatisticsMessage{
		Type:      "error",
		Timestamp: time.Now(),
		Error:     errorMsg,
	})
}

// StartStreaming starts the real-time statistics streaming
func (ws *WebSocketStreamer) StartStreaming() {
	ticker := time.NewTicker(ws.updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ws.ctx.Done():
			return
		case <-ticker.C:
			ws.broadcastStatistics()
		}
	}
}

// broadcastStatistics broadcasts statistics to all subscribed clients
func (ws *WebSocketStreamer) broadcastStatistics() {
	ws.clientsMux.RLock()
	clients := make([]*Client, 0, len(ws.clients))
	for _, client := range ws.clients {
		clients = append(clients, client)
	}
	ws.clientsMux.RUnlock()

	for _, client := range clients {
		if !client.authenticated {
			continue // Skip unauthenticated clients
		}

		for _, subscription := range client.subscriptions {
			if subscription == "all" {
				ws.sendAllStatistics(client)
			} else {
				ws.sendInterfaceStatistics(client, subscription)
			}
		}
	}
}

// sendInterfaceStatistics sends statistics for a specific interface
func (ws *WebSocketStreamer) sendInterfaceStatistics(client *Client, interfaceName string) {
	stats, err := ws.statisticsCollector.CollectInterfaceStatistics(interfaceName)
	if err != nil {
		_ = ws.sendError(client, fmt.Sprintf("Failed to collect stats for %s: %v", interfaceName, err))
		return
	}

	msg := &StatisticsMessage{
		Type:      "interface_update",
		Timestamp: time.Now(),
		Interface: interfaceName,
		Data:      stats,
	}

	if err := ws.sendMessage(client, msg); err != nil {
		log.Printf("Failed to send message to client: %v", err)
		// Client will be cleaned up by connection handler
	}
}

// sendAllStatistics sends statistics for all interfaces
func (ws *WebSocketStreamer) sendAllStatistics(client *Client) {
	allStats, err := ws.statisticsCollector.CollectAllStatistics()
	if err != nil {
		_ = ws.sendError(client, fmt.Sprintf("Failed to collect all stats: %v", err))
		return
	}

	msg := &StatisticsMessage{
		Type:      "all_update",
		Timestamp: time.Now(),
		AllData:   allStats,
	}

	if err := ws.sendMessage(client, msg); err != nil {
		log.Printf("Failed to send message to client: %v", err)
		// Client will be cleaned up by connection handler
	}
}

// pingRoutine sends periodic ping messages to keep connections alive
func (ws *WebSocketStreamer) pingRoutine(client *Client) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ws.ctx.Done():
			return
		case <-ticker.C:
			// Check if client is still responsive
			if time.Since(client.lastPongReceived) > 60*time.Second {
				log.Printf("Client unresponsive, closing connection")
				_ = client.conn.Close()
				return
			}

			// Send ping
			if err := client.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("Failed to send ping: %v", err)
				return
			}
			client.lastPingSent = time.Now()
		}
	}
}

// Stop stops the WebSocket streamer
func (ws *WebSocketStreamer) Stop() {
	ws.cancel()

	// Close all client connections
	ws.clientsMux.Lock()
	for conn := range ws.clients {
		if conn != nil {
			_ = conn.Close()
		}
	}
	ws.clients = make(map[*websocket.Conn]*Client)
	ws.clientsMux.Unlock()
}

// GetConnectedClientCount returns the number of connected clients
func (ws *WebSocketStreamer) GetConnectedClientCount() int {
	ws.clientsMux.RLock()
	defer ws.clientsMux.RUnlock()
	return len(ws.clients)
}

// GetClientSubscriptions returns information about client subscriptions
func (ws *WebSocketStreamer) GetClientSubscriptions() map[string][]string {
	ws.clientsMux.RLock()
	defer ws.clientsMux.RUnlock()

	subscriptions := make(map[string][]string)
	counter := 0
	for _, client := range ws.clients {
		clientID := fmt.Sprintf("client_%d", counter)
		subscriptions[clientID] = client.subscriptions
		counter++
	}

	return subscriptions
}

// BroadcastMessage broadcasts a custom message to all connected clients
func (ws *WebSocketStreamer) BroadcastMessage(msgType string, data interface{}) {
	msg := &StatisticsMessage{
		Type:      msgType,
		Timestamp: time.Now(),
		Data:      data.(*InterfaceStatistics),
	}

	ws.clientsMux.RLock()
	clients := make([]*Client, 0, len(ws.clients))
	for _, client := range ws.clients {
		if client.authenticated {
			clients = append(clients, client)
		}
	}
	ws.clientsMux.RUnlock()

	for _, client := range clients {
		if err := ws.sendMessage(client, msg); err != nil {
			log.Printf("Failed to broadcast message to client: %v", err)
		}
	}
}
