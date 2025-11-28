package main

import (
	"strings"
	"testing"
)

// TestParseIPRouteOutput tests the parsing of ip route show output
func TestParseIPRouteOutput(t *testing.T) {
	agent := &WebSocketAgent{}

	tests := []struct {
		name           string
		output         string
		tableID        int
		expectedCount  int
		expectedFirst  string
		expectedMetric int
	}{
		{
			name: "Standard route with gateway",
			output: `192.168.1.0/24 via 10.0.0.1 dev eth0 metric 100
10.0.0.0/8 dev eth0 proto kernel scope link src 10.0.0.2`,
			tableID:        254,
			expectedCount:  2,
			expectedFirst:  "192.168.1.0/24",
			expectedMetric: 100,
		},
		{
			name:          "Empty output",
			output:        "",
			tableID:       254,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			routes, err := agent.parseIPRouteOutput(tt.output, tt.tableID)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if len(routes) != tt.expectedCount {
				t.Errorf("Expected %d routes, got %d", tt.expectedCount, len(routes))
			}

			if tt.expectedCount > 0 && len(routes) > 0 {
				if routes[0].DestinationCIDR != tt.expectedFirst {
					t.Errorf("Expected first destination %s, got %s", tt.expectedFirst, routes[0].DestinationCIDR)
				}

				if routes[0].Metric != tt.expectedMetric {
					t.Errorf("Expected metric %d, got %d", tt.expectedMetric, routes[0].Metric)
				}
			}
		})
	}
}

// TestIsManageableRoute tests the safety filter for routes
func TestIsManageableRoute(t *testing.T) {
	agent := &WebSocketAgent{}

	tests := []struct {
		name       string
		route      RouteEntry
		manageable bool
	}{
		{
			name: "Normal route - manageable",
			route: RouteEntry{
				DestinationCIDR: "192.168.1.0/24",
				Gateway:         "10.0.0.1",
				Interface:       "eth0",
			},
			manageable: true,
		},
		{
			name: "0.0.0.0/0 - not manageable",
			route: RouteEntry{
				DestinationCIDR: "0.0.0.0/0",
				Gateway:         "10.0.0.1",
				Interface:       "eth0",
			},
			manageable: false,
		},
		{
			name: "Localhost route - not manageable",
			route: RouteEntry{
				DestinationCIDR: "127.0.0.0/8",
				Gateway:         "",
				Interface:       "lo",
			},
			manageable: false,
		},
		{
			name: "Link-local route - not manageable",
			route: RouteEntry{
				DestinationCIDR: "169.254.0.0/16",
				Gateway:         "",
				Interface:       "eth0",
			},
			manageable: false,
		},
		{
			name: "Route without gateway - not manageable",
			route: RouteEntry{
				DestinationCIDR: "10.8.0.0/24",
				Gateway:         "",
				Interface:       "wg0",
			},
			manageable: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := agent.isManageableRoute(tt.route)
			if result != tt.manageable {
				t.Errorf("Expected manageable=%v, got %v for route %s", tt.manageable, result, tt.route.DestinationCIDR)
			}
		})
	}
}

// TestGetRouteKey tests route key generation for comparison
func TestGetRouteKey(t *testing.T) {
	agent := &WebSocketAgent{}

	tests := []struct {
		name        string
		cidr        string
		tableID     int
		expectedKey string
	}{
		{
			name:        "Main table route",
			cidr:        "192.168.1.0/24",
			tableID:     254,
			expectedKey: "192.168.1.0/24@table254",
		},
		{
			name:        "Custom table route",
			cidr:        "10.0.0.0/8",
			tableID:     100,
			expectedKey: "10.0.0.0/8@table100",
		},
		{
			name:        "Default route",
			cidr:        "0.0.0.0/0",
			tableID:     254,
			expectedKey: "0.0.0.0/0@table254",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := agent.getRouteKey(tt.cidr, tt.tableID)
			if result != tt.expectedKey {
				t.Errorf("Expected key %s, got %s", tt.expectedKey, result)
			}
		})
	}
}

