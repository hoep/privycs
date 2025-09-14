-- PRIVYCS 2.0 - UPSERT Patterns für WireGuard Konfiguration
-- Verhindert Duplikate und ermöglicht saubere Updates

-- ===========================================
-- WIREGUARD INTERFACE UPSERT PATTERN
-- ===========================================

-- Interface Update/Insert basierend auf (agent_id, interface_name)
INSERT INTO wireguard_interfaces (
    agent_id, 
    interface_name, 
    listen_port, 
    address, 
    private_key, 
    public_key, 
    dns_servers, 
    status, 
    created_at, 
    updated_at
) VALUES (
    $1, -- agent_id
    $2, -- interface_name  
    $3, -- listen_port
    $4, -- address
    $5, -- private_key
    $6, -- public_key
    $7, -- dns_servers
    $8, -- status
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
)
ON CONFLICT (agent_id, interface_name) 
DO UPDATE SET 
    listen_port = EXCLUDED.listen_port,
    address = EXCLUDED.address,
    private_key = EXCLUDED.private_key,
    public_key = EXCLUDED.public_key,
    dns_servers = EXCLUDED.dns_servers,
    status = EXCLUDED.status,
    updated_at = CURRENT_TIMESTAMP
RETURNING id, interface_name, status;

-- ===========================================
-- WIREGUARD PEER UPSERT PATTERN  
-- ===========================================

-- Peer Update/Insert basierend auf (interface_id, public_key)
INSERT INTO wireguard_peers (
    interface_id,
    public_key,
    peer_name,
    preshared_key,
    endpoint,
    allowed_ips,
    persistent_keepalive,
    peer_type,
    is_connected,
    created_at,
    updated_at
) VALUES (
    $1, -- interface_id
    $2, -- public_key
    $3, -- peer_name
    $4, -- preshared_key
    $5, -- endpoint
    $6, -- allowed_ips
    $7, -- persistent_keepalive
    $8, -- peer_type
    $9, -- is_connected
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
)
ON CONFLICT (interface_id, public_key)
DO UPDATE SET 
    peer_name = EXCLUDED.peer_name,
    preshared_key = EXCLUDED.preshared_key,
    endpoint = EXCLUDED.endpoint,
    allowed_ips = EXCLUDED.allowed_ips,
    persistent_keepalive = EXCLUDED.persistent_keepalive,
    peer_type = EXCLUDED.peer_type,
    is_connected = EXCLUDED.is_connected,
    updated_at = CURRENT_TIMESTAMP
RETURNING id, public_key, peer_name, is_connected;

-- ===========================================
-- BULK PEER UPDATE PATTERN
-- ===========================================

-- Für mehrere Peers gleichzeitig (z.B. Interface-weite Updates)
WITH peer_updates AS (
    SELECT 
        unnest($1::int[]) as interface_id,
        unnest($2::text[]) as public_key,
        unnest($3::text[]) as peer_name,
        unnest($4::text[]) as endpoint,
        unnest($5::text[]) as allowed_ips,
        unnest($6::boolean[]) as is_connected
)
INSERT INTO wireguard_peers (interface_id, public_key, peer_name, endpoint, allowed_ips, is_connected, updated_at)
SELECT interface_id, public_key, peer_name, endpoint, allowed_ips, is_connected, CURRENT_TIMESTAMP
FROM peer_updates
ON CONFLICT (interface_id, public_key)
DO UPDATE SET 
    peer_name = EXCLUDED.peer_name,
    endpoint = EXCLUDED.endpoint,
    allowed_ips = EXCLUDED.allowed_ips,
    is_connected = EXCLUDED.is_connected,
    updated_at = EXCLUDED.updated_at;

-- ===========================================
-- CONFIGURATION CLEANUP PATTERN
-- ===========================================

-- Entfernt verwaiste Peers (nicht mehr in der neuen Konfiguration)
DELETE FROM wireguard_peers 
WHERE interface_id = $1 
  AND public_key NOT IN (
    SELECT unnest($2::text[]) -- Array der aktuellen public_keys
  );

-- ===========================================
-- USAGE EXAMPLES
-- ===========================================

/*
BEISPIEL 1: Interface aktualisieren/erstellen
*/
-- EXECUTE upsert_interface('agent-privycs-dev', 'wg0', 51820, '10.8.0.1/24', 'priv_key', 'pub_key', '1.1.1.1,8.8.8.8', 'active');

/*  
BEISPIEL 2: Peer aktualisieren/erstellen
*/
-- EXECUTE upsert_peer(1, 'peer_public_key', 'Mobile Client', NULL, '192.168.1.100:51820', '10.8.0.2/32', 25, 'mobile', true);

/*
BEISPIEL 3: Komplette Interface-Konfiguration synchronisieren
*/
-- 1. Interface upserten
-- 2. Alle Peers des Interfaces upserten  
-- 3. Verwaiste Peers entfernen (die nicht mehr in der Config sind)

-- ===========================================
-- BENEFITS DIESER STRATEGIE
-- ===========================================

/*
✅ KEINE DUPLIKATE: Unique Constraints verhindern Doppeleinträge
✅ ATOMIC UPDATES: Transactional updates für konsistente Daten
✅ HISTORY PRESERVATION: updated_at tracking für Audit Trail
✅ BULK OPERATIONS: Effiziente Batch-Updates für große Änderungen
✅ CLEANUP: Automatische Entfernung verwaister Konfigurationen
✅ PERFORMANCE: Index-optimierte Unique Constraint Checks
*/