package config

import (
	"testing"
)

// TestNewDefaultExternalInterfaceDetector tests constructor
func TestNewDefaultExternalInterfaceDetector(t *testing.T) {
	detector := NewDefaultExternalInterfaceDetector()
	if detector == nil {
		t.Fatal("NewDefaultExternalInterfaceDetector() returned nil")
	}
}

// TestDetectExternalInterface tests interface detection
func TestDetectExternalInterface(t *testing.T) {
	detector := NewDefaultExternalInterfaceDetector()

	t.Run("detect external interface", func(t *testing.T) {
		iface, err := detector.DetectExternalInterface()
		if err != nil {
			// It's OK if detection fails in test environment
			t.Skipf("Interface detection not available in test environment: %v", err)
			return
		}

		if iface == "" {
			t.Error("DetectExternalInterface() returned empty interface name")
		}

		// Check that it's not a VPN interface
		if len(iface) >= 2 && iface[:2] == "wg" {
			t.Error("DetectExternalInterface() should not return WireGuard interface")
		}

		if len(iface) >= 3 && iface[:3] == "tun" {
			t.Error("DetectExternalInterface() should not return tunnel interface")
		}
	})
}

// TestGetDefaultRoute tests default route detection
func TestGetDefaultRoute(t *testing.T) {
	detector := NewDefaultExternalInterfaceDetector()

	t.Run("get default route", func(t *testing.T) {
		iface, err := detector.GetDefaultRoute()
		if err != nil {
			// It's OK if /proc/net/route doesn't exist in test environment
			t.Skipf("Default route detection not available: %v", err)
			return
		}

		if iface == "" {
			t.Error("GetDefaultRoute() returned empty interface name")
		}
	})
}

// TestDetectAllExternalInterfaces tests detection of all external interfaces
func TestDetectAllExternalInterfaces(t *testing.T) {
	detector := NewDefaultExternalInterfaceDetector()

	t.Run("detect all external interfaces", func(t *testing.T) {
		interfaces, err := detector.DetectAllExternalInterfaces()
		if err != nil {
			t.Skipf("External interface detection not available: %v", err)
			return
		}

		if len(interfaces) == 0 {
			t.Error("DetectAllExternalInterfaces() should return at least one interface")
		}

		// Check that no VPN interfaces are returned
		for _, iface := range interfaces {
			if len(iface) >= 2 && iface[:2] == "wg" {
				t.Errorf("DetectAllExternalInterfaces() should not return WireGuard interface: %s", iface)
			}
			if len(iface) >= 3 && iface[:3] == "tun" {
				t.Errorf("DetectAllExternalInterfaces() should not return tunnel interface: %s", iface)
			}
			if len(iface) >= 3 && iface[:3] == "tap" {
				t.Errorf("DetectAllExternalInterfaces() should not return tap interface: %s", iface)
			}
		}
	})
}

// BenchmarkDetectExternalInterface benchmarks interface detection
func BenchmarkDetectExternalInterface(b *testing.B) {
	detector := NewDefaultExternalInterfaceDetector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = detector.DetectExternalInterface()
	}
}

// BenchmarkGetDefaultRoute benchmarks default route detection
func BenchmarkGetDefaultRoute(b *testing.B) {
	detector := NewDefaultExternalInterfaceDetector()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = detector.GetDefaultRoute()
	}
}
