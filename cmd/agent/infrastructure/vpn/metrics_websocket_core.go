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
	"github.com/hoep/privycs/pkg/logger"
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

	return service, nil
}

// Start starts the WebSocket service and metrics collection
func (ws *MetricsWebSocketService) Start() {

	// Start metrics collection timer
	ws.metricsTimer = time.NewTicker(2 * time.Second)

	// Start WebSocket hub
	go ws.runHub()

	// Start metrics collection
	go ws.collectMetrics()

	// Create isolated mux to avoid global conflicts
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/metrics", ws.handleWebSocketConnection)

	// G112: Add HTTP server timeouts for security
	ws.server = &http.Server{
		Addr:              fmt.Sprintf(":%d", ws.port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	go func() {
		if err := ws.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("WebSocket server error: %v", err)
		}
	}()
}

// Stop stops the WebSocket service
func (ws *MetricsWebSocketService) Stop() {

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
		if err := conn.Close(); err != nil {
			logger.Warning("Failed to close WebSocket connection during shutdown: %v", err)
		}
	}
	ws.clients = make(map[*websocket.Conn]*MetricsClient)
	ws.mutex.Unlock()

	if ws.db != nil {
		if err := ws.db.Close(); err != nil {
			logger.Warning("Failed to close database connection during shutdown: %v", err)
		}
	}
}

// runHub manages WebSocket client connections
func (ws *MetricsWebSocketService) runHub() {
	for {
		select {
		case client := <-ws.register:
			ws.mutex.Lock()
			ws.clients[client.conn] = client
			ws.mutex.Unlock()

		case client := <-ws.unregister:
			ws.mutex.Lock()
			if _, ok := ws.clients[client.conn]; ok {
				delete(ws.clients, client.conn)
				close(client.send)
			}
			ws.mutex.Unlock()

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
		// log.Printf("WebSocket upgrade error: %v", err)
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
				Type:      "metrics",
				Timestamp: time.Now(),
				AgentID:   ws.agentID,
				Location:  ws.getAgentLocation(),
				Data: map[string]interface{}{
					"system": metrics,
				},
			}

			// DEBUG: Log VPN interface data being sent
			if len(metrics.VPN.Interfaces) > 0 {
				for range metrics.VPN.Interfaces {
					//	iface.Name, iface.ConnectedPeers, iface.TotalPeers)
				}
			}

			messageBytes, err := json.Marshal(message)
			if err != nil {
				// log.Printf("Error marshaling metrics: %v", err)
				continue
			}

			select {
			case ws.broadcast <- messageBytes:
			default:
				// log.Printf("Broadcast channel full, dropping metrics message")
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
		if err := c.conn.Close(); err != nil {
			logger.Debug("Failed to close WebSocket connection in writePump cleanup: %v", err)
		}
	}()

	for {
		select {
		case message, ok := <-c.send:
			if err := c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
				logger.Debug("Failed to set write deadline: %v", err)
				return
			}

			if !ok {
				// Hub closed the channel
				if err := c.conn.WriteMessage(websocket.CloseMessage, []byte{}); err != nil {
					logger.Debug("Failed to send close message: %v", err)
				}
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				logger.Debug("Failed to get next writer: %v", err)
				return
			}

			if _, err := w.Write(message); err != nil {
				logger.Debug("Failed to write message: %v", err)
				return
			}

			// Add queued messages to current message
			n := len(c.send)
			for i := 0; i < n; i++ {
				if _, err := w.Write([]byte{'\n'}); err != nil {
					logger.Debug("Failed to write newline separator: %v", err)
					return
				}
				if _, err := w.Write(<-c.send); err != nil {
					logger.Debug("Failed to write queued message: %v", err)
					return
				}
			}

			if err := w.Close(); err != nil {
				logger.Debug("Failed to close writer: %v", err)
				return
			}

		case <-ticker.C:
			if err := c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
				logger.Debug("Failed to set ping write deadline: %v", err)
				return
			}
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				logger.Debug("Failed to send ping message: %v", err)
				return
			}
		}
	}
}

// readPump pumps messages from the WebSocket connection to the hub
func (c *MetricsClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		if err := c.conn.Close(); err != nil {
			logger.Debug("Failed to close WebSocket connection in readPump cleanup: %v", err)
		}
	}()

	c.conn.SetReadLimit(512)
	if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
		logger.Debug("Failed to set initial read deadline: %v", err)
		return
	}

	c.conn.SetPongHandler(func(string) error {
		if err := c.conn.SetReadDeadline(time.Now().Add(60 * time.Second)); err != nil {
			logger.Debug("Failed to set read deadline in pong handler: %v", err)
			return err
		}
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				// log.Printf("WebSocket error: %v", err)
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
