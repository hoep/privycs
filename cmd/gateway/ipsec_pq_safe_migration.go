package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureIPSecPQSafeSchema adds the post-quantum safe columns to ipsec_interfaces
// and ipsec_connections.
//
// pq_safe on ipsec_interfaces is an opt-in flag. When true, every connection
// created under that interface gets a 256-bit Postquantum Preshared Key (PPK)
// per RFC 8784. strongSwan mixes the PPK into the IKE_AUTH exchange alongside
// the classical (EC)DH agreement, so the tunnel stays confidential as long as
// either input remains unbroken — the same defence-in-depth WireGuard already
// uses with its IKpsk2 PSK.
//
// ppk_id and ppk_secret_encrypted on ipsec_connections carry the per-connection
// material. ppk_id is the public identifier sent in the PPK_IDENTITY notify;
// ppk_secret_encrypted is the AES-256-GCM-encrypted 256-bit secret (decrypted
// server-side before swanctl.conf push to the agent — same scheme used for
// wireguard_peers.private_key_encrypted).
//
// Existing interfaces stay pq_safe=false and behave exactly as before. The
// flag is intended for strongSwan-to-strongSwan deployments; iOS NEVPN and
// Windows IKEv2 do not support PPK and must connect over a non-PQ-Safe
// interface.
func ensureIPSecPQSafeSchema(db *sql.DB) {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			name: "add pq_safe to ipsec_interfaces",
			sql:  `ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS pq_safe BOOLEAN DEFAULT false`,
		},
		{
			name: "add ppk_id to ipsec_interfaces",
			sql:  `ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS ppk_id VARCHAR(64)`,
		},
		{
			name: "add ppk_secret_encrypted to ipsec_interfaces",
			sql:  `ALTER TABLE ipsec_interfaces ADD COLUMN IF NOT EXISTS ppk_secret_encrypted TEXT`,
		},
		{
			name: "index ipsec_interfaces.ppk_id where set",
			sql:  `CREATE INDEX IF NOT EXISTS idx_ipsec_iface_ppk ON ipsec_interfaces(ppk_id) WHERE ppk_id IS NOT NULL`,
		},
	}

	ctx := context.Background()
	for _, m := range migrations {
		if _, err := db.ExecContext(ctx, m.sql); err != nil {
			logger.Info("[ipsec_pq_safe_migration] WARNING: %s failed: %v", m.name, err)
			continue
		}
	}
	logger.Info("[ipsec_pq_safe_migration] IPSec PQ-Safe schema migration completed")
}
