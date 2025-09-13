package main

import (
	"log"
	"time"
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
		log.Printf("Service %s is %s", service, status)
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

// logHealthStatus logs current health status
func (a *Agent) logHealthStatus() {
	healthStatus := a.vpnManager.GetHealthStatus()
	deploymentStatus := a.vpnManager.GetStatus()

	log.Printf("Overall deployment state: %s", deploymentStatus.OverallState)

	healthyCount := 0
	totalServices := len(healthStatus)

	for service, result := range healthStatus {
		if result.Healthy {
			healthyCount++
		} else {
			log.Printf("Service %s is unhealthy: %s", service, result.Error)
		}
	}

	if totalServices > 0 {
		healthPercentage := float64(healthyCount) / float64(totalServices) * 100
		log.Printf("Health status: %d/%d services healthy (%.1f%%)", healthyCount, totalServices, healthPercentage)
	}
}
