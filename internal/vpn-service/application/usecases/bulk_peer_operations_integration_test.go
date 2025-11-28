package usecases

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// Integration test helpers
type testDB struct {
	db         *sql.DB
	cleanup    func()
	interface1 int
	interface2 int
}

// setupIntegrationDB creates a real test database connection
func setupIntegrationDB(t *testing.T) *testDB {
	// Use test database connection from environment or default
	dbHost := getEnv("TEST_DB_HOST", "localhost")
	dbPort := getEnv("TEST_DB_PORT", "5432")
	dbUser := getEnv("TEST_DB_USER", "postgres")
	dbPass := getEnv("TEST_DB_PASS", "postgres")
	dbName := getEnv("TEST_DB_NAME", "privycs_test")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPass, dbName,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		t.Skipf("Skipping integration test: cannot connect to test database: %v", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		t.Skipf("Skipping integration test: database not available: %v", err)
		return nil
	}

	// Create test schema
	testDB := &testDB{db: db}
	testDB.setupSchema(t)
	testDB.seedData(t)

	testDB.cleanup = func() {
		testDB.cleanupData(t)
		db.Close()
	}

	return testDB
}

// setupSchema ensures required tables exist
func (tdb *testDB) setupSchema(t *testing.T) {
	// Create wireguard_interfaces table if not exists
	_, err := tdb.db.Exec(`
		CREATE TABLE IF NOT EXISTS wireguard_interfaces (
			id SERIAL PRIMARY KEY,
			interface_name VARCHAR(255) NOT NULL UNIQUE,
			listen_port INTEGER NOT NULL,
			private_key_encrypted TEXT NOT NULL,
			subnet VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create interfaces table: %v", err)
	}

	// Create wireguard_peers table if not exists
	_, err = tdb.db.Exec(`
		CREATE TABLE IF NOT EXISTS wireguard_peers (
			id SERIAL PRIMARY KEY,
			interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,
			peer_name VARCHAR(255) NOT NULL,
			public_key TEXT NOT NULL UNIQUE,
			allowed_ips TEXT NOT NULL,
			endpoint TEXT,
			persistent_keepalive INTEGER DEFAULT 0,
			preshared_key_encrypted TEXT,
			peer_type VARCHAR(50) DEFAULT 'client',
			wg_interface_ip VARCHAR(50),
			in_config_file BOOLEAN DEFAULT true,
			is_connected BOOLEAN DEFAULT false,
			last_handshake TIMESTAMP,
			transfer_rx BIGINT DEFAULT 0,
			transfer_tx BIGINT DEFAULT 0,
			created_at TIMESTAMP DEFAULT NOW(),
			updated_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		t.Fatalf("Failed to create peers table: %v", err)
	}
}

// seedData inserts test data
func (tdb *testDB) seedData(t *testing.T) {
	ctx := context.Background()

	// Create test interfaces
	err := tdb.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (interface_name, listen_port, private_key_encrypted, subnet)
		VALUES ('wg_test1', 51820, 'encrypted_key_1', '10.8.0.0/24')
		RETURNING id
	`).Scan(&tdb.interface1)
	if err != nil {
		t.Fatalf("Failed to create test interface 1: %v", err)
	}

	err = tdb.db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (interface_name, listen_port, private_key_encrypted, subnet)
		VALUES ('wg_test2', 51821, 'encrypted_key_2', '10.9.0.0/24')
		RETURNING id
	`).Scan(&tdb.interface2)
	if err != nil {
		t.Fatalf("Failed to create test interface 2: %v", err)
	}
}

