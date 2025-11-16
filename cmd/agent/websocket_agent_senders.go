package main

import (
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// SendMetrics sends metrics to gateway
func (w *WebSocketAgent) SendMetrics(metrics interface{}) error {
	w.mutex.RLock()
	authenticated := w.authenticated
	w.mutex.RUnlock()

	if !authenticated {
		return fmt.Errorf("not authenticated with gateway")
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
		return fmt.Errorf("not authenticated with gateway")
	}

	select {
	case w.statusCh <- status:
		return nil
	default:
		return fmt.Errorf("status channel full")
	}
}

// SendMessage sends a custom message to the gateway (for WireGuard sync)
func (w *WebSocketAgent) SendMessage(msg GatewayMessage) error {
	w.mutex.RLock()
	authenticated := w.authenticated
	w.mutex.RUnlock()

	if !authenticated {
		return fmt.Errorf("not authenticated with gateway")
	}

	// Set agent ID if not already set
	if msg.AgentID == "" {
		msg.AgentID = w.config.AgentID
	}

	// Set timestamp if not already set
	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	return w.sendMessage(msg)
}

// metricsSender handles sending metrics to gateway
func (w *WebSocketAgent) metricsSender() {
	for {
		select {
		case metrics := <-w.metricsCh:
			w.mutex.RLock()
			authenticated := w.authenticated
			w.mutex.RUnlock()

			if authenticated {
				// Convert metrics to map[string]interface{} safely
				var metricsData map[string]interface{}
				if data, ok := metrics.(map[string]interface{}); ok {
					metricsData = data
				} else {
					// log.Printf("ERROR: Unable to convert metrics to map, got type %T", metrics)
					continue
				}

				msg := GatewayMessage{
					Type:      "metrics",
					AgentID:   w.config.AgentID,
					Timestamp: time.Now(),
					Data:      metricsData,
				}

				if err := w.sendMessage(msg); err != nil {
					logger.Debug("Failed to send metrics: %v - triggering reconnect", err)
					// Trigger reconnect instead of immediately setting authenticated = false
					go func() {
						w.reconnectCh <- true
					}()
				} else {
				}
			} else {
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
					// log.Printf("Failed to send status: %v", err)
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
					},
				}

				if err := w.sendMessage(msg); err != nil {
					// log.Printf("Failed to send heartbeat: %v", err)
				}
			}
		case <-w.stopCh:
			return
		}
	}
}
