package usecases

import (
	"context"
	"testing"
)

// MockRoutingRepository implements RoutingRepository for testing
type MockRoutingRepository struct {
	assignments      []RouteAssignment
	templates        map[string]*RouteTemplate
	networks         map[string]*Network
	interfaces       map[string]*WireGuardInterface
	peers            map[string][]WireGuardPeer
	updatedPeerIPs   map[string][]string
	markedInterfaces []string
}

func NewMockRoutingRepository() *MockRoutingRepository {
	return &MockRoutingRepository{
		templates:        make(map[string]*RouteTemplate),
		networks:         make(map[string]*Network),
		interfaces:       make(map[string]*WireGuardInterface),
		peers:            make(map[string][]WireGuardPeer),
		updatedPeerIPs:   make(map[string][]string),
		markedInterfaces: []string{},
	}
}

func (m *MockRoutingRepository) GetActiveRouteAssignmentsForAgent(ctx context.Context, agentID string) ([]RouteAssignment, error) {
	var filtered []RouteAssignment
	for _, a := range m.assignments {
		if a.AgentID == agentID && a.Enabled {
			filtered = append(filtered, a)
		}
	}
	return filtered, nil
}

func (m *MockRoutingRepository) GetRouteTemplateByID(ctx context.Context, templateID string) (*RouteTemplate, error) {
	if t, ok := m.templates[templateID]; ok {
		return t, nil
	}
	return nil, nil
}

func (m *MockRoutingRepository) GetNetworkByCIDR(ctx context.Context, cidr string) (*Network, error) {
	if n, ok := m.networks[cidr]; ok {
		return n, nil
	}
	return nil, nil
}

func (m *MockRoutingRepository) GetInterfaceByNameAndAgent(ctx context.Context, name, agentID string) (*WireGuardInterface, error) {
	key := agentID + ":" + name
	if iface, ok := m.interfaces[key]; ok {
		return iface, nil
	}
	return nil, nil
}

func (m *MockRoutingRepository) GetPeersForInterface(ctx context.Context, interfaceID string) ([]WireGuardPeer, error) {
	if peers, ok := m.peers[interfaceID]; ok {
		return peers, nil
	}
	return []WireGuardPeer{}, nil
}

func (m *MockRoutingRepository) UpdatePeerAllowedIPs(ctx context.Context, peerID string, allowedIPs []string) error {
	m.updatedPeerIPs[peerID] = allowedIPs
	// Also update in peers map
	for ifaceID, peers := range m.peers {
		for i := range peers {
			if peers[i].ID == peerID {
				m.peers[ifaceID][i].AllowedIPs = allowedIPs
			}
		}
	}
	return nil
}

func (m *MockRoutingRepository) MarkInterfaceForConfigUpdate(ctx context.Context, interfaceID string) error {
	m.markedInterfaces = append(m.markedInterfaces, interfaceID)
	return nil
}

