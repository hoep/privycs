-- Reverses 20261222090000. Rows whose user reference was cleared while the
-- up migration was in place keep NULL, so the NOT NULL constraints are not
-- restored (they would fail on those rows); the foreign keys go back to
-- ON DELETE CASCADE / no action.
ALTER TABLE connect_enrollment_tokens DROP CONSTRAINT IF EXISTS connect_enrollment_tokens_created_by_fkey;
ALTER TABLE connect_enrollment_tokens ADD CONSTRAINT connect_enrollment_tokens_created_by_fkey
    FOREIGN KEY (created_by) REFERENCES users(id);

ALTER TABLE config_snapshots DROP CONSTRAINT IF EXISTS fk_snapshots_user;
ALTER TABLE config_snapshots ADD CONSTRAINT fk_snapshots_user
    FOREIGN KEY (created_by_user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE commands DROP CONSTRAINT IF EXISTS fk_commands_user;
ALTER TABLE commands ADD CONSTRAINT fk_commands_user
    FOREIGN KEY (initiated_by_user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE audit_events DROP CONSTRAINT IF EXISTS fk_audit_events_user;
ALTER TABLE audit_events ADD CONSTRAINT fk_audit_events_user
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE access_control_matrix
    ALTER COLUMN starts_at TYPE timestamp USING starts_at AT TIME ZONE 'UTC',
    ALTER COLUMN expires_at TYPE timestamp USING expires_at AT TIME ZONE 'UTC';
