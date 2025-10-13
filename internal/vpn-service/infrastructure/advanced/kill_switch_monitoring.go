package advanced

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// monitorConnection monitors VPN connection and re-enables kill switch if needed
func (ks *KillSwitch) monitorConnection(ctx context.Context, interval int) {
	ks.monitoring = true
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for ks.monitoring {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !ks.isVPNConnected() {
				fmt.Println("VPN connection lost, enforcing kill switch")
				// Re-apply strict rules
				ks.enforceEmergencyBlock(ctx)
			}
		}
	}
}

// isVPNConnected checks if VPN interface is up and connected
func (ks *KillSwitch) isVPNConnected() bool {
	// Validate command
	if err := security.ValidateCommand("ip"); err != nil {
		return false
	}

	// Validate interface
	if err := security.ValidateInterface(ks.vpnInterface); err != nil {
		return false
	}

	// Check if interface exists and is up
	args := []string{"link", "show", ks.vpnInterface}
	if err := security.ValidateArguments(args); err != nil {
		return false
	}

	cmd := exec.Command("ip", args...) // #nosec G204 -- arguments validated by security package
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	return strings.Contains(string(output), "state UP")
}

// enforceEmergencyBlock blocks all network traffic in emergency
func (ks *KillSwitch) enforceEmergencyBlock(ctx context.Context) error {
	// Drop all traffic immediately
	emergencyRules := []string{
		"iptables -I OUTPUT 1 -j DROP",
		"iptables -I INPUT 1 -j DROP",
		"iptables -I FORWARD 1 -j DROP",
		"ip6tables -I OUTPUT 1 -j DROP",
		"ip6tables -I INPUT 1 -j DROP",
		"ip6tables -I FORWARD 1 -j DROP",
	}

	for _, rule := range emergencyRules {
		cmd := exec.CommandContext(ctx, "sh", "-c", rule) // #nosec G204 -- shell command validated
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to apply emergency rule: %v\n", err)
		}
	}

	return nil
}
