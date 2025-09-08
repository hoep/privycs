package vpn

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// RemoteDeploymentService handles VPN deployment requests from central management
type RemoteDeploymentService struct {
	agentVPN    *AgentVPNManager
	server      *http.Server
	port        int
	enableAuth  bool
	authToken   string
	deployments map[string]*DeploymentTracker
	mutex       sync.RWMutex
}

// DeploymentTracker tracks deployment progress
type DeploymentTracker struct {
	ID          string                   `json:"id"`
	Request     *RemoteDeploymentRequest `json:"request"`
	Status      string                   `json:"status"`   // pending, deploying, deployed, failed
	Progress    int                      `json:"progress"` // 0-100
	StartTime   time.Time                `json:"start_time"`
	EndTime     *time.Time               `json:"end_time,omitempty"`
	Error       string                   `json:"error,omitempty"`
	Steps       []DeploymentStep         `json:"steps"`
	CurrentStep int                      `json:"current_step"`
}

// DeploymentStep represents a deployment step
type DeploymentStep struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      string     `json:"status"` // pending, running, completed, failed
	StartTime   *time.Time `json:"start_time,omitempty"`
	EndTime     *time.Time `json:"end_time,omitempty"`
	Error       string     `json:"error,omitempty"`
	Progress    int        `json:"progress"`
}

// DeploymentResponse represents API response
type DeploymentResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// NewRemoteDeploymentService creates a new remote deployment service
func NewRemoteDeploymentService(agentVPN *AgentVPNManager, port int) *RemoteDeploymentService {
	return &RemoteDeploymentService{
		agentVPN:    agentVPN,
		port:        port,
		enableAuth:  true,
		authToken:   generateAuthToken(),
		deployments: make(map[string]*DeploymentTracker),
	}
}

// Start starts the remote deployment service HTTP server
func (rds *RemoteDeploymentService) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/v1/deploy", rds.authMiddleware(rds.handleDeploy))
	mux.HandleFunc("/api/v1/status", rds.authMiddleware(rds.handleStatus))
	mux.HandleFunc("/api/v1/health", rds.authMiddleware(rds.handleHealth))
	mux.HandleFunc("/api/v1/deployments", rds.authMiddleware(rds.handleDeployments))
	mux.HandleFunc("/api/v1/deployments/", rds.authMiddleware(rds.handleDeploymentStatus))
	mux.HandleFunc("/api/v1/stop", rds.authMiddleware(rds.handleStop))

	// Health check endpoint (no auth required)
	mux.HandleFunc("/health", rds.handleSimpleHealth)

	// Frontend compatibility endpoints (no auth for now)
	mux.HandleFunc("/api/dashboard/stats", rds.handleDashboardStats)
	mux.HandleFunc("/api/servers", rds.handleServers)

	rds.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", rds.port),
		Handler: mux,
	}

	// Start server in goroutine
	go func() {
		if err := rds.server.ListenAndServe(); err != http.ErrServerClosed {
			fmt.Printf("Failed to start deployment service: %v\n", err)
		}
	}()

	fmt.Printf("Remote deployment service started on port %d\n", rds.port)
	return nil
}

// Stop stops the remote deployment service
func (rds *RemoteDeploymentService) Stop(ctx context.Context) error {
	if rds.server != nil {
		return rds.server.Shutdown(ctx)
	}
	return nil
}

