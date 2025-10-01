package vpn

import (
	"time"
)

// GetStatus returns the current deployment status
func (avm *AgentVPNManager) GetStatus() DeploymentStatus {
	avm.mutex.Lock()
	defer avm.mutex.Unlock()

	// Update status with real-time checks
	avm.updateDeploymentStatus()

	return avm.deploymentStatus
}

// GetHealthStatus returns health status of all services
func (avm *AgentVPNManager) GetHealthStatus() map[string]HealthResult {
	if avm.healthCheck == nil {
		return make(map[string]HealthResult)
	}

	return avm.healthCheck.GetResults()
}

// updateDeploymentStatus updates the deployment status
func (avm *AgentVPNManager) updateDeploymentStatus() {
	now := time.Now()

	// Check WireGuard status
	if avm.deploymentStatus.WireGuard.Enabled {
		// Real status check would go here
		avm.deploymentStatus.WireGuard.LastChecked = now
	}

	// Check OpenVPN status
	if avm.deploymentStatus.OpenVPN.Enabled {
		// Real status check would go here
		avm.deploymentStatus.OpenVPN.LastChecked = now
	}

	// Check advanced features status
	if avm.deploymentStatus.SplitTunnel.Enabled {
		status := avm.splitTunnelManager.GetStatus()
		avm.deploymentStatus.SplitTunnel.Running = status["enabled"].(bool)
		avm.deploymentStatus.SplitTunnel.LastChecked = now
	}

	if avm.deploymentStatus.KillSwitch.Enabled {
		status := avm.killSwitchManager.GetStatus()
		avm.deploymentStatus.KillSwitch.Running = status["enabled"].(bool)
		avm.deploymentStatus.KillSwitch.LastChecked = now
	}

	// Update overall state
	healthyCount := 0
	totalEnabled := 0

	services := []ServiceStatus{
		avm.deploymentStatus.WireGuard,
		avm.deploymentStatus.OpenVPN,
		avm.deploymentStatus.SplitTunnel,
		avm.deploymentStatus.KillSwitch,
		avm.deploymentStatus.Performance,
	}

	for _, service := range services {
		if service.Enabled {
			totalEnabled++
			if service.Healthy && service.Running {
				healthyCount++
			}
		}
	}

	if totalEnabled == 0 {
		avm.deploymentStatus.OverallState = "inactive"
	} else if healthyCount == totalEnabled {
		avm.deploymentStatus.OverallState = "healthy"
	} else if healthyCount > 0 {
		avm.deploymentStatus.OverallState = "degraded"
	} else {
		avm.deploymentStatus.OverallState = "failed"
	}

	avm.deploymentStatus.LastUpdated = now
}
