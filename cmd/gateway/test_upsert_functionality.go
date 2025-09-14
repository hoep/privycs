package main

import (
	"fmt"
	"log"
	"os"
)

// TestUpsertFunctionality tests the UPSERT operations for WireGuard configurations
func TestUpsertFunctionality() error {
	// Database connection string from environment or config
	dbConnectionString := os.Getenv("DATABASE_URL")
	if dbConnectionString == "" {
		dbConnectionString = "postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable"
	}

	// Initialize database manager
	dm, err := NewDatabaseManager(dbConnectionString)
	if err != nil {
		return fmt.Errorf("failed to initialize database manager: %w", err)
	}
	defer dm.db.Close()

	log.Println("=== Testing UPSERT Functionality ===")

	// Test 1: Create new interface
	log.Println("Test 1: Creating new WireGuard interface...")
	testInterface := &WireGuardInterface{
		AgentID:       "test-agent-001",
		InterfaceName: "wg-test",
		ListenPort:    51820,
		Address:       "10.8.0.1/24",
		PrivateKey:    "test_private_key",
		PublicKey:     "test_public_key",
		DNSServers:    "1.1.1.1,8.8.8.8",
		Status:        "active",
	}

	result1, err := dm.UpsertWireGuardInterface(testInterface)
	if err != nil {
		return fmt.Errorf("failed to create interface: %w", err)
	}
	log.Printf("✅ Interface created: ID=%d, Name=%s", result1.ID, result1.InterfaceName)

	// Test 2: Update existing interface (same agent_id + interface_name)
	log.Println("Test 2: Updating existing WireGuard interface...")
	testInterface.ListenPort = 51821 // Change port
	testInterface.Address = "10.9.0.1/24" // Change address
	testInterface.Status = "configured" // Change status

	result2, err := dm.UpsertWireGuardInterface(testInterface)
	if err != nil {
		return fmt.Errorf("failed to update interface: %w", err)
	}
	log.Printf("✅ Interface updated: ID=%d (same as before), Port=%d, Address=%s", 
		result2.ID, testInterface.ListenPort, testInterface.Address)

	// Verify no duplicate was created
	if result1.ID != result2.ID {
		return fmt.Errorf("❌ UPSERT failed: Different IDs suggest duplicate creation (%d vs %d)", result1.ID, result2.ID)
	}
	log.Printf("✅ No duplicate created - same ID maintained")

	// Test 3: Create peers for the interface
	log.Println("Test 3: Creating peers for the interface...")
	testPeers := []WireGuardPeer{
		{
			InterfaceID:         result2.ID,
			PublicKey:           "peer1_public_key",
			PeerName:            "Test Peer 1",
			Endpoint:            "192.168.1.100:51820",
			AllowedIPs:          "10.8.0.2/32",
			PersistentKeepalive: 25,
			PeerType:            "mobile",
			IsConnected:         true,
		},
		{
			InterfaceID:         result2.ID,
			PublicKey:           "peer2_public_key",
			PeerName:            "Test Peer 2",
			Endpoint:            "192.168.1.101:51820",
			AllowedIPs:          "10.8.0.3/32",
			PersistentKeepalive: 0,
			PeerType:            "server",
			IsConnected:         false,
		},
	}

	for i, peer := range testPeers {
		peerResult, err := dm.UpsertWireGuardPeer(&peer)
		if err != nil {
			return fmt.Errorf("failed to create peer %d: %w", i+1, err)
		}
		log.Printf("✅ Peer %d created: ID=%d, Name=%s, Connected=%t", 
			i+1, peerResult.ID, peerResult.PeerName, peerResult.IsConnected)
	}

	// Test 4: Update existing peers
	log.Println("Test 4: Updating existing peers...")
	testPeers[0].IsConnected = false // Disconnect peer 1
	testPeers[0].Endpoint = "192.168.1.200:51820" // Change endpoint
	testPeers[1].IsConnected = true  // Connect peer 2
	testPeers[1].PeerName = "Updated Test Peer 2" // Change name

	for i, peer := range testPeers {
		peerResult, err := dm.UpsertWireGuardPeer(&peer)
		if err != nil {
			return fmt.Errorf("failed to update peer %d: %w", i+1, err)
		}
		log.Printf("✅ Peer %d updated: ID=%d, Name=%s, Connected=%t, Endpoint=%s", 
			i+1, peerResult.ID, peerResult.PeerName, peerResult.IsConnected, peer.Endpoint)
	}

	// Test 5: Test complete configuration sync
	log.Println("Test 5: Testing complete configuration sync...")
	configWithPeers := []WireGuardInterfaceWithPeers{
		{
			WireGuardInterface: WireGuardInterface{
				AgentID:       "test-agent-sync",
				InterfaceName: "wg-sync-test",
				ListenPort:    51822,
				Address:       "10.10.0.1/24",
				PrivateKey:    "sync_private_key",
				PublicKey:     "sync_public_key",
				DNSServers:    "1.1.1.1",
				Status:        "active",
			},
			Peers: []WireGuardPeer{
				{
					PublicKey:           "sync_peer1_key",
					PeerName:            "Sync Peer 1",
					Endpoint:            "1.2.3.4:51820",
					AllowedIPs:          "10.10.0.2/32",
					PersistentKeepalive: 30,
					PeerType:            "mobile",
					IsConnected:         true,
				},
				{
					PublicKey:           "sync_peer2_key",
					PeerName:            "Sync Peer 2",
					Endpoint:            "5.6.7.8:51820",
					AllowedIPs:          "10.10.0.3/32",
					PersistentKeepalive: 0,
					PeerType:            "desktop",
					IsConnected:         false,
				},
			},
		},
	}

	err = dm.SyncWireGuardConfigurationWithPeers("test-agent-sync", configWithPeers)
	if err != nil {
		return fmt.Errorf("failed to sync configuration: %w", err)
	}
	log.Printf("✅ Configuration sync completed successfully")

	// Test 6: Verify retrieval operations
	log.Println("Test 6: Testing retrieval operations...")
	retrievedInterface, err := dm.GetWireGuardInterface("test-agent-sync", "wg-sync-test")
	if err != nil {
		return fmt.Errorf("failed to retrieve interface: %w", err)
	}
	if retrievedInterface == nil {
		return fmt.Errorf("interface not found after sync")
	}
	log.Printf("✅ Interface retrieved: %s (Port: %d)", retrievedInterface.InterfaceName, retrievedInterface.ListenPort)

	retrievedPeers, err := dm.GetWireGuardPeers(retrievedInterface.ID)
	if err != nil {
		return fmt.Errorf("failed to retrieve peers: %w", err)
	}
	log.Printf("✅ Retrieved %d peers for interface", len(retrievedPeers))

	// Test 7: Test orphaned peer cleanup
	log.Println("Test 7: Testing orphaned peer cleanup...")
	// Sync with only one peer (should remove the other)
	configWithFewerPeers := configWithPeers
	configWithFewerPeers[0].Peers = configWithFewerPeers[0].Peers[:1] // Keep only first peer

	err = dm.SyncWireGuardConfigurationWithPeers("test-agent-sync", configWithFewerPeers)
	if err != nil {
		return fmt.Errorf("failed to sync configuration with fewer peers: %w", err)
	}

	updatedPeers, err := dm.GetWireGuardPeers(retrievedInterface.ID)
	if err != nil {
		return fmt.Errorf("failed to retrieve updated peers: %w", err)
	}

	if len(updatedPeers) != 1 {
		return fmt.Errorf("orphaned peer cleanup failed: expected 1 peer, got %d", len(updatedPeers))
	}
	log.Printf("✅ Orphaned peer cleanup successful: %d peer(s) remaining", len(updatedPeers))

	log.Println("=== All UPSERT tests completed successfully! ===")
	return nil
}

