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

// UpdateVPNNetworkBasics migrated from
// cmd/gateway/ipsec_interfaces_api.go's ensureVPNNetwork (update branch).
// SQL preserved verbatim including is_active = true and NOW().
func (r *NetworksSQL) UpdateVPNNetworkBasics(ctx context.Context, id, networkName, description string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE networks SET network_name = $1, description = $2, is_active = true, updated_at = NOW()
		WHERE id = $3
	`, networkName, description, id)
	return err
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
// CIDR-name map builder. SQL preserved verbatim (no filter, no
// ORDER BY -- the consumer materializes the entire result into a
// map).
func (r *NetworksSQL) ListCIDRsAndNamesRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `SELECT network_cidr, network_name FROM networks`)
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