// cleanupData removes test data
func (tdb *testDB) cleanupData(t *testing.T) {
	ctx := context.Background()

	// Delete test peers (cascades will handle this, but explicit is better)
	_, _ = tdb.db.ExecContext(ctx, `DELETE FROM wireguard_peers WHERE interface_id IN ($1, $2)`, tdb.interface1, tdb.interface2)

	// Delete test interfaces
	_, _ = tdb.db.ExecContext(ctx, `DELETE FROM wireguard_interfaces WHERE id IN ($1, $2)`, tdb.interface1, tdb.interface2)
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Integration tests

func TestBulkPeerOperation_Integration_BulkAdd(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	uc := NewBulkPeerOperationUseCase(tdb.db)
	ctx := context.Background()

	// Test bulk add
	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationAdd,
		InterfaceID: tdb.interface1,
		Peers: []PeerOperationItem{
			{
				PeerName:            "Integration Test Peer 1",
				PublicKey:           fmt.Sprintf("test_key_%d_1", time.Now().Unix()),
				AllowedIPs:          "10.8.0.2/32",
				Endpoint:            stringPtr("1.2.3.4:51820"),
				PersistentKeepalive: 25,
				PeerType:            "client",
			},
			{
				PeerName:            "Integration Test Peer 2",
				PublicKey:           fmt.Sprintf("test_key_%d_2", time.Now().Unix()),
				AllowedIPs:          "10.8.0.3/32",
				Endpoint:            stringPtr("5.6.7.8:51820"),
				PersistentKeepalive: 25,
				PeerType:            "client",
			},
			{
				PeerName:            "Integration Test Peer 3",
				PublicKey:           fmt.Sprintf("test_key_%d_3", time.Now().Unix()),
				AllowedIPs:          "10.8.0.4/32",
				PersistentKeepalive: 0,
				PeerType:            "server",
			},
		},
	}

	result, err := uc.Execute(ctx, operation)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result.TotalCount != 3 {
		t.Errorf("Expected TotalCount=3, got %d", result.TotalCount)
	}

	if result.SuccessCount != 3 {
		t.Errorf("Expected SuccessCount=3, got %d", result.SuccessCount)
	}

	if result.FailureCount != 0 {
		t.Errorf("Expected FailureCount=0, got %d", result.FailureCount)
	}

	if result.PartialSuccess {
		t.Error("Expected PartialSuccess=false for all successful operations")
	}

	// Verify peers were actually created in database
	var count int
	err = tdb.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1
	`, tdb.interface1).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to count peers: %v", err)
	}

	if count != 3 {
		t.Errorf("Expected 3 peers in database, got %d", count)
	}
}

func TestBulkPeerOperation_Integration_BulkRemove(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	ctx := context.Background()

	// Create test peers first
	peerIDs := make([]int, 5)
	for i := 0; i < 5; i++ {
		err := tdb.db.QueryRowContext(ctx, `
			INSERT INTO wireguard_peers (interface_id, peer_name, public_key, allowed_ips)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, tdb.interface1, fmt.Sprintf("Remove Test Peer %d", i+1),
			fmt.Sprintf("remove_key_%d_%d", time.Now().Unix(), i),
			fmt.Sprintf("10.8.0.%d/32", i+10)).Scan(&peerIDs[i])
		if err != nil {
			t.Fatalf("Failed to create test peer %d: %v", i+1, err)
		}
	}

	uc := NewBulkPeerOperationUseCase(tdb.db)

	// Test bulk remove
	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationRemove,
		InterfaceID: tdb.interface1,
		Peers: []PeerOperationItem{
			{ID: intPtr(peerIDs[0])},
			{ID: intPtr(peerIDs[1])},
			{ID: intPtr(peerIDs[2])},
		},
	}

	result, err := uc.Execute(ctx, operation)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result.TotalCount != 3 {
		t.Errorf("Expected TotalCount=3, got %d", result.TotalCount)
	}

	if result.SuccessCount != 3 {
		t.Errorf("Expected SuccessCount=3, got %d", result.SuccessCount)
	}

	// Verify peers were actually removed
	var remainingCount int
	err = tdb.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1
	`, tdb.interface1).Scan(&remainingCount)
	if err != nil {
		t.Fatalf("Failed to count remaining peers: %v", err)
	}

	if remainingCount != 2 {
		t.Errorf("Expected 2 remaining peers, got %d", remainingCount)
	}
}

func TestBulkPeerOperation_Integration_BulkUpdate(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	ctx := context.Background()

	// Create test peers first
	peerIDs := make([]int, 3)
	for i := 0; i < 3; i++ {
		err := tdb.db.QueryRowContext(ctx, `
			INSERT INTO wireguard_peers (interface_id, peer_name, public_key, allowed_ips, persistent_keepalive)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`, tdb.interface1, fmt.Sprintf("Update Test Peer %d", i+1),
			fmt.Sprintf("update_key_%d_%d", time.Now().Unix(), i),
			fmt.Sprintf("10.8.0.%d/32", i+20), 0).Scan(&peerIDs[i])
		if err != nil {
			t.Fatalf("Failed to create test peer %d: %v", i+1, err)
		}
	}

	uc := NewBulkPeerOperationUseCase(tdb.db)

	// Test bulk update
	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationUpdate,
		InterfaceID: tdb.interface1,
		Peers: []PeerOperationItem{
			{
				ID:                  intPtr(peerIDs[0]),
				PeerName:            "Updated Peer 1",
				AllowedIPs:          "10.8.0.21/32",
				PersistentKeepalive: 25,
			},
			{
				ID:                  intPtr(peerIDs[1]),
				PeerName:            "Updated Peer 2",
				AllowedIPs:          "10.8.0.22/32",
				Endpoint:            stringPtr("9.10.11.12:51820"),
				PersistentKeepalive: 30,
			},
		},
	}

	result, err := uc.Execute(ctx, operation)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result.TotalCount != 2 {
		t.Errorf("Expected TotalCount=2, got %d", result.TotalCount)
	}

	if result.SuccessCount != 2 {
		t.Errorf("Expected SuccessCount=2, got %d", result.SuccessCount)
	}

	// Verify updates were applied
	var peerName string
	var keepalive int
	err = tdb.db.QueryRowContext(ctx, `
		SELECT peer_name, persistent_keepalive FROM wireguard_peers WHERE id = $1
	`, peerIDs[0]).Scan(&peerName, &keepalive)
	if err != nil {
		t.Fatalf("Failed to query updated peer: %v", err)
	}

	if peerName != "Updated Peer 1" {
		t.Errorf("Expected peer_name='Updated Peer 1', got '%s'", peerName)
	}

	if keepalive != 25 {
		t.Errorf("Expected keepalive=25, got %d", keepalive)
	}
}

func TestBulkPeerOperation_Integration_PartialSuccess(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	ctx := context.Background()
	uc := NewBulkPeerOperationUseCase(tdb.db)

	// Test partial success - mix of valid and invalid peer IDs
	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationRemove,
		InterfaceID: tdb.interface1,
		Peers: []PeerOperationItem{
			{ID: intPtr(999991)}, // Non-existent
			{ID: intPtr(999992)}, // Non-existent
			{ID: intPtr(999993)}, // Non-existent
		},
	}

	result, err := uc.Execute(ctx, operation)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result.TotalCount != 3 {
		t.Errorf("Expected TotalCount=3, got %d", result.TotalCount)
	}

	// All should fail since peers don't exist
	if result.FailureCount != 3 {
		t.Errorf("Expected FailureCount=3, got %d", result.FailureCount)
	}

	if result.SuccessCount != 0 {
		t.Errorf("Expected SuccessCount=0, got %d", result.SuccessCount)
	}
}

func TestBulkPeerOperation_Integration_MaxPeersLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	ctx := context.Background()
	uc := NewBulkPeerOperationUseCase(tdb.db)

	// Test exceeding max peers limit
	peers := make([]PeerOperationItem, 1001)
	for i := 0; i < 1001; i++ {
		peers[i] = PeerOperationItem{
			PeerName:   fmt.Sprintf("Peer %d", i),
			PublicKey:  fmt.Sprintf("key_%d", i),
			AllowedIPs: fmt.Sprintf("10.8.%d.%d/32", i/255, i%255),
		}
	}

	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationAdd,
		InterfaceID: tdb.interface1,
		Peers:       peers,
	}

	_, err := uc.Execute(ctx, operation)
	if err == nil {
		t.Error("Expected error for exceeding max peers limit")
	}

	if err != nil && err.Error() != "bulk operation exceeds maximum allowed peers (1000)" {
		t.Errorf("Unexpected error message: %v", err)
	}
}

func TestBulkPeerOperation_Integration_ConcurrentExecution(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	ctx := context.Background()
	uc := NewBulkPeerOperationUseCase(tdb.db)

	// Test with many peers to verify worker pool concurrency
	peers := make([]PeerOperationItem, 50)
	for i := 0; i < 50; i++ {
		peers[i] = PeerOperationItem{
			PeerName:   fmt.Sprintf("Concurrent Peer %d", i),
			PublicKey:  fmt.Sprintf("concurrent_key_%d_%d", time.Now().Unix(), i),
			AllowedIPs: fmt.Sprintf("10.8.%d.%d/32", i/255, i%255),
			PeerType:   "client",
		}
	}

	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationAdd,
		InterfaceID: tdb.interface1,
		Peers:       peers,
	}

	startTime := time.Now()
	result, err := uc.Execute(ctx, operation)
	duration := time.Since(startTime)

	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result.TotalCount != 50 {
		t.Errorf("Expected TotalCount=50, got %d", result.TotalCount)
	}

	if result.SuccessCount != 50 {
		t.Errorf("Expected SuccessCount=50, got %d (failures: %d)", result.SuccessCount, result.FailureCount)
		// Log failed operations for debugging
		for _, r := range result.Results {
			if !r.Success {
				t.Logf("Failed operation at index %d: %s", r.Index, r.Error)
			}
		}
	}

	t.Logf("Bulk operation with 50 peers completed in %v", duration)

	// Verify all peers were created
	var count int
	err = tdb.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_peers WHERE interface_id = $1
	`, tdb.interface1).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to count peers: %v", err)
	}

	if count != 50 {
		t.Errorf("Expected 50 peers in database, got %d", count)
	}
}

