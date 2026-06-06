package repository

import (
	"context"
	"database/sql"
)

// PushoverRepository abstracts SQL access for the Pushover notification
// channel: the per-user pushover_* columns on user_settings (config +
// encrypted credentials + verification timestamp) and the
// notification_logs rows written for each send attempt.
//
// Scope (Phase 2.25): the eleven inline-SQL sites in
// cmd/gateway/pushover_notification_service.go. The encryption /
// HTTP-to-Pushover-API business logic stays in PushoverService; only
// the SQL boundary moves here. Encrypted credentials are stored as
// opaque text -- this repository never decrypts (key handling stays in
// the service via agentKeyManager).
type PushoverRepository interface {
	// GetPushoverConfigRow returns *sql.Row with the 8-col config
	// projection used by GetPushoverConfig (enabled, user_key_enc,
	// api_token_enc, device, priority, sound, verified_at,
	// notifications JSONB). COALESCE defaults preserved verbatim so
	// missing columns read as false / 0 / 'pushover' / '{}'.
	// Pattern-D row-handoff.
	GetPushoverConfigRow(ctx context.Context, userID string) *sql.Row

	// UpsertPushoverConfig writes the non-secret config columns via
	// INSERT ... ON CONFLICT (user_id) DO UPDATE. The encrypted
	// credential columns are written separately (see
	// UpdatePushoverUserKey / UpdatePushoverAPIToken) so an empty
	// credential on save never clobbers a stored one. device is
	// passed as interface{} (nil when empty) to preserve the
	// source's nullIfEmptyStr behavior.
	UpsertPushoverConfig(ctx context.Context, userID string, enabled bool, device interface{}, priority int, sound string, notificationsJSON []byte) error

	// UpdatePushoverUserKey writes the encrypted user key onto an
	// existing user_settings row. Distinct from UpdatePushoverAPIToken
	// because the target column name differs (a column name cannot be
	// a bound parameter).
	UpdatePushoverUserKey(ctx context.Context, userKeyEnc, userID string) error

	// UpdatePushoverAPIToken writes the encrypted API token onto an
	// existing user_settings row.
	UpdatePushoverAPIToken(ctx context.Context, apiTokenEnc, userID string) error

	// TouchPushoverVerifiedAt sets pushover_verified_at = NOW() after
	// a successful credential validation against the Pushover API.
	TouchPushoverVerifiedAt(ctx context.Context, userID string) error

	// GetPushoverSendConfigRow returns *sql.Row with the 6-col send-
	// path projection used by SendNotification (enabled, user_key_enc,
	// api_token_enc, device, priority, sound). Distinct from
	// GetPushoverConfigRow: the send path does not need verified_at or
	// the notifications JSONB. Pattern-D row-handoff.
	GetPushoverSendConfigRow(ctx context.Context, userID string) *sql.Row

	// InsertNotificationLogRow returns *sql.Row from
	// INSERT INTO notification_logs (...) RETURNING id. Records a
	// 'pending' push attempt; the literal notification_type='push',
	// channel='pushover', status='pending' are preserved verbatim.
	InsertNotificationLogRow(ctx context.Context, userID, title, message string, priority int) *sql.Row

	// UpdateNotificationLog updates a notification_logs row's status +
	// external_id + error_message and stamps sent_at = NOW(). externalID
	// and errorMsg are passed as interface{} (nil when empty) to
	// preserve the source's nullIfEmptyStr behavior.
	UpdateNotificationLog(ctx context.Context, status string, externalID, errorMsg interface{}, logID string) error

	// GetPushoverUserKeyEnc returns the encrypted user key for a user
	// as sql.NullString. Used by getDecryptedUserKey before the
	// service decrypts it.
	GetPushoverUserKeyEnc(ctx context.Context, userID string) (sql.NullString, error)

	// GetPushoverAPITokenEnc returns the encrypted API token for a user
	// as sql.NullString. Used by getDecryptedAPIToken.
	GetPushoverAPITokenEnc(ctx context.Context, userID string) (sql.NullString, error)

	// GetPushoverEncryptedKeysRow returns *sql.Row with both encrypted
	// credential columns (user_key_enc, api_token_enc). Used by
	// GetDecryptedKeys' explicit view-keys path. Pattern-D row-handoff.
	GetPushoverEncryptedKeysRow(ctx context.Context, userID string) *sql.Row
}
