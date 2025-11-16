package main

import (
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// setupHealthMonitoring sets up health monitoring callbacks
func (a *Agent) setupHealthMonitoring() {
	healthStatus := a.vpnManager.GetHealthStatus()

	// Log initial health status
	for service, result := range healthStatus {
		status := "unhealthy"
		if result.Healthy {
			status = "healthy"
		}
		logger.Debug("Service %s is %s", service, status)
	}

	// This would set up periodic health monitoring in a production system
	go a.healthMonitoringLoop()
}

// healthMonitoringLoop runs the health monitoring loop
func (a *Agent) healthMonitoringLoop() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			a.logHealthStatus()
		}
	}
}

// logHealthStatus logs current health status and sends it to gateway
func (a *Agent) logHealthStatus() {
	healthStatus := a.vpnManager.GetHealthStatus()
	deploymentStatus := a.vpnManager.GetStatus()

	logger.Debug("Overall deployment state: %s", deploymentStatus.OverallState)

	healthyCount := 0
	totalServices := len(healthStatus)
	unhealthyServices := []string{}

	for service, result := range healthStatus {
		if result.Healthy {
			healthyCount++
		} else {
			logger.Debug("Service %s is unhealthy: %s", service, result.Error)
			unhealthyServices = append(unhealthyServices, service)
		}
	}

	var healthPercentage float64
	if totalServices > 0 {
		healthPercentage = float64(healthyCount) / float64(totalServices) * 100
		logger.Debug("Health status: %d/%d services healthy (%.1f%%)", healthyCount, totalServices, healthPercentage)
	}

	// Send health status to gateway via WebSocket
	a.sendHealthStatusToGateway(healthyCount, totalServices, healthPercentage, unhealthyServices, deploymentStatus.OverallState)
}

// sendHealthStatusToGateway sends health status metrics to gateway
func (a *Agent) sendHealthStatusToGateway(healthyCount, totalServices int, healthPercentage float64, unhealthyServices []string, deploymentState string) {
	if a.wsAgent == nil {
		logger.Debug("WebSocket agent is nil, cannot send health status")
		return
	}

	healthData := map[string]interface{}{
		"metric_type":        "health_status",
		"healthy_services":   healthyCount,
		"total_services":     totalServices,
		"health_percentage":  healthPercentage,
		"unhealthy_services": unhealthyServices,
		"deployment_state":   deploymentState,
	}

	message := GatewayMessage{
		Type:      "metrics",
		AgentID:   a.serverID,
		Timestamp: time.Now(),
		Data:      healthData,
	}

	logger.Debug("Sending health status to gateway: %d/%d healthy (%.1f%%)", healthyCount, totalServices, healthPercentage)
	if err := a.wsAgent.SendMessage(message); err != nil {
		logger.Error("Failed to send health status to gateway: %v", err)
	} else {
		logger.Debug("Health status sent successfully")
	}
}
