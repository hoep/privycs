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
// OpenVPN Certificate Authority Repository - Core CRUD Operations
// ============================================================================
// Types are defined in openvpn_repository_types.go
// Query operations are in openvpn_ca_repository_queries.go
// SECURITY: Private keys are stored encrypted with AES-256-GCM.
// ============================================================================

// OpenVPNCARepository handles OpenVPN CA database operations
type OpenVPNCARepository struct {
	db *sql.DB
}

// NewOpenVPNCARepository creates a new OpenVPN CA repository
func NewOpenVPNCARepository(db *sql.DB) *OpenVPNCARepository {
	return &OpenVPNCARepository{db: db}
}

// Create creates a new Certificate Authority
func (r *OpenVPNCARepository) Create(ctx context.Context, req *CreateOpenVPNCARequest) (*OpenVPNCA, error) {
	applyCADefaults(req)
	ca, err := r.executeCAInsert(ctx, req)
	if err != nil {
		return nil, handleCAError(err, req.Name, req.AgentID)
	}
	return ca, nil
}

// applyCADefaults sets default values for CA creation
func applyCADefaults(req *CreateOpenVPNCARequest) {
	if req.KeySize == 0 {
		req.KeySize = 4096
	}
	if req.Digest == "" {
		req.Digest = "sha256"
	}
	if req.DaysValid == 0 {
		req.DaysValid = 3650
	}
	if req.CASerial == 0 {
		req.CASerial = 1
	}
}

// executeCAInsert executes the CA insert query
func (r *OpenVPNCARepository) executeCAInsert(ctx context.Context, req *CreateOpenVPNCARequest) (*OpenVPNCA, error) {
	query := caInsertQuery()
	var ca OpenVPNCA
	err := r.db.QueryRowContext(ctx, query,
		req.Name, req.AgentID, req.CACert, req.CAKeyEncrypted, req.CASerial,
		req.KeySize, req.Digest, req.DaysValid,
		req.Country, req.State, req.Locality, req.Organization, req.OrganizationalUnit, req.CommonName, req.Email,
	).Scan(scanCAFields(&ca)...)
	return &ca, err
}

// caInsertQuery returns the CA insert SQL query
func caInsertQuery() string {
	return `INSERT INTO openvpn_certificate_authorities (
		name, agent_id, ca_cert, ca_key_encrypted, ca_serial,
		key_size, digest, days_valid,
		country, state, locality, organization, organizational_unit, common_name, email,
		created_at, updated_at
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW(), NOW())
	RETURNING id, name, agent_id, ca_cert, ca_key_encrypted, ca_serial,
		key_size, digest, days_valid,
		country, state, locality, organization, organizational_unit, common_name, email,
		crl, crl_updated_at, crl_next_update, created_at, updated_at`
}

// scanCAFields returns pointers to CA struct fields for scanning
func scanCAFields(ca *OpenVPNCA) []interface{} {
	return []interface{}{
		&ca.ID, &ca.Name, &ca.AgentID, &ca.CACert, &ca.CAKeyEncrypted, &ca.CASerial,
		&ca.KeySize, &ca.Digest, &ca.DaysValid,
		&ca.Country, &ca.State, &ca.Locality, &ca.Organization, &ca.OrganizationalUnit, &ca.CommonName, &ca.Email,
		&ca.CRL, &ca.CRLUpdatedAt, &ca.CRLNextUpdate, &ca.CreatedAt, &ca.UpdatedAt,
	}
}

// Update updates CA metadata (NOT the certificate/key)
func (r *OpenVPNCARepository) Update(ctx context.Context, id int, req *CreateOpenVPNCARequest) (*OpenVPNCA, error) {
	ca, err := r.executeCAUpdate(ctx, id, req)
	if err != nil {
		return nil, handleCAUpdateError(err, id, req.Name)
	}
	return ca, nil
}

