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
// AGENT PORT FORWARDS REPOSITORY (inbound ingress)
// ============================================================================
//
// CRUD for per-agent inbound port-forwarding (ingress) entries. Cloned from the
// agent_ip_rules pattern: the data model is intentionally agent-scoped (no
// template/assignment indirection) because listen ports, routing tables, and
// connmark are machine-local to the Relay agent.
//
// Table:   agent_port_forwards      (migrations/20260725120000_create_agent_port_forwards.up.sql)
// API:     cmd/gateway/agent_port_forwards_api.go
// Sync:    cmd/gateway/websocket_port_forward_sync.go
// Apply:   cmd/agent/port_forward_sync_handler.go
//
// Reserved, collision-free namespaces the applied kernel state uses:
//   iptables chains: nat PRIVYCS-PORTFWD, filter PRIVYCS-PORTFWD-FWD, mangle PRIVYCS-PORTFWD-MARK
//   rule comment tag: privycs-portfwd:<id>   ip rule priority 33000
//   routing table 60000+id (pf-<id>)         connmark 0x40000000/0x40000000
//
// ============================================================================

// AgentPortForward is one row in agent_port_forwards. Fields map 1:1 onto the
// table. JSON tags match the REST API contract consumed by the frontend.
type AgentPortForward struct {
	ID             int       `json:"id"`
	AgentID        string    `json:"agent_id"`
	Protocol       string    `json:"protocol"`
	ListenPort     int       `json:"listen_port"`
	ListenFamily   string    `json:"listen_family"`
	SourceCIDR     *string   `json:"source_cidr,omitempty"`
	TargetKind     string    `json:"target_kind"`
	TargetRef      *string   `json:"target_ref,omitempty"`
	DestIP         string    `json:"dest_ip"`
	DestIPv6       *string   `json:"dest_ipv6,omitempty"`
	DestPort       int       `json:"dest_port"`
	WGInterface    string    `json:"wg_interface"`
	PreserveSource bool      `json:"preserve_source"`
	HopAgentIDs    []string  `json:"hop_agent_ids,omitempty"`
	Enabled        bool      `json:"enabled"`
	Description    *string   `json:"description,omitempty"`
	CreatedBy      *string   `json:"created_by,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AgentPortForwardsRepository persists AgentPortForward rows. Reuses the
// gateway's shared ConnectionPoolManager rather than holding its own *sql.DB.
type AgentPortForwardsRepository struct {
	connectionPool *ConnectionPoolManager
}

// NewAgentPortForwardsRepository constructs a repository against an existing
// pool. Returns an error if the pool itself is unusable so callers can fail
// fast at gateway startup rather than at first write.
func NewAgentPortForwardsRepository(pool *ConnectionPoolManager) (*AgentPortForwardsRepository, error) {
	if pool == nil {
		return nil, fmt.Errorf("connection pool is nil")
	}
	if pool.GetDB() == nil {
		return nil, fmt.Errorf("connection pool has no database")
	}
	return &AgentPortForwardsRepository{connectionPool: pool}, nil
}

// ----------------------------------------------------------------------------
// Reads
// ----------------------------------------------------------------------------

// portForwardSelectColumns is the shared column list. dest_ip is an inet column
// so we convert it to plain text via host() -- database/sql doesn't natively
// decode postgres's `inet` OID.
const portForwardSelectColumns = `
	id, agent_id, protocol, listen_port, listen_family,
	source_cidr, target_kind, target_ref,
	host(dest_ip) AS dest_ip_text, host(dest_ipv6) AS dest_ipv6_text, dest_port, wg_interface,
	preserve_source, hop_agent_ids, enabled, description,
	created_by, created_at, updated_at`

// ListForAgent returns every forward for an agent ordered by listen_port.
// enabledOnly=true filters out disabled rows -- used by the WebSocket sync
// path. The UI uses enabledOnly=false to render the full list.
func (r *AgentPortForwardsRepository) ListForAgent(ctx context.Context, agentID string, enabledOnly bool) ([]AgentPortForward, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	// #nosec G202 -- ternaryString returns one of two fixed strings ("AND enabled = true " or ""), not user input.
	query := `
		SELECT` + portForwardSelectColumns + `
		FROM agent_port_forwards
		WHERE agent_id = $1
		` + ternaryString(enabledOnly, "AND enabled = true ", "") + `
		ORDER BY listen_port ASC, created_at ASC;
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("query agent_port_forwards: %w", err)
	}
	defer func() { _ = rows.Close() }()

	forwards := []AgentPortForward{}
	for rows.Next() {
		fwd, err := scanPortForward(rows)
		if err != nil {
			return nil, err
		}
		forwards = append(forwards, fwd)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate agent_port_forwards: %w", err)
	}
	return forwards, nil
}

