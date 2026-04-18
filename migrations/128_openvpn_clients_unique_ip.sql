-- Migration 128: UNIQUE constraint on openvpn_clients.(interface_id, assigned_ip)
-- and openvpn_clients.(interface_id, assigned_ip_ipv6).
--
-- Background: up to v0.8.1.126 only (interface_id, client_name) was UNIQUE.
-- The Create + Update REST handlers accepted any user-supplied assigned_ip
-- and wrote it to the row without any collision check -- two different
-- clients on the same interface could end up with the same ifconfig-push IP
-- in their CCDs, kicking each other off the static lease and making OpenVPN
-- routing flap. Handler-level validation was added in the same release;
-- this migration adds the DB-level guard as defense in depth so that even
-- direct SQL paths (future migrations, debugging scripts, imports) cannot
-- re-introduce duplicates.
--
-- Pre-flight: fail fast with a clear message if duplicates already exist.
-- In that case the operator must resolve them (free up one of the IPs)
-- before this migration can apply. Intentionally NOT an automatic fixup
-- because picking which of two colliding clients loses its IP is an
-- operator decision, not a script's.

DO $$
DECLARE
    dup_count INTEGER;
    dup_ipv4_msg TEXT;
    dup_ipv6_msg TEXT;
BEGIN
    -- IPv4 duplicates
    SELECT COUNT(*), string_agg(DISTINCT interface_id::text || ':' || assigned_ip::text, ', ')
    INTO dup_count, dup_ipv4_msg
    FROM (
        SELECT interface_id, assigned_ip
        FROM openvpn_clients
        WHERE assigned_ip IS NOT NULL
        GROUP BY interface_id, assigned_ip
        HAVING COUNT(*) > 1
    ) d;

    IF dup_count > 0 THEN
        RAISE EXCEPTION
            'Migration 128 aborted: % duplicate (interface_id, assigned_ip) combinations exist in openvpn_clients: %. Resolve them (reassign one of the clients to a free IP) before re-running.',
            dup_count, dup_ipv4_msg;
    END IF;

    -- IPv6 duplicates
    SELECT COUNT(*), string_agg(DISTINCT interface_id::text || ':' || assigned_ip_ipv6::text, ', ')
    INTO dup_count, dup_ipv6_msg
    FROM (
        SELECT interface_id, assigned_ip_ipv6
        FROM openvpn_clients
        WHERE assigned_ip_ipv6 IS NOT NULL
        GROUP BY interface_id, assigned_ip_ipv6
        HAVING COUNT(*) > 1
    ) d;

    IF dup_count > 0 THEN
        RAISE EXCEPTION
            'Migration 128 aborted: % duplicate (interface_id, assigned_ip_ipv6) combinations exist in openvpn_clients: %. Resolve them before re-running.',
            dup_count, dup_ipv6_msg;
    END IF;
END$$;

-- Add the constraints. Partial unique indexes so that NULL IPs do not collide
-- (standard pattern: many clients may legitimately have no static IP and
-- receive one dynamically from ifconfig-pool at connect time).
CREATE UNIQUE INDEX IF NOT EXISTS openvpn_clients_interface_ip_unique
    ON openvpn_clients (interface_id, assigned_ip)
    WHERE assigned_ip IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS openvpn_clients_interface_ipv6_unique
    ON openvpn_clients (interface_id, assigned_ip_ipv6)
    WHERE assigned_ip_ipv6 IS NOT NULL;