// executeCAUpdate executes the CA update query
func (r *OpenVPNCARepository) executeCAUpdate(ctx context.Context, id int, req *CreateOpenVPNCARequest) (*OpenVPNCA, error) {
	query := caUpdateQuery()
	var ca OpenVPNCA
	err := r.db.QueryRowContext(ctx, query,
		req.Name, req.KeySize, req.Digest, req.DaysValid,
		req.Country, req.State, req.Locality, req.Organization, req.OrganizationalUnit, req.CommonName, req.Email, id,
	).Scan(scanCAFields(&ca)...)
	return &ca, err
}

// caUpdateQuery returns the CA update SQL query
func caUpdateQuery() string {
	return `UPDATE openvpn_certificate_authorities SET
		name = $1, key_size = $2, digest = $3, days_valid = $4,
		country = $5, state = $6, locality = $7, organization = $8,
		organizational_unit = $9, common_name = $10, email = $11, updated_at = NOW()
	WHERE id = $12
	RETURNING id, name, agent_id, ca_cert, ca_key_encrypted, ca_serial,
		key_size, digest, days_valid,
		country, state, locality, organization, organizational_unit, common_name, email,
		crl, crl_updated_at, crl_next_update, created_at, updated_at`
}

// handleCAUpdateError handles errors from CA update operations
func handleCAUpdateError(err error, id int, name string) error {
	if err == sql.ErrNoRows {
		return fmt.Errorf("CA not found: %d", id)
	}
	if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
		return fmt.Errorf("CA name %s already exists on this agent", name)
	}
	return fmt.Errorf("failed to update CA: %w", err)
}

