package vpn

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/websocket"
)

// NewMetricsWebSocketService creates a new WebSocket metrics service
func NewMetricsWebSocketService(agentVPN *AgentVPNManager, dbConnString, agentID string, port int) (*MetricsWebSocketService, error) {
	ctx, cancel := context.WithCancel(context.Background())

	// Use default port if not specified
	if port == 0 {
		port = 8081
	}

	service := &MetricsWebSocketService{
		agentVPN:   agentVPN,
		clients:    make(map[*websocket.Conn]*MetricsClient),
		broadcast:  make(chan []byte, 256),
		register:   make(chan *MetricsClient),
		unregister: make(chan *MetricsClient),
		ctx:        ctx,
		cancel:     cancel,
		agentID:    agentID,
		port:       port,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}

	// Initialize database connection if provided
	if dbConnString != "" {
		if err := service.initDatabase(dbConnString); err != nil {
			log.Printf("Warning: Failed to initialize database: %v", err)
		}
	}

	log.Printf("MetricsWebSocketService initialized for agent %s", agentID)
	return service, nil
}

// Start starts the WebSocket service and metrics collection
func (ws *MetricsWebSocketService) Start() {
	log.Printf("Starting WebSocket metrics service on port %d...", ws.port)

	// Start metrics collection timer
	ws.metricsTimer = time.NewTicker(2 * time.Second)

	// Start WebSocket hub
	go ws.runHub()

	// Start metrics collection
	go ws.collectMetrics()

	// Create isolated mux to avoid global conflicts
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/metrics", ws.handleWebSocketConnection)

	// Start HTTP server with isolated mux
	ws.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", ws.port),
		Handler: mux,
	}

	go func() {
		if err := ws.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("WebSocket server error: %v", err)
		}
	}()

	log.Printf("WebSocket metrics service started successfully on port %d", ws.port)
}

// Stop stops the WebSocket service
func (ws *MetricsWebSocketService) Stop() {
	log.Printf("Stopping WebSocket metrics service...")

	if ws.metricsTimer != nil {
		ws.metricsTimer.Stop()
	}

	// Shutdown HTTP server gracefully
	if ws.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := ws.server.Shutdown(ctx); err != nil {
			log.Printf("Error shutting down WebSocket server: %v", err)
		}
	}

	ws.cancel()

	ws.mutex.Lock()
	for conn := range ws.clients {
		conn.Close()
	}
	ws.clients = make(map[*websocket.Conn]*MetricsClient)
	ws.mutex.Unlock()

	if ws.db != nil {
		ws.db.Close()
	}

	log.Printf("WebSocket metrics service stopped")
}

// runHub manages WebSocket client connections
func (ws *MetricsWebSocketService) runHub() {
	for {
		select {
		case client := <-ws.register:
			ws.mutex.Lock()
			ws.clients[client.conn] = client
			ws.mutex.Unlock()
			log.Printf("WebSocket client connected (total: %d)", len(ws.clients))

		case client := <-ws.unregister:
			ws.mutex.Lock()
			if _, ok := ws.clients[client.conn]; ok {
				delete(ws.clients, client.conn)
				close(client.send)
			}
			ws.mutex.Unlock()
			log.Printf("WebSocket client disconnected (remaining: %d)", len(ws.clients))

		case message := <-ws.broadcast:
			ws.mutex.RLock()
			for conn, client := range ws.clients {
				select {
				case client.send <- message:
				default:
					delete(ws.clients, conn)
					close(client.send)
				}
			}
			ws.mutex.RUnlock()

		case <-ws.ctx.Done():
			return
		}
	}
}

// handleWebSocketConnection handles new WebSocket connections
func (ws *MetricsWebSocketService) handleWebSocketConnection(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &MetricsClient{
		conn: conn,
		send: make(chan []byte, 256),
		hub:  ws,
	}

	ws.register <- client

	go client.writePump()
	go client.readPump()
}

// collectMetrics periodically collects and broadcasts metrics
func (ws *MetricsWebSocketService) collectMetrics() {
	for {
		select {
		case <-ws.metricsTimer.C:
			metrics := ws.getSystemMetrics()
			message := MetricsMessage{
				Type:      "system_metrics",
				Timestamp: time.Now(),
				AgentID:   ws.agentID,
				Location:  ws.getAgentLocation(),
				Data: map[string]interface{}{
					"system": metrics,
				},
			}

			// DEBUG: Log VPN interface data being sent
			if len(metrics.VPN.Interfaces) > 0 {
				for _, iface := range metrics.VPN.Interfaces {
					log.Printf("DEBUG: Sending VPN Interface %s - Connected: %d, Total: %d", 
						iface.Name, iface.ConnectedPeers, iface.TotalPeers)
				}
			}

			messageBytes, err := json.Marshal(message)
			if err != nil {
				log.Printf("Error marshaling metrics: %v", err)
				continue
			}

			select {
			case ws.broadcast <- messageBytes:
			default:
				log.Printf("Broadcast channel full, dropping metrics message")
			}

		case <-ws.ctx.Done():
			return
		}
	}
}

// getAgentLocation returns the agent location (hostname-based)
func (ws *MetricsWebSocketService) getAgentLocation() string {
	if hostname, err := os.Hostname(); err == nil {
		return fmt.Sprintf("Agent-%s", hostname)
	}
	return fmt.Sprintf("Agent-%s", ws.agentID[:8])
}

// writePump pumps messages from the hub to the WebSocket connection
func (c *MetricsClient) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to current message
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *MetricsClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(512)
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming messages (ping/pong, etc.)
		var msgData map[string]interface{}
		if err := json.Unmarshal(message, &msgData); err == nil {
			if msgType, ok := msgData["type"].(string); ok && msgType == "ping" {
				response := map[string]interface{}{
					"type":      "pong",
					"timestamp": time.Now(),
				}
				if responseBytes, err := json.Marshal(response); err == nil {
					select {
					case c.send <- responseBytes:
					default:
						close(c.send)
						return
					}
				}
			}
		}
	}
}
