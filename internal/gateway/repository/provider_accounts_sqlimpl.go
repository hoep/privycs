package repository

import (
	"context"
	"database/sql"
	"time"
)

// Provider accounts (cmd/gateway/provider_accounts.go): a read-only copy of
// the devices registered on a provider account.

// ProviderAccount is one registered provider account. The account number is
// only ever handled encrypted.
type ProviderAccount struct {
	ID               int
	Provider         string
	Label            string
	EncAccountNumber string
	Hint             string
	Expiry           sql.NullTime
	ExpiryWarnedDays int
	LastSyncAt       sql.NullTime
	LastError        string
}

// AccountDeviceRow is one device of a provider account.
type AccountDeviceRow struct {
	AccountID    int
	AccountLabel string
	Provider     string
	Name         string
	PublicKey    string
	IPv4         string
	IPv6         string
	Created      sql.NullTime
}

const providerAccountCols = `id, provider, label, account_number_encrypted, account_hint, expiry,
	expiry_warned_days, last_sync_at, last_error`

func scanProviderAccount(sc interface{ Scan(...interface{}) error }) (ProviderAccount, error) {
	var a ProviderAccount
	err := sc.Scan(&a.ID, &a.Provider, &a.Label, &a.EncAccountNumber, &a.Hint, &a.Expiry,
		&a.ExpiryWarnedDays, &a.LastSyncAt, &a.LastError)
	return a, err
}

// ListProviderAccounts returns all registered accounts ordered by provider, label.
func (r *ProviderCatalogSQL) ListProviderAccounts(ctx context.Context) ([]ProviderAccount, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+providerAccountCols+` FROM provider_accounts ORDER BY provider, label`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ProviderAccount
	for rows.Next() {
		a, err := scanProviderAccount(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetProviderAccount returns one account (sql.ErrNoRows when unknown).
func (r *ProviderCatalogSQL) GetProviderAccount(ctx context.Context, id int) (ProviderAccount, error) {
	return scanProviderAccount(r.db.QueryRowContext(ctx,
		`SELECT `+providerAccountCols+` FROM provider_accounts WHERE id = $1`, id))
}

// CreateProviderAccount stores a new account and returns its id.
func (r *ProviderCatalogSQL) CreateProviderAccount(ctx context.Context, provider, label, encNumber, hint string) (int, error) {
	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO provider_accounts (provider, label, account_number_encrypted, account_hint)
		VALUES ($1, $2, $3, $4) RETURNING id
	`, provider, label, encNumber, hint).Scan(&id)
	return id, err
}

// DeleteProviderAccount removes an account and its devices. Returns false when
// the id is unknown.
func (r *ProviderCatalogSQL) DeleteProviderAccount(ctx context.Context, id int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `DELETE FROM provider_accounts WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// RecordAccountSyncError keeps the last good device list and stores the error.
func (r *ProviderCatalogSQL) RecordAccountSyncError(ctx context.Context, id int, errText string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE provider_accounts SET last_error = $1, last_sync_at = NOW(), updated_at = NOW() WHERE id = $2
	`, errText, id)
	return err
}

// ReplaceAccountDevices stores the account's current device list and expiry in
// one transaction and clears the last error.
func (r *ProviderCatalogSQL) ReplaceAccountDevices(ctx context.Context, id int, expiry time.Time, devices []AccountDeviceRow) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM provider_account_devices WHERE account_id = $1`, id); err != nil {
		return err
	}
	for _, d := range devices {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO provider_account_devices (account_id, name, public_key, ipv4_address, ipv6_address, created)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (account_id, public_key) DO NOTHING
		`, id, d.Name, d.PublicKey, d.IPv4, d.IPv6, d.Created); err != nil {
			return err
		}
	}
	var exp interface{}
	if !expiry.IsZero() {
		exp = expiry
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE provider_accounts SET expiry = $1, last_error = '', last_sync_at = NOW(), updated_at = NOW() WHERE id = $2
	`, exp, id); err != nil {
		return err
	}
	return tx.Commit()
}

// SetAccountExpiryWarned records the warning threshold (days) last notified.
func (r *ProviderCatalogSQL) SetAccountExpiryWarned(ctx context.Context, id, days int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE provider_accounts SET expiry_warned_days = $1 WHERE id = $2`, days, id)
	return err
}

// ListAccountDevices returns the devices of all accounts.
func (r *ProviderCatalogSQL) ListAccountDevices(ctx context.Context) ([]AccountDeviceRow, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT d.account_id, a.label, a.provider, d.name, d.public_key, d.ipv4_address, d.ipv6_address, d.created
		FROM provider_account_devices d
		JOIN provider_accounts a ON a.id = d.account_id
		ORDER BY a.label, d.name
	`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []AccountDeviceRow
	for rows.Next() {
		var d AccountDeviceRow
		if err := rows.Scan(&d.AccountID, &d.AccountLabel, &d.Provider, &d.Name, &d.PublicKey, &d.IPv4, &d.IPv6, &d.Created); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UpdateExitAddress sets an exit's tunnel address, only if it is still
// oldAddr (a concurrent edit wins). Returns whether a row changed.
func (r *ProviderCatalogSQL) UpdateExitAddress(ctx context.Context, peerID int, oldAddr, newAddr string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE wireguard_peers SET wg_interface_ip = $1, updated_at = NOW()
		WHERE id = $2 AND COALESCE(wg_interface_ip, '') = $3
	`, newAddr, peerID, oldAddr)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// MarkAccountDue clears the last read time so the next run reads the account
// (an explicit "read now"). Returns false when the id is unknown.
func (r *ProviderCatalogSQL) MarkAccountDue(ctx context.Context, id int) (bool, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE provider_accounts SET last_sync_at = NULL WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
