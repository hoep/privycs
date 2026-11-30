ALTER TABLE wireguard_peers
    DROP COLUMN IF EXISTS endpoint_conflict_at;
