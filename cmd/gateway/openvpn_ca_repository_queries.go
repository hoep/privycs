package main

import (
	"context"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OpenVPN Certificate Authority Repository - Query Operations
// ============================================================================
// Core CRUD operations are in openvpn_ca_repository.go
// Types are defined in openvpn_repository_types.go
// ============================================================================

const openvpnCASelectQuery = `
	SELECT
		ca.id, ca.name, ca.agent_id,
		ca.ca_cert, ca.ca_key_encrypted, ca.ca_serial,
		ca.key_size, ca.digest, ca.days_valid,
		ca.country, ca.state, ca.locality, ca.organization, ca.organizational_unit, ca.common_name, ca.email,
		ca.crl, ca.crl_updated_at, ca.crl_next_update,
		ca.created_at, ca.updated_at,
		COALESCE(iface_count.count, 0) AS interface_count,
		COALESCE(client_count.total, 0) AS client_count,
		COALESCE(client_count.total, 0) AS certificates_issued,
		COALESCE(client_count.revoked, 0) AS certificates_revoked
	FROM openvpn_certificate_authorities ca
	LEFT JOIN (
		SELECT ca_id, COUNT(*) as count
		FROM openvpn_interfaces
		WHERE ca_id IS NOT NULL
		GROUP BY ca_id
	) iface_count ON ca.id = iface_count.ca_id
	LEFT JOIN (
		SELECT oi.ca_id,
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE oc.certificate_revoked = TRUE) as revoked
		FROM openvpn_clients oc
		INNER JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
		WHERE oi.ca_id IS NOT NULL
		GROUP BY oi.ca_id
	) client_count ON ca.id = client_count.ca_id
`

// GetByID retrieves a CA by ID (includes encrypted private key - internal use only)
func (r *OpenVPNCARepository) GetByID(ctx context.Context, id int) (*OpenVPNCA, error) {
	query := openvpnCASelectQuery + ` WHERE ca.id = $1`
	return r.scanCA(r.db.QueryRowContext(ctx, query, id))
}

// GetByIDPublic retrieves a CA by ID (without private key - safe for API)
func (r *OpenVPNCARepository) GetByIDPublic(ctx context.Context, id int) (*OpenVPNCAPublic, error) {
	ca, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ca.ToPublic(), nil
}

// GetByAgentID retrieves all CAs for an agent
func (r *OpenVPNCARepository) GetByAgentID(ctx context.Context, agentID string) ([]OpenVPNCA, error) {
	query := openvpnCASelectQuery + ` WHERE ca.agent_id = $1 ORDER BY ca.name`

	rows, err := r.db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get CAs for agent %s: %w", agentID, err)
	}

	return r.scanCAs(rows)
}

// GetByAgentIDPublic retrieves all CAs for an agent (without private keys)
func (r *OpenVPNCARepository) GetByAgentIDPublic(ctx context.Context, agentID string) ([]OpenVPNCAPublic, error) {
	cas, err := r.GetByAgentID(ctx, agentID)
	if err != nil {
		return nil, err
	}

	publicCAs := make([]OpenVPNCAPublic, len(cas))
	for i, ca := range cas {
		publicCAs[i] = *ca.ToPublic()
	}

	return publicCAs, nil
}

// GetAll retrieves CAs with optional filters
func (r *OpenVPNCARepository) GetAll(ctx context.Context, filters *OpenVPNCAListFilters) ([]OpenVPNCA, int, error) {
	filters = normalizeCAFilters(filters)
	qp := buildCAQueryParams(filters)
	return r.fetchCAsWithPagination(ctx, qp, filters)
}

// normalizeCAFilters applies default values to CA filters
func normalizeCAFilters(filters *OpenVPNCAListFilters) *OpenVPNCAListFilters {
	if filters == nil {
		filters = &OpenVPNCAListFilters{}
	}
	if filters.Limit <= 0 || filters.Limit > 1000 {
		filters.Limit = 100
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}
	return filters
}