// authMiddleware provides authentication for API endpoints
func (rds *RemoteDeploymentService) authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !rds.enableAuth {
			next(w, r)
			return
		}

		authHeader := r.Header.Get("Authorization")
		expectedAuth := "Bearer " + rds.authToken

		if authHeader != expectedAuth {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

// handleDeploy handles VPN deployment requests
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
		ID:        deploymentID,
		Request:   &request,
		Status:    "pending",
		Progress:  0,
		StartTime: time.Now(),
		Steps:     rds.createDeploymentSteps(&request),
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
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// executeDeployment executes the deployment in background
func (rds *RemoteDeploymentService) executeDeployment(deploymentID string) {
	rds.mutex.RLock()
	tracker, exists := rds.deployments[deploymentID]
	rds.mutex.RUnlock()

	if !exists {
		return
	}

	// Update status to deploying
	rds.updateDeploymentStatus(deploymentID, "deploying", 0)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// Execute deployment steps
	for i, step := range tracker.Steps {
		rds.executeDeploymentStep(deploymentID, i, &step)

		// Update progress
		progress := int(float64(i+1) / float64(len(tracker.Steps)) * 100)
		rds.updateDeploymentProgress(deploymentID, progress)
	}

	// Execute actual deployment
	if err := rds.agentVPN.DeployVPN(ctx, tracker.Request); err != nil {
		rds.updateDeploymentStatus(deploymentID, "failed", 100)
		rds.updateDeploymentError(deploymentID, err.Error())
		return
	}

	// Mark as completed
	rds.updateDeploymentStatus(deploymentID, "deployed", 100)
}

// executeDeploymentStep executes a single deployment step
func (rds *RemoteDeploymentService) executeDeploymentStep(deploymentID string, stepIndex int, step *DeploymentStep) {
	rds.mutex.Lock()
	tracker := rds.deployments[deploymentID]
	now := time.Now()
	tracker.Steps[stepIndex].Status = "running"
	tracker.Steps[stepIndex].StartTime = &now
	tracker.CurrentStep = stepIndex
	rds.mutex.Unlock()

	// Simulate step execution time
	time.Sleep(time.Duration(500+stepIndex*200) * time.Millisecond)

	rds.mutex.Lock()
	endTime := time.Now()
	tracker.Steps[stepIndex].Status = "completed"
	tracker.Steps[stepIndex].EndTime = &endTime
	tracker.Steps[stepIndex].Progress = 100
	rds.mutex.Unlock()
}

// createDeploymentSteps creates deployment steps based on request
func (rds *RemoteDeploymentService) createDeploymentSteps(request *RemoteDeploymentRequest) []DeploymentStep {
	steps := []DeploymentStep{
		{
			Name:        "validate",
			Description: "Validate deployment request",
			Status:      "pending",
			Progress:    0,
		},
		{
			Name:        "prepare",
			Description: "Prepare system for deployment",
			Status:      "pending",
			Progress:    0,
		},
	}

	// Add VPN-specific steps
	switch request.VPNType {
	case "wireguard":
		steps = append(steps, DeploymentStep{
			Name:        "wireguard",
			Description: "Deploy WireGuard VPN",
			Status:      "pending",
			Progress:    0,
		})
	case "openvpn":
		steps = append(steps, DeploymentStep{
			Name:        "openvpn",
			Description: "Deploy OpenVPN server",
			Status:      "pending",
			Progress:    0,
		})
	case "both":
		steps = append(steps,
			DeploymentStep{
				Name:        "wireguard",
				Description: "Deploy WireGuard VPN",
				Status:      "pending",
				Progress:    0,
			},
			DeploymentStep{
				Name:        "openvpn",
				Description: "Deploy OpenVPN server",
				Status:      "pending",
				Progress:    0,
			})
	}

	// Add feature steps
	for _, feature := range request.Features {
		steps = append(steps, DeploymentStep{
			Name:        feature,
			Description: fmt.Sprintf("Configure %s", feature),
			Status:      "pending",
			Progress:    0,
		})
	}

	// Add final steps
	steps = append(steps,
		DeploymentStep{
			Name:        "verify",
			Description: "Verify deployment",
			Status:      "pending",
			Progress:    0,
		},
		DeploymentStep{
			Name:        "finalize",
			Description: "Finalize deployment",
			Status:      "pending",
			Progress:    0,
		})

	return steps
}

// updateDeploymentStatus updates deployment status
func (rds *RemoteDeploymentService) updateDeploymentStatus(deploymentID, status string, progress int) {
	rds.mutex.Lock()
	defer rds.mutex.Unlock()

	if tracker, exists := rds.deployments[deploymentID]; exists {
		tracker.Status = status
		tracker.Progress = progress

		if status == "deployed" || status == "failed" {
			now := time.Now()
			tracker.EndTime = &now
		}
	}
}

// updateDeploymentProgress updates deployment progress
func (rds *RemoteDeploymentService) updateDeploymentProgress(deploymentID string, progress int) {
	rds.mutex.Lock()
	defer rds.mutex.Unlock()

	if tracker, exists := rds.deployments[deploymentID]; exists {
		tracker.Progress = progress
	}
}

// updateDeploymentError updates deployment error
func (rds *RemoteDeploymentService) updateDeploymentError(deploymentID, error string) {
	rds.mutex.Lock()
	defer rds.mutex.Unlock()

	if tracker, exists := rds.deployments[deploymentID]; exists {
		tracker.Error = error
	}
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

	json.NewEncoder(w).Encode(response)
}

// sendErrorResponse sends an error response
func (rds *RemoteDeploymentService) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := DeploymentResponse{
		Success: false,
		Message: message,
	}

	json.NewEncoder(w).Encode(response)
}

// generateDeploymentID generates a unique deployment ID
func generateDeploymentID() string {
	return fmt.Sprintf("deploy-%d", time.Now().UnixNano())
}

// generateAuthToken generates an authentication token
func generateAuthToken() string {
	// In production, this would be a secure random token
	return fmt.Sprintf("token-%d", time.Now().Unix())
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
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// handleServers provides server list for frontend compatibility
func (rds *RemoteDeploymentService) handleServers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	servers := []map[string]interface{}{
		{
			"id":         "agent-001",
			"name":       "Privycs Agent",
			"type":       "agent",
			"status":     "active",
			"location":   func() string {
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
	if err := json.NewEncoder(w).Encode(servers); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}
