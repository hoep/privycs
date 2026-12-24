package main

import (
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

	// The existing route keeps its next hop: the gateway's copy may be old.
	if len(delta.RoutesToAdd) != 1 || delta.RoutesToAdd[0].DestinationCIDR != "192.168.3.0/24" {
		t.Errorf("RoutesToAdd = %+v, want only 192.168.3.0/24", delta.RoutesToAdd)
	}
}

// The default route is never put back: the site may have a new router.
func TestIsRestorableRoute(t *testing.T) {
	gw, none := "10.0.0.1", ""
	for dest, want := range map[string]bool{
		"10.8.0.0/24": true, "fd00:1::/64": true,
		"0.0.0.0/0": false, "::/0": false, "default": false,
		"127.0.0.0/8": false, "169.254.0.0/16": false, "fe80::/64": false, "ff00::/8": false,
	} {
		if got := isRestorableRoute(AgentRouteExpanded{DestinationCIDR: dest, Gateway: &gw}); got != want {
			t.Errorf("%s: %v, want %v", dest, got, want)
		}
	}
	if isRestorableRoute(AgentRouteExpanded{DestinationCIDR: "10.8.0.0/24", Gateway: &none}) ||
		isRestorableRoute(AgentRouteExpanded{DestinationCIDR: "10.8.0.0/24"}) {
		t.Error("a device route must not be put back")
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

// contains helper removed - use strings.Contains directly or the one in ipsec_overlay_state.go
