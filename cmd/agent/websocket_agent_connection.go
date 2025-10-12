package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
)

// connect establishes WebSocket connection to gateway
func (w *WebSocketAgent) connect() error {
	// Prevent concurrent connection attempts
	w.connectMutex.Lock()
	defer w.connectMutex.Unlock()

	log.Printf("DEBUG: connect() STARTING - URL: %s", w.config.GatewayURL)

	// Parse URL
	u, err := url.Parse(w.config.GatewayURL)
	if err != nil {
		log.Printf("DEBUG: connect() FAILED - invalid URL: %v", err)
		return fmt.Errorf("invalid gateway URL: %w", err)
	}

	// Configure TLS
	tlsConfig := &tls.Config{
		InsecureSkipVerify: w.config.SkipTLSVerify, // #nosec G402 - User-configurable for internal gateways
		MinVersion:         tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_AES_128_GCM_SHA256,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	// Create dialer with TLS config
	dialer := &websocket.Dialer{
		TLSClientConfig:  tlsConfig,
		HandshakeTimeout: 45 * time.Second,
	}

	log.Printf("DEBUG: connect() - Dialing WebSocket...")
	// Connect to gateway
	conn, _, err := dialer.Dial(u.String(), nil)
	if err != nil {
		log.Printf("DEBUG: connect() FAILED - Dial error: %v", err)
		return fmt.Errorf("failed to connect to gateway: %w", err)
	}

	log.Printf("DEBUG: connect() - WebSocket connected, setting conn...")
	w.mutex.Lock()
	w.conn = conn
	w.mutex.Unlock()

	log.Println("DEBUG: connect() - Sending authentication...")

	// Send authentication
	if err := w.authenticate(); err != nil {
		log.Printf("DEBUG: connect() FAILED - Auth error: %v", err)
		conn.Close()
		return err
	}

	log.Println("DEBUG: connect() - Starting messageHandler goroutine...")
	// Start message handler
	go w.messageHandler()

	log.Println("DEBUG: connect() COMPLETED successfully")
	return nil
}

// authenticate sends authentication message to gateway
func (w *WebSocketAgent) authenticate() error {
	authMsg := GatewayMessage{
		Type:      "auth",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"agent_id": w.config.AgentID,
			"location": w.config.Location,
			"token":    w.config.Token,
		},
	}

	return w.sendMessage(authMsg)
}

// messageHandler handles incoming messages from gateway
func (w *WebSocketAgent) messageHandler() {
	log.Printf("DEBUG: messageHandler STARTED for connection")
	defer func() {
		log.Println("DEBUG: messageHandler STOPPED - triggering reconnect")
		w.reconnectCh <- true
	}()

	for {
		// Check connection state on EVERY iteration to prevent race conditions
		w.mutex.RLock()
		conn := w.conn
		w.mutex.RUnlock()

		// Check for nil connection to prevent panic
		if conn == nil {
			log.Printf("DEBUG: messageHandler EXIT - connection is nil")
			return
		}

		var msg GatewayMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			log.Printf("DEBUG: messageHandler EXIT - ReadJSON error: %v", err)
			return
		}

		log.Printf("DEBUG: messageHandler received message type: %s", msg.Type)

		// Process message based on type
		switch msg.Type {
		case "auth":
			w.handleAuth(msg)
		case "command":
			w.handleCommand(msg)
		case "heartbeat":
			w.handleHeartbeat(msg)
		case "config":
			w.handleConfig(msg)
		case "system_config":
			w.handleSystemConfig(msg)
		case "encryption_key":
			w.handleEncryptionKey(msg)
		case "config_update":
			w.handleConfigUpdate(msg)
		case "config_updated":
			w.handleConfigUpdated(msg)
		case "config_applied":
			w.handleConfigApplied(msg)
		case "get_active_firewall_rules":
			w.handleGetActiveFirewallRules(msg)
		case "remove_firewall_rule":
			w.handleRemoveFirewallRule(msg)
		case "crowdsec_service_control":
			w.handleCrowdSecServiceControl(msg)
		case "crowdsec_settings_update":
			w.handleCrowdSecSettingsUpdate(msg.Data)
		default:
			log.Printf("DEBUG: Unknown message type from gateway: %s", msg.Type)
		}
	}
}

// sendMessage sends a message to gateway
func (w *WebSocketAgent) sendMessage(msg GatewayMessage) error {
	w.mutex.RLock()
	conn := w.conn
	w.mutex.RUnlock()

	if conn == nil {
		return fmt.Errorf("no connection to gateway")
	}

	// Protect WebSocket writes with mutex to prevent concurrent write panic
	w.writeMutex.Lock()
	defer w.writeMutex.Unlock()

	return conn.WriteJSON(msg)
}

// connectionManager handles reconnection logic
func (w *WebSocketAgent) connectionManager() {
	ticker := time.NewTicker(w.config.ReconnectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-w.reconnectCh:
			log.Println("DEBUG: Connection lost, attempting to reconnect...")

			w.mutex.Lock()
			// Fixed: Don't aggressively reset authenticated - let auth process handle it
			if w.conn != nil {
				w.conn.Close()
				w.conn = nil
			}
			w.mutex.Unlock()

			// Wait before reconnecting
			time.Sleep(w.config.ReconnectInterval)

			// Attempt to reconnect
			if err := w.connect(); err != nil {
				log.Printf("DEBUG: Reconnection failed: %v", err)
				// Don't send to channel - ticker will handle periodic retries
			} else {
				log.Println("DEBUG: Reconnection successful!")
			}

		case <-ticker.C:
			// Only check if connection is completely dead (nil), don't check auth status
			// Auth status gets set asynchronously after connect, so checking it here causes premature disconnects
			w.mutex.RLock()
			connectionExists := w.conn != nil
			w.mutex.RUnlock()

			if !connectionExists {
				log.Println("DEBUG: Connection check: no connection object, attempting to reconnect...")

				// Attempt to reconnect
				if err := w.connect(); err != nil {
					log.Printf("DEBUG: Periodic reconnection failed: %v", err)
				} else {
					log.Println("DEBUG: Periodic reconnection successful!")
				}
			}

		case <-w.stopCh:
			return
		}
	}
}
