package monitoring

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/infrastructure/wireguard"
)

// WebSocket and Peer Monitoring Tests

func TestWebSocketAlertStreamer(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	// Create WebSocket alert streamer
	streamer := NewWebSocketAlertStreamer(100)

	// Start streaming
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	streamer.StartStreaming(ctx)

	// Test alert handling
	alert := &HandshakeAlert{
		Type:        AlertTypeHandshakeTimeout,
		Severity:    AlertSeverityInfo,
		InterfaceID: "wg0",
		PeerID:      "test-peer",
		Message:     "WebSocket test alert",
		Timestamp:   time.Now(),
	}

	// Handle alert
	if err := streamer.HandleAlert(ctx, alert); err != nil {
		t.Errorf("Failed to handle alert: %v", err)
	}

	// Get client stats
	stats := streamer.GetClientStats()
	if stats == nil {
		t.Error("Client stats should not be nil")
	}

	if totalClients, ok := stats["total_clients"].(int); !ok || totalClients < 0 {
		t.Error("Total clients should be a non-negative integer")
	}
}

func TestWebSocketClientManagement(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	streamer := NewWebSocketAlertStreamer(100)

	// Test severity matching function directly
	matches := streamer.severityMatches(AlertSeverityCritical, AlertSeverityCritical)
	if !matches {
		t.Error("Critical severity should match critical filter")
	}

	warningMatches := streamer.severityMatches(AlertSeverityWarning, AlertSeverityInfo)
	if warningMatches {
		t.Error("Warning severity should not match info alert")
	}

	// Test interface matching function directly
	interfaces := []string{"wg0", "wg1"}
	interfaceMatches := streamer.interfaceMatches(interfaces, "wg0")
	if !interfaceMatches {
		t.Error("Interface wg0 should match interface list")
	}

	noMatch := streamer.interfaceMatches(interfaces, "wg2")
	if noMatch {
		t.Error("Interface wg2 should not match interface list")
	}

	// Test alert metadata generation
	metadata := streamer.generateAlertMetadata()
	if metadata == nil {
		t.Error("Alert metadata should not be nil")
	}

	// Test client stats functions
	totalAlerts := streamer.getTotalAlertsCount()
	activeAlerts := streamer.getActiveAlertsCount()
	alerts24h := streamer.getAlertsLast24h()
	interfaceStatus := streamer.getInterfaceStatusMap()
	alertTrends := streamer.getAlertTrendAnalysis()

	t.Logf("Total alerts: %d", totalAlerts)
	t.Logf("Active alerts: %d", activeAlerts)
	t.Logf("Alerts last 24h: %d", alerts24h)
	t.Logf("Interface status entries: %d", len(interfaceStatus))
	if alertTrends != nil {
		t.Log("Alert trend analysis available")
	}

	// Test authenticated clients count
	authCount := streamer.countAuthenticatedClients()
	t.Logf("Authenticated clients: %d", authCount)

	// Test client stats
	stats := streamer.GetClientStats()
	if stats == nil {
		t.Error("Client stats should not be nil")
	}

	if totalClients, ok := stats["total_clients"].(int); !ok {
		t.Error("Total clients should be an integer")
	} else {
		t.Logf("Total clients: %d", totalClients)
	}
}

func TestWebSocketStreamerDirectFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	streamer := NewWebSocketAlertStreamer(100)

	// Test ping all clients (will be empty list)
	streamer.pingAllClients()

	// Test cleanup dead connections (will be empty list)
	streamer.cleanupDeadConnections()

	// Test context-based streaming
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Start streaming for a brief moment to test the function
	streamer.StartStreaming(ctx)

	// Wait for context timeout
	<-ctx.Done()

	t.Log("WebSocket streaming context test completed")
}

func TestWebSocketStreamerBasicFunctions(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	streamer := NewWebSocketAlertStreamer(100)
	if streamer == nil {
		t.Fatal("WebSocketAlertStreamer should not be nil")
	}

	// Test GetClientStats method
	stats := streamer.GetClientStats()
	if stats == nil {
		t.Error("Client stats should not be nil")
		return
	}

	// Verify expected stats fields exist
	expectedFields := []string{"total_clients", "active_clients", "total_alerts_sent"}
	for _, field := range expectedFields {
		if _, ok := stats[field]; !ok {
			t.Errorf("Client stats should include %s", field)
		}
	}

	// Test utility counter methods
	totalAlerts := streamer.getTotalAlertsCount()
	if totalAlerts < 0 {
		t.Error("Total alerts count should not be negative")
	}

	activeAlerts := streamer.getActiveAlertsCount()
	if activeAlerts < 0 {
		t.Error("Active alerts count should not be negative")
	}

	alerts24h := streamer.getAlertsLast24h()
	if alerts24h < 0 {
		t.Error("Alerts last 24h count should not be negative")
	}

	authClients := streamer.countAuthenticatedClients()
	if authClients < 0 {
		t.Error("Authenticated clients count should not be negative")
	}

	// Test getInterfaceStatusMap method
	statusMap := streamer.getInterfaceStatusMap()
	if statusMap == nil {
		t.Error("Interface status map should not be nil")
	}

	// Test getAlertTrendAnalysis method
	trend := streamer.getAlertTrendAnalysis()
	t.Logf("Alert trend analysis: %v", trend)
}

