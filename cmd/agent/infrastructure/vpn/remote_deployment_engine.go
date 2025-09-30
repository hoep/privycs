package vpn

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"
)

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
	for i, step := range tracker.Progress.Steps {
		rds.executeDeploymentStep(deploymentID, i, &step)

		// Update progress
		progress := int(float64(i+1) / float64(len(tracker.Progress.Steps)) * 100)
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
	tracker.Progress.Steps[stepIndex].Status = "running"
	tracker.Progress.Steps[stepIndex].StartTime = &now
	tracker.Progress.CurrentStep = stepIndex
	rds.mutex.Unlock()

	// Simulate step execution time
	time.Sleep(time.Duration(500+stepIndex*200) * time.Millisecond)

	rds.mutex.Lock()
	endTime := time.Now()
	tracker.Progress.Steps[stepIndex].Status = "completed"
	tracker.Progress.Steps[stepIndex].EndTime = &endTime
	tracker.Progress.Steps[stepIndex].Progress = 100
	rds.mutex.Unlock()
}

// createDeploymentSteps creates deployment steps based on request
func (rds *RemoteDeploymentService) createDeploymentSteps(request *RemoteDeploymentRequest) []DeploymentStep {
	var steps []DeploymentStep
	steps = append(steps, getInitialSteps()...)
	steps = append(steps, getVPNSteps(request.VPNType)...)
	steps = append(steps, getFeatureSteps(request.Features)...)
	steps = append(steps, getFinalSteps()...)
	return steps
}

// getInitialSteps returns initial deployment steps
func getInitialSteps() []DeploymentStep {
	return []DeploymentStep{
		createStep("validate", "Validate deployment request"),
		createStep("prepare", "Prepare system for deployment"),
	}
}

// getVPNSteps returns VPN-specific deployment steps
func getVPNSteps(vpnType string) []DeploymentStep {
	switch vpnType {
	case "wireguard":
		return []DeploymentStep{createStep("wireguard", "Deploy WireGuard VPN")}
	case "openvpn":
		return []DeploymentStep{createStep("openvpn", "Deploy OpenVPN server")}
	case "both":
		return []DeploymentStep{
			createStep("wireguard", "Deploy WireGuard VPN"),
			createStep("openvpn", "Deploy OpenVPN server"),
		}
	default:
		return []DeploymentStep{}
	}
}

// getFeatureSteps returns feature configuration steps
func getFeatureSteps(features []string) []DeploymentStep {
	steps := make([]DeploymentStep, len(features))
	for i, feature := range features {
		steps[i] = createStep(feature, fmt.Sprintf("Configure %s", feature))
	}
	return steps
}

// getFinalSteps returns final deployment steps
func getFinalSteps() []DeploymentStep {
	return []DeploymentStep{
		createStep("verify", "Verify deployment"),
		createStep("finalize", "Finalize deployment"),
	}
}

// createStep creates a deployment step
func createStep(name, description string) DeploymentStep {
	return DeploymentStep{
		Name:        name,
		Description: description,
		Status:      "pending",
		Progress:    0,
	}
}

// updateDeploymentStatus updates deployment status
func (rds *RemoteDeploymentService) updateDeploymentStatus(deploymentID, status string, progress int) {
	rds.mutex.Lock()
	defer rds.mutex.Unlock()

	if tracker, exists := rds.deployments[deploymentID]; exists {
		tracker.Status.State = status
		tracker.Progress.Percent = progress

		if status == "deployed" || status == "failed" {
			now := time.Now()
			tracker.Status.EndTime = &now
		}
	}
}

// updateDeploymentProgress updates deployment progress
func (rds *RemoteDeploymentService) updateDeploymentProgress(deploymentID string, progress int) {
	rds.mutex.Lock()
	defer rds.mutex.Unlock()

	if tracker, exists := rds.deployments[deploymentID]; exists {
		tracker.Progress.Percent = progress
	}
}

// updateDeploymentError updates deployment error
func (rds *RemoteDeploymentService) updateDeploymentError(deploymentID, error string) {
	rds.mutex.Lock()
	defer rds.mutex.Unlock()

	if tracker, exists := rds.deployments[deploymentID]; exists {
		tracker.Status.Error = error
	}
}

// generateDeploymentID generates a unique deployment ID
func generateDeploymentID() string {
	return fmt.Sprintf("deploy-%d", time.Now().UnixNano())
}

// generateAuthToken generates an authentication token
func generateAuthToken() string {
	// Generate a secure random token
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		// Fallback to timestamp with nanoseconds for uniqueness
		return fmt.Sprintf("token-%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("token-%x", bytes)
}
