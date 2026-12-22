-- Enrollment tokens are kept as a SHA-256 digest ("sha256:<hex>") plus the
-- last four characters as a hint; the per-client JWT secrets are sealed with
-- the master key by the gateway (credential_secret_storage.go). The sealed
-- secrets and the digests are longer than the old column limits.

ALTER TABLE agent_credentials ALTER COLUMN jwt_secret TYPE TEXT;
ALTER TABLE connect_client_credentials ALTER COLUMN jwt_secret TYPE TEXT;

ALTER TABLE agent_enrollment_tokens ALTER COLUMN token TYPE TEXT;
ALTER TABLE connect_enrollment_tokens ALTER COLUMN token TYPE TEXT;

ALTER TABLE agent_enrollment_tokens ADD COLUMN IF NOT EXISTS token_hint VARCHAR(8);
ALTER TABLE connect_enrollment_tokens ADD COLUMN IF NOT EXISTS token_hint VARCHAR(8);

UPDATE agent_enrollment_tokens
SET token_hint = right(token, 4),
    token = 'sha256:' || encode(sha256(convert_to(token, 'UTF8')), 'hex')
WHERE token NOT LIKE 'sha256:%';

UPDATE connect_enrollment_tokens
SET token_hint = right(token, 4),
    token = 'sha256:' || encode(sha256(convert_to(token, 'UTF8')), 'hex')
WHERE token NOT LIKE 'sha256:%';