// buildCAQueryParams builds query parameters from CA filters
func buildCAQueryParams(filters *OpenVPNCAListFilters) *queryParams {
	qp := &queryParams{argIdx: 1}
	if filters.AgentID != nil && *filters.AgentID != "" {
		qp.whereClause = fmt.Sprintf(" WHERE ca.agent_id = $%d", qp.argIdx)
		qp.args = append(qp.args, *filters.AgentID)
		qp.argIdx++
	}
	return qp
}

// countCAs counts total CAs matching filters
func (r *OpenVPNCARepository) countCAs(ctx context.Context, qp *queryParams) (int, error) {
	countQuery := `SELECT COUNT(*) FROM openvpn_certificate_authorities ca` + qp.whereClause
	var totalCount int
	if err := r.db.QueryRowContext(ctx, countQuery, qp.args...).Scan(&totalCount); err != nil {
		return 0, fmt.Errorf("failed to count CAs: %w", err)
	}
	return totalCount, nil
}

// fetchCAsWithPagination fetches CAs with pagination
func (r *OpenVPNCARepository) fetchCAsWithPagination(ctx context.Context, qp *queryParams, filters *OpenVPNCAListFilters) ([]OpenVPNCA, int, error) {
	totalCount, err := r.countCAs(ctx, qp)
	if err != nil {
		return nil, 0, err
	}

	whereClause := qp.whereClause
	if whereClause == "" {
		whereClause = " WHERE 1=1"
	}
	// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
	fullQuery := openvpnCASelectQuery + whereClause +
		fmt.Sprintf(" ORDER BY ca.created_at DESC LIMIT $%d OFFSET $%d", qp.argIdx, qp.argIdx+1)
	args := append([]interface{}{}, qp.args...)
	args = append(args, filters.Limit, filters.Offset)

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list CAs: %w", err)
	}

	cas, err := r.scanCAs(rows)
	if err != nil {
		return nil, 0, err
	}

	return cas, totalCount, nil
}

// GetAllPublic retrieves CAs without private keys
func (r *OpenVPNCARepository) GetAllPublic(ctx context.Context, filters *OpenVPNCAListFilters) ([]OpenVPNCAPublic, int, error) {
	cas, count, err := r.GetAll(ctx, filters)
	if err != nil {
		return nil, 0, err
	}

	publicCAs := make([]OpenVPNCAPublic, len(cas))
	for i, ca := range cas {
		publicCAs[i] = *ca.ToPublic()
	}

	return publicCAs, count, nil
}

// GetByName retrieves a CA by agent ID and name
func (r *OpenVPNCARepository) GetByName(ctx context.Context, agentID, name string) (*OpenVPNCA, error) {
	query := openvpnCASelectQuery + ` WHERE ca.agent_id = $1 AND ca.name = $2`
	return r.scanCA(r.db.QueryRowContext(ctx, query, agentID, name))
}

// GetCAsWithExpiredCRL retrieves CAs with CRLs that need updating
func (r *OpenVPNCARepository) GetCAsWithExpiredCRL(ctx context.Context) ([]OpenVPNCA, error) {
	query := `
		SELECT
			ca.id, ca.name, ca.agent_id,
			ca.ca_cert, ca.ca_key_encrypted, ca.ca_serial,
			ca.key_size, ca.digest, ca.days_valid,
			ca.country, ca.state, ca.locality, ca.organization, ca.organizational_unit, ca.common_name, ca.email,
			ca.crl, ca.crl_updated_at, ca.crl_next_update,
			ca.created_at, ca.updated_at,
			0 AS interface_count,
			0 AS client_count,
			0 AS certificates_issued,
			0 AS certificates_revoked
		FROM openvpn_certificate_authorities ca
		WHERE ca.crl_next_update IS NOT NULL AND ca.crl_next_update <= NOW()
		ORDER BY ca.crl_next_update ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get CAs with expired CRL: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	return r.scanCAsWithoutCounts(rows)
}

// scanCAsWithoutCounts scans rows without JOIN counts (for queries that don't include them)
func (r *OpenVPNCARepository) scanCAsWithoutCounts(rows interface {
	Next() bool
	Scan(dest ...interface{}) error
	Err() error
}) ([]OpenVPNCA, error) {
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
