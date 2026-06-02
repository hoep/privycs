package repository

import (
	"context"
	"database/sql"
)

// GeoGraphRepository backs the per-protocol "geo graph" endpoints
// (peers_geo_api / openvpn_geo_api / ipsec_geo_api). The projections are
// endpoint-specific (the GeoGraph node/link DTO column order), so they live
// together here rather than in the per-protocol repos -- mirroring
// UnifiedInterfaceGetRepository. All three endpoints share the same
// agent-public-IP lookup, exposed once as ListAgentPublicIPsRows.
type GeoGraphRepository interface {
	// ListAgentPublicIPsRows returns agent_id + nullable public_ipv4/public_fqdn
	// for every agent. Shared verbatim by all three geo endpoints (note: no
	// COALESCE -- the handlers scan into nullable pointers). Pattern-D
	// row-handoff.
	ListAgentPublicIPsRows(ctx context.Context) (*sql.Rows, error)
	// ListPeersGeoGraphRows returns the WireGuard interface+peer rows feeding the
	// peers geo graph. Pattern-D row-handoff.
	ListPeersGeoGraphRows(ctx context.Context) (*sql.Rows, error)
	// ListOpenVPNGeoGraphRows returns the active OpenVPN interface+client rows
	// feeding the OpenVPN geo graph. Pattern-D row-handoff.
	ListOpenVPNGeoGraphRows(ctx context.Context) (*sql.Rows, error)
	// ListIPSecGeoGraphRows returns the active IPSec interface+connection rows
	// feeding the IPSec geo graph. Pattern-D row-handoff.
	ListIPSecGeoGraphRows(ctx context.Context) (*sql.Rows, error)
}
