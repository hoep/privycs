package usecases

import (
	"context"
	"testing"
)

// TestComplexScenario_MultipleRoutesToSameDestination tests handling of multiple routes to same network
func TestComplexScenario_MultipleRoutesToSameDestination(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Setup: Two route templates to same destination (192.168.50.0/24)
	// Template 1: Via gateway 10.100.10.20 on wgRouter1
	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Munich Office Primary",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.100.10.20",
		InterfaceName:   "wgRouter1",
		Metric:          100,
	}

	// Template 2: Via gateway 10.100.10.21 on wgRouter2 (backup)
	mockRepo.templates["template-2"] = &RouteTemplate{
		ID:              "template-2",
		TemplateName:    "Munich Office Backup",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.100.10.21",
		InterfaceName:   "wgRouter2",
		Metric:          200,
	}

	// Setup interfaces and peers
	mockRepo.interfaces["agent-1:wgRouter1"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wgRouter1",
		AgentID: "agent-1",
	}

	mockRepo.interfaces["agent-1:wgRouter2"] = &WireGuardInterface{
		ID:      "iface-2",
		Name:    "wgRouter2",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.100.10.20",
			AllowedIPs:  []string{"10.100.10.0/24"},
		},
	}

	mockRepo.peers["iface-2"] = []WireGuardPeer{
		{
			ID:          "peer-2",
			InterfaceID: "iface-2",
			VPNIPv4:     "10.100.10.21",
			AllowedIPs:  []string{"10.100.10.0/24"},
		},
	}

	// Two assignments for same agent
	mockRepo.assignments = []RouteAssignment{
		{
			ID:              "assignment-1",
			RouteTemplateID: "template-1",
			AgentID:         "agent-1",
			Enabled:         true,
		},
		{
			ID:              "assignment-2",
			RouteTemplateID: "template-2",
			AgentID:         "agent-1",
			Enabled:         true,
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Execute: Sync all routes
	err := manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-1")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Both peers should have the destination network
	peer1IPs := mockRepo.updatedPeerIPs["peer-1"]
	peer2IPs := mockRepo.updatedPeerIPs["peer-2"]

	// Peer 1 should have added 192.168.50.0/24
	foundInPeer1 := false
	for _, ip := range peer1IPs {
		if ip == "192.168.50.0/24" {
			foundInPeer1 = true
		}
	}

	// Peer 2 should have added 192.168.50.0/24
	foundInPeer2 := false
	for _, ip := range peer2IPs {
		if ip == "192.168.50.0/24" {
			foundInPeer2 = true
		}
	}

	if !foundInPeer1 {
		t.Error("Primary route peer-1 should have 192.168.50.0/24 in AllowedIPs")
	}

	if !foundInPeer2 {
		t.Error("Backup route peer-2 should have 192.168.50.0/24 in AllowedIPs")
	}
}

// TestComplexScenario_PeerSelectionWithMultiplePeers tests peer selection when interface has multiple peers
func TestComplexScenario_PeerSelectionWithMultiplePeers(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	wgInterface := &WireGuardInterface{
		ID:            "iface-1",
		Name:          "wgRouter1",
		AgentID:       "agent-1",
		InterfaceType: "server",
	}

	// Multiple peers on same interface
	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.5",
			Endpoint:    "203.0.113.10:51820",
			AllowedIPs:  []string{"10.8.0.5/32"},
		},
		{
			ID:          "peer-2",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.10",
			Endpoint:    "203.0.113.20:51820",
			AllowedIPs:  []string{"10.8.0.10/32"},
		},
		{
			ID:          "peer-3",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.15",
			Endpoint:    "203.0.113.30:51820",
			AllowedIPs:  []string{"10.8.0.15/32"},
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Test 1: Find peer by VPN IP match
	peer, err := manager.FindPeerForRoute(context.Background(), wgInterface, "10.8.0.10")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if peer.ID != "peer-2" {
		t.Errorf("Expected peer-2, got %s", peer.ID)
	}

	// Test 2: Find peer by endpoint match
	peer, err = manager.FindPeerForRoute(context.Background(), wgInterface, "203.0.113.30")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if peer.ID != "peer-3" {
		t.Errorf("Expected peer-3, got %s", peer.ID)
	}

	// Test 3: Gateway not matching any peer should return error
	peer, err = manager.FindPeerForRoute(context.Background(), wgInterface, "10.100.10.99")
	if err == nil {
		t.Error("Expected error when gateway doesn't match any peer")
	}
}

// TestComplexScenario_AgentGroupDynamicMembership tests route syncing with dynamic agent group membership
func TestComplexScenario_AgentGroupDynamicMembership(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Setup route template
	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Shared Resource",
		DestinationCIDR: "192.168.100.0/24",
		Gateway:         "10.8.0.1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	// Setup interfaces for multiple agents
	mockRepo.interfaces["agent-1:wg0"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wg0",
		AgentID: "agent-1",
	}

	mockRepo.interfaces["agent-2:wg0"] = &WireGuardInterface{
		ID:      "iface-2",
		Name:    "wg0",
		AgentID: "agent-2",
	}

	mockRepo.interfaces["agent-3:wg0"] = &WireGuardInterface{
		ID:      "iface-3",
		Name:    "wg0",
		AgentID: "agent-3",
	}

	// Each interface has one peer
	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{ID: "peer-1", InterfaceID: "iface-1", VPNIPv4: "10.8.0.1", AllowedIPs: []string{}},
	}

	mockRepo.peers["iface-2"] = []WireGuardPeer{
		{ID: "peer-2", InterfaceID: "iface-2", VPNIPv4: "10.8.0.1", AllowedIPs: []string{}},
	}

	mockRepo.peers["iface-3"] = []WireGuardPeer{
		{ID: "peer-3", InterfaceID: "iface-3", VPNIPv4: "10.8.0.1", AllowedIPs: []string{}},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Scenario 1: Initially only agent-1 and agent-2 in group
	mockRepo.assignments = []RouteAssignment{
		{
			ID:              "assignment-1",
			RouteTemplateID: "template-1",
			AgentID:         "agent-1",
			Enabled:         true,
		},
		{
			ID:              "assignment-2",
			RouteTemplateID: "template-1",
			AgentID:         "agent-2",
			Enabled:         true,
		},
	}

	// Sync agent-1
	err := manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("Sync agent-1 failed: %v", err)
	}

	// Sync agent-2
	err = manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-2")
	if err != nil {
		t.Fatalf("Sync agent-2 failed: %v", err)
	}

	// Verify peer-1 and peer-2 have the route
	if len(mockRepo.updatedPeerIPs["peer-1"]) == 0 {
		t.Error("peer-1 should have AllowedIPs updated")
	}

	if len(mockRepo.updatedPeerIPs["peer-2"]) == 0 {
		t.Error("peer-2 should have AllowedIPs updated")
	}

	// peer-3 should not have updates yet
	if len(mockRepo.updatedPeerIPs["peer-3"]) != 0 {
		t.Error("peer-3 should not have AllowedIPs updated yet")
	}

	// Scenario 2: Add agent-3 to group
	mockRepo.assignments = append(mockRepo.assignments, RouteAssignment{
		ID:              "assignment-3",
		RouteTemplateID: "template-1",
		AgentID:         "agent-3",
		Enabled:         true,
	})

	// Sync agent-3 (simulating agent connection after group membership change)
	err = manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-3")
	if err != nil {
		t.Fatalf("Sync agent-3 failed: %v", err)
	}

	// Now peer-3 should have the route
	if len(mockRepo.updatedPeerIPs["peer-3"]) == 0 {
		t.Error("peer-3 should have AllowedIPs updated after joining group")
	}
}

