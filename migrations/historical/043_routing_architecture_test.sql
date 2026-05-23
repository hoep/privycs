-- Test Script: 043_routing_architecture_test.sql
-- Description: Validates routing architecture schema with comprehensive sample data
-- Author: Privycs Network Team
-- Date: 2025-10-23
-- Usage: Run after 043_routing_architecture.sql migration

-- ============================================================================
-- TEST DATA SETUP
-- ============================================================================

BEGIN;

-- ============================================================================
-- TEST 1: NETWORK CATALOG POPULATION
-- ============================================================================

-- Insert sample networks
INSERT INTO networks (network_name, network_cidr, network_type, location, description, tags) VALUES
    -- Datacenter networks
    ('HQ-Datacenter-LAN', '10.0.0.0/16', 'datacenter', 'New York HQ', 'Primary datacenter LAN network', ARRAY['datacenter', 'critical', 'hq']),
    ('HQ-Management-Subnet', '10.0.1.0/24', 'management', 'New York HQ', 'Management subnet for infrastructure devices', ARRAY['datacenter', 'management', 'restricted']),
    ('HQ-DMZ-Subnet', '10.0.10.0/24', 'dmz', 'New York HQ', 'DMZ subnet for public-facing services', ARRAY['datacenter', 'dmz', 'public']),

    -- Office networks
    ('Office-London-LAN', '192.168.10.0/24', 'office', 'London Office', 'London office local network', ARRAY['office', 'europe', 'lan']),
    ('Office-Tokyo-LAN', '192.168.20.0/24', 'office', 'Tokyo Office', 'Tokyo office local network', ARRAY['office', 'asia', 'lan']),
    ('Office-SaoPaulo-LAN', '192.168.30.0/24', 'remote_office', 'Sao Paulo Office', 'Sao Paulo remote office network', ARRAY['office', 'south-america', 'remote']),

    -- Cloud VPC networks
    ('AWS-VPC-Production', '172.16.0.0/16', 'cloud_vpc', 'AWS us-east-1', 'AWS production VPC', ARRAY['cloud', 'aws', 'production', 'critical']),
    ('AWS-VPC-Development', '172.17.0.0/16', 'cloud_vpc', 'AWS us-west-2', 'AWS development VPC', ARRAY['cloud', 'aws', 'development', 'non-critical']),
    ('Azure-VNet-Production', '172.18.0.0/16', 'cloud_vpc', 'Azure westeurope', 'Azure production virtual network', ARRAY['cloud', 'azure', 'production', 'critical']),

    -- VPN subnets
    ('VPN-Subnet-WireGuard', '10.8.0.0/24', 'vpn_subnet', 'Global', 'WireGuard VPN tunnel subnet', ARRAY['vpn', 'wireguard', 'secure']),
    ('VPN-Subnet-OpenVPN', '10.9.0.0/24', 'vpn_subnet', 'Global', 'OpenVPN tunnel subnet', ARRAY['vpn', 'openvpn', 'secure']),

    -- Customer and partner networks
    ('Customer-Acme-Corp', '192.168.100.0/24', 'customer_network', 'External', 'Acme Corporation customer network', ARRAY['customer', 'external', 'trusted']),
    ('Partner-TechVendor', '192.168.200.0/24', 'partner_network', 'External', 'Tech vendor partner network', ARRAY['partner', 'external', 'trusted']);

-- ============================================================================
-- TEST 2: ROUTE TEMPLATES WITH NETWORK REFERENCES
-- ============================================================================

