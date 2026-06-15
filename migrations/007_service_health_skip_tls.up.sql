-- 007_service_health_skip_tls.up.sql
--
-- Per-service "Skip TLS verification" toggle for health checks.
--
-- The agent health checker (cmd/agent/service_health_checker.go) probes
-- https_get services with an HTTPS client. Internal hosts frequently present
-- self-signed or internal-CA certificates that fail Go's default verification,
-- so a perfectly reachable service (e.g. Proxmox on 8006) is reported
-- "unhealthy" purely because of the certificate, not the service.
--
-- Previously the only escape hatch was the global PRIVYCS_SKIP_TLS_VERIFY
-- environment variable, which disables verification for EVERY service on the
-- agent. This column makes the choice per-service: when true, the agent ORs it
-- with the env fallback so only the opted-in service skips verification while
-- all others keep strict TLS checking.
--
-- Default false preserves the existing strict behaviour for all current rows.

BEGIN;

ALTER TABLE services
    ADD COLUMN IF NOT EXISTS health_check_skip_tls boolean NOT NULL DEFAULT false;

COMMENT ON COLUMN services.health_check_skip_tls IS
    'When true, the agent skips TLS certificate verification for this service''s https_get health check (self-signed/internal-CA hosts). OR-combined with the global PRIVYCS_SKIP_TLS_VERIFY env var. Default false = strict verification.';

COMMIT;
