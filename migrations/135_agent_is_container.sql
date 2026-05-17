-- Migration 135: agent container/VM awareness
--
-- Adds is_container to agent_configurations, reported by the agent on
-- WebSocket registration via `systemd-detect-virt --container`. Containers
-- (LXC/docker/...) share the host kernel and cannot load kernel modules, so
-- the frontend VPN-software view uses this to disable the WireGuard /
-- AmneziaWG "install kernel module" option on containers. Mirrors the
-- awg_capable column added in migration 134. Default false = host/VM
-- (safe default; byte-identical to pre-migration behaviour).

BEGIN;

ALTER TABLE agent_configurations
    ADD COLUMN IF NOT EXISTS is_container BOOLEAN NOT NULL DEFAULT false;

COMMENT ON COLUMN agent_configurations.is_container IS
    'Reported by the agent on WebSocket-registration via systemd-detect-virt --container. True when the agent runs inside a container (LXC/docker/...) that shares the host kernel and cannot load kernel modules. Used by the frontend to disable the WireGuard/AmneziaWG kernel-module install option on containers. Default false = host/VM.';

COMMIT;
