package main

import (
	"testing"
	"time"
)

// TestRouteVerificationResult tests route verification result structure
func TestRouteVerificationResult(t *testing.T) {
	result := RouteVerificationResult{
		Success:      true,
		VerifiedOK:   []string{"192.168.1.0/24", "10.0.0.0/8"},
		VerifiedFail: []string{},
		Error:        "",
	}

	if !result.Success {
		t.Error("Expected success to be true")
	}

	if len(result.VerifiedOK) != 2 {
		t.Errorf("Expected 2 verified OK routes, got %d", len(result.VerifiedOK))
	}

	if len(result.VerifiedFail) != 0 {
		t.Errorf("Expected 0 failed routes, got %d", len(result.VerifiedFail))
	}
}

// TestRouteRollbackSnapshot tests snapshot structure
func TestRouteRollbackSnapshot(t *testing.T) {
	routes := []RouteEntry{
		{DestinationCIDR: "192.168.1.0/24", Gateway: "10.0.0.1", Interface: "eth0"},
		{DestinationCIDR: "10.0.0.0/8", Gateway: "192.168.1.1", Interface: "eth1"},
	}

	snapshot := RouteRollbackSnapshot{
		Timestamp:    time.Now(),
		Routes:       routes,
		SnapshotHash: "test-hash-123",
	}

	if len(snapshot.Routes) != 2 {
		t.Errorf("Expected 2 routes in snapshot, got %d", len(snapshot.Routes))
	}

	if snapshot.SnapshotHash != "test-hash-123" {
		t.Errorf("Expected hash 'test-hash-123', got '%s'", snapshot.SnapshotHash)
	}

	if snapshot.Timestamp.IsZero() {
		t.Error("Expected timestamp to be set")
	}
}

// TestCalculateSnapshotHash tests snapshot hash generation
func TestCalculateSnapshotHash(t *testing.T) {
	agent := &WebSocketAgent{}

	tests := []struct {
		name   string
		routes []RouteEntry
	}{
		{
			name: "Multiple routes",
			routes: []RouteEntry{
				{DestinationCIDR: "192.168.1.0/24"},
				{DestinationCIDR: "192.168.2.0/24"},
				{DestinationCIDR: "192.168.3.0/24"},
			},
		},
		{
			name:   "Empty routes",
			routes: []RouteEntry{},
		},
		{
			name: "Single route",
			routes: []RouteEntry{
				{DestinationCIDR: "10.0.0.0/8"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash := agent.calculateSnapshotHash(tt.routes)

			// Hash should always be non-empty
			if hash == "" {
				t.Error("Expected non-empty hash")
			}

			// Hash should be deterministic
			hash2 := agent.calculateSnapshotHash(tt.routes)
			if hash != hash2 {
				t.Errorf("Expected deterministic hash, got different hashes: %s vs %s", hash, hash2)
			}
		})
	}
}

// TestVerifyRoutesAfterApply tests route verification logic
func TestVerifyRoutesAfterApply(t *testing.T) {
	agent := &WebSocketAgent{}

	nilGateway := (*string)(nil)
	emptyGateway := ""

	tests := []struct {
		name          string
		routes        []AgentRouteExpanded
		expectedOK    int
		expectedFail  int
		expectSuccess bool
	}{
		{
			name: "Routes without gateway (directly connected)",
			routes: []AgentRouteExpanded{
				{DestinationCIDR: "10.8.0.0/24", Gateway: nilGateway},
				{DestinationCIDR: "10.9.0.0/24", Gateway: &emptyGateway},
			},
			expectedOK:    2,
			expectedFail:  0,
			expectSuccess: true,
		},
		{
			name:          "Empty routes list",
			routes:        []AgentRouteExpanded{},
			expectedOK:    0,
			expectedFail:  0,
			expectSuccess: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := agent.verifyRoutesAfterApply(tt.routes, 5*time.Second)

			if len(result.VerifiedOK) != tt.expectedOK {
				t.Errorf("Expected %d OK routes, got %d", tt.expectedOK, len(result.VerifiedOK))
			}

			if len(result.VerifiedFail) != tt.expectedFail {
				t.Errorf("Expected %d failed routes, got %d", tt.expectedFail, len(result.VerifiedFail))
			}

			if result.Success != tt.expectSuccess {
				t.Errorf("Expected success=%v, got %v", tt.expectSuccess, result.Success)
			}
		})
	}
}

// TestRollbackDeltaCalculation tests rollback delta calculation logic
func TestRollbackDeltaCalculation(t *testing.T) {
	agent := &WebSocketAgent{}

	// Simulate current routes (after failed apply)
	currentRoutes := []RouteEntry{
		{DestinationCIDR: "192.168.1.0/24", Gateway: "10.0.0.1", RoutingTableID: 254},
		{DestinationCIDR: "192.168.2.0/24", Gateway: "10.0.0.1", RoutingTableID: 254},
		{DestinationCIDR: "192.168.3.0/24", Gateway: "10.0.0.1", RoutingTableID: 254},
	}

	// Simulate snapshot routes (before changes)
	snapshotRoutes := []RouteEntry{
		{DestinationCIDR: "192.168.1.0/24", Gateway: "10.0.0.1", RoutingTableID: 254},
		{DestinationCIDR: "192.168.4.0/24", Gateway: "10.0.0.1", RoutingTableID: 254},
	}

	// Build maps
	currentMap := make(map[string]RouteEntry)
	for _, route := range currentRoutes {
		key := agent.getRouteKey(route.DestinationCIDR, route.RoutingTableID)
		currentMap[key] = route
	}

	snapshotMap := make(map[string]RouteEntry)
	for _, route := range snapshotRoutes {
		key := agent.getRouteKey(route.DestinationCIDR, route.RoutingTableID)
		snapshotMap[key] = route
	}

	// Calculate what needs to be removed and restored
	toRemove := 0
	toRestore := 0

	for key := range currentMap {
		if _, exists := snapshotMap[key]; !exists {
			toRemove++
		}
	}

	for key := range snapshotMap {
		if _, exists := currentMap[key]; !exists {
			toRestore++
		}
	}

	// Expect: Remove 192.168.2.0/24 and 192.168.3.0/24 (not in snapshot)
	// Expect: Restore 192.168.4.0/24 (in snapshot but not current)
	if toRemove != 2 {
		t.Errorf("Expected 2 routes to remove, got %d", toRemove)
	}

	if toRestore != 1 {
		t.Errorf("Expected 1 route to restore, got %d", toRestore)
	}
}

// TestSnapshotNilHandling tests nil snapshot handling
func TestSnapshotNilHandling(t *testing.T) {
	agent := &WebSocketAgent{}

	err := agent.rollbackToSnapshot(nil)
	if err == nil {
		t.Error("Expected error when rolling back to nil snapshot")
	}

	if err != nil && err.Error() == "" {
		t.Error("Expected non-empty error message")
	}
}

// TestVerificationTimeout tests timeout handling in verification
func TestVerificationTimeout(t *testing.T) {
	agent := &WebSocketAgent{}

	unreachableIP := "255.255.255.255"

	// Test with very short timeout
	routes := []AgentRouteExpanded{
		{DestinationCIDR: "192.168.1.0/24", Gateway: &unreachableIP}, // Unreachable
	}

	result := agent.verifyRoutesAfterApply(routes, 100*time.Millisecond)

	// Should complete quickly even with unreachable gateway
	if len(result.VerifiedFail) != 1 {
		t.Errorf("Expected 1 failed route due to unreachable gateway, got %d", len(result.VerifiedFail))
	}

	if result.Success {
		t.Error("Expected verification to fail for unreachable gateway")
	}
}
