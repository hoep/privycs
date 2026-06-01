package repository

import (
	"context"
	"database/sql"
)

// PushoverSQL is the production *sql.DB-backed PushoverRepository.
type PushoverSQL struct {
	db *sql.DB
}

// NewPushoverSQL returns a PushoverSQL bound to the given *sql.DB.
func NewPushoverSQL(db *sql.DB) *PushoverSQL {
	return &PushoverSQL{db: db}
}

// GetPushoverConfigRow migrated from
// cmd/gateway/pushover_notification_service.go's GetPushoverConfig.
// SQL preserved verbatim including the COALESCE defaults and the
// ::jsonb cast on the notifications fallback.
func (r *PushoverSQL) GetPushoverConfigRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(pushover_enabled, false),
			pushover_user_key_encrypted,
			pushover_api_token_encrypted,
			pushover_device,
			COALESCE(pushover_priority, 0),
			COALESCE(pushover_sound, 'pushover'),
			pushover_verified_at,
			COALESCE(pushover_notifications, '{}'::jsonb)
		FROM user_settings
		WHERE user_id = $1
	`, userID)
}

// UpsertPushoverConfig migrated from
// cmd/gateway/pushover_notification_service.go's SavePushoverConfig
// non-secret upsert. SQL preserved verbatim.
func (r *PushoverSQL) UpsertPushoverConfig(ctx context.Context, userID string, enabled bool, device interface{}, priority int, sound string, notificationsJSON []byte) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_settings (user_id, pushover_enabled, pushover_device, pushover_priority, pushover_sound, pushover_notifications)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id) DO UPDATE SET
			pushover_enabled = EXCLUDED.pushover_enabled,
			pushover_device = EXCLUDED.pushover_device,
			pushover_priority = EXCLUDED.pushover_priority,
			pushover_sound = EXCLUDED.pushover_sound,
			pushover_notifications = EXCLUDED.pushover_notifications,
			updated_at = NOW()
	`, userID, enabled, device, priority, sound, notificationsJSON)
	return err
}

// UpdatePushoverUserKey migrated from
// cmd/gateway/pushover_notification_service.go's SavePushoverConfig
// user-key write. SQL preserved verbatim.
func (r *PushoverSQL) UpdatePushoverUserKey(ctx context.Context, userKeyEnc, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_settings SET pushover_user_key_encrypted = $1 WHERE user_id = $2
	`, userKeyEnc, userID)
	return err
}

// UpdatePushoverAPIToken migrated from
// cmd/gateway/pushover_notification_service.go's SavePushoverConfig
// api-token write. SQL preserved verbatim.
func (r *PushoverSQL) UpdatePushoverAPIToken(ctx context.Context, apiTokenEnc, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_settings SET pushover_api_token_encrypted = $1 WHERE user_id = $2
	`, apiTokenEnc, userID)
	return err
}

// TouchPushoverVerifiedAt migrated from
// cmd/gateway/pushover_notification_service.go's ValidateCredentials
// success branch. SQL preserved verbatim.
func (r *PushoverSQL) TouchPushoverVerifiedAt(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE user_settings SET pushover_verified_at = NOW() WHERE user_id = $1
	`, userID)
	return err
}

// GetPushoverSendConfigRow migrated from
// cmd/gateway/pushover_notification_service.go's SendNotification
// config load. SQL preserved verbatim.
func (r *PushoverSQL) GetPushoverSendConfigRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT
			COALESCE(pushover_enabled, false),
			pushover_user_key_encrypted,
			pushover_api_token_encrypted,
			pushover_device,
			COALESCE(pushover_priority, 0),
			COALESCE(pushover_sound, 'pushover')
		FROM user_settings
		WHERE user_id = $1
	`, userID)
}

// InsertNotificationLogRow migrated from
// cmd/gateway/pushover_notification_service.go's sendPushoverMessage
// log-attempt insert. SQL preserved verbatim including the literal
// notification_type='push', channel='pushover', status='pending'.
func (r *PushoverSQL) InsertNotificationLogRow(ctx context.Context, userID, title, message string, priority int) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		INSERT INTO notification_logs (user_id, notification_type, channel, title, message, priority, status)
		VALUES ($1, 'push', 'pushover', $2, $3, $4, 'pending')
		RETURNING id
	`, userID, title, message, priority)
}

// UpdateNotificationLog migrated from
// cmd/gateway/pushover_notification_service.go's updateNotificationLog.
// SQL preserved verbatim including the sent_at = NOW() stamp. The
// source used context.Background(); callers now pass the request ctx.
func (r *PushoverSQL) UpdateNotificationLog(ctx context.Context, status string, externalID, errorMsg interface{}, logID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE notification_logs
		SET status = $1, external_id = $2, error_message = $3, sent_at = NOW()
		WHERE id = $4
	`, status, externalID, errorMsg, logID)
	return err
}

// GetPushoverUserKeyEnc migrated from
// cmd/gateway/pushover_notification_service.go's getDecryptedUserKey.
// SQL preserved verbatim.
func (r *PushoverSQL) GetPushoverUserKeyEnc(ctx context.Context, userID string) (sql.NullString, error) {
	var encryptedKey sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT pushover_user_key_encrypted FROM user_settings WHERE user_id = $1
	`, userID).Scan(&encryptedKey)
	return encryptedKey, err
}

// GetPushoverAPITokenEnc migrated from
// cmd/gateway/pushover_notification_service.go's getDecryptedAPIToken.
// SQL preserved verbatim. Distinct from GetPushoverUserKeyEnc -- the
// selected column name differs and a column cannot be parameterized.
func (r *PushoverSQL) GetPushoverAPITokenEnc(ctx context.Context, userID string) (sql.NullString, error) {
	var encryptedToken sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT pushover_api_token_encrypted FROM user_settings WHERE user_id = $1
	`, userID).Scan(&encryptedToken)
	return encryptedToken, err
}

// GetPushoverEncryptedKeysRow migrated from
// cmd/gateway/pushover_notification_service.go's GetDecryptedKeys.
// SQL preserved verbatim.
func (r *PushoverSQL) GetPushoverEncryptedKeysRow(ctx context.Context, userID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT pushover_user_key_encrypted, pushover_api_token_encrypted
		FROM user_settings
		WHERE user_id = $1
	`, userID)
}
