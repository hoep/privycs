package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

func (ms *MigrationService) rollbackWireguard(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID > 0 {
		// Stop the interface on the target agent before deleting from DB
		var targetAgentID, ifaceName string
		_ = db.QueryRowContext(ctx, `SELECT agent_id, interface_name FROM wireguard_interfaces WHERE id = $1`, rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
		if targetAgentID != "" && ifaceName != "" {
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "stop_wireguard_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
			// Also remove the config file
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "delete_wireguard_config", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
		}
		_, _ = db.ExecContext(ctx, `DELETE FROM interface_pool_assignments WHERE interface_id = $1`, rb.TargetInterfaceID)
		_ = repository.NewWireGuardSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		logger.Info("[MigrationService] Rollback: stopped and deleted interface %d (%s) on %s", rb.TargetInterfaceID, ifaceName, targetAgentID)
	}
}

// rollbackOpenVPN reverses a partially-completed OpenVPN twin/move. Mirrors
// rollbackWireguard: stops the interface on the target agent via openvpn_stop,
// removes the config via openvpn_delete_interface, deletes any
// interface_pool_assignments rows for this interface (filtered by
// interface_vpn_type='openvpn' for safety against accidental cross-protocol
// id collisions), then deletes the openvpn_interfaces row. CASCADE FKs handle
// openvpn_clients and openvpn_client_templates automatically.
func (ms *MigrationService) rollbackOpenVPN(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID > 0 {
		var targetAgentID, ifaceName string
		_ = db.QueryRowContext(ctx,
			`SELECT agent_id, interface_name FROM openvpn_interfaces WHERE id = $1`,
			rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
		if targetAgentID != "" && ifaceName != "" {
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "openvpn_stop", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "openvpn_delete_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
		}
		_, _ = db.ExecContext(ctx,
			`DELETE FROM interface_pool_assignments WHERE interface_id = $1 AND interface_vpn_type = 'openvpn'`,
			rb.TargetInterfaceID)
		_ = repository.NewOpenVPNSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		logger.Info("[MigrationService] Rollback: stopped and deleted OpenVPN interface %d (%s) on %s", rb.TargetInterfaceID, ifaceName, targetAgentID)
	}
}

// rollbackIPSec reverses a partially-completed IPSec twin/move. Mirrors
// rollbackWireguard: stops the interface on the target agent via
// ipsec_stop_interface + ipsec_delete_interface, then deletes the
// ipsec_interfaces row. CASCADE FKs handle ipsec_connections,
// ipsec_bypass_networks (via the connection->interface cascade),
// ipsec_eap_users, and ipsec_connection_templates automatically. The
// interface_pool_assignments table CHECK constraint forbids
// interface_vpn_type='ipsec' rows so no pool cleanup is needed here.
func (ms *MigrationService) rollbackIPSec(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID > 0 {
		var targetAgentID, ifaceName string
		_ = db.QueryRowContext(ctx,
			`SELECT agent_id, interface_name FROM ipsec_interfaces WHERE id = $1`,
			rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
		if targetAgentID != "" && ifaceName != "" {
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "ipsec_stop_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
			_, _ = ms.gateway.SendCommandAndWait(targetAgentID, "ipsec_delete_interface", map[string]interface{}{
				"interface": ifaceName,
			}, 10*time.Second)
		}
		_ = repository.NewIPSecSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID)
		logger.Info("[MigrationService] Rollback: stopped and deleted IPSec interface %d (%s) on %s", rb.TargetInterfaceID, ifaceName, targetAgentID)
	}
}
