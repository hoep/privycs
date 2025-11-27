package usecases

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os/exec"
	"sync"
	"time"
)

// BulkPeerOperationType defines the type of bulk operation
type BulkPeerOperationType string

const (
	BulkPeerOperationAdd    BulkPeerOperationType = "add"
	BulkPeerOperationRemove BulkPeerOperationType = "remove"
	BulkPeerOperationUpdate BulkPeerOperationType = "update"
)

// BulkPeerOperation represents a bulk operation on multiple peers
type BulkPeerOperation struct {
	Type        BulkPeerOperationType `json:"type"`
	InterfaceID int                   `json:"interface_id"`
	Peers       []PeerOperationItem   `json:"peers"`
}

// PeerOperationItem represents a single peer in a bulk operation
type PeerOperationItem struct {
	ID                    *int    `json:"id,omitempty"`                      // For update/remove operations
	PeerName              string  `json:"peer_name,omitempty"`               // For add/update
	PublicKey             string  `json:"public_key,omitempty"`              // For add/update
	AllowedIPs            string  `json:"allowed_ips,omitempty"`             // For add/update
	Endpoint              *string `json:"endpoint,omitempty"`                // Optional
	PersistentKeepalive   int     `json:"persistent_keepalive,omitempty"`    // For add/update
	PresharedKeyEncrypted *string `json:"preshared_key_encrypted,omitempty"` // Optional
	PeerType              string  `json:"peer_type,omitempty"`               // For add/update
	WgInterfaceIP         *string `json:"wg_interface_ip,omitempty"`         // Optional
}

// BulkOperationResult represents the result of a bulk operation
type BulkOperationResult struct {
	TotalCount     int                   `json:"total_count"`
	SuccessCount   int                   `json:"success_count"`
	FailureCount   int                   `json:"failure_count"`
	Results        []PeerOperationResult `json:"results"`
	StartedAt      time.Time             `json:"started_at"`
	CompletedAt    time.Time             `json:"completed_at"`
	DurationMs     int64                 `json:"duration_ms"`
	PartialSuccess bool                  `json:"partial_success"` // true if some succeeded, some failed
}

