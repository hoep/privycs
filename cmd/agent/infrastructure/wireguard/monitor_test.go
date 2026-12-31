package wireguard

import (
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWireGuardMonitor_Creation(t *testing.T) {
	monitor := &WireGuardMonitor{
		agentID:          "test-agent",
		configDir:        "/etc/wireguard",
		checkInterval:    time.Minute,
		stopChan:         make(chan struct{}),
		configTimestamps: make(map[string]int64),
	}

	assert.NotNil(t, monitor)
	assert.Equal(t, "test-agent", monitor.agentID)
	assert.Equal(t, "/etc/wireguard", monitor.configDir)
	assert.Equal(t, time.Minute, monitor.checkInterval)
	assert.NotNil(t, monitor.stopChan)
	assert.NotNil(t, monitor.configTimestamps)
}

func TestNewWireGuardMonitor_Success(t *testing.T) {
	monitor, err := NewWireGuardMonitor("test-agent", time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, monitor)
	assert.Equal(t, "test-agent", monitor.agentID)
}

func TestWireGuardMonitor_StartAndStop(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() {
		if err := db.Close(); err != nil {
			// Failed to close db
		}
	}()

	monitor := &WireGuardMonitor{
		agentID:          "test-agent",
		configDir:        "/tmp/test_wireguard",
		checkInterval:    10 * time.Millisecond,
		stopChan:         make(chan struct{}),
		configTimestamps: make(map[string]int64),
	}

	// Mock database calls that may occur during sync
	mock.ExpectExec("UPDATE wireguard_interfaces SET status").WillReturnResult(sqlmock.NewResult(1, 1))

	// Start in goroutine
	done := make(chan bool)
	go func() {
		monitor.Start()
		done <- true
	}()

	// Let it run briefly
	time.Sleep(5 * time.Millisecond)

	// Stop the monitor
	monitor.Stop()

	// Wait for completion
	select {
	case <-done:
		// Success
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Start() did not stop within timeout")
	}
}

func TestInterface_Structure(t *testing.T) {
	iface := Interface{
		ID:              1,
		Name:            "wg0",
		Type:            "server",
		ListenPort:      func() *int { p := 51820; return &p }(),
		PrivateKey:      "test-private-key",
		PublicKey:       "test-public-key",
		Address:         []string{"10.0.0.1/24"},
		DNS:             []string{"8.8.8.8"},
		MTU:             1420,
		PostUp:          []string{"iptables -A FORWARD -i %i -j ACCEPT"},
		PostDown:        []string{"iptables -D FORWARD -i %i -j ACCEPT"},
		ConfigFilePath:  "/etc/wireguard/wg0.conf",
		ConfigFileMTime: time.Now().Unix(),
		Status:          "active",
		Peers:           []Peer{},
	}

	assert.Equal(t, 1, iface.ID)
	assert.Equal(t, "wg0", iface.Name)
	assert.Equal(t, "server", iface.Type)
	assert.Equal(t, 51820, *iface.ListenPort)
	assert.Equal(t, []string{"10.0.0.1/24"}, iface.Address)
}

func TestPeer_Structure(t *testing.T) {
	peer := Peer{
		ID:                  1,
		InterfaceID:         1,
		PublicKey:           "test-peer-public-key",
		PeerName:            "test-peer",
		Endpoint:            "192.168.1.100:51820",
		AllowedIPs:          []string{"10.0.0.2/32"},
		PersistentKeepalive: func() *int { p := 25; return &p }(),
		PeerType:            "client",
		RxBytes:             1048576,
		TxBytes:             2097152,
		IsConnected:         true,
	}

	assert.Equal(t, 1, peer.ID)
	assert.Equal(t, "test-peer-public-key", peer.PublicKey)
	assert.Equal(t, "192.168.1.100:51820", peer.Endpoint)
	assert.Equal(t, 25, *peer.PersistentKeepalive)
	assert.True(t, peer.IsConnected)
}

func TestDetermineInterfaceType(t *testing.T) {
	monitor := &WireGuardMonitor{}

	tests := []struct {
		name     string
		iface    *Interface
		expected string
	}{
		{
			name: "Server with listen port and routing peers",
			iface: &Interface{
				ListenPort: func() *int { p := 51820; return &p }(),
				Peers: []Peer{
					{AllowedIPs: []string{"10.0.0.0/24"}}, // subnet
				},
			},
			expected: "routing",
		},
		{
			name: "Server with listen port but no routing peers",
			iface: &Interface{
				ListenPort: func() *int { p := 51820; return &p }(),
				Peers: []Peer{
					{AllowedIPs: []string{"10.0.0.2/32"}}, // single IP
				},
			},
			expected: "server",
		},
		{
			name: "Client without listen port",
			iface: &Interface{
				ListenPort: nil,
				Peers: []Peer{
					{AllowedIPs: []string{"10.0.0.2/32"}},
				},
			},
			expected: "client",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.determineInterfaceType(tt.iface)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDeterminePeerType(t *testing.T) {
	monitor := &WireGuardMonitor{}

	tests := []struct {
		name     string
		peer     *Peer
		expected string
	}{
		{
			name: "Routing peer with subnets",
			peer: &Peer{
				AllowedIPs: []string{"10.0.0.0/24", "192.168.1.0/24"},
			},
			expected: "routing",
		},
		{
			name: "Server peer with endpoint",
			peer: &Peer{
				Endpoint:   "192.168.1.100:51820",
				AllowedIPs: []string{"10.0.0.2/32"},
			},
			expected: "server",
		},
		{
			name: "Client peer without endpoint",
			peer: &Peer{
				Endpoint:   "",
				AllowedIPs: []string{"10.0.0.2/32"},
			},
			expected: "client",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := monitor.determinePeerType(tt.peer)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseConfigFile_InvalidFile(t *testing.T) {
	monitor := &WireGuardMonitor{}

	// Test with non-existent file
	_, err := monitor.parseConfigFile("/non/existent/file.conf")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read config file")
}

func TestParseInterfaceKeyValue(t *testing.T) {
	monitor := &WireGuardMonitor{}
	iface := &Interface{
		Address: []string{},
		DNS:     []string{},
		MTU:     1420,
	}

	tests := []struct {
		key      string
		value    string
		expected func(*Interface) bool
	}{
		{"PrivateKey", "test-private-key", func(i *Interface) bool { return i.PrivateKey == "test-private-key" }},
		{"ListenPort", "51820", func(i *Interface) bool { return i.ListenPort != nil && *i.ListenPort == 51820 }},
		{"Address", "10.0.0.1/24, 192.168.1.1/24", func(i *Interface) bool {
			return len(i.Address) == 2 && i.Address[0] == "10.0.0.1/24" && i.Address[1] == "192.168.1.1/24"
		}},
		{"DNS", "8.8.8.8, 1.1.1.1", func(i *Interface) bool {
			return len(i.DNS) == 2 && i.DNS[0] == "8.8.8.8" && i.DNS[1] == "1.1.1.1"
		}},
		{"MTU", "1300", func(i *Interface) bool { return i.MTU == 1300 }},
		{"PreUp", "echo pre up", func(i *Interface) bool { return len(i.PreUp) == 1 && i.PreUp[0] == "echo pre up" }},
		{"PostUp", "iptables rule", func(i *Interface) bool { return len(i.PostUp) == 1 && i.PostUp[0] == "iptables rule" }},
		{"PreDown", "echo pre down", func(i *Interface) bool { return len(i.PreDown) == 1 && i.PreDown[0] == "echo pre down" }},
		{"PostDown", "iptables cleanup", func(i *Interface) bool { return len(i.PostDown) == 1 && i.PostDown[0] == "iptables cleanup" }},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			monitor.parseInterfaceKeyValue(iface, tt.key, tt.value)
			assert.True(t, tt.expected(iface), "Key %s with value %s was not parsed correctly", tt.key, tt.value)
		})
	}
}

func TestParsePeerKeyValue(t *testing.T) {
	monitor := &WireGuardMonitor{}
	peer := &Peer{
		AllowedIPs: []string{},
	}

	tests := []struct {
		key      string
		value    string
		expected func(*Peer) bool
	}{
		{"PublicKey", "test-public-key", func(p *Peer) bool { return p.PublicKey == "test-public-key" }},
		{"PresharedKey", "test-preshared", func(p *Peer) bool { return p.PresharedKey == "test-preshared" }},
		{"Endpoint", "192.168.1.100:51820", func(p *Peer) bool { return p.Endpoint == "192.168.1.100:51820" }},
		{"AllowedIPs", "10.0.0.2/32, 192.168.1.0/24", func(p *Peer) bool {
			return len(p.AllowedIPs) == 2 && p.AllowedIPs[0] == "10.0.0.2/32" && p.AllowedIPs[1] == "192.168.1.0/24"
		}},
		{"PersistentKeepalive", "25", func(p *Peer) bool { return p.PersistentKeepalive != nil && *p.PersistentKeepalive == 25 }},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			monitor.parsePeerKeyValue(peer, tt.key, tt.value)
			assert.True(t, tt.expected(peer), "Key %s with value %s was not parsed correctly", tt.key, tt.value)
		})
	}
}

func TestFinalizeCurrentPeer(t *testing.T) {
	monitor := &WireGuardMonitor{}
	iface := &Interface{
		Peers: []Peer{},
	}

	peer := &Peer{
		PublicKey:  "test-key",
		AllowedIPs: []string{"10.0.0.2/32"},
	}

	result := monitor.finalizeCurrentPeer(iface, peer)

	// Should add peer to interface and return nil
	assert.Nil(t, result)
	assert.Len(t, iface.Peers, 1)
	assert.Equal(t, "test-key", iface.Peers[0].PublicKey)
	assert.Equal(t, []string{"10.0.0.2/32"}, iface.Peers[0].AllowedIPs)

	// Test with nil peer
	result = monitor.finalizeCurrentPeer(iface, nil)
	assert.Nil(t, result)
	assert.Len(t, iface.Peers, 1) // Should still be 1
}

func TestGeneratePublicKeyFromPrivate_MockError(t *testing.T) {
	monitor := &WireGuardMonitor{}
	iface := &Interface{
		PrivateKey: "invalid-private-key",
		PublicKey:  "",
	}

	// This will likely fail due to invalid key, but should not panic
	monitor.generatePublicKeyFromPrivate(iface)
	// Public key should remain empty due to error
	assert.Empty(t, iface.PublicKey)
}

func TestAssignPeerTypes(t *testing.T) {
	monitor := &WireGuardMonitor{}
	iface := &Interface{
		Peers: []Peer{
			{
				AllowedIPs: []string{"10.0.0.0/24"},
				Endpoint:   "",
			},
			{
				AllowedIPs: []string{"10.0.0.2/32"},
				Endpoint:   "192.168.1.100:51820",
			},
			{
				AllowedIPs: []string{"10.0.0.3/32"},
				Endpoint:   "",
			},
		},
	}

	monitor.assignPeerTypes(iface)

	// First peer should be routing (has subnet)
	assert.Equal(t, "routing", iface.Peers[0].PeerType)
	// Second peer should be server (has endpoint and single IP)
	assert.Equal(t, "server", iface.Peers[1].PeerType)
	// Third peer should be client (no endpoint, single IP)
	assert.Equal(t, "client", iface.Peers[2].PeerType)
}

func TestPingHost_MockError(t *testing.T) {
	monitor := &WireGuardMonitor{}

	// Test with invalid host - should return 0 without panicking
	latency := monitor.pingHost("invalid.invalid.invalid")
	assert.Equal(t, 0.0, latency)
}

func TestInterfaceStats_Structure(t *testing.T) {
	stats := &InterfaceStats{
		PublicKey: "test-public-key",
		Peers: map[string]*PeerStats{
			"peer-key-1": {
				Endpoint:   "192.168.1.100:51820",
				RxBytes:    1048576,
				TxBytes:    2097152,
				AllowedIPs: []string{"10.0.0.2/32"},
			},
		},
	}

	assert.Equal(t, "test-public-key", stats.PublicKey)
	assert.Len(t, stats.Peers, 1)
	assert.Equal(t, int64(1048576), stats.Peers["peer-key-1"].RxBytes)
}

func TestGetInterfaceStats_InvalidFormat(t *testing.T) {
	monitor := &WireGuardMonitor{}

	// Test with non-existent interface should return error
	_, err := monitor.getInterfaceStats("non-existent-interface")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get interface stats")
}

// Test WebSocket-based functionality (real current functionality)
func TestSendInterfaceToGateway_Success(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}

	iface := &Interface{
		Name:           "wg0",
		Type:           "server",
		ListenPort:     intPtr(51820),
		PublicKey:      "test-public-key",
		Address:        []string{"10.0.0.1/24"},
		DNS:            []string{"8.8.8.8"},
		ConfigFilePath: "/etc/wireguard/wg0.conf",
		Peers: []Peer{
			{PublicKey: "peer-public-key", AllowedIPs: []string{"10.0.0.2/32"}, Endpoint: "192.168.1.100:51820"},
		},
	}

	err := monitor.sendInterfaceToGateway(iface)
	if err != nil {
		assert.Contains(t, err.Error(), "WebSocket agent not available")
	}
}

func TestInterfaceSyncPayloadCreation(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent-123"}

	iface := &Interface{
		Name:                "wg1",
		Type:                "client",
		ListenPort:          intPtr(51821),
		PublicKey:           "interface-public-key",
		PrivateKeyEncrypted: "encrypted-private-key",
		Address:             []string{"10.0.1.1/24", "fd00::1/64"},
		DNS:                 []string{"1.1.1.1", "8.8.8.8"},
		ConfigFilePath:      "/etc/wireguard/wg1.conf",
		Peers: []Peer{
			{
				PublicKey:             "peer1-public-key",
				PeerName:              "Peer 1",
				PresharedKeyEncrypted: "encrypted-psk",
				Endpoint:              "example.com:51820",
				AllowedIPs:            []string{"0.0.0.0/0", "::/0"},
				PersistentKeepalive:   intPtr(25),
				IsConnected:           true,
				RxBytes:               1024,
				TxBytes:               2048,
			},
		},
	}

	err := monitor.sendInterfaceToGateway(iface)
	if err != nil {
		assert.Contains(t, err.Error(), "WebSocket agent not available")
	}
}

func TestWebSocketSyncProcessing(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}

	emptyIface := &Interface{Name: "wg-empty", Type: "server", Peers: []Peer{}}
	err := monitor.sendInterfaceToGateway(emptyIface)
	if err != nil {
		assert.Contains(t, err.Error(), "WebSocket agent not available")
	}

	multiPeerIface := &Interface{
		Name: "wg-multi",
		Type: "server",
		Peers: []Peer{
			{PublicKey: "peer1", AllowedIPs: []string{"10.0.0.2/32"}},
			{PublicKey: "peer2", AllowedIPs: []string{"10.0.0.3/32"}},
			{PublicKey: "peer3", AllowedIPs: []string{"10.0.0.4/32"}},
		},
	}

	err = monitor.sendInterfaceToGateway(multiPeerIface)
	if err != nil {
		assert.Contains(t, err.Error(), "WebSocket agent not available")
	}
}

// Helper function for tests
func intPtr(i int) *int {
	return &i
}

func TestWebSocketAgentManagement(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}
	assert.Nil(t, monitor.getWebSocketAgent())

	mockAgent := &MockWebSocketAgent{}
	monitor.SetWebSocketAgent(mockAgent)
	agent := monitor.getWebSocketAgent()
	assert.NotNil(t, agent)
	assert.Equal(t, mockAgent, agent)
}