-- Route templates using network catalog
INSERT INTO route_templates (template_name, description, destination_network_id, gateway, metric, routing_table_id, tags) VALUES
    -- Routes to datacenter
    (
        'Route-to-HQ-Datacenter',
        'Route traffic to HQ datacenter LAN',
        (SELECT id FROM networks WHERE network_name = 'HQ-Datacenter-LAN'),
        '10.100.1.1',
        100,
        254,
        ARRAY['datacenter', 'core', 'critical']
    ),
    (
        'Route-to-HQ-Management',
        'Route traffic to HQ management subnet',
        (SELECT id FROM networks WHERE network_name = 'HQ-Management-Subnet'),
        '10.100.1.1',
        50,
        254,
        ARRAY['management', 'restricted', 'high-priority']
    ),

    -- Routes to offices
    (
        'Route-to-London-Office',
        'Route traffic to London office LAN',
        (SELECT id FROM networks WHERE network_name = 'Office-London-LAN'),
        '10.100.2.1',
        200,
        254,
        ARRAY['office', 'europe', 'lan']
    ),
    (
        'Route-to-Tokyo-Office',
        'Route traffic to Tokyo office LAN',
        (SELECT id FROM networks WHERE network_name = 'Office-Tokyo-LAN'),
        '10.100.3.1',
        200,
        254,
        ARRAY['office', 'asia', 'lan']
    ),

    -- Routes to cloud VPCs
    (
        'Route-to-AWS-Production',
        'Route traffic to AWS production VPC',
        (SELECT id FROM networks WHERE network_name = 'AWS-VPC-Production'),
        '172.31.1.1',
        100,
        254,
        ARRAY['cloud', 'aws', 'production', 'critical']
    ),
    (
        'Route-to-Azure-Production',
        'Route traffic to Azure production VNet',
        (SELECT id FROM networks WHERE network_name = 'Azure-VNet-Production'),
        '172.31.2.1',
        100,
        254,
        ARRAY['cloud', 'azure', 'production', 'critical']
    );

-- ============================================================================
-- TEST 3: ROUTE TEMPLATES WITH CUSTOM CIDR (NOT IN CATALOG)
-- ============================================================================

-- Route templates with custom CIDR (not referencing network catalog)
INSERT INTO route_templates (template_name, description, destination_cidr, gateway, metric, routing_table_id, tags) VALUES
    (
        'Route-to-Internet-Default',
        'Default internet gateway route',
        '0.0.0.0/0',
        '10.100.0.1',
        1000,
        254,
        ARRAY['internet', 'default', 'low-priority']
    ),
    (
        'Route-to-Legacy-System',
        'Route to legacy system not in catalog',
        '192.168.99.0/24',
        '10.100.5.1',
        300,
        254,
        ARRAY['legacy', 'deprecated', 'temporary']
    );

-- ============================================================================
-- TEST 4: ROUTE TEMPLATES WITH ADVANCED FEATURES
-- ============================================================================

-- Route template with failover and health check
INSERT INTO route_templates (
    template_name,
    description,
    destination_network_id,
    gateway,
    metric,
    routing_table_id,
    failover_enabled,
    failover_gateway,
    health_check_enabled,
    health_check_interval,
    health_check_timeout,
    tags
) VALUES (
    'Route-to-HQ-Datacenter-HA',
    'High availability route to HQ datacenter with failover',
    (SELECT id FROM networks WHERE network_name = 'HQ-Datacenter-LAN'),
    '10.100.1.1',
    100,
    254,
    TRUE,
    '10.100.1.2',
    TRUE,
    30,
    5,
    ARRAY['datacenter', 'high-availability', 'critical', 'monitored']
);

-- ============================================================================
-- TEST 5: POLICY-BASED ROUTING (CUSTOM ROUTING TABLES)
-- ============================================================================

-- Route templates using custom routing tables for policy-based routing
INSERT INTO route_templates (template_name, description, destination_cidr, gateway, metric, routing_table_id, tags) VALUES
    (
        'PBR-Customer-Traffic-Table100',
        'Policy-based route for customer traffic isolation',
        '0.0.0.0/0',
        '10.100.10.1',
        100,
        100,
        ARRAY['pbr', 'customer', 'isolated', 'table-100']
    ),
    (
        'PBR-Management-Traffic-Table101',
        'Policy-based route for management traffic priority',
        '0.0.0.0/0',
        '10.100.11.1',
        50,
        101,
        ARRAY['pbr', 'management', 'priority', 'table-101']
    );

-- ============================================================================
-- TEST 6: AGENT GROUPS (default groups already created by migration)
-- ============================================================================

-- Add custom agent groups
INSERT INTO agent_groups (group_name, description, tags) VALUES
    ('Europe-Region', 'All agents in European region', ARRAY['region:europe', 'geographic']),
    ('Asia-Region', 'All agents in Asian region', ARRAY['region:asia', 'geographic']),
    ('Americas-Region', 'All agents in Americas region', ARRAY['region:americas', 'geographic']),
    ('Cloud-Agents', 'Agents running in cloud infrastructure', ARRAY['cloud', 'aws', 'azure', 'gcp']),
    ('On-Premise-Agents', 'Agents running on-premise', ARRAY['on-premise', 'datacenter', 'office']);

