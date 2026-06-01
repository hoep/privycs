package repository

import (
	"context"
	"database/sql"
)

// SelfServiceRepository abstracts SQL access for the authenticated-user
// self-service endpoints (cmd/gateway/user_selfservice_api.go): own
// profile/password updates, own-device and own-session listings, the
// owned-peer config read, and the per-session revoke. Every query is
// scoped to the calling user's id -- distinct from the admin queries on
// the same tables -- so they live together here.
//
// Scope (Phase 2.41): the 8 inline-SQL sites in user_selfservice_api.go.
// Password hashing/verification, key decryption and config string
// assembly stay in the handler; only the SQL boundary moves here. (The
// device-delete handlers already use WireGuardSQL/IPSecSQL owner-scoped
// deletes and are unchanged.)
type SelfServiceRepository interface {
	// UpdateOwnProfile patches first_name/last_name/email, each kept when
	// the supplied value is empty (COALESCE(NULLIF(...))).
	UpdateOwnProfile(ctx context.Context, firstName, lastName, email, userID string) error
	// UpdateOwnPassword sets password_hash + password_changed_at.
	UpdateOwnPassword(ctx context.Context, hashedPassword, userID string) error
	// ListOwnWireGuardDevicesRows returns the user's WG peers joined to
	// their interface (Pattern-D row-handoff).
	ListOwnWireGuardDevicesRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListOwnIPSecDevicesRows returns the user's IPSec connections
	// (Pattern-D row-handoff).
	ListOwnIPSecDevicesRows(ctx context.Context, userID string) (*sql.Rows, error)
	// ListOwnSessionsRows returns the user's non-revoked sessions
	// (Pattern-D row-handoff).
	ListOwnSessionsRows(ctx context.Context, userID string) (*sql.Rows, error)
	// RevokeOwnSession revokes a session by id-or-token for the user,
	// returning rows affected for the not-found check.
	RevokeOwnSession(ctx context.Context, sessionID, userID string) (int64, error)
	// GetOwnPeerConfigRow returns the owned peer's config projection
	// (Pattern-D; sql.ErrNoRows => not owned / not found).
	GetOwnPeerConfigRow(ctx context.Context, deviceID int, userID string) *sql.Row
	// GetServerPublicKeyRow returns the interface server public_key for
	// the config [Peer] block (Pattern-D row-handoff).
	GetServerPublicKeyRow(ctx context.Context, interfaceName, agentID string) *sql.Row
}