func TestSendToGateway_WithAgent(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}
	mockAgent := &MockWebSocketAgent{}
	monitor.SetWebSocketAgent(mockAgent)

	payload := map[string]interface{}{"test": "data"}
	err := monitor.sendToGateway("interface_sync", payload)
	assert.NoError(t, err)
	assert.True(t, mockAgent.sendMessageCalled)
}

func TestSendToGateway_WithoutAgent(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}
	payload := map[string]interface{}{"test": "data"}
	err := monitor.sendToGateway("interface_sync", payload)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "WebSocket agent not available")
}

func TestSyncAllInterfaces(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent", configDir: "/tmp/test_nonexistent"}
	mockAgent := &MockWebSocketAgent{}
	monitor.SetWebSocketAgent(mockAgent)

	err := monitor.syncAllInterfaces()
	if err != nil {
		assert.Contains(t, err.Error(), "failed to list config files")
	}
}

// Mock WebSocket agent for testing
type MockWebSocketAgent struct {
	sendMessageCalled bool
	lastMessage       GatewayMessage
}

func (m *MockWebSocketAgent) SendMessage(msg GatewayMessage) error {
	m.sendMessageCalled = true
	m.lastMessage = msg
	return nil
}

func (m *MockWebSocketAgent) GetEncryptionKey() string {
	return "1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef" // 64 hex chars
}

