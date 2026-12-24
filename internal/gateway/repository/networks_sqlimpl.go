package repository

import (
	"context"
	"database/sql"
)

// NetworksSQL is the production *sql.DB-backed NetworksRepository.
type NetworksSQL struct {
	db *sql.DB
}

// NewNetworksSQL returns a NetworksSQL bound to the given *sql.DB.
func NewNetworksSQL(db *sql.DB) *NetworksSQL {
	return &NetworksSQL{db: db}
}

// FindIDByCIDR migrated from two byte-identical inline sites:
//   - cmd/gateway/ipsec_interfaces_api.go (ensureVPNNetwork)
//   - cmd/gateway/route_discovery_handler.go
//
// SQL preserved verbatim including LIMIT 1.
func (r *NetworksSQL) FindIDByCIDR(ctx context.Context, networkCIDR string) (string, error) {
	var id string
	err := r.db.QueryRowContext(ctx,
		"SELECT id FROM networks WHERE network_cidr = $1 LIMIT 1",
		networkCIDR,
	).Scan(&id)
	return id, err
}

// VPNNetworkState tells what the catalog knows about the subnet of a VPN
// interface: whether it is there, or was there under this name and has been
// deleted by an operator.
func (r *NetworksSQL) VPNNetworkState(ctx context.Context, networkCIDR, networkName string) (listed, deleted bool, err error) {
	err = r.db.QueryRowContext(ctx, `
		SELECT COALESCE(bool_or(deleted_at IS NULL), false),
		       COALESCE(bool_or(deleted_at IS NOT NULL AND network_name = $2), false)
		FROM networks WHERE network_cidr = $1`,
		networkCIDR, networkName).Scan(&listed, &deleted)
	return listed, deleted, err
}

// MoveVPNNetwork gives the catalog entry of a VPN interface its new subnet. It
// reports whether there was one.
func (r *NetworksSQL) MoveVPNNetwork(ctx context.Context, networkName, agentID, networkCIDR string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE networks SET network_cidr = $1, updated_at = NOW()
		WHERE network_name = $2 AND discovered_by_agent = $3 AND network_type = 'vpn_subnet' AND deleted_at IS NULL`,
		networkCIDR, networkName, agentID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// InsertVPNNetwork migrated from
// cmd/gateway/ipsec_interfaces_api.go's ensureVPNNetwork (insert branch).
// SQL preserved verbatim including the hard-coded 'vpn_subnet' type and
// is_active = true literal.
func (r *NetworksSQL) InsertVPNNetwork(ctx context.Context, networkName, networkCIDR, description, discoveredByAgent string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO networks (network_name, network_cidr, network_type, description, is_active, discovered_by_agent)
		VALUES ($1, $2, 'vpn_subnet', $3, true, $4)
	`, networkName, networkCIDR, description, discoveredByAgent)
	return err
}

// ListCIDRsAndNamesRows migrated from
// cmd/gateway/overlay_client_routing.go's GetPeerBypassNetworks
// CIDR-name map builder. The consumer materializes the entire result
// into a map, so networks in use come last and win over deleted ones.
func (r *NetworksSQL) ListCIDRsAndNamesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT network_cidr, network_name FROM networks ORDER BY is_active`)
}

// InsertDiscoveredNetworkRow -- storeDiscoveredNetwork insert. SQL preserved
// verbatim (RETURNING id; 6 values variadic).
func (r *NetworksSQL) InsertDiscoveredNetworkRow(ctx context.Context, args ...interface{}) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO networks (
			network_name,
			network_cidr,
			network_type,
			description,
			is_active,
			discovered_by_agent
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, args...)
}
