-- Migration 125: Role System Cleanup
-- Consolidate roles to: admin, user, api (remove manager, viewer)

UPDATE users SET role = 'api' WHERE role = 'viewer';
UPDATE users SET role = 'admin' WHERE role = 'manager';
UPDATE users SET role = 'admin' WHERE role = 'moderator';

COMMENT ON COLUMN users.role IS 'User role: admin (full dashboard access), user (self-service portal), api (API-only access)';