-- ============================================================================
-- TEST 7: AGENT GROUP MEMBERSHIPS (requires actual agent_ids from system)
-- ============================================================================

-- Note: These are test agent IDs - replace with actual agent_id values from agent_configurations table
-- For testing purposes, we'll use mock agent IDs

-- Add mock agents to groups
INSERT INTO agent_group_members (agent_group_id, agent_id) VALUES
    -- Production group
    ((SELECT id FROM agent_groups WHERE group_name = 'Production'), 'agent-prod-001'),
    ((SELECT id FROM agent_groups WHERE group_name = 'Production'), 'agent-prod-002'),
    ((SELECT id FROM agent_groups WHERE group_name = 'Production'), 'agent-prod-003'),

    -- Development group
    ((SELECT id FROM agent_groups WHERE group_name = 'Development'), 'agent-dev-001'),
    ((SELECT id FROM agent_groups WHERE group_name = 'Development'), 'agent-dev-002'),

    -- Testing group
    ((SELECT id FROM agent_groups WHERE group_name = 'Testing'), 'agent-test-001'),

    -- Europe region
    ((SELECT id FROM agent_groups WHERE group_name = 'Europe-Region'), 'agent-prod-001'),
    ((SELECT id FROM agent_groups WHERE group_name = 'Europe-Region'), 'agent-dev-001'),

    -- Asia region
    ((SELECT id FROM agent_groups WHERE group_name = 'Asia-Region'), 'agent-prod-002'),

    -- Cloud agents
    ((SELECT id FROM agent_groups WHERE group_name = 'Cloud-Agents'), 'agent-prod-003'),
    ((SELECT id FROM agent_groups WHERE group_name = 'Cloud-Agents'), 'agent-dev-002');

-- ============================================================================
-- TEST 8: ROUTE ASSIGNMENTS TO INDIVIDUAL AGENTS
-- ============================================================================

-- Assign routes to individual agents
INSERT INTO route_assignments (route_template_id, target_type, agent_id, enabled) VALUES
    -- Production agent 1 gets HQ datacenter route
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-HQ-Datacenter'),
        'agent',
        'agent-prod-001',
        TRUE
    ),
    -- Production agent 1 gets AWS production route
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-AWS-Production'),
        'agent',
        'agent-prod-001',
        TRUE
    ),
    -- Development agent 1 gets HQ datacenter route
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-HQ-Datacenter'),
        'agent',
        'agent-dev-001',
        TRUE
    );

-- ============================================================================
-- TEST 9: ROUTE ASSIGNMENTS TO AGENT GROUPS
-- ============================================================================

-- Assign routes to entire agent groups
INSERT INTO route_assignments (route_template_id, target_type, agent_group_id, enabled) VALUES
    -- All production agents get internet default route
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-Internet-Default'),
        'agent_group',
        (SELECT id FROM agent_groups WHERE group_name = 'Production'),
        TRUE
    ),
    -- All Europe region agents get London office route
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-London-Office'),
        'agent_group',
        (SELECT id FROM agent_groups WHERE group_name = 'Europe-Region'),
        TRUE
    ),
    -- All Asia region agents get Tokyo office route
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-Tokyo-Office'),
        'agent_group',
        (SELECT id FROM agent_groups WHERE group_name = 'Asia-Region'),
        TRUE
    ),
    -- All cloud agents get HA route with failover
    (
        (SELECT id FROM route_templates WHERE template_name = 'Route-to-HQ-Datacenter-HA'),
        'agent_group',
        (SELECT id FROM agent_groups WHERE group_name = 'Cloud-Agents'),
        TRUE
    );

-- ============================================================================
-- TEST 10: ROUTE ASSIGNMENTS WITH OVERRIDES
-- ============================================================================

-- Assign routes with per-assignment overrides
INSERT INTO route_assignments (
    route_template_id,
    target_type,
    agent_id,
    override_gateway,
    override_metric,
    override_interface,
    enabled
) VALUES (
    -- Override gateway and metric for specific agent
    (SELECT id FROM route_templates WHERE template_name = 'Route-to-HQ-Datacenter'),
    'agent',
    'agent-prod-002',
    '10.100.1.10',  -- Custom gateway
    50,              -- Higher priority metric
    'wg0',          -- Specific interface
    TRUE
);

