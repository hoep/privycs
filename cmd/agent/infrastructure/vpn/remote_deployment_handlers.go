package vpn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// handleDeploy handles VPN deployment requests
// respondJSON encodes and sends JSON response, logging any encoding errors
func (rds *RemoteDeploymentService) respondJSON(w http.ResponseWriter, data interface{}) {
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Error("Failed to encode JSON response: %v", err)
	}
}

func (rds *RemoteDeploymentService) handleDeploy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request RemoteDeploymentRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		rds.sendErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Create deployment tracker
	deploymentID := generateDeploymentID()
	tracker := &DeploymentTracker{
		ID:      deploymentID,
		Request: &request,
		Status: &TrackerStatus{
			State:     "pending",
			StartTime: time.Now(),
		},
		Progress: &TrackerProgress{
			Percent: 0,
			Steps:   rds.createDeploymentSteps(&request),
		},
	}

	rds.mutex.Lock()
	rds.deployments[deploymentID] = tracker
	rds.mutex.Unlock()

	// Start deployment in background
	go rds.executeDeployment(deploymentID)

	// Return deployment ID
	rds.sendSuccessResponse(w, "Deployment started", map[string]string{
		"deployment_id": deploymentID,
		"status":        "pending",
	})
}

// handleStatus handles status requests
func (rds *RemoteDeploymentService) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := rds.agentVPN.GetStatus()
	rds.sendSuccessResponse(w, "Status retrieved", status)
}

// handleHealth handles health check requests
func (rds *RemoteDeploymentService) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	health := rds.agentVPN.GetHealthStatus()
	rds.sendSuccessResponse(w, "Health status retrieved", health)
}

// handleDeployments handles listing deployments
func (rds *RemoteDeploymentService) handleDeployments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rds.mutex.RLock()
	deployments := make(map[string]*DeploymentTracker)
	for k, v := range rds.deployments {
		deployments[k] = v
	}
	rds.mutex.RUnlock()

	rds.sendSuccessResponse(w, "Deployments retrieved", deployments)
}

// handleDeploymentStatus handles individual deployment status
func (rds *RemoteDeploymentService) handleDeploymentStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract deployment ID from URL path
	deploymentID := r.URL.Path[len("/api/v1/deployments/"):]
	if deploymentID == "" {
		rds.sendErrorResponse(w, "Deployment ID required", http.StatusBadRequest)
		return
	}

	rds.mutex.RLock()
	tracker, exists := rds.deployments[deploymentID]
	rds.mutex.RUnlock()

	if !exists {
		rds.sendErrorResponse(w, "Deployment not found", http.StatusNotFound)
		return
	}

	rds.sendSuccessResponse(w, "Deployment status retrieved", tracker)
}

// handleStop handles stop requests
func (rds *RemoteDeploymentService) handleStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := rds.agentVPN.Stop(ctx); err != nil {
		rds.sendErrorResponse(w, fmt.Sprintf("Failed to stop VPN services: %v", err), http.StatusInternalServerError)
		return
	}

	rds.sendSuccessResponse(w, "VPN services stopped", nil)
}

// handleSimpleHealth handles simple health check (no auth)
func (rds *RemoteDeploymentService) handleSimpleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	rds.respondJSON(w, map[string]string{"status": "healthy"})
}

// handleDashboardStats provides dashboard statistics for frontend compatibility
func (rds *RemoteDeploymentService) handleDashboardStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := map[string]interface{}{
		"totalServers":     1,
		"activeServers":    1,
		"totalUsers":       0,
		"activeUsers":      0,
		"totalInterfaces":  0,
		"activeInterfaces": 0,
		"systemHealth":     "healthy",
		"uptime":           time.Since(time.Now().Add(-time.Hour)).Seconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	rds.respondJSON(w, stats)
}

// handleServers provides server list for frontend compatibility
func (rds *RemoteDeploymentService) handleServers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	servers := []map[string]interface{}{
		{
			"id":     "agent-001",
			"name":   "Privycs Agent",
			"type":   "agent",
			"status": "active",
			"location": func() string {
				if hostname, err := os.Hostname(); err == nil {
					return hostname
				}
				return "unknown"
			}(),
			"created_at": time.Now().Add(-time.Hour).Format(time.RFC3339),
			"updated_at": time.Now().Format(time.RFC3339),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	rds.respondJSON(w, servers)
}

// sendSuccessResponse sends a success response
func (rds *RemoteDeploymentService) sendSuccessResponse(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	response := DeploymentResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	rds.respondJSON(w, response)
}

// sendErrorResponse sends an error response
func (rds *RemoteDeploymentService) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := DeploymentResponse{
		Success: false,
		Message: message,
	}

	rds.respondJSON(w, response)
}