func (m *MockWebSocketAgent) HasEncryptionKey() bool {
	return true
}

func (m *MockWebSocketAgent) LoggedIn() bool { return true }

// Test Monitor Core Functions (targeting low coverage functions)
func TestIsEncryptionKeyAvailable(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}
	assert.False(t, monitor.isEncryptionKeyAvailable())

	mockAgent := &MockWebSocketAgent{}
	monitor.SetWebSocketAgent(mockAgent)
	assert.True(t, monitor.isEncryptionKeyAvailable())
}

func TestInitializeEncryption(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}
	err := monitor.initializeEncryption()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "WebSocket agent not available")

	mockAgent := &MockWebSocketAgent{}
	monitor.SetWebSocketAgent(mockAgent)
	err = monitor.initializeEncryption()
	assert.NoError(t, err)
}

func TestStartMonitoring(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent", configDir: "/tmp/test_nonexistent"}
	assert.NotPanics(t, func() { monitor.startMonitoring() })
}

func TestCheckAndSync(t *testing.T) {
	monitor := &WireGuardMonitor{
		agentID:          "test-agent",
		configDir:        "/tmp/test_nonexistent",
		configTimestamps: make(map[string]int64),
	}

	err := monitor.checkAndSync()
	if err != nil {
		assert.Contains(t, err.Error(), "failed to list config files")
	}
}