// CleanupTestData removes test data created during testing
func CleanupTestData() error {
	dbConnectionString := os.Getenv("DATABASE_URL")
	if dbConnectionString == "" {
		dbConnectionString = "postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable"
	}

	dm, err := NewDatabaseManager(dbConnectionString)
	if err != nil {
		return fmt.Errorf("failed to initialize database manager: %w", err)
	}
	defer dm.db.Close()

	log.Println("Cleaning up test data...")

	// Remove test interfaces (CASCADE will remove peers automatically)
	_, err = dm.db.Exec("DELETE FROM wireguard_interfaces WHERE agent_id IN ('test-agent-001', 'test-agent-sync')")
	if err != nil {
		return fmt.Errorf("failed to cleanup test interfaces: %w", err)
	}

	log.Println("✅ Test data cleanup completed")
	return nil
}

// RunUpsertTests is the main test runner
func RunUpsertTests() {
	fmt.Println("Starting WireGuard UPSERT functionality tests...")

	// Run the tests
	if err := TestUpsertFunctionality(); err != nil {
		log.Fatalf("❌ UPSERT tests failed: %v", err)
	}

	// Cleanup test data
	if err := CleanupTestData(); err != nil {
		log.Printf("⚠️ Warning: Failed to cleanup test data: %v", err)
	}

	fmt.Println("🎉 All UPSERT tests passed successfully!")
}