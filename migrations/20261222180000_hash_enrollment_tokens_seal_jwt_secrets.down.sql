-- A digest cannot be turned back into a token: hashed tokens are revoked and
-- keep a unique 64-character value. Sealed JWT secrets cannot be opened in SQL;
-- an older gateway would use the envelope as the HMAC key and lock every site
-- and VPN client out, so the rollback refuses while sealed secrets exist.

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM agent_credentials WHERE jwt_secret !~ '^[0-9a-fA-F]+$')
       OR EXISTS (SELECT 1 FROM connect_client_credentials WHERE jwt_secret !~ '^[0-9a-fA-F]+$') THEN
        RAISE EXCEPTION 'sealed JWT secrets present: rolling back would lock out all sites and VPN clients (re-enroll them after the rollback instead)';
    END IF;
END $$;

UPDATE agent_enrollment_tokens
SET token = substr(token, 8), is_revoked = true
WHERE token LIKE 'sha256:%';

UPDATE connect_enrollment_tokens
SET token = substr(token, 8), is_revoked = true
WHERE token LIKE 'sha256:%';

ALTER TABLE agent_enrollment_tokens DROP COLUMN IF EXISTS token_hint;
ALTER TABLE connect_enrollment_tokens DROP COLUMN IF EXISTS token_hint;

ALTER TABLE agent_enrollment_tokens ALTER COLUMN token TYPE VARCHAR(64);
ALTER TABLE connect_enrollment_tokens ALTER COLUMN token TYPE VARCHAR(64);

ALTER TABLE agent_credentials ALTER COLUMN jwt_secret TYPE VARCHAR(128);
ALTER TABLE connect_client_credentials ALTER COLUMN jwt_secret TYPE VARCHAR(128);