// TestComplexScenario_ConcurrentRouteSyncs tests concurrent sync operations
func TestComplexScenario_ConcurrentRouteSyncs(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A (needs DB / system mock; Phase F rewrites with sqlmock)")
	}
	mockRepo := NewMockRoutingRepository()

	// Setup
	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Test Route",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.8.0.1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	mockRepo.interfaces["agent-1:wg0"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wg0",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{ID: "peer-1", InterfaceID: "iface-1", VPNIPv4: "10.8.0.1", AllowedIPs: []string{}},
	}

	mockRepo.assignments = []RouteAssignment{
		{
			ID:              "assignment-1",
			RouteTemplateID: "template-1",
			AgentID:         "agent-1",
			Enabled:         true,
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Execute concurrent syncs
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			err := manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-1")
			if err != nil {
				t.Errorf("Concurrent sync failed: %v", err)
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify peer was updated (final state should be consistent)
	if len(mockRepo.updatedPeerIPs["peer-1"]) == 0 {
		t.Error("peer-1 should have AllowedIPs after concurrent syncs")
	}
}

// TestComplexScenario_ErrorRecovery tests error handling and recovery
func TestComplexScenario_ErrorRecovery(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Setup valid template
	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Valid Route",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.8.0.1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	// Setup invalid template (missing destination CIDR)
	mockRepo.templates["template-2"] = &RouteTemplate{
		ID:              "template-2",
		TemplateName:    "Invalid Route",
		DestinationCIDR: "", // Missing!
		Gateway:         "10.8.0.1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	mockRepo.interfaces["agent-1:wg0"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wg0",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{ID: "peer-1", InterfaceID: "iface-1", VPNIPv4: "10.8.0.1", AllowedIPs: []string{}},
	}

	// Mix of valid and invalid assignments
	mockRepo.assignments = []RouteAssignment{
		{
			ID:              "assignment-1",
			RouteTemplateID: "template-1",
			AgentID:         "agent-1",
			Enabled:         true,
		},
		{
			ID:              "assignment-2",
			RouteTemplateID: "template-2",
			AgentID:         "agent-1",
			Enabled:         true,
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Execute: Sync should handle errors gracefully
	err := manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-1")

	// Should succeed overall (graceful error handling)
	if err != nil {
		t.Errorf("Expected graceful error handling, got error: %v", err)
	}

	// Verify only the valid route was synced (1 route CIDR added)
	peer := mockRepo.peers["iface-1"][0]
	if len(peer.AllowedIPs) != 1 {
		t.Errorf("Expected 1 AllowedIP (valid route only), got %d: %v", len(peer.AllowedIPs), peer.AllowedIPs)
	}

	// Verify the valid route was added
	if peer.AllowedIPs[0] != "192.168.50.0/24" {
		t.Errorf("Expected valid route 192.168.50.0/24, got: %s", peer.AllowedIPs[0])
	}
}

// TestComplexScenario_RouteRemovalAndReAddition tests removing and re-adding routes
func TestComplexScenario_RouteRemovalAndReAddition(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Test Route",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.8.0.1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	mockRepo.interfaces["agent-1:wg0"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wg0",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.1",
			AllowedIPs:  []string{"10.8.0.0/24", "192.168.50.0/24"},
		},
	}

	assignment := RouteAssignment{
		ID:              "assignment-1",
		RouteTemplateID: "template-1",
		AgentID:         "agent-1",
		Enabled:         true,
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Step 1: Remove route
	err := manager.RemoveRouteFromWireGuardAllowedIPs(context.Background(), assignment, "agent-1")
	if err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	// Verify route removed
	updatedIPs := mockRepo.updatedPeerIPs["peer-1"]
	for _, ip := range updatedIPs {
		if ip == "192.168.50.0/24" {
			t.Error("Route should be removed from AllowedIPs")
		}
	}

	// Step 2: Re-add route
	// Reset peer state to simulate config application
	mockRepo.peers["iface-1"][0].AllowedIPs = updatedIPs

	err = manager.AddRouteToWireGuardAllowedIPs(context.Background(), assignment, "agent-1")
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	// Verify route re-added
	finalIPs := mockRepo.updatedPeerIPs["peer-1"]
	found := false
	for _, ip := range finalIPs {
		if ip == "192.168.50.0/24" {
			found = true
		}
	}

	if !found {
		t.Error("Route should be re-added to AllowedIPs")
	}
}

// TestComplexScenario_IPv4AndIPv6MixedRoutes tests handling of mixed IPv4/IPv6 routes
func TestComplexScenario_IPv4AndIPv6MixedRoutes(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// IPv4 route
	mockRepo.templates["template-ipv4"] = &RouteTemplate{
		ID:              "template-ipv4",
		TemplateName:    "IPv4 Route",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.8.0.1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	// IPv6 route
	mockRepo.templates["template-ipv6"] = &RouteTemplate{
		ID:              "template-ipv6",
		TemplateName:    "IPv6 Route",
		DestinationCIDR: "2001:db8::/32",
		Gateway:         "fd00::1",
		InterfaceName:   "wg0",
		Metric:          100,
	}

	mockRepo.interfaces["agent-1:wg0"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wg0",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.1",
			VPNIPv6:     "fd00::1",
			AllowedIPs:  []string{},
		},
	}

	mockRepo.assignments = []RouteAssignment{
		{
			ID:              "assignment-ipv4",
			RouteTemplateID: "template-ipv4",
			AgentID:         "agent-1",
			Enabled:         true,
		},
		{
			ID:              "assignment-ipv6",
			RouteTemplateID: "template-ipv6",
			AgentID:         "agent-1",
			Enabled:         true,
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Sync both routes
	err := manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("Sync failed: %v", err)
	}

	// Verify both IPv4 and IPv6 routes are added
	updatedIPs := mockRepo.updatedPeerIPs["peer-1"]

	hasIPv4 := false
	hasIPv6 := false

	for _, ip := range updatedIPs {
		if ip == "192.168.50.0/24" {
			hasIPv4 = true
		}
		if ip == "2001:db8::/32" {
			hasIPv6 = true
		}
	}

	if !hasIPv4 {
		t.Error("IPv4 route should be in AllowedIPs")
	}

	if !hasIPv6 {
		t.Error("IPv6 route should be in AllowedIPs")
	}
}
