package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// errNotLoggedIn: there is no connection to the gateway at the moment, or its
// login is not confirmed yet. That is normal while either side restarts, and the
// loss of the connection itself is logged.
var errNotLoggedIn = errors.New("not authenticated with gateway")

// logNotSent logs that a message did not reach the gateway. Without a connection
// every collector fails in every round, which buried all other errors.
func logNotSent(log func(string, ...interface{}), format string, err error) {
	if errors.Is(err, errNotLoggedIn) {
		log = logger.Debug
	}
	log(format, err)
}

// LoggedIn reports whether messages can be sent to the gateway at the moment.
func (w *WebSocketAgent) LoggedIn() bool {
	w.mutex.RLock()
	defer w.mutex.RUnlock()
	return w.authenticated
}

// SendMetrics sends metrics to gateway via the metricsCh buffer.
// metricsSender goroutine will route to priority or bulk channel based on content.
func (w *WebSocketAgent) SendMetrics(metrics interface{}) error {
	w.mutex.RLock()
	authenticated := w.authenticated
	w.mutex.RUnlock()

	if !authenticated {
		return errNotLoggedIn
	}

	select {
	case w.metricsCh <- metrics:
		return nil
	default:
		return fmt.Errorf("metrics channel full")
	}
}

// SendStatus sends status update to gateway
func (w *WebSocketAgent) SendStatus(status interface{}) error {
	w.mutex.RLock()
	authenticated := w.authenticated
	w.mutex.RUnlock()

	if !authenticated {
		return errNotLoggedIn
	}

	select {
	case w.statusCh <- status:
		return nil
	default:
		return fmt.Errorf("status channel full")
	}
}

// SendMessage sends a custom message to the gateway (for WireGuard sync, etc.)
// Routes to priority channel (these are small control/event messages).
func (w *WebSocketAgent) SendMessage(msg GatewayMessage) error {
	w.mutex.RLock()
	authenticated := w.authenticated
	w.mutex.RUnlock()

	if !authenticated {
		return errNotLoggedIn
	}

	if msg.AgentID == "" {
		msg.AgentID = w.config.AgentID
	}
	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	// IDS alerts and log batches arrive in bursts (Suricata can emit many alerts
	// in a single millisecond). Routing them through the priority channel lets a
	// burst fill the 200-slot buffer and starve heartbeats, commands and acks --
	// observed in production as repeated "priority send channel full" and the
	// agent going stale. These are non-critical and flood-prone, so send them via
	// the bulk channel: writerLoop always drains ALL priority messages first, so
	// critical control traffic can never be blocked by an alert/log flood.
	switch msg.Type {
	case "suricata_alert", "agent_log_batch":
		return w.sendMessageBulk(msg)
	default:
		return w.sendMessage(msg)
	}
}

// metricsSender reads from metricsCh and routes to priority or bulk channel.
// VPN metrics (large, contains "vpn" key) -> bulkSendCh
// System/security metrics (small) -> prioritySendCh
func (w *WebSocketAgent) metricsSender() {
	for {
		select {
		case metrics := <-w.metricsCh:
			w.mutex.RLock()
			authenticated := w.authenticated
			w.mutex.RUnlock()

			if !authenticated {
				continue
			}

			var metricsData map[string]interface{}
			if data, ok := metrics.(map[string]interface{}); ok {
				metricsData = data
			} else {
				continue
			}

			msg := GatewayMessage{
				Type:      "metrics",
				AgentID:   w.config.AgentID,
				Timestamp: time.Now(),
				Data:      metricsData,
			}

			// Route based on content: VPN metrics are large -> bulk channel
			_, hasVPN := metricsData["vpn"]
			if hasVPN {
				if err := w.sendMessageBulk(msg); err != nil {
					logger.Debug("Failed to enqueue VPN metrics to bulk: %v", err)
				}
			} else {
				// System/security/other metrics are small -> priority channel
				if err := w.sendMessage(msg); err != nil {
					logger.Debug("Failed to enqueue metrics to priority: %v", err)
				}
			}

		case status := <-w.statusCh:
			w.mutex.RLock()
			authenticated := w.authenticated
			w.mutex.RUnlock()

			if authenticated {
				msg := GatewayMessage{
					Type:      "status",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data:      map[string]interface{}{"status": status},
				}
				if err := w.sendMessage(msg); err != nil {
					logger.Debug("Failed to send status: %v", err)
				}
			}

		case <-w.stopCh:
			return
		}
	}
}

// heartbeatSender sends periodic heartbeats to gateway
func (w *WebSocketAgent) heartbeatSender() {
	ticker := time.NewTicker(w.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.mutex.RLock()
			authenticated := w.authenticated
			w.mutex.RUnlock()

			if authenticated {
				msg := GatewayMessage{
					Type:      "heartbeat",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data: map[string]interface{}{
						"status": "alive",
						// DNS stack capability flags, refreshed live each
						// heartbeat so the gateway sees deploy_dns_stack results
						// reflected without waiting for a reconnect/re-auth.
						"dns_routing_capable": isDnsmasqPresent(),
						"coredns_installed":   isCoreDNSPresent(),
						"coredns_version":     reportedCoreDNSVersion(),
					},
				}
				if err := w.sendMessage(msg); err != nil {
					logger.Debug("Failed to send heartbeat: %v", err)
				}
			}
		case <-w.stopCh:
			return
		}
	}
}
