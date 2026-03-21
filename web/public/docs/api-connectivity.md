# Connectivity & DNS API

## Networks
`GET /api/v1/networks` (Auth) - List networks
`POST /api/v1/networks` (Admin) - Create: {"name": "string", "cidr": "10.0.0.0/24", "type": "datacenter|office|cloud_vpc|vpn_subnet|...", "location": "string", "description": "string", "vlan_id": 1-4094, "active": bool}
`PUT /api/v1/networks/{id}` (Admin)
`DELETE /api/v1/networks/{id}` (Admin)

## Network Groups
`GET/POST /api/v1/network-groups` (Auth/Admin)
`PUT/DELETE /api/v1/network-groups/{id}` (Admin)

## Domain Routing

### List Groups
`GET /api/v1/domain-routing/agents/{agentId}/groups` (Auth)

### Create Group
`POST /api/v1/domain-routing/agents/{agentId}/groups` (Admin)
Request: {"group_name": "string (required)", "description": "string", "exit_protocol": "string (required)", "exit_id": int (required), "enabled": bool, "dns_intercept_enabled": bool, "auto_resolve_enabled": bool, "conntrack_discovery_enabled": bool}

### Add Rule
`POST /api/v1/domain-routing/groups/{id}/rules` (Admin)
Request: {"domain_pattern": "*.netflix.com", "rule_type": "string"}

### Update/Delete Group
`PUT/DELETE /api/v1/domain-routing/groups/{id}` (Admin)

### Delete Rule
`DELETE /api/v1/domain-routing/groups/{groupId}/rules/{ruleId}` (Admin)

### Presets
`GET /api/v1/domain-routing/presets` (Auth)

### Create From Preset
`POST /api/v1/domain-routing/agents/{agentId}/from-preset` (Admin)
Request: {"preset": "string", "template_id": int, "exit_protocol": "string", "exit_id": int}

### Test Routing
`POST /api/v1/domain-routing/test` (Admin)

## Service Discovery
`GET /api/v1/services` (Auth) - Query: network_id, status (healthy/unhealthy/unknown), search
`POST /api/v1/services` (Admin) - Create: {"network_id": "string (required)", "service_name": "string (required)", "dns_name": "string", "protocol": "tcp|udp|http|https|grpc (required)", "port": 1-65535 (required), "internal_ip": "string (required)", "health_check_type": "none|http|tcp|udp", "health_check_path": "/healthz", "health_check_interval_seconds": 30, "health_check_timeout_seconds": 5, "description": "string", "tags": ["string"]}
`GET/PUT/DELETE /api/v1/services/{id}` (Auth/Admin)

## Route Templates
`GET/POST /api/v1/route-templates` (Auth/Admin)
`GET/PUT/DELETE /api/v1/route-templates/{id}` (Auth/Admin)

## Route Assignments
`GET/POST /api/v1/route-assignments` (Auth/Admin)
`PUT/DELETE /api/v1/route-assignments/{id}` (Admin)

## Site-to-Site
`POST /api/v1/site-to-site/quick-link` (Admin)
Request: {"site_a": {"agent_id": "string", "subnet": "CIDR", "lan_networks": ["CIDR"]}, "site_b": {...}, "link_name": "string", "persistent_keepalive": 25, "mtu": 1420}
`GET /api/v1/site-to-site/links` (Auth)
`GET /api/v1/site-to-site/links/{id}` (Auth)
`DELETE /api/v1/site-to-site/links/{id}` (Admin)
`GET /api/v1/site-to-site/links/{id}/status` (Auth)
`GET /api/v1/site-to-site/available-agents` (Auth)

## Web Access
`GET /api/v1/web-access/stats` (Auth) - Dashboard stats
`GET/POST /api/v1/web-access/domains` (Auth/Admin)
`PUT/DELETE /api/v1/web-access/domains/{id}` (Admin)
`GET/POST /api/v1/web-access/resources` (Auth/Admin) - Create: {"name": "string", "subdomain": "string", "target_host": "string", "target_port": int, "target_protocol": "http|https", "health_check_path": "string", "health_check_interval": int, "domain_id": int}
`PUT/DELETE /api/v1/web-access/resources/{id}` (Admin)
`POST /api/v1/web-access/resources/{id}/toggle` (Admin)
`POST /api/v1/web-access/resources/{id}/health-check` (Admin)

## DNS Settings
`GET /api/v1/settings/dns` (Admin)
Response: coredns_port, bind_mode (all/private/localhost), domain_suffix, internal_dns_records [{domain, ip_address}]
`PUT /api/v1/settings/dns` (Admin)
Same fields as response.

## Per-Agent DNS
`GET /api/v1/sites/{agent_id}/dns` (Admin)
`POST /api/v1/sites/{agent_id}/dns` (Admin) - {"upstream_servers": ["IP (required)"], "enable_dnssec": bool, "enable_caching": bool, "cache_ttl": int}
`PUT /api/v1/sites/{agent_id}/dns` (Admin)
`DELETE /api/v1/sites/{agent_id}/dns` (Admin)
`POST /api/v1/sites/{agent_id}/dns/sync` (Admin) - Trigger sync
`GET /api/v1/sites/{agent_id}/dns/metrics` (Admin)
`GET /api/v1/sites/{agent_id}/dns/audit` (Admin)
`GET /api/v1/dns/configs` (Admin) - All agents
`GET /api/v1/dns/metrics` (Admin)
`GET /api/v1/dns/lookup` (Admin) - Query: domain

## NAT Traversal
`GET /api/v1/nat-traversal/config` (Admin) - stun_enabled, stun_port, turn_enabled, turn details
`PUT /api/v1/nat-traversal/config` (Admin) - Update config. Ports 1-65535, min < max.
`GET /api/v1/nat-traversal/status` (Admin) - server_running, active_allocations, total_bytes_relayed, uptime_seconds
`POST /api/v1/nat-traversal/credentials` (Admin) - Generate TURN credential: {"agent_id": "string"} -> {username, password, expires_at}
`GET /api/v1/nat-traversal/sessions` (Admin) - Query: agent_id
