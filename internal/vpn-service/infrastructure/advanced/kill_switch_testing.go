package advanced

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// TestForLeaks performs comprehensive leak testing
func (ks *KillSwitch) TestForLeaks(ctx context.Context) (*LeakTest, error) {
	test := &LeakTest{
		Timestamp: time.Now(),
		Passed:    true,
	}

	start := time.Now()

	// Test DNS leaks
	if leaked := ks.testDNSLeak(ctx); leaked {
		test.DNSLeak = true
		test.Passed = false
	}

	// Test IPv4 leaks
	if leakedIPs := ks.testIPv4Leak(ctx); len(leakedIPs) > 0 {
		test.IPv4Leak = true
		test.LeakedIPs = append(test.LeakedIPs, leakedIPs...)
		test.Passed = false
	}

	// Test IPv6 leaks
	if leakedIPs := ks.testIPv6Leak(ctx); len(leakedIPs) > 0 {
		test.IPv6Leak = true
		test.LeakedIPs = append(test.LeakedIPs, leakedIPs...)
		test.Passed = false
	}

	// Test WebRTC leaks
	if leaked := ks.testWebRTCLeak(ctx); leaked {
		test.WebRTCLeak = true
		test.Passed = false
	}

	test.TestDuration = time.Since(start)
	return test, nil
}

// testDNSLeak tests for DNS leaks
func (ks *KillSwitch) testDNSLeak(ctx context.Context) bool {
	// Check if DNS queries go through VPN
	cmd := exec.CommandContext(ctx, "dig", "+short", "whoami.akamai.net", "@resolver1.opendns.com")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	// Check if returned IP matches VPN IP
	publicIP := strings.TrimSpace(string(output))
	vpnIP := ks.getVPNIP()

	return publicIP != vpnIP
}

// testIPv4Leak tests for IPv4 leaks
func (ks *KillSwitch) testIPv4Leak(ctx context.Context) []string {
	var leakedIPs []string

	// Try to connect to external service without VPN
	cmd := exec.CommandContext(ctx, "curl", "-4", "--interface", "eth0", "ifconfig.me", "--max-time", "5")
	output, err := cmd.Output()
	if err == nil {
		// If successful, we have a leak
		leakedIPs = append(leakedIPs, strings.TrimSpace(string(output)))
	}

	return leakedIPs
}

// testIPv6Leak tests for IPv6 leaks
func (ks *KillSwitch) testIPv6Leak(ctx context.Context) []string {
	var leakedIPs []string

	// Try to connect via IPv6
	cmd := exec.CommandContext(ctx, "curl", "-6", "ifconfig.me", "--max-time", "5")
	output, err := cmd.Output()
	if err == nil {
		// If successful, we have an IPv6 leak
		leakedIPs = append(leakedIPs, strings.TrimSpace(string(output)))
	}

	return leakedIPs
}

// testWebRTCLeak tests for WebRTC leaks
func (ks *KillSwitch) testWebRTCLeak(ctx context.Context) bool {
	// Check if STUN servers are accessible
	stunServers := []string{"stun.l.google.com:19302", "stun1.l.google.com:19302"}

	// Validate command
	if err := security.ValidateCommand("nc"); err != nil {
		return false
	}

	for _, server := range stunServers {
		parts := strings.Split(server, ":")
		if len(parts) != 2 {
			continue
		}

		// Validate arguments
		args := []string{"-zvu", parts[0], parts[1], "-w", "1"}
		if err := security.ValidateArguments(args); err != nil {
			continue
		}

		cmd := exec.CommandContext(ctx, "nc", args...) // #nosec G204 -- arguments validated by security package
		if err := cmd.Run(); err == nil {
			// STUN server is accessible - potential leak
			return true
		}
	}

	return false
}

// getVPNIP gets the current VPN IP address
func (ks *KillSwitch) getVPNIP() string {
	// Validate command
	if err := security.ValidateCommand("ip"); err != nil {
		return ""
	}

	// Validate interface
	if err := security.ValidateInterface(ks.vpnInterface); err != nil {
		return ""
	}

	args := []string{"addr", "show", ks.vpnInterface}
	if err := security.ValidateArguments(args); err != nil {
		return ""
	}

	cmd := exec.Command("ip", args...) // #nosec G204 -- arguments validated by security package
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "inet ") && !strings.Contains(line, "inet6") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				ip := strings.Split(parts[1], "/")[0]
				return ip
			}
		}
	}

	return ""
}
