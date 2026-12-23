package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// MIGRATION ROLLBACK -- A ROLLBACK THAT DOES NOT ROLL BACK IS WORSE THAN NONE
// ============================================================================
//
// These three functions undo a partially-completed twin/move. They run on the
// FAILURE path: the caller has already decided the migration failed and will
// return an error. Their job is to leave the system in a state that TELLS THE
// TRUTH about what is actually on the target agent.
//
// What they used to do, and why it was a lie: every agent command was sent with
// `_, _ =`, discarding the error, and the interface row was then deleted from
// the database UNCONDITIONALLY -- followed by a logger.Info claiming the
// interface had been "stopped and deleted". If the target agent was offline,
// hung, or rejected the command, the interface stayed LIVE on the box while its
// only record was erased. The operator was told the system had been restored,
// and nothing anywhere still knew the interface existed.
//
// The rule now enforced here:
//
//	THE DATABASE ROW IS DELETED ONLY AFTER THE AGENT HAS CONFIRMED THE TEARDOWN.
//
// If the agent cannot confirm, the row is KEPT and marked status='error'. That
// is deliberate. An interface that may still be running must stay ACCOUNTED
// FOR: a stranded interface you can see in the UI is recoverable; one whose row
// you deleted is a live, invisible orphan that nobody will ever find.
//
// The caller already surfaces the migration failure itself (every call site is
// `ms.rollbackX(...); return fmt.Errorf(...)`), and the migration job is marked
// failed with that error. The rollback's own outcome is reported the only way
// that outlives a log line: in the database, as a row the operator can still
// see.
//
// SendCommandAndWait (agent_command_sync.go) turns an agent-side
// `success: false` -- including the "Unknown command" reply of a command with no
// handler -- into a real error, so a teardown command that no agent implements
// is surfaced here rather than silently passing.

// agentRollbackTimeout bounds each individual teardown command sent to the
// target agent during a rollback.
const agentRollbackTimeout = 10 * time.Second

// tearDownOnAgent sends the given stop / config-removal commands to an agent and
// reports the TRUE outcome.
//
// All commands are attempted even when the first fails -- a failed stop must
// not prevent the attempt to remove the config -- and every error is collected
// and returned. Nothing is discarded.
func (ms *MigrationService) tearDownOnAgent(agentID, ifaceName string, commands ...string) error {
	var errs []error

	for _, cmd := range commands {
		if _, err := ms.gateway.SendCommandAndWait(agentID, cmd, map[string]interface{}{
			"interface":      ifaceName,
			"interface_name": ifaceName, // the OpenVPN and IPSec handlers read only this one
		}, agentRollbackTimeout); err != nil {
			logger.Error("[MigrationService] Rollback: command %s failed for interface %s on agent %s: %v",
				cmd, ifaceName, agentID, err)
			errs = append(errs, fmt.Errorf("%s: %w", cmd, err))
		}
	}

	return errors.Join(errs...)
}

// strandInterface is the honest outcome of a teardown the agent did not
// confirm: the interface row is KEPT (never deleted) and flagged status='error'
// so the possibly-live interface remains visible to the operator.
//
// The UPDATE is per-protocol because the table name cannot be parameterised in
// SQL; each caller passes its own statement rather than building one by string
// formatting.
func strandInterface(ctx context.Context, db *sql.DB, updateStatusSQL string, ifaceID int, protocol, ifaceName, agentID string, cause error) {
	if _, err := db.ExecContext(ctx, updateStatusSQL, ifaceID); err != nil {
		logger.Error("[MigrationService] Rollback: failed to flag stranded %s interface %d as status=error: %v",
			protocol, ifaceID, err)
	}

	logger.Error("[MigrationService] Rollback INCOMPLETE for %s interface %d (%s) on agent %s: %v. "+
		"The interface may still be LIVE on the target agent, so its database row was KEPT and marked "+
		"status=error instead of being deleted. MANUAL INTERVENTION REQUIRED.",
		protocol, ifaceID, ifaceName, agentID, cause)
}