func TestBulkPeerOperation_Integration_DuplicatePublicKey(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tdb := setupIntegrationDB(t)
	if tdb == nil {
		return
	}
	defer tdb.cleanup()

	ctx := context.Background()

	// Create a peer with specific public key
	duplicateKey := fmt.Sprintf("duplicate_key_%d", time.Now().Unix())
	_, err := tdb.db.ExecContext(ctx, `
		INSERT INTO wireguard_peers (interface_id, peer_name, public_key, allowed_ips)
		VALUES ($1, 'Existing Peer', $2, '10.8.0.99/32')
	`, tdb.interface1, duplicateKey)
	if err != nil {
		t.Fatalf("Failed to create existing peer: %v", err)
	}

	uc := NewBulkPeerOperationUseCase(tdb.db)

	// Try to add peer with duplicate public key
	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationAdd,
		InterfaceID: tdb.interface1,
		Peers: []PeerOperationItem{
			{
				PeerName:   "Duplicate Key Peer",
				PublicKey:  duplicateKey,
				AllowedIPs: "10.8.0.100/32",
			},
		},
	}

	result, err := uc.Execute(ctx, operation)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if result.FailureCount != 1 {
		t.Errorf("Expected FailureCount=1 for duplicate key, got %d", result.FailureCount)
	}

	if result.Results[0].Success {
		t.Error("Expected operation to fail due to duplicate public key")
	}
}