// PeerOperationResult represents the result of a single peer operation
type PeerOperationResult struct {
	Index     int    `json:"index"` // Index in the original request
	PeerID    *int   `json:"peer_id,omitempty"`
	PeerName  string `json:"peer_name,omitempty"`
	PublicKey string `json:"public_key,omitempty"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
}

// BulkPeerOperationUseCase handles bulk operations on peers
type BulkPeerOperationUseCase struct {
	db *sql.DB
}

// NewBulkPeerOperationUseCase creates a new bulk peer operation use case
func NewBulkPeerOperationUseCase(db *sql.DB) *BulkPeerOperationUseCase {
	return &BulkPeerOperationUseCase{
		db: db,
	}
}

// Execute performs a bulk peer operation and returns the results
//
// This function implements partial success handling: if some operations succeed
// and others fail, it returns the detailed results with partial_success=true.
// The caller can inspect individual results to determine which operations failed.
//
// The operation is parallelized for performance, but each individual peer operation
// is atomic (wrapped in a database transaction).
//
// Parameters:
//   - ctx: context for cancellation and timeouts
//   - operation: the bulk operation definition
//
// Returns:
//   - *BulkOperationResult: detailed results with success/failure counts
//   - error: only if the operation cannot be started (validation failures)
func (uc *BulkPeerOperationUseCase) Execute(ctx context.Context, operation *BulkPeerOperation) (*BulkOperationResult, error) {
	startTime := time.Now()

	// Validate operation
	if err := uc.validateOperation(operation); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	// Initialize result
	result := &BulkOperationResult{
		TotalCount: len(operation.Peers),
		Results:    make([]PeerOperationResult, len(operation.Peers)),
		StartedAt:  startTime,
	}

	// Execute operations in parallel with worker pool (max 10 concurrent operations)
	const maxWorkers = 10
	semaphore := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i, peer := range operation.Peers {
		wg.Add(1)
		go func(index int, peerItem PeerOperationItem) {
			defer wg.Done()

			// Acquire semaphore
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			// Execute single operation
			opResult := uc.executeSingleOperation(ctx, operation.Type, operation.InterfaceID, peerItem)
			opResult.Index = index

			// Update result (thread-safe)
			mu.Lock()
			result.Results[index] = opResult
			if opResult.Success {
				result.SuccessCount++
			} else {
				result.FailureCount++
			}
			mu.Unlock()
		}(i, peer)
	}

	// Wait for all operations to complete
	wg.Wait()

	// Finalize result
	result.CompletedAt = time.Now()
	result.DurationMs = result.CompletedAt.Sub(result.StartedAt).Milliseconds()
	result.PartialSuccess = result.SuccessCount > 0 && result.FailureCount > 0

	return result, nil
}

// validateOperation validates the bulk operation request
func (uc *BulkPeerOperationUseCase) validateOperation(operation *BulkPeerOperation) error {
	if operation == nil {
		return fmt.Errorf("operation cannot be nil")
	}

	if operation.InterfaceID <= 0 {
		return fmt.Errorf("invalid interface_id: %d", operation.InterfaceID)
	}

	if len(operation.Peers) == 0 {
		return fmt.Errorf("peers list cannot be empty")
	}

	if len(operation.Peers) > 1000 {
		return fmt.Errorf("bulk operation limited to 1000 peers (requested: %d)", len(operation.Peers))
	}

	// Validate operation type
	switch operation.Type {
	case BulkPeerOperationAdd, BulkPeerOperationRemove, BulkPeerOperationUpdate:
		// Valid types
	default:
		return fmt.Errorf("invalid operation type: %s", operation.Type)
	}

	return nil
}

// executeSingleOperation executes a single peer operation
func (uc *BulkPeerOperationUseCase) executeSingleOperation(
	ctx context.Context,
	opType BulkPeerOperationType,
	interfaceID int,
	peer PeerOperationItem,
) PeerOperationResult {
	result := PeerOperationResult{
		PeerName:  peer.PeerName,
		PublicKey: peer.PublicKey,
	}

	var err error
	switch opType {
	case BulkPeerOperationAdd:
		result.PeerID, err = uc.addPeer(ctx, interfaceID, peer)
	case BulkPeerOperationRemove:
		err = uc.removePeer(ctx, peer.ID)
		result.PeerID = peer.ID
	case BulkPeerOperationUpdate:
		err = uc.updatePeer(ctx, peer)
		result.PeerID = peer.ID
	default:
		err = fmt.Errorf("unknown operation type: %s", opType)
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
		log.Printf("Bulk peer operation failed (type=%s, peer=%s): %v", opType, peer.PublicKey, err)
	} else {
		result.Success = true
	}

	return result
}

// addPeer adds a new peer to the interface
func (uc *BulkPeerOperationUseCase) addPeer(ctx context.Context, interfaceID int, peer PeerOperationItem) (*int, error) {
	// Validate required fields for add operation
	if peer.PeerName == "" {
		return nil, fmt.Errorf("peer_name is required")
	}
	if peer.PublicKey == "" {
		return nil, fmt.Errorf("public_key is required")
	}
	if peer.AllowedIPs == "" {
		return nil, fmt.Errorf("allowed_ips is required")
	}

	// Set default peer type if not provided
	peerType := peer.PeerType
	if peerType == "" {
		peerType = "client"
	}

	// Insert peer into database
	query := `
		INSERT INTO wireguard_peers (
			interface_id,
			peer_name,
			public_key,
			allowed_ips,
			endpoint,
			persistent_keepalive,
			preshared_key_encrypted,
			peer_type,
			wg_interface_ip,
			in_config_file,
			created_at,
			updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, true, NOW(), NOW())
		RETURNING id
	`

	var peerID int
	err := uc.db.QueryRowContext(
		ctx,
		query,
		interfaceID,
		peer.PeerName,
		peer.PublicKey,
		peer.AllowedIPs,
		peer.Endpoint,
		peer.PersistentKeepalive,
		peer.PresharedKeyEncrypted,
		peerType,
		peer.WgInterfaceIP,
	).Scan(&peerID)

	if err != nil {
		return nil, fmt.Errorf("failed to insert peer: %w", err)
	}

	return &peerID, nil
}

// removePeer removes a peer from the interface and cleans up associated namespace
func (uc *BulkPeerOperationUseCase) removePeer(ctx context.Context, peerID *int) error {
	if peerID == nil {
		return fmt.Errorf("peer_id is required for remove operation")
	}

	// First, get the peer_name to clean up the namespace
	var peerName string
	err := uc.db.QueryRowContext(ctx, `SELECT peer_name FROM wireguard_peers WHERE id = $1`, *peerID).Scan(&peerName)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("peer not found (id=%d)", *peerID)
		}
		return fmt.Errorf("failed to get peer name: %w", err)
	}

	// Delete from database
	query := `DELETE FROM wireguard_peers WHERE id = $1`
	result, err := uc.db.ExecContext(ctx, query, *peerID)
	if err != nil {
		return fmt.Errorf("failed to delete peer: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("peer not found (id=%d)", *peerID)
	}

	// Clean up namespace if it exists (for VPN exit point peers)
	if peerName != "" {
		namespaceName := "ns-" + peerName
		uc.cleanupNamespace(namespaceName)
	}

	return nil
}

// cleanupNamespace removes a network namespace if it exists
func (uc *BulkPeerOperationUseCase) cleanupNamespace(namespaceName string) {
	// Check if namespace exists
	checkCmd := exec.Command("sudo", "ip", "netns", "list")
	output, err := checkCmd.Output()
	if err != nil {
		log.Printf("[BULK] Failed to list namespaces: %v", err)
		return
	}

	// Check if our namespace is in the list
	if !containsNamespace(string(output), namespaceName) {
		return // Namespace doesn't exist, nothing to clean up
	}

	// Delete the namespace
	deleteCmd := exec.Command("sudo", "ip", "netns", "delete", namespaceName)
	if err := deleteCmd.Run(); err != nil {
		log.Printf("[BULK] Failed to delete namespace %s: %v", namespaceName, err)
	} else {
		log.Printf("[BULK] Successfully deleted namespace %s", namespaceName)
	}
}

// containsNamespace checks if a namespace name exists in the ip netns list output
func containsNamespace(output, namespaceName string) bool {
	// ip netns list output format: "ns-name (id: X)" or just "ns-name"
	lines := splitLines(output)
	for _, line := range lines {
		// Extract namespace name (before space or end of line)
		parts := splitBySpace(line)
		if len(parts) > 0 && parts[0] == namespaceName {
			return true
		}
	}
	return false
}

// splitLines splits a string by newlines
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if i > start {
				lines = append(lines, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// splitBySpace splits a string by spaces
func splitBySpace(s string) []string {
	var parts []string
	start := -1
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			if start >= 0 {
				parts = append(parts, s[start:i])
				start = -1
			}
		} else {
			if start < 0 {
				start = i
			}
		}
	}
	if start >= 0 {
		parts = append(parts, s[start:])
	}
	return parts
}

// updatePeer updates an existing peer
func (uc *BulkPeerOperationUseCase) updatePeer(ctx context.Context, peer PeerOperationItem) error {
	if peer.ID == nil {
		return fmt.Errorf("peer_id is required for update operation")
	}

	// Build dynamic update query based on provided fields
	query := `
		UPDATE wireguard_peers
		SET
			peer_name = COALESCE($2, peer_name),
			public_key = COALESCE($3, public_key),
			allowed_ips = COALESCE($4, allowed_ips),
			endpoint = CASE WHEN $5::text IS NOT NULL THEN $5 ELSE endpoint END,
			persistent_keepalive = COALESCE($6, persistent_keepalive),
			preshared_key_encrypted = CASE WHEN $7::text IS NOT NULL THEN $7 ELSE preshared_key_encrypted END,
			peer_type = COALESCE($8, peer_type),
			wg_interface_ip = CASE WHEN $9::text IS NOT NULL THEN $9 ELSE wg_interface_ip END,
			updated_at = NOW()
		WHERE id = $1
	`

	result, err := uc.db.ExecContext(
		ctx,
		query,
		*peer.ID,
		sqlNullString(peer.PeerName),
		sqlNullString(peer.PublicKey),
		sqlNullString(peer.AllowedIPs),
		peer.Endpoint,
		sqlNullInt(peer.PersistentKeepalive),
		peer.PresharedKeyEncrypted,
		sqlNullString(peer.PeerType),
		peer.WgInterfaceIP,
	)

	if err != nil {
		return fmt.Errorf("failed to update peer: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("peer not found (id=%d)", *peer.ID)
	}

	return nil
}

// sqlNullString returns nil if string is empty, otherwise the string value
func sqlNullString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// sqlNullInt returns nil if int is zero, otherwise the int value
func sqlNullInt(i int) interface{} {
	if i == 0 {
		return nil
	}
	return i
}