// rollbackWireguard reverses a partially-completed WireGuard twin/move. It
// stops the interface on the target agent and removes its .conf
// (delete_wireguard_config), and only deletes the database records once the
// agent has confirmed BOTH. On any unconfirmed teardown the records are kept
// and the interface is flagged status='error'.
func (ms *MigrationService) rollbackWireguard(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID <= 0 {
		return
	}

	var targetAgentID, ifaceName, role string
	err := db.QueryRowContext(ctx,
		`SELECT agent_id, interface_name, COALESCE(interface_role, '') FROM wireguard_interfaces WHERE id = $1`,
		rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName, &role)
	if errors.Is(err, sql.ErrNoRows) {
		logger.Info("[MigrationService] Rollback: WireGuard interface %d no longer exists - nothing to undo", rb.TargetInterfaceID)
		return
	}
	if err != nil {
		// We cannot even establish WHAT to tear down. Deleting the row now would
		// erase the only record of an interface that may be live on the agent.
		logger.Error("[MigrationService] Rollback: cannot read WireGuard interface %d: %v - row KEPT, "+
			"target agent NOT cleaned up. MANUAL INTERVENTION REQUIRED.", rb.TargetInterfaceID, err)
		return
	}

	if targetAgentID != "" && ifaceName != "" && !rb.notDeployed {
		var teardownErr error
		if role == "overlay_providers" {
			// Runs as one namespace per exit; there is no interface to stop.
			teardownErr = ms.removeProviderExits(ctx, db, targetAgentID, rb.TargetInterfaceID)
		} else {
			teardownErr = ms.tearDownOnAgent(targetAgentID, ifaceName,
				"stop_wireguard_interface", "delete_wireguard_config")
		}
		if teardownErr != nil {
			strandInterface(ctx, db,
				`UPDATE wireguard_interfaces SET status = 'error', updated_at = CURRENT_TIMESTAMP WHERE id = $1`,
				rb.TargetInterfaceID, "WireGuard", ifaceName, targetAgentID, teardownErr)
			return
		}
	}

	// The target agent is confirmed clean. Only NOW may the records go.
	if _, err := db.ExecContext(ctx,
		`DELETE FROM interface_pool_assignments WHERE interface_id = $1`, rb.TargetInterfaceID); err != nil {
		logger.Error("[MigrationService] Rollback: failed to delete pool assignments for WireGuard interface %d: %v",
			rb.TargetInterfaceID, err)
	}
	if err := repository.NewWireGuardSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID); err != nil {
		logger.Error("[MigrationService] Rollback: agent %s cleaned up, but deleting WireGuard interface row %d (%s) "+
			"failed: %v - stale row remains", targetAgentID, rb.TargetInterfaceID, ifaceName, err)
		return
	}

	logger.Info("[MigrationService] Rollback: stopped and deleted WireGuard interface %d (%s) on %s",
		rb.TargetInterfaceID, ifaceName, targetAgentID)
}

// rollbackOpenVPN reverses a partially-completed OpenVPN twin/move. Mirrors
// rollbackWireguard: stops the interface on the target agent via openvpn_stop,
// removes the config via openvpn_delete_interface, and deletes the database
// records ONLY once the agent has confirmed both. interface_pool_assignments
// rows are filtered by interface_vpn_type='openvpn' for safety against
// accidental cross-protocol id collisions. CASCADE FKs handle openvpn_clients
// and openvpn_client_templates automatically.
func (ms *MigrationService) rollbackOpenVPN(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID <= 0 {
		return
	}

	var targetAgentID, ifaceName string
	err := db.QueryRowContext(ctx,
		`SELECT agent_id, interface_name FROM openvpn_interfaces WHERE id = $1`,
		rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
	if errors.Is(err, sql.ErrNoRows) {
		logger.Info("[MigrationService] Rollback: OpenVPN interface %d no longer exists - nothing to undo", rb.TargetInterfaceID)
		return
	}
	if err != nil {
		logger.Error("[MigrationService] Rollback: cannot read OpenVPN interface %d: %v - row KEPT, "+
			"target agent NOT cleaned up. MANUAL INTERVENTION REQUIRED.", rb.TargetInterfaceID, err)
		return
	}

	if targetAgentID != "" && ifaceName != "" && !rb.notDeployed {
		if teardownErr := ms.tearDownOnAgent(targetAgentID, ifaceName,
			"openvpn_stop", "openvpn_delete_interface"); teardownErr != nil {
			strandInterface(ctx, db,
				`UPDATE openvpn_interfaces SET status = 'error', updated_at = CURRENT_TIMESTAMP WHERE id = $1`,
				rb.TargetInterfaceID, "OpenVPN", ifaceName, targetAgentID, teardownErr)
			return
		}
	}

	if _, err := db.ExecContext(ctx,
		`DELETE FROM interface_pool_assignments WHERE interface_id = $1 AND interface_vpn_type = 'openvpn'`,
		rb.TargetInterfaceID); err != nil {
		logger.Error("[MigrationService] Rollback: failed to delete pool assignments for OpenVPN interface %d: %v",
			rb.TargetInterfaceID, err)
	}
	if err := repository.NewOpenVPNSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID); err != nil {
		logger.Error("[MigrationService] Rollback: agent %s cleaned up, but deleting OpenVPN interface row %d (%s) "+
			"failed: %v - stale row remains", targetAgentID, rb.TargetInterfaceID, ifaceName, err)
		return
	}

	logger.Info("[MigrationService] Rollback: stopped and deleted OpenVPN interface %d (%s) on %s",
		rb.TargetInterfaceID, ifaceName, targetAgentID)
}

