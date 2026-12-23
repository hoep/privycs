package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// ============================================================================
// OpenVPN Clients Repository - Core CRUD Operations
// ============================================================================
// Types are defined in openvpn_repository_types.go
// Query operations are in openvpn_clients_repository_queries.go
// ============================================================================

// OpenVPNClientsRepository handles OpenVPN client database operations
type OpenVPNClientsRepository struct {
	db *sql.DB
}

// NewOpenVPNClientsRepository creates a new OpenVPN clients repository
func NewOpenVPNClientsRepository(db *sql.DB) *OpenVPNClientsRepository {
	return &OpenVPNClientsRepository{db: db}
}

// Create creates a new OpenVPN client
func (r *OpenVPNClientsRepository) Create(ctx context.Context, req *CreateOpenVPNClientRequest) (*OpenVPNClient, error) {
	if req.ClientType == "" {
		req.ClientType = "client"
	}

	query := `
		INSERT INTO openvpn_clients (
			interface_id, client_name, client_type, user_id,
			certificate_cn, certificate_serial, certificate_fingerprint,
			certificate_issued_at, certificate_expires_at,
			certificate_pem, private_key_encrypted,
			assigned_ip, assigned_ip_ipv6,
			push_routes, iroute, push_reset, ifconfig_push_netmask, ccd_config,
			persistent_tunnel,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, NOW(), NOW()
		)
		RETURNING id
	`

	var id int
	err := r.db.QueryRowContext(ctx, query,
		req.InterfaceID, req.ClientName, req.ClientType, req.UserID,
		req.CertificateCN, req.CertificateSerial, req.CertificateFingerprint,
		req.CertificateIssuedAt, req.CertificateExpiresAt,
		req.CertificatePEM, req.PrivateKeyEncrypted,
		req.AssignedIP, req.AssignedIPIPv6,
		pq.Array(req.PushRoutes), pq.Array(req.IRoute), req.PushReset, req.IfconfigPushNetmask, req.CCDConfig,
		req.PersistentTunnel,
	).Scan(&id)

	if err != nil {
		return nil, handleClientError(err, req.ClientName)
	}

	return r.GetByID(ctx, id)
}

// Update updates an existing OpenVPN client (non-certificate fields only)
// Certificate fields are updated separately via UpdateCertificate
func (r *OpenVPNClientsRepository) Update(ctx context.Context, id int, req *CreateOpenVPNClientRequest) (*OpenVPNClient, error) {
	query := `
		UPDATE openvpn_clients SET
			client_name = $1, client_type = $2, user_id = $3,
			assigned_ip = $4, assigned_ip_ipv6 = $5,
			push_routes = $6, iroute = $7, push_reset = $8, ifconfig_push_netmask = $9, ccd_config = $10,
			persistent_tunnel = $11,
			updated_at = NOW()
		WHERE id = $12
	`

	result, err := r.db.ExecContext(ctx, query,
		req.ClientName, req.ClientType, req.UserID,
		req.AssignedIP, req.AssignedIPIPv6,
		pq.Array(req.PushRoutes), pq.Array(req.IRoute), req.PushReset, req.IfconfigPushNetmask, req.CCDConfig,
		req.PersistentTunnel,
		id,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update OpenVPN client: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, fmt.Errorf("OpenVPN client not found: %d", id)
	}

	return r.GetByID(ctx, id)
}

// Delete deletes an OpenVPN client by ID
func (r *OpenVPNClientsRepository) Delete(ctx context.Context, id int) error {
	// Drop any routing obligation recorded for this client first. Both deletion
	// paths -- the direct one when the agent is offline and the deferred one when
	// it is not -- pass through here, so this is the single point that keeps a
	// removed client from leaving an intent the reconciler would keep re-sending.
	// Best-effort: a client that fails to delete because of this would be worse
	// than an intent that ages out through its attempt cap.
	if err := DeleteRoutingIntentsForClient(ctx, r.db, id, "openvpn"); err != nil {
		logger.Warning("Could not clear routing intents for OpenVPN client %d: %v", id, err)
	}

	result, err := r.db.ExecContext(ctx, `DELETE FROM openvpn_clients WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete OpenVPN client: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// SetExpiry limits a client's access to a point in time; nil makes it permanent.
func (r *OpenVPNClientsRepository) SetExpiry(ctx context.Context, id int, expiresAt *time.Time) error {
	if _, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_clients SET expires_at = $1, updated_at = NOW() WHERE id = $2`, expiresAt, id); err != nil {
		return fmt.Errorf("failed to set the client's expiry: %w", err)
	}
	return nil
}

