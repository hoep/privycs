package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/websocket"
)

// HandleWebSocket handles incoming WebSocket connections from agents
func (g *Gateway) HandleWebSocket(w http.ResponseWriter, r *http.Request) {

	conn, err := g.upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.Info("Failed to upgrade connection: %v", err)
		return
	}
	defer func() {
		_ = conn.Close()
	}()

	agent := NewAgentConnection(conn, r.RemoteAddr)
	agent.ClientIP = trustedClientIP(r)

	// Extract client certificate if mTLS is enabled
	if g.config.EnableMTLS && r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
		cert := r.TLS.PeerCertificates[0]
		agent.Certificate = cert.Subject.CommonName
		agent.ID = cert.Subject.CommonName
		agent.Authenticated = true
		agent.loggedIn.Store(true)
		logger.Info("Agent connected with certificate: %s", agent.Certificate)
	}

	// Handle agent messages
	g.handleAgentConnection(agent)
}

// handleAgentConnection manages the lifecycle of an agent connection
func (g *Gateway) handleAgentConnection(agent *AgentConnection) {
	if !g.agentConns.enter() {
		agent.Close() // shutting down; the agent reconnects to the new process
		return
	}
	// Deferred first, so it runs after the teardown below has unregistered the
	// agent and written its disconnect to the database.
	defer g.agentConns.leave()

	// Explicit ping handler that responds with a pong AND serializes the write
	// through the same writeMutex used by SendMessage.
	//
	// gorilla/websocket's default handler calls WriteControl directly, which
	// the docs claim is concurrent-safe with regular writes. In practice we
	// saw zero pongs reaching the agent — possibly because the default writer
	// got starved when SendMessage hot-paths ran on a different goroutine, or
	// because the auto-pong's 10s write deadline expired silently. Either
	// way, taking explicit control here makes the behaviour debuggable and
	// guarantees the pong gets the same write-mutex treatment as any other
	// outbound frame.
	agent.Conn.SetPingHandler(func(appData string) error {
		// A protocol-level ping is proof the agent + link are alive, so count it as a
		// heartbeat. Otherwise an agent that pings but sends no app messages for a while
		// (or a briefly stalled read loop) could trip the heartbeat timeout needlessly.
		agent.UpdateHeartbeat()
		logger.Info("[WS] Ping received from agent %s", agent.ID)
		agent.writeMutex.Lock()
		err := agent.Conn.WriteControl(
			websocket.PongMessage,
			[]byte(appData),
			time.Now().Add(10*time.Second),
		)
		agent.writeMutex.Unlock()
		if err != nil {
			logger.Warning("Failed to send pong to agent %s: %v", agent.ID, err)
		} else {
			logger.Info("[WS] Pong sent to agent %s", agent.ID)
		}
		return nil
	})

	// Start command sender goroutine
	go g.sendCommandsToAgent(agent)

	// Start heartbeat monitor
	go g.monitorAgentHeartbeat(agent)

	// Start asynchronous message processor goroutine
	go g.processMessageQueue(agent)

	defer func() {
		// Unregister ONLY IF this connection is still the registered one. A
		// reconnect replaces the map entry and closes this connection, so this
		// teardown can be running while a healthy successor holds the agent --
		// removing the entry by ID would then delete the successor and leave a
		// live connection that can be read from but never written to. See
		// UnregisterAgentConn for the incident this comes from.
		// Close BEFORE unregistering. Both orders unregister the same entry, but
		// this one leaves no instant in which the connection is absent from the
		// registry while still not marked dead -- an observer catching that
		// instant cannot distinguish a torn-down connection from the live,
		// unregistered successor that UnregisterAgentConn exists to protect.
		// See noteAgentConnectionIfOrphaned for the alert that read it wrong.
		agent.Close()
		g.UnregisterAgentConn(agent)
	}()

	// Set read deadline to prevent hanging connections (24 hours to match nginx proxy timeout)
	if err := agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour)); err != nil {
		logger.Warning("Failed to set initial read deadline for agent %s: %v", agent.ID, err)
	}

	agent.Conn.SetReadLimit(maxAgentMessageBytes)

	// WebSocket rate limiting: max 500 messages per second per agent
	var wsRateCount int
	wsRateReset := time.Now().Add(time.Second)

	for {
		// Reset read deadline for each message (24 hours to match nginx proxy timeout)
		if err := agent.Conn.SetReadDeadline(time.Now().Add(24 * time.Hour)); err != nil {
			// Closed connection: the frames still buffered are read, then
			// ReadMessage reports the close.
			logger.Debug("Failed to set read deadline for agent %s: %v", agent.ID, err)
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
				logger.Info("WebSocket unexpected close from agent %s: %v", agent.ID, err)
			} else {
				logger.Info("WebSocket normal close from agent %s: %v", agent.ID, err)
			}
			break
		}

		// Update last heartbeat time immediately (before JSON parsing)
		agent.LastHeartbeat = time.Now()

		// Update health-monitor agent lastSeen on every WS frame, decoupled
		// from the worker queue. Coupling it to worker consumption caused
		// false-positive "agent disconnected" alerts on 2026-05-06 when the
		// per-agent queue overflowed (heavy peer_traffic + slow DB writes)
		// — frames were arriving but workers couldn't drain, so lastSeen
		// stalled even though the wire was healthy. metrics_stale tracking
		// remains tied to worker consumption in processAgentMessage.
		if g.healthMonitor != nil && agent.ID != "" {
			g.healthMonitor.UpdateAgentLastSeen(agent.ID, agent.Hostname)
		}

		// Parse and enqueue in a goroutine so the read loop is NEVER blocked by
		// JSON parsing or gzip decompression of large VPN payloads.
		// This allows the next WebSocket frame to be read immediately.
		agentRef := agent
		go func(data []byte, mt int) {
			// Recover from panic if messageQueue was closed between read and enqueue
			defer func() {
				if r := recover(); r != nil {
					logger.Info("[WebSocket] Recovered from send-on-closed-channel for agent %s: %v", agentRef.ID, r)
				}
			}()

			// Handle gzip-compressed messages (detected by magic bytes 0x1f 0x8b)
			jsonData := data
			if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
				if !agentRef.loggedIn.Load() {
					return // a login is never compressed
				}
				gz, gzErr := gzip.NewReader(bytes.NewReader(data))
				if gzErr != nil {
					logger.Warning("Failed to decompress gzip from agent %s: %v", agentRef.ID, gzErr)
					return
				}
				decompressed, readErr := io.ReadAll(io.LimitReader(gz, maxAgentMessageBytes))
				_ = gz.Close()
				if readErr != nil {
					logger.Warning("Failed to read decompressed from agent %s: %v", agentRef.ID, readErr)
					return
				}
				jsonData = decompressed
			}

			var msg GatewayMessage
			if err := json.Unmarshal(jsonData, &msg); err != nil {
				logger.Warning("Failed to unmarshal from agent %s: %v", agentRef.ID, err)
				return
			}

			select {
			case agentRef.messageQueue <- msg:
			default:
				atomic.AddUint64(&dispatcherMessagesDropped, 1)
				logger.Warning("Message queue full for agent %s, dropping type: %s", agentRef.ID, msg.Type)
			}
		}(rawData, messageType)
	}
}

