package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// HandleWebSocket handles incoming WebSocket connections from agents
func (g *Gateway) HandleWebSocket(w http.ResponseWriter, r *http.Request) {

	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Failed to upgrade connection: %v", err)
		return
	}
	defer func() {
		if err := conn.Close(); err != nil {
			// Failed to close conn
		}
	}()

	agent := NewAgentConnection(conn, r.RemoteAddr)

	// Extract client certificate if mTLS is enabled
	if g.config.EnableMTLS && r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
		cert := r.TLS.PeerCertificates[0]
		agent.Certificate = cert.Subject.CommonName
		agent.ID = cert.Subject.CommonName
		agent.Authenticated = true
		log.Printf("Agent connected with certificate: %s", agent.Certificate)
	}

	// Handle agent messages
	g.handleAgentConnection(agent)
}

// handleAgentConnection manages the lifecycle of an agent connection
func (g *Gateway) handleAgentConnection(agent *AgentConnection) {
	// Start command sender goroutine
	go g.sendCommandsToAgent(agent)

	// Start heartbeat monitor
	go g.monitorAgentHeartbeat(agent)

	// Start asynchronous message processor goroutine
	go g.processMessageQueue(agent)

	defer func() {
		// Only unregister agent if it hasn't been active recently
		// This prevents removing agents that are reconnecting frequently

		// Check if agent was active in the last 30 seconds
		if time.Since(agent.LastHeartbeat) > 30*time.Second {
			g.UnregisterAgent(agent.ID)
		} else {
		}
		agent.Close()
	}()

	// Set read deadline to prevent hanging connections (24 hours to match nginx proxy timeout)
	if err := agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour)); err != nil {
		log.Printf("Warning: Failed to set initial read deadline for agent %s: %v", agent.ID, err)
	}

	// WebSocket rate limiting: max 500 messages per second per agent
	var wsRateCount int
	wsRateReset := time.Now().Add(time.Second)

	for {
		// Reset read deadline for each message (24 hours to match nginx proxy timeout)
		if err := agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour)); err != nil {
			log.Printf("Warning: Failed to set read deadline for agent %s: %v", agent.ID, err)
		}

		// Rate limit check
		now := time.Now()
		if now.After(wsRateReset) {
			wsRateCount = 0
			wsRateReset = now.Add(time.Second)
		}
		wsRateCount++
		if wsRateCount > 500 {
			time.Sleep(10 * time.Millisecond) // Throttle instead of drop
		}

		// Read raw bytes from WebSocket (fast I/O only, no JSON parsing yet)
		messageType, rawData, err := agent.Conn.ReadMessage()
		if err != nil {
			// Check if it's a timeout error
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNormalClosure) {
				log.Printf("WebSocket unexpected close from agent %s: %v", agent.ID, err)
			} else {
				log.Printf("WebSocket normal close from agent %s: %v", agent.ID, err)
			}
			break
		}

		// Update last heartbeat time immediately (before JSON parsing)
		agent.LastHeartbeat = time.Now()

		// Parse and enqueue in a goroutine so the read loop is NEVER blocked by
		// JSON parsing or gzip decompression of large VPN payloads.
		// This allows the next WebSocket frame to be read immediately.
		agentRef := agent
		go func(data []byte, mt int) {
			// Recover from panic if messageQueue was closed between read and enqueue
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[WebSocket] Recovered from send-on-closed-channel for agent %s: %v", agentRef.ID, r)
				}
			}()

			// Handle gzip-compressed messages (detected by magic bytes 0x1f 0x8b)
			jsonData := data
			if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
				gz, gzErr := gzip.NewReader(bytes.NewReader(data))
				if gzErr != nil {
					log.Printf("Warning: Failed to decompress gzip from agent %s: %v", agentRef.ID, gzErr)
					return
				}
				decompressed, readErr := io.ReadAll(gz)
				gz.Close()
				if readErr != nil {
					log.Printf("Warning: Failed to read decompressed from agent %s: %v", agentRef.ID, readErr)
					return
				}
				jsonData = decompressed
			}

			var msg GatewayMessage
			if err := json.Unmarshal(jsonData, &msg); err != nil {
				log.Printf("Warning: Failed to unmarshal from agent %s: %v", agentRef.ID, err)
				return
			}

			select {
			case agentRef.messageQueue <- msg:
			default:
				log.Printf("Warning: Message queue full for agent %s, dropping type: %s", agentRef.ID, msg.Type)
			}
		}(rawData, messageType)
	}
}

// sendCommandsToAgent sends queued commands to agent
func (g *Gateway) sendCommandsToAgent(agent *AgentConnection) {
	for cmd := range agent.commandChannel {
		// Debug: log ALL commands being sent (legacy and Enterprise C&C)
		if cmdName, ok := cmd.Data["command"].(string); ok {
			log.Printf("[DEBUG] Sending LEGACY command to agent %s: type=%s command=%s", agent.ID, cmd.Type, cmdName)
		} else if cmdType, ok := cmd.Data["command_type"].(string); ok {
			cmdID, _ := cmd.Data["command_id"].(string)
			log.Printf("[DEBUG] Sending Enterprise C&C command to agent %s: type=%s command_type=%s command_id=%s", agent.ID, cmd.Type, cmdType, cmdID)
		} else {
			log.Printf("[DEBUG] Sending command to agent %s: type=%s Data=%+v", agent.ID, cmd.Type, cmd.Data)
		}
		// Use thread-safe SendMessage instead of direct WriteJSON
		if err := agent.SendMessage(cmd); err != nil {
			log.Printf("Failed to send command to agent %s: %v", agent.ID, err)
			break
		} else {
			log.Printf("[DEBUG] Command sent successfully to agent %s", agent.ID)
		}
	}
}

// processMessageQueue processes incoming messages from agent with parallel workers.
// Multiple goroutines process messages concurrently to prevent queue backup
// from large VPN metrics blocking small time-critical messages.
func (g *Gateway) processMessageQueue(agent *AgentConnection) {
	// Use 4 worker goroutines to process messages in parallel
	const numWorkers = 4
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for msg := range agent.messageQueue {
				g.processAgentMessage(agent, msg)
			}
		}(i)
	}
	wg.Wait()
	log.Printf("Message queue processor stopped for agent %s (%d workers)", agent.ID, numWorkers)
}

// monitorAgentHeartbeat monitors agent heartbeat and removes dead connections
func (g *Gateway) monitorAgentHeartbeat(agent *AgentConnection) {
	ticker := time.NewTicker(g.config.HeartbeatInterval)
	defer ticker.Stop()

	for range ticker.C {
		if !agent.IsAlive(g.config.HeartbeatInterval * 3) {
			log.Printf("Agent %s heartbeat timeout", agent.ID)
			// Use thread-safe Close() instead of direct Conn.Close()
			agent.Close()
			break
		}
	}
}