// Delete deletes a CA by ID
func (r *OpenVPNCARepository) Delete(ctx context.Context, id int) error {
	// Check if CA is in use
	var interfaceCount int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM openvpn_interfaces WHERE ca_id = $1", id).Scan(&interfaceCount)
	if err != nil {
		return fmt.Errorf("failed to check CA usage: %w", err)
	}
	if interfaceCount > 0 {
		return fmt.Errorf("CA is in use by %d interface(s), cannot delete", interfaceCount)
	}

	result, err := r.db.ExecContext(ctx, `DELETE FROM openvpn_certificate_authorities WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete CA: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("CA not found: %d", id)
	}

	return nil
}

// ============================================================================
// Rename Operations
// ============================================================================

// Rename updates only the name of a CA (database-only operation)
func (r *OpenVPNCARepository) Rename(ctx context.Context, id int, newName string) error {
	query := `
		UPDATE openvpn_certificate_authorities
		SET name = $1, updated_at = NOW()
		WHERE id = $2
	`

	result, err := r.db.ExecContext(ctx, query, newName, id)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return fmt.Errorf("CA name '%s' already exists on this agent", newName)
		}
		return fmt.Errorf("failed to rename CA: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("CA not found: %d", id)
	}

	return nil
}

// ============================================================================
// CRL Operations
// ============================================================================

// UpdateCRL updates the Certificate Revocation List for a CA
func (r *OpenVPNCARepository) UpdateCRL(ctx context.Context, id int, crl string, nextUpdate time.Time) error {
	query := `
		UPDATE openvpn_certificate_authorities
		SET crl = $1,
			crl_updated_at = NOW(),
			crl_next_update = $2,
			updated_at = NOW()
		WHERE id = $3
	`

	result, err := r.db.ExecContext(ctx, query, crl, nextUpdate, id)
	if err != nil {
		return fmt.Errorf("failed to update CRL: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("CA not found: %d", id)
	}

	return nil
}

// GetCRL retrieves the CRL for a CA
func (r *OpenVPNCARepository) GetCRL(ctx context.Context, id int) (crl string, updatedAt, nextUpdate *time.Time, err error) {
	query := `
		SELECT crl, crl_updated_at, crl_next_update
		FROM openvpn_certificate_authorities
		WHERE id = $1
	`

	err = r.db.QueryRowContext(ctx, query, id).Scan(&crl, &updatedAt, &nextUpdate)
	if err == sql.ErrNoRows {
		return "", nil, nil, fmt.Errorf("CA not found: %d", id)
	}
	if err != nil {
		return "", nil, nil, fmt.Errorf("failed to get CRL: %w", err)
	}

	return crl, updatedAt, nextUpdate, nil
}

// ============================================================================
// Serial Number Operations
// ============================================================================

// IncrementSerial increments and returns the new serial number for a CA
func (r *OpenVPNCARepository) IncrementSerial(ctx context.Context, id int) (int, error) {
	query := `
		UPDATE openvpn_certificate_authorities
		SET ca_serial = ca_serial + 1,
			updated_at = NOW()
		WHERE id = $1
		RETURNING ca_serial
	`

	var newSerial int
	err := r.db.QueryRowContext(ctx, query, id).Scan(&newSerial)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("CA not found: %d", id)
	}
	if err != nil {
		return 0, fmt.Errorf("failed to increment serial: %w", err)
	}

	return newSerial, nil
}

// GetSerial retrieves the current serial number for a CA
func (r *OpenVPNCARepository) GetSerial(ctx context.Context, id int) (int, error) {
	var serial int
	err := r.db.QueryRowContext(ctx, `SELECT ca_serial FROM openvpn_certificate_authorities WHERE id = $1`, id).Scan(&serial)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("CA not found: %d", id)
	}
	if err != nil {
		return 0, fmt.Errorf("failed to get serial: %w", err)
	}

	return serial, nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// handleCAError handles PostgreSQL errors for CA operations
func handleCAError(err error, name, agentID string) error {
	if pqErr, ok := err.(*pq.Error); ok {
		if pqErr.Code == "23505" && pqErr.Constraint == "openvpn_ca_agent_name_unique" {
			return fmt.Errorf("CA %s already exists on agent %s", name, agentID)
		}
	}
	return fmt.Errorf("failed to create CA: %w", err)
}

// scanCA scans a single row into an OpenVPNCA struct
func (r *OpenVPNCARepository) scanCA(row *sql.Row) (*OpenVPNCA, error) {
	var ca OpenVPNCA

	err := row.Scan(
		&ca.ID, &ca.Name, &ca.AgentID,
		&ca.CACert, &ca.CAKeyEncrypted, &ca.CASerial,
		&ca.KeySize, &ca.Digest, &ca.DaysValid,
		&ca.Country, &ca.State, &ca.Locality, &ca.Organization, &ca.OrganizationalUnit, &ca.CommonName, &ca.Email,
		&ca.CRL, &ca.CRLUpdatedAt, &ca.CRLNextUpdate,
		&ca.CreatedAt, &ca.UpdatedAt,
		&ca.InterfaceCount, &ca.ClientCount,
		&ca.CertificatesIssued, &ca.CertificatesRevoked,
	)

	if err == sql.ErrNoRows {
		// Wrap with %w so callers can detect not-found via
		// errors.Is(err, sql.ErrNoRows) and return 404. Previously this
		// returned a plain fmt.Errorf("CA not found") string error, which
		// defeated handlers' direct `== sql.ErrNoRows` checks and made their
		// 404 branches dead (a missing CA surfaced as 500).
		return nil, fmt.Errorf("CA not found: %w", sql.ErrNoRows)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to scan CA: %w", err)
	}

	return &ca, nil
}

// scanCAs scans multiple rows into a slice of OpenVPNCA structs
func (r *OpenVPNCARepository) scanCAs(rows *sql.Rows) ([]OpenVPNCA, error) {
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var cas []OpenVPNCA

	for rows.Next() {
		var ca OpenVPNCA

		err := rows.Scan(
			&ca.ID, &ca.Name, &ca.AgentID,
			&ca.CACert, &ca.CAKeyEncrypted, &ca.CASerial,
			&ca.KeySize, &ca.Digest, &ca.DaysValid,
			&ca.Country, &ca.State, &ca.Locality, &ca.Organization, &ca.OrganizationalUnit, &ca.CommonName, &ca.Email,
			&ca.CRL, &ca.CRLUpdatedAt, &ca.CRLNextUpdate,
			&ca.CreatedAt, &ca.UpdatedAt,
			&ca.InterfaceCount, &ca.ClientCount,
			&ca.CertificatesIssued, &ca.CertificatesRevoked,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan CA row: %w", err)
		}

		cas = append(cas, ca)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating CA rows: %w", err)
	}

	return cas, nil
}
