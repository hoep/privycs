package repository

import (
	"context"
	"database/sql"
)

// PortValidationRepository abstracts SQL access for cross-protocol listen-port
// conflict validation (cmd/gateway/port_validation.go): a count of interfaces
// already using a port on an agent, one method per protocol table.
//
// Scope (Phase 2.93): the 3 inline-SQL sites in port_validation.go.
type PortValidationRepository interface {
	// CountWGPortConflictRow counts WireGuard interfaces on an agent using a
	// listen port, excluding one id (Pattern-D).
	CountWGPortConflictRow(ctx context.Context, agentID string, listenPort, excludeID int) *sql.Row
	// CountOpenVPNPortConflictRow counts OpenVPN interfaces using a port as
	// listen_port OR management_port, excluding one id (Pattern-D).
	CountOpenVPNPortConflictRow(ctx context.Context, agentID string, listenPort, excludeID int) *sql.Row
	// CountIPSecPortConflictRow counts IPSec interfaces using a listen port,
	// excluding one id (Pattern-D).
	CountIPSecPortConflictRow(ctx context.Context, agentID string, listenPort, excludeID int) *sql.Row
	// CountPublishedPortConflictRow counts published services (port forwards) on
	// an agent that take a port away from an interface of the given protocol.
	CountPublishedPortConflictRow(ctx context.Context, agentID, protocol string, listenPort int) *sql.Row
}
