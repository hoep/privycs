-- Connect enrollment tokens can name the user the enrolled devices belong to.
-- Devices then carry that user and get the user's network access grants.
-- Without a user an enrolled device has no grants: internal networks stay
-- closed to it.
ALTER TABLE connect_enrollment_tokens
    ADD COLUMN IF NOT EXISTS user_id character varying(255)
    REFERENCES users(id) ON DELETE SET NULL;