-- ============================================================================
-- VERIFICATION QUERIES
-- ============================================================================

-- Test 1: Verify network catalog population
SELECT
    'Network Catalog Test' AS test_name,
    COUNT(*) AS total_networks,
    COUNT(*) FILTER (WHERE is_active = TRUE) AS active_networks,
    COUNT(DISTINCT network_type) AS network_types
FROM networks;

-- Test 2: Verify route templates
SELECT
    'Route Templates Test' AS test_name,
    COUNT(*) AS total_templates,
    COUNT(*) FILTER (WHERE destination_network_id IS NOT NULL) AS templates_with_network_ref,
    COUNT(*) FILTER (WHERE destination_cidr IS NOT NULL) AS templates_with_custom_cidr,
    COUNT(*) FILTER (WHERE failover_enabled = TRUE) AS templates_with_failover
FROM route_templates;

-- Test 3: Verify agent groups
SELECT
    'Agent Groups Test' AS test_name,
    COUNT(*) AS total_groups,
    COUNT(*) FILTER (WHERE is_active = TRUE) AS active_groups
FROM agent_groups;

-- Test 4: Verify agent group memberships
SELECT
    'Agent Group Memberships Test' AS test_name,
    COUNT(*) AS total_memberships,
    COUNT(DISTINCT agent_id) AS unique_agents,
    COUNT(DISTINCT agent_group_id) AS groups_with_members
FROM agent_group_members;

-- Test 5: Verify route assignments
SELECT
    'Route Assignments Test' AS test_name,
    COUNT(*) AS total_assignments,
    COUNT(*) FILTER (WHERE target_type = 'agent') AS agent_assignments,
    COUNT(*) FILTER (WHERE target_type = 'agent_group') AS group_assignments,
    COUNT(*) FILTER (WHERE enabled = TRUE) AS enabled_assignments,
    COUNT(*) FILTER (WHERE override_gateway IS NOT NULL) AS assignments_with_overrides
FROM route_assignments;

-- Test 6: Verify materialized view expansion
SELECT
    'Agent Routes Expanded View Test' AS test_name,
    COUNT(*) AS total_expanded_routes,
    COUNT(DISTINCT agent_id) AS agents_with_routes,
    COUNT(DISTINCT route_template_id) AS templates_in_use
FROM agent_routes_expanded;

-- Test 7: Sample expanded routes for specific agent
SELECT
    'Sample Expanded Routes for agent-prod-001' AS test_name,
    agent_id,
    template_name,
    destination_cidr,
    gateway,
    metric,
    interface_name,
    target_type,
    assignment_enabled
FROM agent_routes_expanded
WHERE agent_id = 'agent-prod-001'
ORDER BY metric ASC;

-- Test 8: Verify audit trail
SELECT
    'Audit Trail Test' AS test_name,
    COUNT(*) AS total_audit_records,
    COUNT(DISTINCT action) AS unique_actions,
    COUNT(*) FILTER (WHERE action = 'created') AS created_records
FROM route_assignment_history;

-- Test 9: Network catalog with usage statistics
SELECT
    n.network_name,
    n.network_cidr,
    n.network_type,
    n.location,
    COUNT(rt.id) AS templates_using_network,
    array_length(n.tags, 1) AS tag_count
FROM networks n
LEFT JOIN route_templates rt ON rt.destination_network_id = n.id
WHERE n.is_active = TRUE
GROUP BY n.id, n.network_name, n.network_cidr, n.network_type, n.location, n.tags
ORDER BY templates_using_network DESC, n.network_name;

-- Test 10: Route templates with assignment statistics
SELECT
    rt.template_name,
    COALESCE(n.network_name, rt.destination_cidr::text) AS destination,
    rt.gateway,
    rt.metric,
    rt.routing_table_id,
    COUNT(ra.id) AS total_assignments,
    COUNT(ra.id) FILTER (WHERE ra.target_type = 'agent') AS direct_agent_assignments,
    COUNT(ra.id) FILTER (WHERE ra.target_type = 'agent_group') AS group_assignments,
    COUNT(ra.id) FILTER (WHERE ra.enabled = TRUE) AS enabled_assignments
