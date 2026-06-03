package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handleSiteGatewayLatency processes server latency measurements from agents
func (g *Gateway) handleSiteGatewayLatency(agent *AgentConnection, msg GatewayMessage) {
	// Verify authentication
	if !agent.Authenticated {
		logger.Warning("Rejected server latency from unauthenticated agent %s", agent.RemoteAddr)
		return
	}

	// Parse latency message from data
	var latencyMsg SiteGatewayLatencyMessage
	dataBytes, err := json.Marshal(msg.Data)
	if err != nil {
		logger.Error("Failed to marshal latency data from agent %s: %v", agent.ID, err)
		return
	}

	err = json.Unmarshal(dataBytes, &latencyMsg)
	if err != nil {
		logger.Error("Failed to unmarshal latency data from agent %s: %v", agent.ID, err)
		return
	}

	// Create repository.SiteGatewayLatency entity
	latency := &repository.SiteGatewayLatency{
		Timestamp:             msg.Timestamp,
		AgentID:               agent.ID,
		GatewayID:             latencyMsg.GatewayID,
		Hostname:              latencyMsg.Hostname,
		LatencyMS:             latencyMsg.LatencyMS,
		MinLatencyMS:          latencyMsg.MinLatencyMS,
		MaxLatencyMS:          latencyMsg.MaxLatencyMS,
		AvgLatencyMS:          latencyMsg.AvgLatencyMS,
		JitterMS:              latencyMsg.JitterMS,
		PacketLossPercent:     latencyMsg.PacketLossPercent,
		PacketsSent:           latencyMsg.PacketsSent,
		PacketsReceived:       latencyMsg.PacketsReceived,
		MeasurementType:       latencyMsg.MeasurementType,
		MeasurementDurationMS: latencyMsg.MeasurementDurationMS,
		MeasurementSuccess:    latencyMsg.MeasurementSuccess,
		ErrorMessage:          latencyMsg.ErrorMessage,
		GatewayEndpoint:       latencyMsg.GatewayEndpoint,
		Protocol:              latencyMsg.Protocol,
	}

	// Set default timestamp if not provided
	if latency.Timestamp.IsZero() {
		latency.Timestamp = time.Now()
	}

	// Validate latency data
	if err := latency.Validate(); err != nil {
		logger.Error("Latency validation failed for agent %s: %v", agent.ID, err)
		return
	}

	// Store in database
	if g.latencyRepo != nil {
		if err := g.latencyRepo.Insert(context.Background(), latency); err != nil {
			logger.Error("Failed to store latency measurement from agent %s: %v", agent.ID, err)
			return
		}

		logger.Debug("Stored latency measurement: Agent=%s, Server=%s, Latency=%.2fms, Loss=%.2f%%",
			agent.ID, latencyMsg.GatewayID, latencyMsg.LatencyMS, latencyMsg.PacketLossPercent)
	} else {
		logger.Warning("Latency repository not initialized, skipping storage")
	}

	// Update agent's latest metrics for real-time dashboard
	agent.mutex.Lock()
	if agent.LatestMetrics == nil {
		agent.LatestMetrics = make(map[string]interface{})
	}
	agent.LatestMetrics["site_latency"] = latencyMsg
	agent.mutex.Unlock()

	// Forward to frontend via WebSocket for real-time visualization
	if g.frontendConnections != nil {
		frontendMsg := map[string]interface{}{
			"type":      "server_latency_update",
			"agent_id":  agent.ID,
			"timestamp": latency.Timestamp,
			"latency":   latencyMsg,
		}

		g.frontendConnMutex.RLock()
		for conn := range g.frontendConnections {
			if err := conn.WriteJSON(frontendMsg); err != nil {
				logger.Debug("Failed to forward latency to frontend: %v", err)
			}
		}
		g.frontendConnMutex.RUnlock()
	}

	// Log quality assessment
	quality := latency.GetQuality()
	if quality == "poor" || !latency.MeasurementSuccess {
		logger.Warning("Poor connection quality detected - Agent: %s, Server: %s, Latency: %.2fms, Loss: %.2f%%",
			agent.ID, latencyMsg.GatewayID, latencyMsg.LatencyMS, latencyMsg.PacketLossPercent)
	}
}