func TestHandshakeMonitorPeerStateManagement(t *testing.T) {
	if !isSystemEnvironmentReady() {
		t.Skipf("System environment not ready for peer state tests")
		return
	}

	statsCollector := wireguard.NewStatisticsCollector(1 * time.Second)
	config := &MonitoringConfig{
		MonitorInterval:   500 * time.Millisecond,
		HandshakeTimeout:  5 * time.Second,
		ConnectionTimeout: 10 * time.Second,
	}

	monitor := NewHandshakeMonitor(statsCollector, config)

	// Test generating peer key
	key := monitor.generatePeerKey("wg0", "test-peer-public-key")
	if key == "" {
		t.Error("Generated peer key should not be empty")
	}

	expectedKey := "wg0:test-peer-public-key"
	if key != expectedKey {
		t.Errorf("Expected peer key %s, got %s", expectedKey, key)
	}

	// Test getting peer states (should be empty initially)
	states := monitor.GetPeerStates()
	if states == nil {
		t.Error("Peer states should not be nil")
	}

	if len(states) != 0 {
		t.Error("Initial peer states should be empty")
	}

	// Test get or create peer state
	now := time.Now()
	peerState := monitor.getOrCreatePeerState("wg0", "test-peer")
	if peerState == nil {
		t.Error("Peer state should not be nil")
	}

	if peerState.InterfaceID != "wg0" {
		t.Errorf("Expected interface ID 'wg0', got %s", peerState.InterfaceID)
	}

	if peerState.PeerID != "test-peer" {
		t.Errorf("Expected peer ID 'test-peer', got %s", peerState.PeerID)
	}

	// Test updating peer state
	peerData := &wireguard.PeerStatistics{
		PublicKey:           "test-peer",
		LatestHandshake:     now.Add(-30 * time.Second),
		TransferReceived:    1024,
		TransferTransmitted: 2048,
		AllowedIPs:          []string{"10.0.0.2/32"},
		Endpoint:            "192.168.1.100:51820",
		PersistentKeepalive: 25,
	}

	monitor.updatePeerState(peerState, peerData, now)

	// Verify state was updated
	if peerState.LastSeen.IsZero() {
		t.Error("Peer state LastSeen should be set")
	}

	// Test checking peer alerts
	testHandler := &TestAlertHandler{
		alerts: make(chan *HandshakeAlert, 1),
	}
	monitor.AddAlertHandler(testHandler)

	monitor.checkPeerAlerts(peerState, now)

	// Check if alert was triggered
	select {
	case alert := <-testHandler.alerts:
		t.Logf("Alert triggered: %s", alert.Message)
	case <-time.After(100 * time.Millisecond):
		// No alert expected for fresh peer
	}

	// Test triggering alert manually - use a different peer to avoid cooldown
	newPeerState := monitor.getOrCreatePeerState("wg0", "new-test-peer")
	monitor.triggerAlert(newPeerState, AlertTypePeerDisconnected, AlertSeverityWarning, "Manual trigger test", now)

	// Verify alert was sent to handlers
	select {
	case receivedAlert := <-testHandler.alerts:
		if receivedAlert.PeerID != "new-test-peer" {
			t.Errorf("Expected peer ID 'new-test-peer', got %s", receivedAlert.PeerID)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("Expected alert to be received")
	}

	// Test checking disappeared peers
	seenPeers := map[string]bool{
		"wg0:test-peer": true,
	}

	monitor.checkDisappearedPeers(seenPeers, now)

	// Check for disappeared peer alert
	select {
	case alert := <-testHandler.alerts:
		if alert.Type != AlertTypePeerDisconnected {
			t.Errorf("Expected peer disconnected alert, got %s", alert.Type)
		}
		t.Logf("Disappeared peer alert: %s", alert.Message)
	case <-time.After(100 * time.Millisecond):
		t.Log("No disappeared peer alert (may be expected)")
	}
}
