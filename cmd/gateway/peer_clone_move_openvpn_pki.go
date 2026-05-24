package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// OpenVPN digital-twin PKI cloning
// ============================================================================
//
// For a cross-agent OpenVPN twin to actually work, the target agent must own
// the CA row in the gateway DB. Without that, openvpn_interfaces.ca_id on
// the clone keeps pointing at the SOURCE agent's CA row, leaving a
// dangling cross-agent reference. The initial deploy still succeeds (the
// gateway sends the cert/key plaintext over WebSocket regardless of which
// agent owns the DB row), but every later CA-touching op (revoke→CRL
// update, manual client-cert issuance, CA rotation) hits the wrong agent.
//
// These helpers mirror peer_clone_move_ipsec_pki.go: rows are cloned
// VERBATIM (identical cert PEM, key re-enveloped for the target agent),
// the (agent_id, name) UNIQUE constraint is respected, and the
// tolerant key_material accessors handle both genuine envelopes and
// the plaintext-PEM CA keys OpenVPN historically stores.
// Idempotent: a re-run finds the existing target-agent CA row by cert
// PEM equality and reuses it without inserting a duplicate.

// ensureOpenVPNCAForAgent guarantees the target agent has a verbatim copy
// of the source CA. Returns the target-side CA id plus its cert/key PEM,
// CRL and name (for deployment via openvpn_deploy_pki).
func (g *Gateway) ensureOpenVPNCAForAgent(ctx context.Context, db *sql.DB, srcCAID int, targetAgentID string) (caID int, caCertPEM, caKeyPlain, caCRL, caName string, err error) {
	var srcName, srcAgentID, srcKeyStored string
	var srcCRL sql.NullString
	if err = db.QueryRowContext(ctx, `
		SELECT name, agent_id, ca_cert, COALESCE(ca_key_encrypted, ''), crl
		FROM openvpn_certificate_authorities WHERE id = $1`,
		srcCAID).Scan(&srcName, &srcAgentID, &caCertPEM, &srcKeyStored, &srcCRL); err != nil {
		return 0, "", "", "", "", fmt.Errorf("load source OpenVPN CA %d: %w", srcCAID, err)
	}
	if srcCRL.Valid {
		caCRL = srcCRL.String
	}

	// Idempotent: an identical CA cert already present for the target agent.
	var existing int
	var existingKey string
	if db.QueryRowContext(ctx, `
		SELECT id, COALESCE(ca_key_encrypted, '') FROM openvpn_certificate_authorities
		WHERE agent_id = $1 AND ca_cert = $2 LIMIT 1`,
		targetAgentID, caCertPEM).Scan(&existing, &existingKey) == nil && existing != 0 {
		caKeyPlain = g.decryptKeyMaterial(targetAgentID, existingKey)
		return existing, caCertPEM, caKeyPlain, caCRL, srcName, nil
	}

	// Re-encrypt the CA key for the target agent. Tolerant accessor: a
	// plaintext-PEM key (the OpenVPN default) is passed through; a real
	// agent-key envelope is decrypted with the source key and re-sealed
	// for the target. Never errors.
	tgtKeyStored := g.reEncryptKeyMaterial(srcAgentID, targetAgentID, srcKeyStored)
	caKeyPlain = g.decryptKeyMaterial(targetAgentID, tgtKeyStored)

	// Respect the UNIQUE(agent_id, name) constraint.
	name := srcName
	var clash int
	if db.QueryRowContext(ctx, `
		SELECT id FROM openvpn_certificate_authorities
		WHERE agent_id = $1 AND name = $2 LIMIT 1`,
		targetAgentID, name).Scan(&clash) == nil && clash != 0 {
		name = fmt.Sprintf("%s (twin %d)", srcName, srcCAID)
	}

	// Copy every column verbatim from source except agent_id/name/key
	// (rewritten for the clone). Timestamps refreshed so the new row's
	// audit trail reflects the clone moment.
	if err = db.QueryRowContext(ctx, `
		INSERT INTO openvpn_certificate_authorities
			(name, agent_id, ca_cert, ca_key_encrypted, ca_serial,
			 key_size, digest, days_valid,
			 country, state, locality, organization, organizational_unit,
			 common_name, email, crl, crl_updated_at, crl_next_update,
			 created_at, updated_at)
		SELECT $1, $2, ca_cert, $3, ca_serial,
			 key_size, digest, days_valid,
			 country, state, locality, organization, organizational_unit,
			 common_name, email, crl, crl_updated_at, crl_next_update,
			 NOW(), NOW()
		FROM openvpn_certificate_authorities WHERE id = $4
		RETURNING id`,
		name, targetAgentID, tgtKeyStored, srcCAID).Scan(&caID); err != nil {
		return 0, "", "", "", "", fmt.Errorf("clone OpenVPN CA %d for agent %s: %w", srcCAID, targetAgentID, err)
	}
	logger.Info("[TwinPKI] cloned OpenVPN CA %d -> %d for agent %s (%q)", srcCAID, caID, targetAgentID, name)
	return caID, caCertPEM, caKeyPlain, caCRL, name, nil
}

// cloneOpenVPNPKIForInterface clones the CA of a source OpenVPN interface
// onto targetAgentID and repoints the target interface's ca_id to the
// new target-agent-owned CA row. Used by interface-level twin creation
// (migrateOpenVPN) so the clone interface has a working, identical PKI
// owned by the correct agent BEFORE deployment.
//
// The server cert/key, client certs and client keys were already copied
// verbatim by migrateOpenVPN; this helper only fixes the CA reference.
// Idempotent — safe to call multiple times.
func (g *Gateway) cloneOpenVPNPKIForInterface(ctx context.Context, db *sql.DB, srcInterfaceID, targetInterfaceID int, targetAgentID string) error {
	var srcCAID sql.NullInt64
	if err := db.QueryRowContext(ctx,
		`SELECT ca_id FROM openvpn_interfaces WHERE id = $1`, srcInterfaceID).Scan(&srcCAID); err != nil {
		return fmt.Errorf("load source OpenVPN interface PKI ref: %w", err)
	}
	if !srcCAID.Valid || srcCAID.Int64 == 0 {
		// CA-less interface (e.g. static-key only) — nothing to clone.
		return nil
	}

	newCAID, _, _, _, _, err := g.ensureOpenVPNCAForAgent(ctx, db, int(srcCAID.Int64), targetAgentID)
	if err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx,
		`UPDATE openvpn_interfaces SET ca_id = $1 WHERE id = $2`, newCAID, targetInterfaceID); err != nil {
		return fmt.Errorf("repoint OpenVPN interface ca_id: %w", err)
	}
	logger.Info("[TwinPKI] OpenVPN iface %d -> ca_id %d (target agent %s)", targetInterfaceID, newCAID, targetAgentID)
	return nil
}
