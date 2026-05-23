-- Migration 009: Add avatar support to users table
-- Date: 2025-09-28
-- Purpose: Add avatar field to store user profile pictures

-- Add avatar column to users table
ALTER TABLE users ADD COLUMN avatar TEXT;

-- Add index for faster avatar queries (optional but recommended)
CREATE INDEX idx_users_avatar ON users(id) WHERE avatar IS NOT NULL;

-- Update comment
COMMENT ON COLUMN users.avatar IS 'Base64 encoded user avatar image data';
