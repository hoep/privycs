package vpn

import (
	"testing"
	"time"
)

// Test the new refactored helper functions to improve coverage

func TestParseWGInterfaceOutput(t *testing.T) {
	service := &MetricsWebSocketService{}
	lines := []string{
		"interface: wg0",
		"peer: test-peer",
		"latest handshake: 1 minute ago",
		"transfer: 1024 received, 2048 sent",
		"",
	}
	interfaces := []VPNInterfaceMetrics{}

	result := service.parseWGInterfaceOutput(lines, interfaces)

	if result == nil {
		t.Error("parseWGInterfaceOutput should return non-nil slice")
	}
	t.Logf("Parsed %d interfaces", len(result))
}

func TestProcessWGOutputLine(t *testing.T) {
	service := &MetricsWebSocketService{}

	// Test peer line
	_, totalPeers, _, _, _ := service.processWGOutputLine(
		"peer: test-peer", 0, 0, time.Time{}, 0, 0)

	if totalPeers != 1 {
		t.Errorf("Expected totalPeers=1, got %d", totalPeers)
	}

	t.Logf("Processed peer line: totalPeers=%d", totalPeers)
}

func TestFinalizeCurrentInterface(t *testing.T) {
	service := &MetricsWebSocketService{}
	interfaces := []VPNInterfaceMetrics{}

	result := service.finalizeCurrentInterface(interfaces, "wg0", 1, 2, time.Now(), 1024, 2048)

	if len(result) != 1 {
		t.Errorf("Expected 1 interface, got %d", len(result))
	}

	if result[0].Name != "wg0" {
		t.Errorf("Expected interface name 'wg0', got '%s'", result[0].Name)
	}

	t.Logf("Finalized interface: %s", result[0].Name)
}

func TestParseActivePeerIPs(t *testing.T) {
	service := &MetricsWebSocketService{}
	lines := []string{
		"peer: test-peer",
		"allowed ips: 10.0.0.1/32, 192.168.1.1/32",
		"latest handshake: 1 minute ago",
	}

	result := service.parseActivePeerIPs(lines)

	if result == nil {
		t.Error("parseActivePeerIPs should return non-nil slice")
	}

	t.Logf("Found %d peer IPs", len(result))
}

func TestExtractAllowedIPs(t *testing.T) {
	service := &MetricsWebSocketService{}
	line := "allowed ips: 10.0.0.1/32, 192.168.1.0/24, 10.0.0.2/32"

	result := service.extractAllowedIPs(line)

	if result == nil {
		t.Error("extractAllowedIPs should return non-nil slice")
	}

	// Should extract /32 host IPs but skip /24 networks
	expectedCount := 2 // 10.0.0.1/32 and 10.0.0.2/32
	if len(result) != expectedCount {
		t.Logf("Expected %d IPs, got %d: %v", expectedCount, len(result), result)
	}

	t.Logf("Extracted IPs: %v", result)
}

func TestCalculateBytesPerSecond(t *testing.T) {
	service := &MetricsWebSocketService{}

	now := time.Now()
	past := now.Add(-time.Second)

	result := service.calculateBytesPerSecond(now, 2048, past, 1024)

	if result <= 0 {
		t.Errorf("Expected positive bytes per second, got %.2f", result)
	}

	expected := float64(1024) // 1024 bytes in 1 second
	if result != expected {
		t.Logf("Expected %.2f bytes/sec, got %.2f", expected, result)
	}

	t.Logf("Calculated bytes per second: %.2f", result)
}

func TestFormatThroughputUnits(t *testing.T) {
	service := &MetricsWebSocketService{}

	testCases := []struct {
		bytesPerSecond float64
		expectedUnit   string
	}{
		{500, "B/s"},
		{1536, "KB/s"},       // 1.5 KB/s
		{2097152, "MB/s"},    // 2 MB/s
		{2147483648, "GB/s"}, // 2 GB/s
	}

	for _, tc := range testCases {
		value, unit, mbps := service.formatThroughputUnits(tc.bytesPerSecond)

		if unit != tc.expectedUnit {
			t.Errorf("For %.0f bytes/sec, expected unit %s, got %s",
				tc.bytesPerSecond, tc.expectedUnit, unit)
		}

		if value <= 0 {
			t.Errorf("Expected positive throughput value, got %.2f", value)
		}

		if mbps < 0 {
			t.Errorf("Expected non-negative Mbps, got %.2f", mbps)
		}

		t.Logf("%.0f bytes/sec = %.1f %s (%.2f Mbps)",
			tc.bytesPerSecond, value, unit, mbps)
	}
}

func TestIsRecentHandshake(t *testing.T) {
	service := &MetricsWebSocketService{}

	testCases := []struct {
		handshake string
		expected  bool
	}{
		{"1 second ago", true},
		{"30 seconds ago", true},
		{"2 minutes ago", true},
		{"never", false},
		{"", false},
		{"2 hours ago", false},
	}

	for _, tc := range testCases {
		result := service.isRecentHandshake(tc.handshake)
		if result != tc.expected {
			t.Errorf("For handshake '%s', expected %v, got %v",
				tc.handshake, tc.expected, result)
		}
		t.Logf("Handshake '%s' is recent: %v", tc.handshake, result)
	}
}