// Get returns one forward by ID or sql.ErrNoRows if absent.
func (r *AgentPortForwardsRepository) Get(ctx context.Context, id int) (*AgentPortForward, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT` + portForwardSelectColumns + `
		FROM agent_port_forwards
		WHERE id = $1;
	`

	row := db.QueryRowContext(ctx, query, id)
	fwd, err := scanPortForward(row)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("get agent_port_forward: %w", err)
	}
	return &fwd, nil
}

// ----------------------------------------------------------------------------
// Writes
// ----------------------------------------------------------------------------

// Create inserts a new forward. The serial ID and canonical timestamps come
// back via the RETURNING clause.
func (r *AgentPortForwardsRepository) Create(ctx context.Context, fwd *AgentPortForward) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		INSERT INTO agent_port_forwards (
			agent_id, protocol, listen_port, listen_family,
			source_cidr, target_kind, target_ref,
			dest_ip, dest_ipv6, dest_port, wg_interface,
			preserve_source, hop_agent_ids, enabled, description, created_by
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10, $11,
			$12, $13, $14, $15, $16
		)
		RETURNING id, created_at, updated_at;
	`

	err := db.QueryRowContext(ctx, query,
		fwd.AgentID, fwd.Protocol, fwd.ListenPort, fwd.ListenFamily,
		nullStringPtr(fwd.SourceCIDR), fwd.TargetKind, nullStringPtr(fwd.TargetRef),
		fwd.DestIP, nullStringPtr(fwd.DestIPv6), fwd.DestPort, fwd.WGInterface,
		fwd.PreserveSource, pq.Array(fwd.HopAgentIDs), fwd.Enabled,
		nullStringPtr(fwd.Description), nullStringPtr(fwd.CreatedBy),
	).Scan(&fwd.ID, &fwd.CreatedAt, &fwd.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create agent_port_forward: %w", err)
	}

	logger.Info("[AgentPortForwardsRepository] Created forward %d for agent %s (%s :%d -> %s:%d)",
		fwd.ID, fwd.AgentID, fwd.Protocol, fwd.ListenPort, fwd.DestIP, fwd.DestPort)
	return nil
}

// Update writes back the editable fields. Agent ID is immutable -- moving a
// forward between agents requires delete+create (intentional: avoids accidental
// cross-agent leaks via mass-update bugs).
func (r *AgentPortForwardsRepository) Update(ctx context.Context, fwd *AgentPortForward) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE agent_port_forwards SET
			protocol        = $2,
			listen_port     = $3,
			listen_family   = $4,
			source_cidr     = $5,
			target_kind     = $6,
			target_ref      = $7,
			dest_ip         = $8,
			dest_ipv6       = $9,
			dest_port       = $10,
			wg_interface    = $11,
			preserve_source = $12,
			hop_agent_ids   = $13,
			enabled         = $14,
			description     = $15,
			updated_at      = NOW()
		WHERE id = $1
		RETURNING updated_at;
	`

	err := db.QueryRowContext(ctx, query,
		fwd.ID,
		fwd.Protocol, fwd.ListenPort, fwd.ListenFamily,
		nullStringPtr(fwd.SourceCIDR), fwd.TargetKind, nullStringPtr(fwd.TargetRef),
		fwd.DestIP, nullStringPtr(fwd.DestIPv6), fwd.DestPort, fwd.WGInterface,
		fwd.PreserveSource, pq.Array(fwd.HopAgentIDs), fwd.Enabled,
		nullStringPtr(fwd.Description),
	).Scan(&fwd.UpdatedAt)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("update agent_port_forward: %w", err)
	}

	logger.Info("[AgentPortForwardsRepository] Updated forward %d for agent %s", fwd.ID, fwd.AgentID)
	return nil
}

// SetEnabled flips the enabled flag without rewriting the whole row. Returns
// sql.ErrNoRows if the forward doesn't exist. Used by the enable/disable
// endpoint that wants a fast no-op patch.
func (r *AgentPortForwardsRepository) SetEnabled(ctx context.Context, id int, enabled bool) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE agent_port_forwards
		SET enabled = $2, updated_at = NOW()
		WHERE id = $1;
	`
	res, err := db.ExecContext(ctx, query, id, enabled)
	if err != nil {
		return fmt.Errorf("set enabled on agent_port_forward: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a forward. The agent tears down the matching kernel state on
// the next sync (forwards absent from the enabled desired-set are removed by
// their exact privycs-portfwd:<id> selector -- add-only never delete-by-absent
// for OTHER owners, but an explicit delete removes this forward's own rules).
func (r *AgentPortForwardsRepository) Delete(ctx context.Context, id int) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	res, err := db.ExecContext(ctx, `DELETE FROM agent_port_forwards WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete agent_port_forward: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}

	logger.Info("[AgentPortForwardsRepository] Deleted forward %d", id)
	return nil
}

// portForwardTargets returns the addresses that services are published to. They
// are not handed out to a new client: it would be reachable from outside through
// a service that was meant for its predecessor.
func portForwardTargets(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT host(dest_ip) FROM agent_port_forwards
		UNION
		SELECT host(dest_ipv6) FROM agent_port_forwards WHERE dest_ipv6 IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("query port forward targets: %w", err)
	}
	defer func() { _ = rows.Close() }()
	targets := map[string]bool{}
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			return nil, fmt.Errorf("scan port forward target: %w", err)
		}
		targets[ip] = true
	}
	return targets, rows.Err()
}

// ListenPortInUse reports whether a (protocol, listen_port) is already claimed
// on the agent by a DIFFERENT forward. excludeID lets an Update skip its own
// row (pass 0 for Create). Backs the H9 uniqueness check in the API layer with
// a clean 409-style message before the DB unique constraint fires.
func (r *AgentPortForwardsRepository) ListenPortInUse(ctx context.Context, agentID, protocol string, listenPort, excludeID int) (bool, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return false, fmt.Errorf("failed to get database connection")
	}

	var exists bool
	err := db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM agent_port_forwards
			WHERE agent_id = $1 AND protocol = $2 AND listen_port = $3 AND id <> $4
		);
	`, agentID, protocol, listenPort, excludeID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check listen port in use: %w", err)
	}
	return exists, nil
}

// AgentWireGuardListenPorts returns the WireGuard listen ports configured on
// the agent's interfaces. Used by the H9 denylist so a forward can never claim
// a port a WG interface is already bound to on the same host.
// AgentOpenVPNListenPorts returns the agent's OpenVPN listen ports. A
// forward on one of them would DNAT the OpenVPN clients away.
func (r *AgentPortForwardsRepository) AgentOpenVPNListenPorts(ctx context.Context, agentID string) ([]int, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}
	rows, err := db.QueryContext(ctx,
		`SELECT DISTINCT listen_port FROM openvpn_interfaces WHERE agent_id = $1 AND listen_port IS NOT NULL`, agentID)
	if err != nil {
		return nil, fmt.Errorf("query openvpn listen ports: %w", err)
	}
	defer func() { _ = rows.Close() }()
	ports := []int{}
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scan openvpn listen port: %w", err)
		}
		ports = append(ports, p)
	}
	return ports, rows.Err()
}

