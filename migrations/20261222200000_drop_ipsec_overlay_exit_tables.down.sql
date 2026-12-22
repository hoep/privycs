-- Reverses 20261222200000: recreates the (empty) IPSec overlay exit tables,
-- the peer_routing_rules column and the views/functions with their IPSec-exit
-- branches, as they were on prod before the drop. Rows are not restored (there
-- were none). The gateway rebuilds unified_provider_exits at start-up from its
-- own definition.

CREATE TABLE IF NOT EXISTS ipsec_overlay_providers (
    id integer NOT NULL,
    agent_id character varying(255) NOT NULL,
    name character varying(255) NOT NULL,
    description text,
    provider_type character varying(50) DEFAULT 'custom'::character varying,
    auth_type character varying(50) DEFAULT 'certificate'::character varying NOT NULL,
    ca_certificate text,
    client_certificate text,
    client_key_encrypted text,
    psk_encrypted text,
    eap_username character varying(255),
    eap_password_encrypted text,
    default_ike_proposals character varying(500),
    default_esp_proposals character varying(500),
    default_port integer DEFAULT 500,
    default_nat_port integer DEFAULT 4500,
    server_id_pattern character varying(255),
    enabled boolean DEFAULT true,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    created_by character varying(255),
    auth_method character varying(50),
    username_encrypted text,
    ike_proposals character varying(500),
    esp_proposals character varying(500),
    password_encrypted text,
    certificate_encrypted text,
    private_key_encrypted text,
    CONSTRAINT ipsec_overlay_providers_auth_type_check CHECK (((auth_type)::text = ANY ((ARRAY['certificate'::character varying, 'psk'::character varying, 'eap'::character varying, 'certificate_psk'::character varying])::text[]))),
    CONSTRAINT ipsec_overlay_providers_default_nat_port_check CHECK (((default_nat_port > 0) AND (default_nat_port <= 65535))),
    CONSTRAINT ipsec_overlay_providers_default_port_check CHECK (((default_port > 0) AND (default_port <= 65535))),
    CONSTRAINT ipsec_overlay_providers_provider_type_check CHECK (((provider_type)::text = ANY ((ARRAY['mullvad'::character varying, 'nordvpn'::character varying, 'protonvpn'::character varying, 'expressvpn'::character varying, 'surfshark'::character varying, 'custom'::character varying])::text[])))
);
CREATE SEQUENCE IF NOT EXISTS ipsec_overlay_providers_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE ipsec_overlay_providers_id_seq OWNED BY ipsec_overlay_providers.id;
ALTER TABLE ONLY ipsec_overlay_providers ALTER COLUMN id SET DEFAULT nextval('ipsec_overlay_providers_id_seq'::regclass);
ALTER TABLE ONLY ipsec_overlay_providers ADD CONSTRAINT ipsec_overlay_providers_pkey PRIMARY KEY (id);
ALTER TABLE ONLY ipsec_overlay_providers ADD CONSTRAINT ipsec_provider_agent_name_unique UNIQUE (agent_id, name);
CREATE INDEX IF NOT EXISTS idx_ipsec_provider_agent ON ipsec_overlay_providers USING btree (agent_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_provider_enabled ON ipsec_overlay_providers USING btree (agent_id, enabled) WHERE (enabled = true);
CREATE INDEX IF NOT EXISTS idx_ipsec_provider_type ON ipsec_overlay_providers USING btree (provider_type);
CREATE TRIGGER trigger_ipsec_provider_updated_at BEFORE UPDATE ON ipsec_overlay_providers FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();
COMMENT ON TABLE ipsec_overlay_providers IS 'IPSec overlay providers (commercial VPN services)';

CREATE TABLE IF NOT EXISTS ipsec_overlay_exits (
    id integer NOT NULL,
    provider_id integer NOT NULL,
    exit_name character varying(255) NOT NULL,
    description text,
    server_hostname character varying(255) NOT NULL,
    server_ip character varying(45),
    server_port integer DEFAULT 500,
    server_id character varying(255),
    country_code character varying(2),
    country_name character varying(255),
    city character varying(255),
    region character varying(255),
    latitude numeric(10,7),
    longitude numeric(11,7),
    network_namespace character varying(255),
    veth_host character varying(20),
    veth_namespace character varying(20),
    veth_subnet cidr,
    tunnel_ip character varying(45),
    is_active boolean DEFAULT false,
    health_status character varying(20) DEFAULT 'unknown'::character varying,
    latency_ms integer,
    last_health_check timestamp with time zone,
    consecutive_failures integer DEFAULT 0,
    last_connected_at timestamp with time zone,
    last_error text,
    bytes_received bigint DEFAULT 0,
    bytes_sent bigint DEFAULT 0,
    packets_received bigint DEFAULT 0,
    packets_sent bigint DEFAULT 0,
    weight integer DEFAULT 100,
    max_connections integer DEFAULT 1000,
    current_connections integer DEFAULT 0,
    psk_encrypted text,
    eap_password_encrypted text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    remote_id character varying(255),
    local_ts text[],
    remote_ts text[],
    veth_host_ip character varying(45),
    veth_ns_ip character varying(45),
    interface_id integer,
    geo_country_code character(2),
    geo_updated_at timestamp with time zone,
    CONSTRAINT ipsec_overlay_exits_health_status_check CHECK (((health_status)::text = ANY ((ARRAY['healthy'::character varying, 'degraded'::character varying, 'unhealthy'::character varying, 'offline'::character varying, 'unknown'::character varying, 'inactive'::character varying])::text[]))),
    CONSTRAINT ipsec_overlay_exits_server_port_check CHECK (((server_port > 0) AND (server_port <= 65535))),
    CONSTRAINT ipsec_overlay_exits_weight_check CHECK (((weight >= 0) AND (weight <= 1000)))
);
CREATE SEQUENCE IF NOT EXISTS ipsec_overlay_exits_id_seq AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE ipsec_overlay_exits_id_seq OWNED BY ipsec_overlay_exits.id;
ALTER TABLE ONLY ipsec_overlay_exits ALTER COLUMN id SET DEFAULT nextval('ipsec_overlay_exits_id_seq'::regclass);
ALTER TABLE ONLY ipsec_overlay_exits ADD CONSTRAINT ipsec_overlay_exits_pkey PRIMARY KEY (id);
ALTER TABLE ONLY ipsec_overlay_exits ADD CONSTRAINT ipsec_exit_provider_name_unique UNIQUE (provider_id, exit_name);
ALTER TABLE ONLY ipsec_overlay_exits ADD CONSTRAINT ipsec_overlay_exits_interface_id_fkey FOREIGN KEY (interface_id) REFERENCES ipsec_interfaces(id) ON DELETE SET NULL;
ALTER TABLE ONLY ipsec_overlay_exits ADD CONSTRAINT ipsec_overlay_exits_provider_id_fkey FOREIGN KEY (provider_id) REFERENCES ipsec_overlay_providers(id) ON DELETE CASCADE;
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_active ON ipsec_overlay_exits USING btree (provider_id, is_active) WHERE (is_active = true);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_country ON ipsec_overlay_exits USING btree (country_code);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_health ON ipsec_overlay_exits USING btree (health_status);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_latency ON ipsec_overlay_exits USING btree (latency_ms) WHERE ((is_active = true) AND (latency_ms IS NOT NULL));
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_namespace ON ipsec_overlay_exits USING btree (network_namespace) WHERE (network_namespace IS NOT NULL);
CREATE INDEX IF NOT EXISTS idx_ipsec_exit_provider ON ipsec_overlay_exits USING btree (provider_id);
CREATE INDEX IF NOT EXISTS idx_ipsec_exits_interface_id ON ipsec_overlay_exits USING btree (interface_id) WHERE (interface_id IS NOT NULL);
CREATE TRIGGER trigger_ipsec_exit_updated_at BEFORE UPDATE ON ipsec_overlay_exits FOR EACH ROW EXECUTE FUNCTION update_ipsec_updated_at();
COMMENT ON TABLE ipsec_overlay_exits IS 'IPSec overlay exit points (provider server endpoints)';

ALTER TABLE ipsec_control_events
    ADD CONSTRAINT ipsec_control_events_exit_id_fkey FOREIGN KEY (exit_id) REFERENCES ipsec_overlay_exits(id) ON DELETE SET NULL;

-- The column is appended at the end of peer_routing_rules (it was the last
-- column before the drop as well).
ALTER TABLE peer_routing_rules ADD COLUMN IF NOT EXISTS ipsec_overlay_exit_id integer;
ALTER TABLE peer_routing_rules
    ADD CONSTRAINT peer_routing_rules_ipsec_exit_fkey FOREIGN KEY (ipsec_overlay_exit_id) REFERENCES ipsec_overlay_exits(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_peer_routing_rules_ipsec_exit ON peer_routing_rules USING btree (ipsec_overlay_exit_id) WHERE (ipsec_overlay_exit_id IS NOT NULL);
COMMENT ON COLUMN peer_routing_rules.ipsec_overlay_exit_id IS 'IPSec overlay exit to route traffic through';

CREATE OR REPLACE VIEW unified_client_routing_rules AS
SELECT 'wireguard'::character varying(20) AS client_protocol,
    r.peer_id AS client_id,
    p.peer_name AS client_name,
    p.allowed_ips AS client_network,
    i.agent_id,
    i.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
        CASE
            WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'::text
            WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'::text
            WHEN r.ipsec_overlay_exit_id IS NOT NULL THEN 'ipsec'::text
            ELSE NULL::text
        END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id, r.ipsec_overlay_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
   FROM peer_routing_rules r
     JOIN wireguard_peers p ON r.peer_id = p.id
     JOIN wireguard_interfaces i ON p.interface_id = i.id
  WHERE r.peer_id IS NOT NULL AND (r.client_protocol::text = 'wireguard'::text OR r.client_protocol IS NULL)
UNION ALL
 SELECT 'openvpn'::character varying(20) AS client_protocol,
    r.openvpn_client_id AS client_id,
    c.client_name,
    c.assigned_ip::text AS client_network,
    oi.agent_id,
    oi.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
        CASE
            WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'::text
            WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'::text
            WHEN r.ipsec_overlay_exit_id IS NOT NULL THEN 'ipsec'::text
            ELSE NULL::text
        END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id, r.ipsec_overlay_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
   FROM peer_routing_rules r
     JOIN openvpn_clients c ON r.openvpn_client_id = c.id
     JOIN openvpn_interfaces oi ON c.interface_id = oi.id
  WHERE r.openvpn_client_id IS NOT NULL AND r.client_protocol::text = 'openvpn'::text
UNION ALL
 SELECT 'ipsec'::character varying(20) AS client_protocol,
    r.ipsec_connection_id AS client_id,
    ic.connection_name AS client_name,
    ic.virtual_ip AS client_network,
    ii.agent_id,
    ii.interface_name AS client_interface_name,
    r.routing_policy,
    r.protocol_preference,
        CASE
            WHEN r.routing_provider_peer_id IS NOT NULL THEN 'wireguard'::text
            WHEN r.openvpn_exit_id IS NOT NULL THEN 'openvpn'::text
            WHEN r.ipsec_overlay_exit_id IS NOT NULL THEN 'ipsec'::text
            ELSE NULL::text
        END AS exit_protocol,
    COALESCE(r.routing_provider_peer_id, r.openvpn_exit_id, r.ipsec_overlay_exit_id) AS exit_id,
    r.round_robin_region,
    r.round_robin_interval_seconds,
    r.enabled,
    r.created_at,
    r.updated_at
   FROM peer_routing_rules r
     JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
     JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
  WHERE r.ipsec_connection_id IS NOT NULL AND r.client_protocol::text = 'ipsec'::text;

CREATE OR REPLACE FUNCTION public.get_client_routing_assignment(p_client_id integer, p_client_protocol character varying)
 RETURNS TABLE(exit_protocol character varying, exit_id integer, exit_name character varying, routing_policy character varying, namespace character varying, veth_host character varying, veth_ns character varying)
 LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    SELECT
        r.exit_protocol,
        r.exit_id,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.peer_name
            WHEN r.exit_protocol = 'openvpn' THEN oe.exit_name
            WHEN r.exit_protocol = 'ipsec' THEN ie.exit_name
            ELSE NULL::VARCHAR(255)
        END AS exit_name,
        r.routing_policy,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.network_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.network_namespace
            WHEN r.exit_protocol = 'ipsec' THEN ie.network_namespace
            ELSE NULL::VARCHAR(255)
        END AS namespace,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_host
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_host
            WHEN r.exit_protocol = 'ipsec' THEN ie.veth_host
            ELSE NULL::VARCHAR(20)
        END AS veth_host,
        CASE
            WHEN r.exit_protocol = 'wireguard' THEN wp.veth_namespace
            WHEN r.exit_protocol = 'openvpn' THEN oe.veth_namespace
            WHEN r.exit_protocol = 'ipsec' THEN ie.veth_namespace
            ELSE NULL::VARCHAR(20)
        END AS veth_ns
    FROM unified_client_routing_rules r
    LEFT JOIN wireguard_peers wp ON r.exit_protocol = 'wireguard' AND r.exit_id = wp.id
    LEFT JOIN openvpn_overlay_exits oe ON r.exit_protocol = 'openvpn' AND r.exit_id = oe.id
    LEFT JOIN ipsec_overlay_exits ie ON r.exit_protocol = 'ipsec' AND r.exit_id = ie.id
    WHERE r.client_id = p_client_id
      AND r.client_protocol = p_client_protocol
      AND r.enabled = true
    LIMIT 1;
END;
$function$;

CREATE OR REPLACE FUNCTION public.find_clients_on_unhealthy_exits()
 RETURNS TABLE(client_protocol character varying, client_id integer, client_name character varying, agent_id character varying, current_exit_protocol character varying, current_exit_id integer, current_exit_name character varying, routing_policy character varying, protocol_preference character varying)
 LANGUAGE plpgsql
AS $function$
BEGIN
    RETURN QUERY
    -- WireGuard clients on unhealthy WireGuard exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- WireGuard clients on unhealthy OpenVPN exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- OpenVPN clients on unhealthy WireGuard exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- OpenVPN clients on unhealthy OpenVPN exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- IPSec clients on unhealthy WireGuard exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'wireguard'::VARCHAR(20) AS current_exit_protocol,
        r.routing_provider_peer_id AS current_exit_id,
        ep.peer_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN wireguard_peers ep ON r.routing_provider_peer_id = ep.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.routing_provider_peer_id IS NOT NULL
      AND (ep.health_status = 'unhealthy' OR ep.is_connected = false)

    UNION ALL

    -- IPSec clients on unhealthy OpenVPN exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'openvpn'::VARCHAR(20) AS current_exit_protocol,
        r.openvpn_exit_id AS current_exit_id,
        oe.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN openvpn_overlay_exits oe ON r.openvpn_exit_id = oe.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.openvpn_exit_id IS NOT NULL
      AND (oe.health_status = 'unhealthy' OR oe.is_active = false)

    UNION ALL

    -- IPSec clients on unhealthy IPSec exits
    SELECT
        'ipsec'::VARCHAR(20) AS client_protocol,
        r.ipsec_connection_id AS client_id,
        ic.connection_name AS client_name,
        ii.agent_id,
        'ipsec'::VARCHAR(20) AS current_exit_protocol,
        r.ipsec_overlay_exit_id AS current_exit_id,
        ie.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN ipsec_connections ic ON r.ipsec_connection_id = ic.id
    JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
    JOIN ipsec_overlay_exits ie ON r.ipsec_overlay_exit_id = ie.id
    WHERE r.enabled = true
      AND r.client_protocol = 'ipsec'
      AND r.ipsec_overlay_exit_id IS NOT NULL
      AND (ie.health_status = 'unhealthy' OR ie.is_active = false)

    UNION ALL

    -- WireGuard clients on unhealthy IPSec exits
    SELECT
        'wireguard'::VARCHAR(20) AS client_protocol,
        r.peer_id AS client_id,
        p.peer_name AS client_name,
        i.agent_id,
        'ipsec'::VARCHAR(20) AS current_exit_protocol,
        r.ipsec_overlay_exit_id AS current_exit_id,
        ie.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN wireguard_peers p ON r.peer_id = p.id
    JOIN wireguard_interfaces i ON p.interface_id = i.id
    JOIN ipsec_overlay_exits ie ON r.ipsec_overlay_exit_id = ie.id
    WHERE r.enabled = true
      AND r.ipsec_overlay_exit_id IS NOT NULL
      AND (ie.health_status = 'unhealthy' OR ie.is_active = false)

    UNION ALL

    -- OpenVPN clients on unhealthy IPSec exits
    SELECT
        'openvpn'::VARCHAR(20) AS client_protocol,
        r.openvpn_client_id AS client_id,
        c.client_name,
        oi.agent_id,
        'ipsec'::VARCHAR(20) AS current_exit_protocol,
        r.ipsec_overlay_exit_id AS current_exit_id,
        ie.exit_name AS current_exit_name,
        r.routing_policy,
        r.protocol_preference
    FROM peer_routing_rules r
    JOIN openvpn_clients c ON r.openvpn_client_id = c.id
    JOIN openvpn_interfaces oi ON c.interface_id = oi.id
    JOIN ipsec_overlay_exits ie ON r.ipsec_overlay_exit_id = ie.id
    WHERE r.enabled = true
      AND r.client_protocol = 'openvpn'
      AND r.ipsec_overlay_exit_id IS NOT NULL
      AND (ie.health_status = 'unhealthy' OR ie.is_active = false);
END;
$function$;

CREATE OR REPLACE VIEW unified_provider_exits AS
SELECT 'wireguard'::character varying(20) AS exit_vpn_type,
    p.id::character varying(36) AS exit_id,
    p.peer_name AS exit_name,
    COALESCE(p.provider_country_code, p.country_code) AS country_code,
    p.provider_city AS city,
    p.endpoint,
    p.health_status,
    p.latency_ms::integer AS latency_ms,
    p.interface_id AS direct_interface_id,
    'wireguard'::character varying(20) AS direct_interface_type,
    wi.interface_name AS direct_interface_name,
    wi.agent_id AS direct_agent_id,
    p.network_namespace,
    COALESCE(p.dns_only, false) AS dns_only,
    p.created_at,
    p.updated_at,
    NULLIF(TRIM(BOTH FROM p.geo_country_code), ''::text) AS geo_country_code
   FROM wireguard_peers p
     JOIN wireguard_interfaces wi ON p.interface_id = wi.id
  WHERE wi.interface_role::text = 'overlay_providers'::text
UNION ALL
 SELECT 'openvpn'::character varying(20) AS exit_vpn_type,
    oe.id::character varying(36) AS exit_id,
    oe.exit_name,
    oe.country_code,
    oe.city,
    concat(oe.server_hostname, ':', oe.port) AS endpoint,
    oe.health_status,
    oe.latency_ms,
    COALESCE(oe.interface_id, oi_fallback.id) AS direct_interface_id,
    'openvpn'::character varying(20) AS direct_interface_type,
    COALESCE(oi.interface_name, oi_fallback.interface_name) AS direct_interface_name,
    COALESCE(oi.agent_id, oi_fallback.agent_id) AS direct_agent_id,
    oe.network_namespace,
    COALESCE(oe.dns_only, false) AS dns_only,
    oe.created_at,
    oe.updated_at,
    NULLIF(TRIM(BOTH FROM oe.geo_country_code), ''::text) AS geo_country_code
   FROM openvpn_overlay_exits oe
     LEFT JOIN openvpn_interfaces oi ON oe.interface_id = oi.id
     LEFT JOIN openvpn_overlay_providers op ON oe.provider_id = op.id
     LEFT JOIN openvpn_interfaces oi_fallback ON op.agent_id::text = oi_fallback.agent_id::text AND oi_fallback.interface_role::text = 'overlay_providers'::text AND oe.interface_id IS NULL
UNION ALL
 SELECT 'ipsec'::character varying(20) AS exit_vpn_type,
    ie.id::character varying(36) AS exit_id,
    ie.exit_name,
    ie.country_code,
    ie.city,
    concat(ie.server_hostname, ':', ie.server_port) AS endpoint,
    ie.health_status,
    ie.latency_ms,
    COALESCE(ie.interface_id, ii_fallback.id) AS direct_interface_id,
    'ipsec'::character varying(20) AS direct_interface_type,
    COALESCE(ii.interface_name, ii_fallback.interface_name) AS direct_interface_name,
    COALESCE(ii.agent_id, ii_fallback.agent_id) AS direct_agent_id,
    ie.network_namespace,
    false AS dns_only,
    ie.created_at,
    ie.updated_at,
    NULLIF(TRIM(BOTH FROM ie.geo_country_code), ''::text) AS geo_country_code
   FROM ipsec_overlay_exits ie
     LEFT JOIN ipsec_interfaces ii ON ie.interface_id = ii.id
     LEFT JOIN ipsec_overlay_providers ip ON ie.provider_id = ip.id
     LEFT JOIN ipsec_interfaces ii_fallback ON ip.agent_id::text = ii_fallback.agent_id::text AND ii_fallback.interface_role::text = 'overlay_providers'::text;
