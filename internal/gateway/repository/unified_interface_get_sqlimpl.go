package repository

import (
	"context"
	"database/sql"
)

// UnifiedInterfaceGetSQL is the production *sql.DB-backed
// UnifiedInterfaceGetRepository.
type UnifiedInterfaceGetSQL struct {
	db *sql.DB
}

// NewUnifiedInterfaceGetSQL returns a UnifiedInterfaceGetSQL bound to the given
// *sql.DB.
func NewUnifiedInterfaceGetSQL(db *sql.DB) *UnifiedInterfaceGetSQL {
	return &UnifiedInterfaceGetSQL{db: db}
}

// GetWireGuardInterfaceRow -- HandleGetInterfaceByID WireGuard probe. SQL
// preserved verbatim.
func (r *UnifiedInterfaceGetSQL) GetWireGuardInterfaceRow(ctx context.Context, id int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name,
		       COALESCE(interface_role, ''), COALESCE(interface_type, ''),
		       COALESCE(interface_mode, ''),
		       agent_id,
		       overlay_provider_interface_id,
		       COALESCE(overlay_routing_policy, ''),
		       COALESCE(status, ''),
		       listen_port,
		       COALESCE(address, ''), COALESCE(dns, ''),
		       mtu, fw_mark,
		       COALESCE(description, ''),
		       autostart,
		       COALESCE(pre_up, ''), COALESCE(post_up, ''),
		       COALESCE(pre_down, ''), COALESCE(post_down, ''),
		       COALESCE(routing_table, 'auto'),
		       COALESCE(obfuscation_enabled, false),
		       obfuscation_config
		FROM wireguard_interfaces WHERE id = $1
	`, id)
}

// GetOpenVPNInterfaceRow -- HandleGetInterfaceByID OpenVPN probe. SQL preserved
// verbatim.
func (r *UnifiedInterfaceGetSQL) GetOpenVPNInterfaceRow(ctx context.Context, id int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name,
		       COALESCE(interface_role, ''), COALESCE(interface_type, ''),
		       agent_id,
		       COALESCE(server_network, ''), COALESCE(server_network_ipv6, ''),
		       overlay_provider_interface_id,
		       COALESCE(overlay_provider_vpn_type, ''), COALESCE(overlay_routing_policy, ''),
		       COALESCE(status, '')
		FROM openvpn_interfaces WHERE id = $1
	`, id)
}

// GetIPSecInterfaceRow -- HandleGetInterfaceByID IPSec probe. SQL preserved
// verbatim.
func (r *UnifiedInterfaceGetSQL) GetIPSecInterfaceRow(ctx context.Context, id int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, interface_name,
		       COALESCE(interface_role, ''), COALESCE(interface_type, ''),
		       agent_id,
		       COALESCE(status, ''),
		       overlay_provider_interface_id,
		       COALESCE(overlay_provider_vpn_type, ''),
		       COALESCE(overlay_routing_policy, '')
		FROM ipsec_interfaces WHERE id = $1
	`, id)
}