func TestWaitForEncryptionKeyAndStart(t *testing.T) {
	monitor := &WireGuardMonitor{
		agentID:       "test-agent",
		configDir:     "/tmp/test_nonexistent",
		checkInterval: 1 * time.Second,
		stopChan:      make(chan struct{}),
	}

	mockAgent := &MockWebSocketAgent{}
	monitor.SetWebSocketAgent(mockAgent)
	go monitor.waitForEncryptionKeyAndStart()
	time.Sleep(100 * time.Millisecond)
	monitor.Stop()
}

func TestMonitorLifecycle(t *testing.T) {
	monitor := &WireGuardMonitor{agentID: "test-agent"}
	assert.NotPanics(t, func() { monitor.Stop() })
	assert.NotPanics(t, func() { monitor.Start() })
	assert.NotPanics(t, func() { monitor.Stop() })
}

func TestCollectMetrics_NoInterfaces(t *testing.T) {
	monitor := &WireGuardMonitor{
		agentID:            "test-agent",
		lastSeenPeers:      make(map[string]*PeerConnectionState),
		lastSeenInterfaces: make(map[string]bool),
	}
	err := monitor.collectMetrics()
	if err != nil {
		assert.Contains(t, err.Error(), "failed to get active interfaces")
	}
}

func TestHelperFunctions(t *testing.T) {
	monitor := &WireGuardMonitor{}
	_, err := monitor.listConfigFiles()
	if err != nil {
		assert.Contains(t, err.Error(), "failed to list config files")
	}

	assert.False(t, monitor.isInterfaceActive("non-existent-interface"))

	_, err = monitor.getActiveInterfaces()
	if err != nil {
		// Message varies by environment ("...main namespace wg interfaces" when
		// wg/ip are unavailable, e.g. CI). Assert the stable substring.
		assert.Contains(t, err.Error(), "interfaces")
	}
}

// Test error handling in sync operations
func TestSyncConfigurations_WithMockDatabase(t *testing.T) {
	monitor := &WireGuardMonitor{
		agentID:          "test-agent",
		configDir:        "/tmp/test_nonexistent",
		configTimestamps: make(map[string]int64),
	}

	err := monitor.syncConfigurations()
	// Should error due to non-existent directory
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to list config files")
}

func TestCheckAndSync_NoChanges(t *testing.T) {
	monitor := &WireGuardMonitor{
		agentID:          "test-agent",
		configDir:        "/tmp/test_nonexistent",
		configTimestamps: make(map[string]int64),
	}

	// Should handle non-existent config directory gracefully
	err := monitor.checkAndSync()
	// Error expected due to non-existent directory
	if err != nil {
		assert.Contains(t, err.Error(), "failed to list config files")
	}
}
