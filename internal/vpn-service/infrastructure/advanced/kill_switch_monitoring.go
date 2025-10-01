package advanced

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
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
	// Check if interface exists and is up
	cmd := exec.Command("ip", "link", "show", ks.vpnInterface)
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
		cmd := exec.CommandContext(ctx, "sh", "-c", rule)
		if err := cmd.Run(); err != nil {
			fmt.Printf("Warning: failed to apply emergency rule: %v\n", err)
		}
	}

	return nil
}
