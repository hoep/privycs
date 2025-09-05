package metrics

import (
	"context"
	"testing"
	"time"
)

func TestNewCollector(t *testing.T) {
	intervalSeconds := 5
	collector := NewCollector(intervalSeconds)

	if collector == nil {
		t.Fatal("NewCollector returned nil")
	}

	expectedInterval := time.Duration(intervalSeconds) * time.Second
	if collector.interval != expectedInterval {
		t.Errorf("Expected interval %v, got %v", expectedInterval, collector.interval)
	}

	if collector.maxBufferSize != 1000 {
		t.Errorf("Expected maxBufferSize 1000, got %d", collector.maxBufferSize)
	}
}

func TestCollectorStartStop(t *testing.T) {
	collector := NewCollector(5)
	ctx := context.Background()

	// Test Start
	err := collector.Start(ctx)
	if err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if !collector.running {
		t.Error("Expected collector to be running after Start")
	}

	// Test Start when already running
	err = collector.Start(ctx)
	if err == nil {
		t.Error("Expected error when starting already running collector")
	}

	// Test Stop
	err = collector.Stop()
	if err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if collector.running {
		t.Error("Expected collector to not be running after Stop")
	}
}

func TestCollectorMetricsBuffer(t *testing.T) {
	collector := NewCollector(5)

	// Test initial state
	metrics := collector.GetMetrics()
	if len(metrics) != 0 {
		t.Errorf("Expected empty buffer initially, got %d items", len(metrics))
	}

	latest := collector.GetLatestMetrics()
	if latest != nil {
		t.Error("Expected no latest metrics initially")
	}

	// Test ClearBuffer
	collector.ClearBuffer()
	metrics = collector.GetMetrics()
	if len(metrics) != 0 {
		t.Errorf("Expected empty buffer after clear, got %d items", len(metrics))
	}
}

func TestParseUint64(t *testing.T) {
	tests := []struct {
		input    string
		expected uint64
	}{
		{"123", 123},
		{"0", 0},
		{"999999999", 999999999},
		{"invalid", 0}, // Should return 0 for invalid input
		{"", 0},        // Should return 0 for empty string
	}

	for _, test := range tests {
		result := parseUint64(test.input)
		if result != test.expected {
			t.Errorf("parseUint64(%s) = %d, expected %d", test.input, result, test.expected)
		}
	}
}

func TestCollectorHelperFunctions(t *testing.T) {
	collector := NewCollector(5)

	// Test isSupportedFilesystem
	supportedFS := []string{"ext4", "ext3", "ext2", "xfs", "btrfs"}
	for _, fs := range supportedFS {
		if !collector.isSupportedFilesystem(fs) {
			t.Errorf("Expected %s to be supported filesystem", fs)
		}
	}

	unsupportedFS := []string{"tmpfs", "proc", "sysfs", "devfs"}
	for _, fs := range unsupportedFS {
		if collector.isSupportedFilesystem(fs) {
			t.Errorf("Expected %s to not be supported filesystem", fs)
		}
	}
}
