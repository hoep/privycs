package repository

import (
	"context"
	"database/sql"
)

// PeerKeyImportSQL is the production *sql.DB-backed PeerKeyImportRepository.
type PeerKeyImportSQL struct {
	db *sql.DB
}

// NewPeerKeyImportSQL returns a PeerKeyImportSQL bound to the given *sql.DB.
func NewPeerKeyImportSQL(db *sql.DB) *PeerKeyImportSQL {
	return &PeerKeyImportSQL{db: db}
}

// PeerExistsRow -- import/delete existence check. SQL preserved verbatim.
func (r *PeerKeyImportSQL) PeerExistsRow(ctx context.Context, peerID string) *sql.Row {
	return r.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM wireguard_peers WHERE id = $1)", peerID)
}

// SetPeerImportedKeys -- handleImportPeerPrivateKey update. SQL preserved
// verbatim. Encrypted blobs pass through opaquely.
func (r *PeerKeyImportSQL) SetPeerImportedKeys(ctx context.Context, encryptedPrivateKey, encryptedPresharedKey interface{}, peerID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET
			private_key_encrypted = $1,
			preshared_key_encrypted = $2,
			updated_at = NOW()
		WHERE id = $3
	`, encryptedPrivateKey, encryptedPresharedKey, peerID)
	return err
}

// ClearPeerImportedKeys -- handleDeletePeerKeys update. SQL preserved verbatim.
func (r *PeerKeyImportSQL) ClearPeerImportedKeys(ctx context.Context, peerID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET
			private_key_encrypted = NULL,
			preshared_key_encrypted = NULL,
			updated_at = NOW()
		WHERE id = $1
	`, peerID)
	return err
}