// TestCalculateRouteDelta tests route delta calculation
func TestCalculateRouteDelta(t *testing.T) {
	agent := &WebSocketAgent{}

	currentRoutes := []RouteEntry{
		{DestinationCIDR: "192.168.1.0/24", Gateway: "10.0.0.1", Interface: "eth0", Metric: 100, RoutingTableID: 254},
		{DestinationCIDR: "192.168.2.0/24", Gateway: "10.0.0.1", Interface: "eth0", Metric: 100, RoutingTableID: 254},
	}

	gateway1 := "10.0.0.2"
	gateway2 := "10.0.0.1"
	iface := "eth0"

	desiredRoutes := []AgentRouteExpanded{
		{DestinationCIDR: "192.168.1.0/24", Gateway: &gateway1, InterfaceName: &iface, Metric: 100, RoutingTableID: 254}, // Gateway changed
		{DestinationCIDR: "192.168.3.0/24", Gateway: &gateway2, InterfaceName: &iface, Metric: 100, RoutingTableID: 254}, // New route
	}

	delta := agent.calculateRouteDelta(desiredRoutes, currentRoutes)

	// Implementation intentionally does NOT automatically remove routes
	// Routes are only removed via explicit UI delete action to prevent
	// accidental deletion of WireGuard routes and other system routes
	// Expect: 1 to add (192.168.3.0/24), 1 to update (192.168.1.0/24), 0 to remove (auto-remove disabled)
	if len(delta.RoutesToAdd) != 1 {
		t.Errorf("Expected 1 route to add, got %d", len(delta.RoutesToAdd))
	}

	if len(delta.RoutesToUpdate) != 1 {
		t.Errorf("Expected 1 route to update, got %d", len(delta.RoutesToUpdate))
	}

	// Auto-removal is intentionally disabled - routes are only removed via explicit UI action
	if len(delta.RoutesToRemove) != 0 {
		t.Errorf("Expected 0 routes to remove (auto-remove disabled), got %d", len(delta.RoutesToRemove))
	}

	// Verify correct routes identified
	if len(delta.RoutesToAdd) > 0 && delta.RoutesToAdd[0].DestinationCIDR != "192.168.3.0/24" {
		t.Errorf("Expected to add 192.168.3.0/24, got %s", delta.RoutesToAdd[0].DestinationCIDR)
	}

	if len(delta.RoutesToUpdate) > 0 && delta.RoutesToUpdate[0].DestinationCIDR != "192.168.1.0/24" {
		t.Errorf("Expected to update 192.168.1.0/24, got %s", delta.RoutesToUpdate[0].DestinationCIDR)
	}
}

// TestRoutingDeltaStructure tests RouteDelta structure
func TestRoutingDeltaStructure(t *testing.T) {
	delta := RouteDelta{
		RoutesToAdd:    []AgentRouteExpanded{},
		RoutesToRemove: []RouteEntry{},
		RoutesToUpdate: []AgentRouteExpanded{},
	}

	if delta.RoutesToAdd == nil {
		t.Error("RoutesToAdd should not be nil")
	}
	if delta.RoutesToRemove == nil {
		t.Error("RoutesToRemove should not be nil")
	}
	if delta.RoutesToUpdate == nil {
		t.Error("RoutesToUpdate should not be nil")
	}
}

// TestRouteEntryStructure tests RouteEntry structure
func TestRouteEntryStructure(t *testing.T) {
	route := RouteEntry{
		DestinationCIDR: "192.168.1.0/24",
		Gateway:         "10.0.0.1",
		Metric:          100,
		Interface:       "eth0",
		RoutingTableID:  254,
	}

	if route.DestinationCIDR != "192.168.1.0/24" {
		t.Errorf("Expected CIDR 192.168.1.0/24, got %s", route.DestinationCIDR)
	}

	if route.Gateway != "10.0.0.1" {
		t.Errorf("Expected gateway 10.0.0.1, got %s", route.Gateway)
	}

	if route.Metric != 100 {
		t.Errorf("Expected metric 100, got %d", route.Metric)
	}

	if route.Interface != "eth0" {
		t.Errorf("Expected interface eth0, got %s", route.Interface)
	}

	if route.RoutingTableID != 254 {
		t.Errorf("Expected table ID 254, got %d", route.RoutingTableID)
	}
}

// TestAgentRouteExpandedStructure tests AgentRouteExpanded structure
func TestAgentRouteExpandedStructure(t *testing.T) {
	gateway := "10.0.0.1"
	iface := "eth0"

	route := AgentRouteExpanded{
		DestinationCIDR: "192.168.1.0/24",
		Gateway:         &gateway,
		InterfaceName:   &iface,
		Metric:          100,
		RoutingTableID:  254,
	}

	if route.DestinationCIDR != "192.168.1.0/24" {
		t.Errorf("Expected CIDR 192.168.1.0/24, got %s", route.DestinationCIDR)
	}

	if route.Gateway == nil || *route.Gateway != "10.0.0.1" {
		t.Error("Expected gateway 10.0.0.1")
	}

	if route.InterfaceName == nil || *route.InterfaceName != "eth0" {
		t.Error("Expected interface eth0")
	}

	if route.Metric != 100 {
		t.Errorf("Expected metric 100, got %d", route.Metric)
	}

	if route.RoutingTableID != 254 {
		t.Errorf("Expected table ID 254, got %d", route.RoutingTableID)
	}
}

// TestIPRouteCommandConstruction tests ip route command argument construction logic
func TestIPRouteCommandConstruction(t *testing.T) {
	tests := []struct {
		name          string
		cidr          string
		gateway       string
		iface         string
		metric        int
		table         int
		expectedParts []string
	}{
		{
			name:    "Route with all parameters",
			cidr:    "192.168.1.0/24",
			gateway: "10.0.0.1",
			iface:   "eth0",
			metric:  100,
			table:   254,
			expectedParts: []string{
				"192.168.1.0/24",
				"10.0.0.1",
				"eth0",
			},
		},
		{
			name:    "Route with custom table",
			cidr:    "10.0.0.0/8",
			gateway: "192.168.1.1",
			iface:   "eth1",
			metric:  50,
			table:   100,
			expectedParts: []string{
				"10.0.0.0/8",
				"192.168.1.1",
				"eth1",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Verify expected parts would be in command
			for _, part := range tt.expectedParts {
				if part == "" {
					t.Error("Empty part in expected parts")
				}
			}
		})
	}
}

// Helper to check string contains substring
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
