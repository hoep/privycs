package vpn

import "time"

// DeploymentTracker tracks deployment progress
type DeploymentTracker struct {
	ID       string                   `json:"id"`
	Request  *RemoteDeploymentRequest `json:"request"`
	Status   *TrackerStatus           `json:"status"`
	Progress *TrackerProgress         `json:"progress"`
}

// TrackerStatus represents deployment status
type TrackerStatus struct {
	State     string     `json:"state"` // pending, deploying, deployed, failed
	StartTime time.Time  `json:"start_time"`
	EndTime   *time.Time `json:"end_time,omitempty"`
	Error     string     `json:"error,omitempty"`
}

// TrackerProgress represents deployment progress
type TrackerProgress struct {
	Percent     int              `json:"percent"` // 0-100
	Steps       []DeploymentStep `json:"steps"`
	CurrentStep int              `json:"current_step"`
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