FROM route_templates rt
LEFT JOIN networks n ON n.id = rt.destination_network_id
LEFT JOIN route_assignments ra ON ra.route_template_id = rt.id
WHERE rt.is_active = TRUE
GROUP BY rt.id, rt.template_name, n.network_name, rt.destination_cidr, rt.gateway, rt.metric, rt.routing_table_id
ORDER BY total_assignments DESC, rt.template_name;

-- Test 11: Agent groups with member and assignment statistics
SELECT
    ag.group_name,
    ag.description,
    COUNT(DISTINCT agm.agent_id) AS member_count,
    COUNT(DISTINCT ra.route_template_id) AS assigned_routes
FROM agent_groups ag
LEFT JOIN agent_group_members agm ON agm.agent_group_id = ag.id
LEFT JOIN route_assignments ra ON ra.agent_group_id = ag.id AND ra.enabled = TRUE
WHERE ag.is_active = TRUE
GROUP BY ag.id, ag.group_name, ag.description
ORDER BY member_count DESC, ag.group_name;

-- Test 12: Complete route expansion for all agents
SELECT
    agent_id,
    COUNT(*) AS total_routes,
    COUNT(*) FILTER (WHERE routing_table_id = 254) AS main_table_routes,
    COUNT(*) FILTER (WHERE routing_table_id != 254) AS custom_table_routes,
    COUNT(*) FILTER (WHERE failover_enabled = TRUE) AS ha_routes,
    COUNT(*) FILTER (WHERE health_check_enabled = TRUE) AS monitored_routes
FROM agent_routes_expanded
GROUP BY agent_id
ORDER BY total_routes DESC, agent_id;

-- ============================================================================
-- PERFORMANCE TESTS
-- ============================================================================

-- Test query performance for WebSocket synchronization
EXPLAIN ANALYZE
SELECT
    route_template_id,
    template_name,
    destination_cidr,
    gateway,
    metric,
    interface_name,
    routing_table_id
FROM agent_routes_expanded
WHERE agent_id = 'agent-prod-001'
ORDER BY metric ASC;

-- Test query performance for assignment statistics
EXPLAIN ANALYZE
SELECT
    rt.template_name,
    COUNT(DISTINCT CASE
        WHEN ra.target_type = 'agent' THEN ra.agent_id
        WHEN ra.target_type = 'agent_group' THEN agm.agent_id
    END) AS total_agents_with_route
FROM route_templates rt
LEFT JOIN route_assignments ra ON ra.route_template_id = rt.id AND ra.enabled = TRUE
LEFT JOIN agent_group_members agm ON ra.target_type = 'agent_group' AND agm.agent_group_id = ra.agent_group_id
WHERE rt.is_active = TRUE
GROUP BY rt.id, rt.template_name;

COMMIT;

-- ============================================================================
-- TEST CLEANUP (optional - uncomment to remove test data)
-- ============================================================================

-- BEGIN;
-- DELETE FROM agent_group_members WHERE agent_id LIKE 'agent-%';
-- DELETE FROM route_assignments WHERE agent_id LIKE 'agent-%';
-- DELETE FROM agent_groups WHERE group_name NOT IN ('All Agents', 'Production', 'Development', 'Testing');
-- DELETE FROM route_templates;
-- DELETE FROM networks;
-- COMMIT;

-- ============================================================================
-- TEST SUMMARY
-- ============================================================================

-- Summary of test results
SELECT
    'TEST SUMMARY' AS section,
    (SELECT COUNT(*) FROM networks WHERE is_active = TRUE) AS networks_created,
    (SELECT COUNT(*) FROM route_templates WHERE is_active = TRUE) AS templates_created,
    (SELECT COUNT(*) FROM agent_groups WHERE is_active = TRUE) AS groups_created,
    (SELECT COUNT(*) FROM agent_group_members) AS memberships_created,
    (SELECT COUNT(*) FROM route_assignments WHERE enabled = TRUE) AS assignments_created,
    (SELECT COUNT(*) FROM agent_routes_expanded) AS total_expanded_routes,
    (SELECT COUNT(DISTINCT agent_id) FROM agent_routes_expanded) AS agents_with_routes;
