package vpn

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/advanced"
	"github.com/hoep/privycs/internal/vpn-service/infrastructure/openvpn"
	"github.com/hoep/privycs/internal/vpn-service/infrastructure/systemd"
)

// NewAgentVPNManager creates a new Agent VPN manager
func NewAgentVPNManager(serverID, location string) *AgentVPNManager {
	return &AgentVPNManager{
		serverID:     serverID,
		location:     location,
		capabilities: []string{"wireguard", "openvpn", "split_tunnel", "kill_switch", "performance"},
		// wireguardManager would be initialized here
		splitTunnelManager: advanced.NewSplitTunnelManager(),
		killSwitchManager:  advanced.NewKillSwitch(),
		serviceManager:     systemd.NewServiceManager(),
		// performanceEngine would be initialized here
		monitoringEnabled: true,
		healthCheck:       NewHealthChecker(30 * time.Second),
		deploymentStatus:  DeploymentStatus{LastUpdated: time.Now(), OverallState: "inactive"},
	}
}

// Initialize initializes the Agent VPN manager
func (avm *AgentVPNManager) Initialize(ctx context.Context) error {
	avm.mutex.Lock()
	defer avm.mutex.Unlock()

	// Initialize performance engine - would initialize actual performance system
	// For now, skip initialization

	// Initialize OpenVPN manager if not already done
	if avm.openvpnManager == nil {
		var err error
		avm.openvpnManager, err = openvpn.NewServerManager("/etc/privycs/openvpn", "/etc/privycs/ca", "/var/log/openvpn")
		if err != nil {
			return fmt.Errorf("failed to initialize OpenVPN manager: %w", err)
		}
	}

	// Start health checker
	if avm.monitoringEnabled {
		if err := avm.healthCheck.Start(ctx); err != nil {
			return fmt.Errorf("failed to start health checker: %w", err)
		}
	}

	// Update capabilities based on system
	avm.detectCapabilities(ctx)

	return nil
}

// Stop stops all VPN services and cleanup
func (avm *AgentVPNManager) Stop(ctx context.Context) error {
	avm.mutex.Lock()
	defer avm.mutex.Unlock()

	var errors []error

	// Stop health checker
	if avm.healthCheck != nil {
		if err := avm.healthCheck.Stop(); err != nil {
			errors = append(errors, fmt.Errorf("failed to stop health checker: %w", err))
		}
	}

	// Stop performance engine - would stop actual performance system
	// For now, just note that we would stop it
	_ = ctx // Use context

	// Disable kill switch
	if avm.killSwitchManager != nil {
		if err := avm.killSwitchManager.Disable(ctx); err != nil {
			errors = append(errors, fmt.Errorf("failed to disable kill switch: %w", err))
		}
	}

	// Disable split tunnel
	if avm.splitTunnelManager != nil {
		if err := avm.splitTunnelManager.DisableSplitTunnel(ctx, avm.getDefaultVPNInterface()); err != nil {
			errors = append(errors, fmt.Errorf("failed to disable split tunnel: %w", err))
		}
	}

	// Stop OpenVPN servers
	if avm.openvpnManager != nil {
		servers, err := avm.openvpnManager.ListServers(ctx)
		if err != nil {
			errors = append(errors, fmt.Errorf("failed to list OpenVPN servers: %w", err))
		} else {
			for _, server := range servers {
				if _, err := avm.openvpnManager.StopServer(ctx, server.Name); err != nil {
					errors = append(errors, fmt.Errorf("failed to stop OpenVPN server %s: %w", server.Name, err))
				}
			}
		}
	}

	// Stop WireGuard interfaces - would use actual manager
	// For now, just log that we would stop interfaces
	_ = ctx // Use context

	if len(errors) > 0 {
		return fmt.Errorf("multiple errors during shutdown: %v", errors)
	}

	return nil
}

// detectCapabilities detects system capabilities
func (avm *AgentVPNManager) detectCapabilities(ctx context.Context) {
	capabilities := []string{}

	// Check WireGuard availability - would check actual system
	// For now, assume available
	capabilities = append(capabilities, "wireguard")

	// Check OpenVPN
	// OpenVPN availability check would go here
	capabilities = append(capabilities, "openvpn")

	// Advanced features are always available (software-based)
	capabilities = append(capabilities, "split_tunnel", "kill_switch", "performance")

	avm.capabilities = capabilities
}