// sendCommandsToAgent sends queued commands to agent
func (g *Gateway) sendCommandsToAgent(agent *AgentConnection) {
	for {
		var cmd GatewayMessage
		select {
		case cmd = <-agent.commandChannel:
		case <-agent.done:
			return
		}
		// Debug: log ALL commands being sent (legacy and Enterprise C&C)
		if cmdName, ok := cmd.Data["command"].(string); ok {
			logger.Debug("Sending LEGACY command to agent %s: type=%s command=%s", agent.ID, cmd.Type, cmdName)
		} else if cmdType, ok := cmd.Data["command_type"].(string); ok {
			cmdID, _ := cmd.Data["command_id"].(string)
			logger.Debug("Sending Enterprise C&C command to agent %s: type=%s command_type=%s command_id=%s", agent.ID, cmd.Type, cmdType, cmdID)
		} else {
			logger.Debug("Sending command to agent %s: type=%s Data=%+v", agent.ID, cmd.Type, cmd.Data)
		}
		// Use thread-safe SendMessage instead of direct WriteJSON
		if err := agent.SendMessage(cmd); err != nil {
			// The next command may work; agent.done ends the loop.
			logger.Info("Failed to send command to agent %s: %v", agent.ID, err)
		} else {
			logger.Debug("Command sent successfully to agent %s", agent.ID)
		}
	}
}

// maxAgentMessageBytes bounds one message, also after decompression, so that a
// single one cannot use up the memory. Backups of a site are the largest.
const maxAgentMessageBytes = 512 << 20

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
				if !agent.acceptIncoming(&msg) {
					logger.Debug("Ignored message type %s from %s: not logged in", msg.Type, agent.RemoteAddr)
					continue
				}
				safelyHandle(agent.ID, msg.Type, func() { g.processAgentMessage(agent, msg) })
			}
		}(i)
	}
	wg.Wait()
	logger.Info("Message queue processor stopped for agent %s (%d workers)", agent.ID, numWorkers)
}

// monitorAgentHeartbeat monitors agent heartbeat and removes dead connections
func (g *Gateway) monitorAgentHeartbeat(agent *AgentConnection) {
	ticker := time.NewTicker(g.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-agent.done:
			return
		case <-ticker.C:
		}
		// 5x the heartbeat interval (= 300s) before declaring a timeout. Generous on
		// purpose: a transient host-CPU spike (e.g. heavy parallel builds on a shared
		// LXC host) can stall the read loop for a minute or two without the connection
		// being dead -- a tighter window dropped the whole fleet on such a spike.
		if !agent.IsAlive(g.config.HeartbeatInterval * 5) {
			logger.Info("Agent %s heartbeat timeout", agent.ID)
			// Use thread-safe Close() instead of direct Conn.Close()
			agent.Close()
			return
		}
	}
}
