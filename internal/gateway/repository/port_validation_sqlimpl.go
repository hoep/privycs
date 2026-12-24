package repository

import (
	"context"
	"database/sql"
)

// PortValidationSQL is the production *sql.DB-backed PortValidationRepository.
type PortValidationSQL struct {
	db *sql.DB
}

// NewPortValidationSQL returns a PortValidationSQL bound to the given *sql.DB.
func NewPortValidationSQL(db *sql.DB) *PortValidationSQL {
	return &PortValidationSQL{db: db}
}

// CountWGPortConflictRow -- validatePortAvailable WireGuard check. SQL
// preserved verbatim.
func (r *PortValidationSQL) CountWGPortConflictRow(ctx context.Context, agentID string, listenPort, excludeID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM wireguard_interfaces
		WHERE agent_id = $1 AND listen_port = $2 AND id != $3
	`, agentID, listenPort, excludeID)
}

// CountOpenVPNPortConflictRow -- validatePortAvailable OpenVPN check. SQL
// preserved verbatim (listen_port OR management_port).
func (r *PortValidationSQL) CountOpenVPNPortConflictRow(ctx context.Context, agentID string, listenPort, excludeID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM openvpn_interfaces
		WHERE agent_id = $1 AND (listen_port = $2 OR management_port = $2) AND id != $3
	`, agentID, listenPort, excludeID)
}

// CountIPSecPortConflictRow -- validatePortAvailable IPSec check. SQL
// preserved verbatim.
func (r *PortValidationSQL) CountIPSecPortConflictRow(ctx context.Context, agentID string, listenPort, excludeID int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM ipsec_interfaces
		WHERE agent_id = $1 AND listen_port = $2 AND id != $3
	`, agentID, listenPort, excludeID)
}

// CountPublishedPortConflictRow -- validatePortAvailable check of published
// services. WireGuard and IPSec only use UDP; OpenVPN can use either.
func (r *PortValidationSQL) CountPublishedPortConflictRow(ctx context.Context, agentID, protocol string, listenPort int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM agent_port_forwards
		WHERE agent_id = $1 AND listen_port = $3
		  AND (protocol = 'udp' OR $2 NOT IN ('wireguard', 'ipsec'))
	`, agentID, protocol, listenPort)
}
