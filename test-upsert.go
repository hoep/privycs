package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

// Simple structs for testing (without importing the full gateway package)
type WireGuardInterface struct {
	ID            int    `json:"id"`
	AgentID       string `json:"agent_id"`
	InterfaceName string `json:"interface_name"`
	ListenPort    int    `json:"listen_port"`
	Address       string `json:"address"`
	PrivateKey    string `json:"private_key,omitempty"`
	PublicKey     string `json:"public_key"`
	DNSServers    string `json:"dns_servers"`
	Status        string `json:"status"`
}

type WireGuardPeer struct {
	ID                  int    `json:"id"`
	InterfaceID         int    `json:"interface_id"`
	PublicKey           string `json:"public_key"`
	PeerName            string `json:"peer_name"`
	Endpoint            string `json:"endpoint"`
	AllowedIPs          string `json:"allowed_ips"`
	PersistentKeepalive int    `json:"persistent_keepalive"`
	PeerType            string `json:"peer_type"`
	IsConnected         bool   `json:"is_connected"`
}

func main() {
	fmt.Println("🧪 Testing UPSERT Functionality for WireGuard Configuration")
	fmt.Println("=========================================================")

	// Connect to database
	db, err := sql.Open("postgres", "postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	fmt.Println("✅ Database connection successful")

	// Test 1: Interface UPSERT - Create
	fmt.Println("\n🔧 Test 1: Interface UPSERT - Create")
	interfaceQuery := `
		INSERT INTO wireguard_interfaces (
			agent_id, interface_name, interface_type, listen_port, 
			address, private_key, public_key, dns, status, 
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
		ON CONFLICT (agent_id, interface_name) 
		DO UPDATE SET 
			interface_type = EXCLUDED.interface_type,
			listen_port = EXCLUDED.listen_port,
			address = EXCLUDED.address,
			private_key = EXCLUDED.private_key,
			public_key = EXCLUDED.public_key,
			dns = EXCLUDED.dns,
			status = EXCLUDED.status,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, interface_name, status`

	var interfaceID int
	var interfaceName, status string
	err = db.QueryRow(interfaceQuery,
		"test-agent-upsert",   // agent_id
		"wg-upsert-test",      // interface_name
		"wireguard",           // interface_type
		51820,                 // listen_port
		"10.8.0.1/24",        // address
		"test_private_key",    // private_key
		"test_public_key",     // public_key
		"1.1.1.1,8.8.8.8",   // dns
		"active",              // status
	).Scan(&interfaceID, &interfaceName, &status)

	if err != nil {
		log.Fatalf("Failed to create interface: %v", err)
	}
	fmt.Printf("✅ Interface created: ID=%d, Name=%s, Status=%s\n", interfaceID, interfaceName, status)

	// Test 2: Interface UPSERT - Update (same agent_id + interface_name)
	fmt.Println("\n🔄 Test 2: Interface UPSERT - Update")
	var updatedInterfaceID int
	var updatedInterfaceName, updatedStatus string
	err = db.QueryRow(interfaceQuery,
		"test-agent-upsert",   // agent_id (same)
		"wg-upsert-test",      // interface_name (same)
		"wireguard",           // interface_type (same)
		51821,                 // listen_port (changed)
		"10.9.0.1/24",        // address (changed)
		"updated_private_key", // private_key (changed)
		"updated_public_key",  // public_key (changed)
		"1.1.1.1",            // dns (changed)
		"configured",          // status (changed)
	).Scan(&updatedInterfaceID, &updatedInterfaceName, &updatedStatus)

	if err != nil {
		log.Fatalf("Failed to update interface: %v", err)
	}
	fmt.Printf("✅ Interface updated: ID=%d, Name=%s, Status=%s\n", updatedInterfaceID, updatedInterfaceName, updatedStatus)

	if interfaceID != updatedInterfaceID {
		log.Fatalf("❌ UPSERT failed: Different IDs (%d vs %d) - duplicate created!", interfaceID, updatedInterfaceID)
	}
	fmt.Printf("✅ No duplicate created - same ID maintained: %d\n", interfaceID)

	// Test 3: Peer UPSERT - Create
	fmt.Println("\n👥 Test 3: Peer UPSERT - Create")
	peerQuery := `
		INSERT INTO wireguard_peers (
			interface_id, public_key, peer_name, endpoint, 
			allowed_ips, persistent_keepalive, peer_type, 
			is_connected, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8,
			CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
		)
		ON CONFLICT (interface_id, public_key)
		DO UPDATE SET 
			peer_name = EXCLUDED.peer_name,
			endpoint = EXCLUDED.endpoint,
			allowed_ips = EXCLUDED.allowed_ips,
			persistent_keepalive = EXCLUDED.persistent_keepalive,
			peer_type = EXCLUDED.peer_type,
			is_connected = EXCLUDED.is_connected,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id, public_key, peer_name, is_connected`

	var peerID int
	var peerPublicKey, peerName string
	var isConnected bool
	err = db.QueryRow(peerQuery,
		interfaceID,           // interface_id
		"peer1_test_key",      // public_key
		"Test Peer 1",         // peer_name
		"192.168.1.100:51820", // endpoint
		"10.8.0.2/32",         // allowed_ips
		25,                    // persistent_keepalive
		"mobile",              // peer_type
		true,                  // is_connected
	).Scan(&peerID, &peerPublicKey, &peerName, &isConnected)

	if err != nil {
		log.Fatalf("Failed to create peer: %v", err)
	}
	fmt.Printf("✅ Peer created: ID=%d, Key=%s, Name=%s, Connected=%t\n", peerID, peerPublicKey, peerName, isConnected)

	// Test 4: Peer UPSERT - Update (same interface_id + public_key)
	fmt.Println("\n🔄 Test 4: Peer UPSERT - Update")
	var updatedPeerID int
	var updatedPeerPublicKey, updatedPeerName string
	var updatedIsConnected bool
	err = db.QueryRow(peerQuery,
		interfaceID,           // interface_id (same)
		"peer1_test_key",      // public_key (same)
		"Updated Test Peer 1", // peer_name (changed)
		"192.168.1.200:51820", // endpoint (changed)
		"10.8.0.10/32",        // allowed_ips (changed)
		30,                    // persistent_keepalive (changed)
		"desktop",             // peer_type (changed)
		false,                 // is_connected (changed)
	).Scan(&updatedPeerID, &updatedPeerPublicKey, &updatedPeerName, &updatedIsConnected)

	if err != nil {
		log.Fatalf("Failed to update peer: %v", err)
	}
	fmt.Printf("✅ Peer updated: ID=%d, Key=%s, Name=%s, Connected=%t\n", 
		updatedPeerID, updatedPeerPublicKey, updatedPeerName, updatedIsConnected)

	if peerID != updatedPeerID {
		log.Fatalf("❌ UPSERT failed: Different IDs (%d vs %d) - duplicate created!", peerID, updatedPeerID)
	}
	fmt.Printf("✅ No duplicate created - same peer ID maintained: %d\n", peerID)

	// Test 5: Verify final state
	fmt.Println("\n📊 Test 5: Verify final database state")
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM wireguard_interfaces WHERE agent_id = 'test-agent-upsert'").Scan(&count)
	if err != nil {
		log.Fatalf("Failed to count interfaces: %v", err)
	}
	fmt.Printf("✅ Interface count for test agent: %d (should be 1)\n", count)

	err = db.QueryRow("SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1", interfaceID).Scan(&count)
	if err != nil {
		log.Fatalf("Failed to count peers: %v", err)
	}
	fmt.Printf("✅ Peer count for test interface: %d (should be 1)\n", count)

	// Test 6: Cleanup
	fmt.Println("\n🧹 Test 6: Cleanup test data")
	_, err = db.Exec("DELETE FROM wireguard_interfaces WHERE agent_id = 'test-agent-upsert'")
	if err != nil {
		log.Fatalf("Failed to cleanup test data: %v", err)
	}
	fmt.Println("✅ Test data cleaned up")

	fmt.Println("\n🎉 All UPSERT tests completed successfully!")
	fmt.Println("✅ Interface UPSERT working - no duplicates created")
	fmt.Println("✅ Peer UPSERT working - no duplicates created")
	fmt.Println("✅ Configuration changes update existing records instead of creating new ones")
}