// TestAddRouteToWireGuardAllowedIPs_Success tests successful route addition
func TestAddRouteToWireGuardAllowedIPs_Success(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Setup mock data
	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Munich Office",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.100.10.20",
		InterfaceName:   "wgRouter1",
		Metric:          100,
	}

	mockRepo.interfaces["agent-1:wgRouter1"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wgRouter1",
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

	assignment := RouteAssignment{
		ID:              "assignment-1",
		RouteTemplateID: "template-1",
		AgentID:         "agent-1",
		Enabled:         true,
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Execute
	err := manager.AddRouteToWireGuardAllowedIPs(context.Background(), assignment, "agent-1")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Check peer AllowedIPs updated
	updatedIPs, ok := mockRepo.updatedPeerIPs["peer-1"]
	if !ok {
		t.Fatal("Expected peer-1 AllowedIPs to be updated")
	}

	if len(updatedIPs) != 2 {
		t.Errorf("Expected 2 AllowedIPs, got %d", len(updatedIPs))
	}

	// Check route CIDR added
	foundRoute := false
	for _, ip := range updatedIPs {
		if ip == "192.168.50.0/24" {
			foundRoute = true
		}
	}
	if !foundRoute {
		t.Error("Expected route CIDR 192.168.50.0/24 in AllowedIPs")
	}

	// Check interface marked for update
	if len(mockRepo.markedInterfaces) != 1 {
		t.Errorf("Expected 1 interface marked for update, got %d", len(mockRepo.markedInterfaces))
	}
}

// TestFindPeerForRoute_VPNIPMatch tests VPN IP matching
func TestFindPeerForRoute_VPNIPMatch(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	wgInterface := &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wgRouter1",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.5",
			AllowedIPs:  []string{},
		},
		{
			ID:          "peer-2",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.10",
			AllowedIPs:  []string{},
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Find peer by VPN IP
	peer, err := manager.FindPeerForRoute(context.Background(), wgInterface, "10.8.0.5")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if peer.ID != "peer-1" {
		t.Errorf("Expected peer-1, got %s", peer.ID)
	}
}

// TestFindPeerForRoute_EndpointMatch tests endpoint IP matching
func TestFindPeerForRoute_EndpointMatch(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	wgInterface := &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wgRouter1",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			Endpoint:    "10.100.111.20:51820",
			VPNIPv4:     "10.8.0.5",
			AllowedIPs:  []string{},
		},
		{
			ID:          "peer-2",
			InterfaceID: "iface-1",
			Endpoint:    "10.100.111.30:51820",
			VPNIPv4:     "10.8.0.10",
			AllowedIPs:  []string{},
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Find peer by endpoint IP
	peer, err := manager.FindPeerForRoute(context.Background(), wgInterface, "10.100.111.20")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if peer.ID != "peer-1" {
		t.Errorf("Expected peer-1, got %s", peer.ID)
	}
}

// TestFindPeerForRoute_SinglePeer tests single peer scenario
func TestFindPeerForRoute_SinglePeer(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	wgInterface := &WireGuardInterface{
		ID:            "iface-1",
		Name:          "wg0",
		AgentID:       "agent-1",
		InterfaceType: "client",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.8.0.1",
			AllowedIPs:  []string{},
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Find peer (should return single peer regardless of gateway)
	peer, err := manager.FindPeerForRoute(context.Background(), wgInterface, "10.100.10.1")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if peer.ID != "peer-1" {
		t.Errorf("Expected peer-1, got %s", peer.ID)
	}
}

// TestRemoveRouteFromWireGuardAllowedIPs tests route removal
func TestRemoveRouteFromWireGuardAllowedIPs(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Setup
	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Munich Office",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.100.10.20",
		InterfaceName:   "wgRouter1",
	}

	mockRepo.interfaces["agent-1:wgRouter1"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wgRouter1",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.100.10.20",
			AllowedIPs:  []string{"10.1.0.0/24", "192.168.50.0/24"},
		},
	}

	assignment := RouteAssignment{
		ID:              "assignment-1",
		RouteTemplateID: "template-1",
		AgentID:         "agent-1",
		Enabled:         true,
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Execute
	err := manager.RemoveRouteFromWireGuardAllowedIPs(context.Background(), assignment, "agent-1")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Check peer AllowedIPs updated
	updatedIPs := mockRepo.updatedPeerIPs["peer-1"]
	if len(updatedIPs) != 1 {
		t.Errorf("Expected 1 AllowedIP remaining, got %d", len(updatedIPs))
	}

	// Check route CIDR removed
	for _, ip := range updatedIPs {
		if ip == "192.168.50.0/24" {
			t.Error("Expected route CIDR 192.168.50.0/24 to be removed")
		}
	}
}

// TestSyncRoutesWithWireGuardAllowedIPs_MultipleRoutes tests syncing multiple routes
func TestSyncRoutesWithWireGuardAllowedIPs_MultipleRoutes(t *testing.T) {
	mockRepo := NewMockRoutingRepository()

	// Setup multiple route assignments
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

	mockRepo.templates["template-1"] = &RouteTemplate{
		ID:              "template-1",
		TemplateName:    "Munich Office",
		DestinationCIDR: "192.168.50.0/24",
		Gateway:         "10.100.10.20",
		InterfaceName:   "wgRouter1",
	}

	mockRepo.templates["template-2"] = &RouteTemplate{
		ID:              "template-2",
		TemplateName:    "Berlin Office",
		DestinationCIDR: "192.168.60.0/24",
		Gateway:         "10.100.10.20",
		InterfaceName:   "wgRouter1",
	}

	mockRepo.interfaces["agent-1:wgRouter1"] = &WireGuardInterface{
		ID:      "iface-1",
		Name:    "wgRouter1",
		AgentID: "agent-1",
	}

	mockRepo.peers["iface-1"] = []WireGuardPeer{
		{
			ID:          "peer-1",
			InterfaceID: "iface-1",
			VPNIPv4:     "10.100.10.20",
			AllowedIPs:  []string{},
		},
	}

	manager := NewRoutingIntegrationManager(mockRepo)

	// Execute
	err := manager.SyncRoutesWithWireGuardAllowedIPs(context.Background(), "agent-1")

	// Verify
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Check peer AllowedIPs includes both routes
	updatedIPs := mockRepo.updatedPeerIPs["peer-1"]
	if len(updatedIPs) != 2 {
		t.Errorf("Expected 2 AllowedIPs, got %d", len(updatedIPs))
	}

	// Check both CIDRs present
	hasMunich := false
	hasBerlin := false
	for _, ip := range updatedIPs {
		if ip == "192.168.50.0/24" {
			hasMunich = true
		}
		if ip == "192.168.60.0/24" {
			hasBerlin = true
		}
	}

	if !hasMunich || !hasBerlin {
		t.Error("Expected both Munich and Berlin route CIDRs in AllowedIPs")
	}
}

// TestEndpointMatchesGateway tests endpoint matching logic
func TestEndpointMatchesGateway(t *testing.T) {
	manager := NewRoutingIntegrationManager(nil)

	tests := []struct {
		endpoint string
		gateway  string
		expected bool
	}{
		{"10.100.111.20:51820", "10.100.111.20", true},
		{"10.100.111.20:51820", "10.100.111.30", false},
		{"[::1]:51820", "::1", true},
		{"[2001:db8::1]:51820", "2001:db8::1", true},
		{"", "10.100.111.20", false},
		{"10.100.111.20:51820", "", false},
	}

	for _, tt := range tests {
		result := manager.endpointMatchesGateway(tt.endpoint, tt.gateway)
		if result != tt.expected {
			t.Errorf("endpointMatchesGateway(%s, %s) = %v, expected %v",
				tt.endpoint, tt.gateway, result, tt.expected)
		}
	}
}

// TestContainsCIDR tests CIDR containment checking
func TestContainsCIDR(t *testing.T) {
	tests := []struct {
		cidrs    []string
		cidr     string
		expected bool
	}{
		{[]string{"10.1.0.0/24", "192.168.50.0/24"}, "192.168.50.0/24", true},
		{[]string{"10.1.0.0/24", "192.168.50.0/24"}, "192.168.60.0/24", false},
		{[]string{}, "10.1.0.0/24", false},
		{nil, "10.1.0.0/24", false},
	}

	for _, tt := range tests {
		result := containsCIDR(tt.cidrs, tt.cidr)
		if result != tt.expected {
			t.Errorf("containsCIDR(%v, %s) = %v, expected %v",
				tt.cidrs, tt.cidr, result, tt.expected)
		}
	}
}

// A route without an interface goes via its gateway; no WireGuard peer carries
// it, so there is nothing to look up and nothing to report.
func TestRouteWithoutInterfaceIsNotAWireGuardRoute(t *testing.T) {
	mockRepo := NewMockRoutingRepository()
	mockRepo.templates["t"] = &RouteTemplate{ID: "t", DestinationCIDR: "192.168.50.0/24", Gateway: "10.0.0.1"}
	assignment := RouteAssignment{ID: "a", RouteTemplateID: "t", AgentID: "agent-1", Enabled: true}
	mockRepo.assignments = []RouteAssignment{assignment}
	manager := NewRoutingIntegrationManager(mockRepo)
	ctx := context.Background()
	if err := manager.AddRouteToWireGuardAllowedIPs(ctx, assignment, "agent-1"); err != nil {
		t.Errorf("add: %v", err)
	}
	if err := manager.SyncRoutesWithWireGuardAllowedIPs(ctx, "agent-1"); err != nil {
		t.Errorf("sync: %v", err)
	}
	if err := manager.RemoveRouteFromWireGuardAllowedIPs(ctx, assignment, "agent-1"); err != nil {
		t.Errorf("remove: %v", err)
	}
	if len(mockRepo.updatedPeerIPs) != 0 || len(mockRepo.markedInterfaces) != 0 {
		t.Errorf("a plain route changed WireGuard peers: %v %v", mockRepo.updatedPeerIPs, mockRepo.markedInterfaces)
	}
}
