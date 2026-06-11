package main

import (
	"context"
	"database/sql"

	"github.com/hoep/privycs/pkg/logger"
)

// ensureAPIKeysSchema creates the api_keys table for API key management
func ensureAPIKeysSchema(db *sql.DB) {
	query := `
		CREATE TABLE IF NOT EXISTS api_keys (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id VARCHAR(255) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			key_prefix VARCHAR(8) NOT NULL,
			key_hash TEXT NOT NULL,
			scopes TEXT[] DEFAULT '{}',
			last_used_at TIMESTAMP WITH TIME ZONE,
			request_count INTEGER DEFAULT 0,
			expires_at TIMESTAMP WITH TIME ZONE,
			revoked_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_api_keys_key_hash ON api_keys(key_hash);
		CREATE INDEX IF NOT EXISTS idx_api_keys_user_id ON api_keys(user_id);
		CREATE INDEX IF NOT EXISTS idx_api_keys_prefix ON api_keys(key_prefix);
	`

	_, err := db.ExecContext(context.Background(), query)
	if err != nil {
		logger.Info("[APIKeys] Failed to create api_keys schema: %v", err)
	} else {
		logger.Info("[APIKeys] api_keys schema ensured")
	}
}
