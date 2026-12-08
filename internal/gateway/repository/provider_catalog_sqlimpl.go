package repository

import (
	"context"
	"database/sql"
)

// ProviderCatalogSQL holds the SQL of the provider catalog check
// (cmd/gateway/provider_catalog_worker.go).
type ProviderCatalogSQL struct {
	db *sql.DB
}

// NewProviderCatalogSQL returns a ProviderCatalogSQL bound to db.
func NewProviderCatalogSQL(db *sql.DB) *ProviderCatalogSQL {
	return &ProviderCatalogSQL{db: db}
}

// CatalogInterface is an overlay provider interface with a catalog selected.
type CatalogInterface struct {
	ID                   int
	AgentID              string
	InterfaceName        string
	Catalog              string
	AutoUpdateEndpoint   bool
	MaxConnectionsPerKey int
	AutoFixAddress       bool // correct tunnel addresses from the provider account
}

// ListCatalogInterfaces returns all overlay provider interfaces that have a
// provider catalog selected.
func (r *ProviderCatalogSQL) ListCatalogInterfaces(ctx context.Context) ([]CatalogInterface, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, agent_id, interface_name, provider_catalog,
		       catalog_auto_update_endpoint, max_connections_per_key, catalog_auto_fix_address
		FROM wireguard_interfaces
		WHERE interface_role = 'overlay_providers' AND provider_catalog <> ''
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CatalogInterface
	for rows.Next() {
		var c CatalogInterface
		if err := rows.Scan(&c.ID, &c.AgentID, &c.InterfaceName, &c.Catalog,
			&c.AutoUpdateEndpoint, &c.MaxConnectionsPerKey, &c.AutoFixAddress); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CatalogExit is an exit (provider peer) of a catalog interface.
type CatalogExit struct {
	ID              int
	Name            string
	ServerPublicKey string
	Endpoint        string
	Active          bool   // has a namespace (tunnel deployed)
	EncPrivateKey   string // local key, peer key else interface key (as activation uses)
	TunnelAddress   string // wg_interface_ip
}

// ListCatalogExits returns the exits of one overlay provider interface that
// take part in the catalog check (excluded exits are left out).
func (r *ProviderCatalogSQL) ListCatalogExits(ctx context.Context, interfaceID int) ([]CatalogExit, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, COALESCE(p.public_key, ''), COALESCE(p.endpoint, ''),
		       p.network_namespace IS NOT NULL,
		       COALESCE(NULLIF(p.private_key_encrypted, ''), i.private_key_encrypted, ''),
		       COALESCE(p.wg_interface_ip, '')
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.interface_id = $1 AND COALESCE(p.peer_name, '') <> '' AND NOT p.catalog_excluded
		ORDER BY p.peer_name
	`, interfaceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CatalogExit
	for rows.Next() {
		var e CatalogExit
		if err := rows.Scan(&e.ID, &e.Name, &e.ServerPublicKey, &e.Endpoint, &e.Active, &e.EncPrivateKey, &e.TunnelAddress); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SetExitCatalogStatus records the catalog result of one exit.
func (r *ProviderCatalogSQL) SetExitCatalogStatus(ctx context.Context, peerID int, status, note string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET catalog_status = $1, catalog_note = $2, catalog_checked_at = NOW()
		WHERE id = $3
	`, status, note, peerID)
	return err
}

// UpdateExitEndpoint re-points an exit to a new server address, only if the
// stored endpoint is still oldEndpoint (a concurrent edit wins). Returns whether
// a row changed.
func (r *ProviderCatalogSQL) UpdateExitEndpoint(ctx context.Context, peerID int, oldEndpoint, newEndpoint string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET endpoint = $1, updated_at = NOW()
		WHERE id = $2 AND endpoint = $3
	`, newEndpoint, peerID, oldEndpoint)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// GetCatalogSettings returns the catalog settings of an overlay provider
// interface. sql.ErrNoRows when id is not an overlay provider interface.
func (r *ProviderCatalogSQL) GetCatalogSettings(ctx context.Context, interfaceID int) (CatalogInterface, error) {
	var c CatalogInterface
	err := r.db.QueryRowContext(ctx, `
		SELECT id, agent_id, interface_name, provider_catalog,
		       catalog_auto_update_endpoint, max_connections_per_key, catalog_auto_fix_address
		FROM wireguard_interfaces
		WHERE id = $1 AND interface_role = 'overlay_providers'
	`, interfaceID).Scan(&c.ID, &c.AgentID, &c.InterfaceName, &c.Catalog, &c.AutoUpdateEndpoint, &c.MaxConnectionsPerKey, &c.AutoFixAddress)
	return c, err
}

// UpdateCatalogSettings stores the catalog settings of an overlay provider
// interface. Returns false when id is not an overlay provider interface.
func (r *ProviderCatalogSQL) UpdateCatalogSettings(ctx context.Context, interfaceID int, catalog string, autoUpdate bool, maxPerKey int, autoFixAddress bool) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_interfaces
		SET provider_catalog = $1, catalog_auto_update_endpoint = $2, max_connections_per_key = $3,
		    catalog_auto_fix_address = $4, updated_at = NOW()
		WHERE id = $5 AND interface_role = 'overlay_providers'
	`, catalog, autoUpdate, maxPerKey, autoFixAddress, interfaceID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// ExitCatalogStatus is the stored catalog result of one exit.
type ExitCatalogStatus struct {
	ExitID      int
	ExitName    string
	InterfaceID int
	AgentID     string
	Status      string
	Note        string
	CheckedAt   sql.NullTime
}

// ListExitCatalogStatus returns the catalog result of every checked exit.
func (r *ProviderCatalogSQL) ListExitCatalogStatus(ctx context.Context) ([]ExitCatalogStatus, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT p.id, p.peer_name, p.interface_id, i.agent_id, p.catalog_status, p.catalog_note, p.catalog_checked_at
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE i.interface_role = 'overlay_providers' AND p.catalog_status <> ''
		ORDER BY p.peer_name
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ExitCatalogStatus
	for rows.Next() {
		var s ExitCatalogStatus
		if err := rows.Scan(&s.ExitID, &s.ExitName, &s.InterfaceID, &s.AgentID, &s.Status, &s.Note, &s.CheckedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// CatalogStatusExcluded marks an exit that is excluded from the catalog check.
const CatalogStatusExcluded = "excluded"

// SetExitCatalogExcluded excludes an exit of an overlay provider interface from
// the catalog check, or includes it again. Excluding sets catalog_status
// 'excluded'; including clears it until the next check. Returns false when the
// exit does not belong to that overlay provider interface.
func (r *ProviderCatalogSQL) SetExitCatalogExcluded(ctx context.Context, interfaceID, peerID int, excluded bool) (bool, error) {
	status := ""
	if excluded {
		status = CatalogStatusExcluded
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers p
		SET catalog_excluded = $1, catalog_status = $2, catalog_note = '', catalog_checked_at = NOW()
		FROM wireguard_interfaces i
		WHERE p.id = $3 AND p.interface_id = $4 AND i.id = p.interface_id
		  AND i.interface_role = 'overlay_providers'
	`, excluded, status, peerID, interfaceID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