// SetPendingDeletion marks a client as pending deletion
func (r *OpenVPNClientsRepository) SetPendingDeletion(ctx context.Context, id int, pending bool) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_clients SET pending_deletion = $1, updated_at = NOW() WHERE id = $2`,
		pending, id)
	if err != nil {
		return fmt.Errorf("failed to update pending_deletion: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// RevokeClient revokes a client's certificate
func (r *OpenVPNClientsRepository) RevokeClient(ctx context.Context, id int, reason string) error {
	query := `
		UPDATE openvpn_clients SET
			certificate_revoked = TRUE,
			certificate_revoked_at = NOW(),
			certificate_revoked_reason = $1,
			is_connected = FALSE,
			updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, reason, id)
	if err != nil {
		return fmt.Errorf("failed to revoke client: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// UnrevokeClient unrevolves a client's certificate
func (r *OpenVPNClientsRepository) UnrevokeClient(ctx context.Context, id int) error {
	query := `
		UPDATE openvpn_clients SET
			certificate_revoked = FALSE,
			certificate_revoked_at = NULL,
			certificate_revoked_reason = NULL,
			updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to unrevoke client: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// UpdateCertificate updates the certificate information for a client
func (r *OpenVPNClientsRepository) UpdateCertificate(ctx context.Context, id int, req *UpdateCertificateRequest) error {
	query := `
		UPDATE openvpn_clients SET
			certificate_pem = $1, private_key_encrypted = $2,
			certificate_cn = $3, certificate_serial = $4, certificate_fingerprint = $5,
			certificate_issued_at = $6, certificate_expires_at = $7,
			certificate_revoked = FALSE, certificate_revoked_at = NULL,
			certificate_revoked_reason = NULL, updated_at = NOW()
		WHERE id = $8
	`

	result, err := r.db.ExecContext(ctx, query,
		req.CertificatePEM, req.PrivateKeyEncrypted, req.CertificateCN,
		req.CertificateSerial, req.Fingerprint, req.IssuedAt, req.ExpiresAt, id)
	if err != nil {
		return fmt.Errorf("failed to update certificate: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// UpdateTLSCryptV2ClientKey stores the per-client tls-crypt-v2 key for a client.
// The key is a wrapped PEM block embedded into the client .ovpn under
// <tls-crypt-v2>. Stored verbatim (not a private key in the cert sense, but a
// control-channel obfuscation key tied to the interface's server key).
func (r *OpenVPNClientsRepository) UpdateTLSCryptV2ClientKey(ctx context.Context, id int, key string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE openvpn_clients SET tls_crypt_v2_client_key = $1, updated_at = NOW() WHERE id = $2`,
		key, id)
	if err != nil {
		return fmt.Errorf("failed to update tls-crypt-v2 client key: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// GetTLSCryptV2ClientKey returns the stored per-client tls-crypt-v2 key, or an
// empty string if none is set. Used by the client config generator.
func (r *OpenVPNClientsRepository) GetTLSCryptV2ClientKey(ctx context.Context, id int) (string, error) {
	var key sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT tls_crypt_v2_client_key FROM openvpn_clients WHERE id = $1`, id).Scan(&key)
	if err != nil {
		return "", fmt.Errorf("failed to read tls-crypt-v2 client key: %w", err)
	}
	if key.Valid {
		return key.String, nil
	}
	return "", nil
}

// UpdateConnectionStatus updates the connection status from management interface
func (r *OpenVPNClientsRepository) UpdateConnectionStatus(ctx context.Context, id int, status *ConnectionStatusUpdate) error {
	query := `
		UPDATE openvpn_clients SET
			is_connected = $1,
			real_address = NULLIF($2, '')::inet,
			virtual_address = NULLIF($3, '')::inet,
			bytes_received = $4, bytes_sent = $5, connected_since = $6,
			last_ref = NOW(), updated_at = NOW()
		WHERE id = $7
	`

	result, err := r.db.ExecContext(ctx, query,
		status.IsConnected, status.RealAddress, status.VirtualAddress,
		status.BytesReceived, status.BytesSent, status.ConnectedSince, id)
	if err != nil {
		return fmt.Errorf("failed to update connection status: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("OpenVPN client not found: %d", id)
	}
	return nil
}

// UpdateConnectionStatusByCommonName updates connection status by CN
func (r *OpenVPNClientsRepository) UpdateConnectionStatusByCommonName(ctx context.Context, interfaceID int, commonName string, status *ConnectionStatusUpdate) error {
	query := `
		UPDATE openvpn_clients SET
			is_connected = $1,
			real_address = NULLIF($2, '')::inet,
			virtual_address = NULLIF($3, '')::inet,
			bytes_received = $4, bytes_sent = $5, connected_since = $6,
			last_ref = NOW(), updated_at = NOW()
		WHERE interface_id = $7 AND certificate_cn = $8
	`

	result, err := r.db.ExecContext(ctx, query,
		status.IsConnected, status.RealAddress, status.VirtualAddress,
		status.BytesReceived, status.BytesSent, status.ConnectedSince, interfaceID, commonName)
	if err != nil {
		return fmt.Errorf("failed to update connection status by CN: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("client with CN %s not found on interface %d", commonName, interfaceID)
	}
	return nil
}

// UpdateConnectionStatusByCommonNameAllInterfaces updates connection status for a client
// across all interfaces belonging to a specific agent (used when interface_name is unknown)
func (r *OpenVPNClientsRepository) UpdateConnectionStatusByCommonNameAllInterfaces(ctx context.Context, agentID string, commonName string, status *ConnectionStatusUpdate) error {
	query := `
		UPDATE openvpn_clients c SET
			is_connected = $1,
			real_address = NULLIF($2, '')::inet,
			virtual_address = NULLIF($3, '')::inet,
			bytes_received = $4, bytes_sent = $5, connected_since = $6,
			last_ref = NOW(), updated_at = NOW()
		FROM openvpn_interfaces i
		WHERE c.interface_id = i.id
			AND i.agent_id = $7
			AND (c.certificate_cn = $8 OR c.client_name = $8)
	`

	result, err := r.db.ExecContext(ctx, query,
		status.IsConnected, status.RealAddress, status.VirtualAddress,
		status.BytesReceived, status.BytesSent, status.ConnectedSince, agentID, commonName)
	if err != nil {
		return fmt.Errorf("failed to update connection status by CN (all interfaces): %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("client with CN/name %s not found for agent %s", commonName, agentID)
	}
	return nil
}

// DisconnectAllClients marks all clients on an interface as disconnected
func (r *OpenVPNClientsRepository) DisconnectAllClients(ctx context.Context, interfaceID int) error {
	query := `
		UPDATE openvpn_clients SET is_connected = FALSE, updated_at = NOW()
		WHERE interface_id = $1 AND is_connected = TRUE
	`
	_, err := r.db.ExecContext(ctx, query, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to disconnect all clients: %w", err)
	}
	return nil
}

// UpdateLastRef updates the last_ref timestamp for a connected client
// This is called periodically to keep the connection status fresh
func (r *OpenVPNClientsRepository) UpdateLastRef(ctx context.Context, clientID int) error {
	query := `UPDATE openvpn_clients SET last_ref = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, clientID)
	if err != nil {
		return fmt.Errorf("failed to update last_ref: %w", err)
	}
	return nil
}

// ReconcileConnectionStatus marks clients as disconnected if they're not in the
// currently connected set. This is used by the metrics collector to keep the
// database in sync with the actual OpenVPN management interface status.
func (r *OpenVPNClientsRepository) ReconcileConnectionStatus(ctx context.Context, interfaceID int, connectedClients map[string]bool) error {
	if len(connectedClients) == 0 {
		// No clients connected - disconnect all
		return r.DisconnectAllClients(ctx, interfaceID)
	}

	// Build list of connected client CNs for the NOT IN clause
	cns := make([]string, 0, len(connectedClients))
	for cn := range connectedClients {
		cns = append(cns, cn)
	}

	// Use ANY() for PostgreSQL array comparison
	query := `
		UPDATE openvpn_clients SET
			is_connected = FALSE,
			updated_at = NOW()
		WHERE interface_id = $1
			AND is_connected = TRUE
			AND certificate_cn != ALL($2)
	`

	result, err := r.db.ExecContext(ctx, query, interfaceID, pq.Array(cns))
	if err != nil {
		return fmt.Errorf("failed to reconcile connection status: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected > 0 {
		logger.Info("Marked %d OpenVPN clients as disconnected (reconciliation)", rowsAffected)
	}

	return nil
}

// GetClientCount returns the count of clients for an interface
func (r *OpenVPNClientsRepository) GetClientCount(ctx context.Context, interfaceID int) (total int, connected int, err error) {
	query := `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE is_connected = TRUE) AS connected
		FROM openvpn_clients WHERE interface_id = $1
	`

	err = r.db.QueryRowContext(ctx, query, interfaceID).Scan(&total, &connected)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get client count: %w", err)
	}
	return total, connected, nil
}

// handleClientError handles PostgreSQL errors for client operations
func handleClientError(err error, name string) error {
	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" && pqErr.Constraint == "openvpn_clients_interface_name_unique" {
			return fmt.Errorf("client %s already exists on this interface", name)
		}
		if pqErr.Code == "23503" {
			return fmt.Errorf("referenced interface does not exist")
		}
		if pqErr.Code == "23514" {
			return fmt.Errorf("invalid value for constrained field: %s", pqErr.Constraint)
		}
	}
	return fmt.Errorf("failed to create OpenVPN client: %w", err)
}

// scanClient scans a single row into an OpenVPNClient struct
func (r *OpenVPNClientsRepository) scanClient(row *sql.Row) (*OpenVPNClient, error) {
	var client OpenVPNClient
	var pushRoutes, iroute pq.StringArray

	err := row.Scan(
		&client.ID, &client.InterfaceID, &client.ClientName, &client.ClientType, &client.UserID,
		&client.CertificateCN, &client.CertificateSerial, &client.CertificateFingerprint,
		&client.CertificateIssuedAt, &client.CertificateExpiresAt, &client.CertificateRevoked,
		&client.CertificateRevokedAt, &client.CertificateRevokedReason,
		&client.CertificatePEM, &client.PrivateKeyEncrypted,
		&client.AssignedIP, &client.AssignedIPIPv6,
		&pushRoutes, &iroute, &client.PushReset, &client.IfconfigPushNetmask, &client.CCDConfig,
		&client.PersistentTunnel,
		&client.ConnectedSince, &client.RealAddress, &client.VirtualAddress, &client.VirtualAddressIPv6,
		&client.BytesReceived, &client.BytesSent, &client.IsConnected, &client.LastRef,
		&client.OpenVPNClientID, &client.OpenVPNPeerID,
		&client.CreatedAt, &client.UpdatedAt,
		&client.InterfaceName, &client.AgentID, &client.UserEmail,
		&client.PendingDeletion, &client.ExpiresAt,
	)

	if err == sql.ErrNoRows {
		// Return sql.ErrNoRows unwrapped so HandleGetOpenVPNClient's
		// `if err == sql.ErrNoRows` check fires and maps to HTTP 404.
		// Pre-fix this returned a wrapped fmt.Errorf("OpenVPN client not
		// found") which the handler couldn't distinguish from real DB
		// errors → mapped to 500 → frontend's repeated polling kept
		// hitting the same 500 in a loop. Issue #6 root cause.
		//
		// Also note: this query uses INNER JOIN openvpn_interfaces, so
		// an orphan client (interface deleted but client_row still in DB)
		// returns 0 rows here too → 404 even though the row exists. That
		// is a separate DB-integrity concern; the FK should cascade-delete
		// or the integrity check should run at startup. Not in scope here.
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan client: %w", err)
	}

	client.PushRoutes = []string(pushRoutes)
	client.IRoute = []string(iroute)

	return &client, nil
}

// scanClients scans multiple rows into a slice of OpenVPNClient structs
func (r *OpenVPNClientsRepository) scanClients(rows *sql.Rows) ([]OpenVPNClient, error) {
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var clients []OpenVPNClient
	for rows.Next() {
		var client OpenVPNClient
		var pushRoutes, iroute pq.StringArray

		err := rows.Scan(
			&client.ID, &client.InterfaceID, &client.ClientName, &client.ClientType, &client.UserID,
			&client.CertificateCN, &client.CertificateSerial, &client.CertificateFingerprint,
			&client.CertificateIssuedAt, &client.CertificateExpiresAt, &client.CertificateRevoked,
			&client.CertificateRevokedAt, &client.CertificateRevokedReason,
			&client.CertificatePEM, &client.PrivateKeyEncrypted,
			&client.AssignedIP, &client.AssignedIPIPv6,
			&pushRoutes, &iroute, &client.PushReset, &client.IfconfigPushNetmask, &client.CCDConfig,
			&client.PersistentTunnel,
			&client.ConnectedSince, &client.RealAddress, &client.VirtualAddress, &client.VirtualAddressIPv6,
			&client.BytesReceived, &client.BytesSent, &client.IsConnected, &client.LastRef,
			&client.OpenVPNClientID, &client.OpenVPNPeerID,
			&client.CreatedAt, &client.UpdatedAt,
			&client.InterfaceName, &client.AgentID, &client.UserEmail,
			&client.PendingDeletion, &client.ExpiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan client row: %w", err)
		}

		client.PushRoutes = []string(pushRoutes)
		client.IRoute = []string(iroute)

		clients = append(clients, client)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating client rows: %w", err)
	}

	return clients, nil
}