// rollbackIPSec reverses a partially-completed IPSec twin/move. Mirrors
// rollbackWireguard: stops the interface on the target agent via
// ipsec_stop_interface + ipsec_delete_interface, and deletes the
// ipsec_interfaces row ONLY once the agent has confirmed both. CASCADE FKs
// handle ipsec_connections, ipsec_bypass_networks (via the
// connection->interface cascade), ipsec_eap_users, and
// ipsec_connection_templates automatically. The interface_pool_assignments
// table CHECK constraint forbids interface_vpn_type='ipsec' rows, so no pool
// cleanup is needed here.
func (ms *MigrationService) rollbackIPSec(ctx context.Context, db *sql.DB, rb rollbackInfo) {
	if rb.TargetInterfaceID <= 0 {
		return
	}

	var targetAgentID, ifaceName string
	err := db.QueryRowContext(ctx,
		`SELECT agent_id, interface_name FROM ipsec_interfaces WHERE id = $1`,
		rb.TargetInterfaceID).Scan(&targetAgentID, &ifaceName)
	if errors.Is(err, sql.ErrNoRows) {
		logger.Info("[MigrationService] Rollback: IPSec interface %d no longer exists - nothing to undo", rb.TargetInterfaceID)
		return
	}
	if err != nil {
		logger.Error("[MigrationService] Rollback: cannot read IPSec interface %d: %v - row KEPT, "+
			"target agent NOT cleaned up. MANUAL INTERVENTION REQUIRED.", rb.TargetInterfaceID, err)
		return
	}

	if targetAgentID != "" && ifaceName != "" && !rb.notDeployed {
		if teardownErr := ms.tearDownOnAgent(targetAgentID, ifaceName,
			"ipsec_stop_interface", "ipsec_delete_interface"); teardownErr != nil {
			// ipsec_interfaces carries last_error, so the reason the rollback could
			// not finish is stored on the row itself, not only in the log.
			if _, err := db.ExecContext(ctx,
				`UPDATE ipsec_interfaces SET last_error = $2 WHERE id = $1`,
				rb.TargetInterfaceID, fmt.Sprintf("migration rollback incomplete: %v", teardownErr)); err != nil {
				logger.Error("[MigrationService] Rollback: failed to record last_error on IPSec interface %d: %v",
					rb.TargetInterfaceID, err)
			}
			strandInterface(ctx, db,
				`UPDATE ipsec_interfaces SET status = 'error', updated_at = CURRENT_TIMESTAMP WHERE id = $1`,
				rb.TargetInterfaceID, "IPSec", ifaceName, targetAgentID, teardownErr)
			return
		}
	}

	if err := repository.NewIPSecSQL(db).DeleteInterface(ctx, rb.TargetInterfaceID); err != nil {
		logger.Error("[MigrationService] Rollback: agent %s cleaned up, but deleting IPSec interface row %d (%s) "+
			"failed: %v - stale row remains", targetAgentID, rb.TargetInterfaceID, ifaceName, err)
		return
	}

	logger.Info("[MigrationService] Rollback: stopped and deleted IPSec interface %d (%s) on %s",
		rb.TargetInterfaceID, ifaceName, targetAgentID)
}