func (r *AgentPortForwardsRepository) AgentWireGuardListenPorts(ctx context.Context, agentID string) ([]int, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT listen_port
		FROM wireguard_interfaces
		WHERE agent_id = $1 AND listen_port IS NOT NULL;
	`, agentID)
	if err != nil {
		return nil, fmt.Errorf("query wireguard listen ports: %w", err)
	}
	defer func() { _ = rows.Close() }()

	ports := []int{}
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scan wireguard listen port: %w", err)
		}
		ports = append(ports, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate wireguard listen ports: %w", err)
	}
	return ports, nil
}

// ----------------------------------------------------------------------------
// Scan helpers
// ----------------------------------------------------------------------------

// scanPortForward extracts one AgentPortForward from a scanner. Shared by
// single-row Get and multi-row List via the rowScanner interface (declared in
// agent_ip_rules_repository.go).
func scanPortForward(s rowScanner) (AgentPortForward, error) {
	var (
		fwd         AgentPortForward
		sourceCIDR  sql.NullString
		targetRef   sql.NullString
		destIPv6    sql.NullString
		hopAgentIDs []string
		descr       sql.NullString
		createdBy   sql.NullString
	)

	err := s.Scan(
		&fwd.ID, &fwd.AgentID, &fwd.Protocol, &fwd.ListenPort, &fwd.ListenFamily,
		&sourceCIDR, &fwd.TargetKind, &targetRef,
		&fwd.DestIP, &destIPv6, &fwd.DestPort, &fwd.WGInterface,
		&fwd.PreserveSource, pq.Array(&hopAgentIDs), &fwd.Enabled, &descr,
		&createdBy, &fwd.CreatedAt, &fwd.UpdatedAt,
	)
	if err != nil {
		return fwd, err
	}

	if sourceCIDR.Valid {
		v := sourceCIDR.String
		fwd.SourceCIDR = &v
	}
	if destIPv6.Valid {
		v := destIPv6.String
		fwd.DestIPv6 = &v
	}
	if targetRef.Valid {
		v := targetRef.String
		fwd.TargetRef = &v
	}
	if descr.Valid {
		v := descr.String
		fwd.Description = &v
	}
	if createdBy.Valid {
		v := createdBy.String
		fwd.CreatedBy = &v
	}
	if len(hopAgentIDs) > 0 {
		fwd.HopAgentIDs = hopAgentIDs
	}
	return fwd, nil
}
