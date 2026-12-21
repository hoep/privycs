-- 0.9.6.55
--
-- 1. access_control_matrix.starts_at / expires_at were timestamp WITHOUT time
--    zone (the other grant tables have time zones). The API writes UTC;
--    PostgreSQL drops the zone on write and later compares the value as local
--    time (Europe/Vienna), so a grant counted as expired up to an hour early,
--    and a grant expiring within the hour never reached the agents. The
--    stored values are UTC wall clock, hence AT TIME ZONE 'UTC'.
ALTER TABLE access_control_matrix
    ALTER COLUMN starts_at TYPE timestamptz USING starts_at AT TIME ZONE 'UTC',
    ALTER COLUMN expires_at TYPE timestamptz USING expires_at AT TIME ZONE 'UTC';

-- 2. Deleting a user deleted their audit trail, command history and config
--    snapshots with them (ON DELETE CASCADE), and failed outright for a user
--    who had created a connect enrollment token (no ON DELETE action). The
--    history now stays; the reference to the deleted user is cleared
--    (owner decision 2026-12-21).
ALTER TABLE audit_events ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE audit_events DROP CONSTRAINT IF EXISTS fk_audit_events_user;
ALTER TABLE audit_events ADD CONSTRAINT fk_audit_events_user
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE commands ALTER COLUMN initiated_by_user_id DROP NOT NULL;
ALTER TABLE commands DROP CONSTRAINT IF EXISTS fk_commands_user;
ALTER TABLE commands ADD CONSTRAINT fk_commands_user
    FOREIGN KEY (initiated_by_user_id) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE config_snapshots ALTER COLUMN created_by_user_id DROP NOT NULL;
ALTER TABLE config_snapshots DROP CONSTRAINT IF EXISTS fk_snapshots_user;
ALTER TABLE config_snapshots ADD CONSTRAINT fk_snapshots_user
    FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE connect_enrollment_tokens DROP CONSTRAINT IF EXISTS connect_enrollment_tokens_created_by_fkey;
ALTER TABLE connect_enrollment_tokens ADD CONSTRAINT connect_enrollment_tokens_created_by_fkey
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL;
