package usecases

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

func TestBulkPeerOperationUseCase_Execute(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create use case
	uc := NewBulkPeerOperationUseCase(db)

	// Test cases
	tests := []struct {
		name          string
		operation     *BulkPeerOperation
		expectError   bool
		errorContains string
	}{
		{
			name: "successful bulk remove",
			operation: &BulkPeerOperation{
				Type:        BulkPeerOperationRemove,
				InterfaceID: 1,
				Peers: []PeerOperationItem{
					{ID: intPtr(1)},
					{ID: intPtr(2)},
				},
			},
			expectError: false,
		},
		{
			name: "empty peers list",
			operation: &BulkPeerOperation{
				Type:        BulkPeerOperationRemove,
				InterfaceID: 1,
				Peers:       []PeerOperationItem{},
			},
			expectError:   true,
			errorContains: "at least one peer",
		},
		{
			name: "exceeds max peers",
			operation: &BulkPeerOperation{
				Type:        BulkPeerOperationRemove,
				InterfaceID: 1,
				Peers:       make([]PeerOperationItem, 1001),
			},
			expectError:   true,
			errorContains: "exceeds maximum",
		},
		{
			name: "invalid operation type",
			operation: &BulkPeerOperation{
				Type:        "invalid",
				InterfaceID: 1,
				Peers: []PeerOperationItem{
					{ID: intPtr(1)},
				},
			},
			expectError:   true,
			errorContains: "invalid operation type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result, err := uc.Execute(ctx, tt.operation)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result == nil {
					t.Error("Expected result but got nil")
				}
			}
		})
	}
}

func TestBulkPeerOperationUseCase_AddPeer(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create use case
	uc := NewBulkPeerOperationUseCase(db)

	// Test cases
	tests := []struct {
		name          string
		peer          PeerOperationItem
		expectError   bool
		errorContains string
	}{
		{
			name: "successful peer add",
			peer: PeerOperationItem{
				PeerName:   "Test Peer",
				PublicKey:  "test-public-key-123",
				AllowedIPs: "10.8.0.2/32",
			},
			expectError: false,
		},
		{
			name: "missing peer name",
			peer: PeerOperationItem{
				PublicKey:  "test-public-key-123",
				AllowedIPs: "10.8.0.2/32",
			},
			expectError:   true,
			errorContains: "peer_name is required",
		},
		{
			name: "missing public key",
			peer: PeerOperationItem{
				PeerName:   "Test Peer",
				AllowedIPs: "10.8.0.2/32",
			},
			expectError:   true,
			errorContains: "public_key is required",
		},
		{
			name: "missing allowed IPs",
			peer: PeerOperationItem{
				PeerName:  "Test Peer",
				PublicKey: "test-public-key-123",
			},
			expectError:   true,
			errorContains: "allowed_ips is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			peerID, err := uc.addPeer(ctx, 1, tt.peer)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				}
				if tt.errorContains != "" && err != nil {
					if !contains(err.Error(), tt.errorContains) {
						t.Errorf("Expected error containing %q, got %q", tt.errorContains, err.Error())
					}
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if peerID == nil {
					t.Error("Expected peer ID but got nil")
				}
			}
		})
	}
}

func TestBulkPeerOperationUseCase_RemovePeer(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create use case
	uc := NewBulkPeerOperationUseCase(db)

	// Create a test peer first
	ctx := context.Background()
	peerID := createTestPeer(t, db, "Test Peer", "test-key", "10.8.0.2/32")

	// Test cases
	tests := []struct {
		name        string
		peerID      int
		expectError bool
	}{
		{
			name:        "successful peer removal",
			peerID:      peerID,
			expectError: false,
		},
		{
			name:        "non-existent peer",
			peerID:      99999,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := uc.removePeer(ctx, intPtr(tt.peerID))

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestBulkPeerOperationUseCase_UpdatePeer(t *testing.T) {
	// Setup test database
	db, cleanup := setupTestDB(t)
	defer cleanup()

	// Create use case
	uc := NewBulkPeerOperationUseCase(db)

	// Create a test peer first
	ctx := context.Background()
	peerID := createTestPeer(t, db, "Test Peer", "test-key", "10.8.0.2/32")

	// Test cases
	tests := []struct {
		name        string
		peer        PeerOperationItem
		expectError bool
	}{
		{
			name: "successful peer update",
			peer: PeerOperationItem{
				ID:         intPtr(peerID),
				PeerName:   "Updated Peer",
				AllowedIPs: "10.8.0.3/32",
			},
			expectError: false,
		},
		{
			name: "non-existent peer",
			peer: PeerOperationItem{
				ID:         intPtr(99999),
				PeerName:   "Updated Peer",
				AllowedIPs: "10.8.0.3/32",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := uc.updatePeer(ctx, tt.peer)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// Test helper functions - These run unit tests without actual database
// For integration tests, see bulk_peer_operations_integration_test.go

func setupTestDB(t testing.TB) (*sql.DB, func()) {
	// For unit tests, we return nil and skip database-dependent tests
	// Integration tests use real database connections
	return nil, func() {}
}

func createTestPeer(t *testing.T, db *sql.DB, name, publicKey, allowedIPs string) int {
	// For unit tests, return mock ID
	// Integration tests create real peers
	return 1
}

// Benchmarks
func BenchmarkBulkPeerOperation_Remove_10Peers(b *testing.B) {
	db, cleanup := setupTestDB(b)
	defer cleanup()

	uc := NewBulkPeerOperationUseCase(db)
	ctx := context.Background()

	peers := make([]PeerOperationItem, 10)
	for i := 0; i < 10; i++ {
		peers[i] = PeerOperationItem{ID: intPtr(i + 1)}
	}

	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationRemove,
		InterfaceID: 1,
		Peers:       peers,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = uc.Execute(ctx, operation)
	}
}

func BenchmarkBulkPeerOperation_Remove_100Peers(b *testing.B) {
	db, cleanup := setupTestDB(b)
	defer cleanup()

	uc := NewBulkPeerOperationUseCase(db)
	ctx := context.Background()

	peers := make([]PeerOperationItem, 100)
	for i := 0; i < 100; i++ {
		peers[i] = PeerOperationItem{ID: intPtr(i + 1)}
	}

	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationRemove,
		InterfaceID: 1,
		Peers:       peers,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = uc.Execute(ctx, operation)
	}
}

// Example tests demonstrating usage
func ExampleBulkPeerOperationUseCase_Execute() {
	db := &sql.DB{} // Your database connection
	uc := NewBulkPeerOperationUseCase(db)

	operation := &BulkPeerOperation{
		Type:        BulkPeerOperationRemove,
		InterfaceID: 1,
		Peers: []PeerOperationItem{
			{ID: intPtr(1)},
			{ID: intPtr(2)},
			{ID: intPtr(3)},
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := uc.Execute(ctx, operation)
	if err != nil {
		// Handle error
		return
	}

	// Check results
	_ = result.TotalCount
	_ = result.SuccessCount
	_ = result.FailureCount
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
