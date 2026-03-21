# Security & Compliance API

## CrowdSec (Admin Required)

### Status
`GET /api/v1/admin/agent/{agent_id}/crowdsec/status`
Returns: agent_id, statistics, latest_metrics, service_running, bouncer_mode

### Install/Deploy
`POST /api/v1/admin/crowdsec/deploy`
Request: {"agent_id": "string", "configure_ipset": bool, "start_service": bool}
Returns: {"session_id": "string"} for progress streaming

### Deploy Progress Stream
`GET /api/v1/admin/crowdsec/stream/{session_id}` (WebSocket)
Streams install steps: check, packages, bouncer, config, collections, service, verify

### Service Control
`POST /api/v1/admin/agent/{agent_id}/crowdsec/start|stop|restart`

### Decisions (Bans)
`GET /api/v1/admin/agent/{agent_id}/crowdsec/decisions`
Query: limit (1-500, default 100), offset (default 0), timeRange (1h/1d/1w/1m/1y)
Returns: {decisions: [], total_count, limit, offset, time_range}

### Decision History (Time Series)
`GET /api/v1/admin/crowdsec/decisions/history`
Query: from (ISO8601), to (ISO8601), interval (1h/1d/1W/1M/1Y), origin (crowdsec/suricata/all), agent_id
Returns time-series with: active_bans, new_bans, expired_bans, per-threat-domain breakdown (reconnaissance, unauthorized_access, execution_exploitation, command_control, exfiltration_impact, policy_reputation)

### Statistics
`GET /api/v1/admin/agent/{agent_id}/crowdsec/statistics`
Returns: active_bans, total_alerts, total_decisions

### Alert Statistics
`GET /api/v1/admin/agent/{agent_id}/crowdsec/alert-statistics`
Query: time_range

### Block IP
`POST /api/v1/admin/agent/{agent_id}/crowdsec/block`
Request: {"ip_address": "IP or CIDR", "decision_type": "ban", "duration": "4h"}
Returns: {success, decision_id, is_cidr, already_banned}

### Unblock IP
`DELETE /api/v1/admin/agent/{agent_id}/crowdsec/unblock`
Request: {"ip_address": "string"}

### Whitelist
`POST /api/v1/admin/agent/{agent_id}/crowdsec/whitelist`

## Suricata IDS/IPS (Admin Required)

### Status
`GET /api/v1/admin/suricata/status`
Query: agent_id (required)
Returns: installed, service_running, version, ruleset_version, mode (IDS/IPS), interface, home_net, rules_loaded, rules_enabled, alerts by severity

### Service Control
`POST /api/v1/admin/suricata/{action}` (action: start/stop/restart)
Request: {"agent_id": "string", "action": "start|stop|restart"}

### Alerts
`GET /api/v1/admin/suricata/alerts`
All agents aggregated.

### Check/Perform Update
`GET /api/v1/admin/suricata/check-update` Query: agent_id
`POST /api/v1/admin/suricata/update` Request: {"agent_id": "string"}

### Update Rules
`POST /api/v1/admin/agent/{agent_id}/suricata/update-rules`

### Reload Rules
`POST /api/v1/admin/agent/{agent_id}/suricata/reload-rules`

### Update HOME_NET
`POST /api/v1/admin/agent/{agent_id}/suricata/home-net`

## Device Posture (Admin Required)

### Policies CRUD
`GET /api/v1/posture/policies` - List all policies (returns with rule_count)
`POST /api/v1/posture/policies` - Create: {"name": "string (required)", "description": "string", "action": "warn|block|quarantine", "enabled": bool, "priority": int (0-100)}
`GET /api/v1/posture/policies/{id}` - Get policy
`PUT /api/v1/posture/policies/{id}` - Update
`DELETE /api/v1/posture/policies/{id}` - Delete

### Policy Rules
`GET /api/v1/posture/policies/{id}/rules` - List rules
`POST /api/v1/posture/policies/{id}/rules` - Add rule: {"check_type": "string", "operator": "string", "expected_value": "string"}
check_type values: os_version, os_name, firewall_enabled, disk_encryption, antivirus_active, kernel_version, client_version, crowdsec_enabled, suricata_enabled, wireguard_installed, openvpn_installed, strongswan_installed, auto_updates_enabled
operator values: equals, not_equals, gte, lte, contains, regex
`DELETE /api/v1/posture/policies/{id}/rules/{rule_id}` - Delete rule

### Reports
`GET /api/v1/posture/reports` - All agent reports (with compliance_status, violations, report_data JSONB)
`GET /api/v1/posture/reports/{agent_id}` - Single agent

### Compliance Summary
`GET /api/v1/posture/compliance/summary` - Returns compliant/non_compliant/unknown counts

### Manual Check
`POST /api/v1/posture/check/{agent_id}` - Trigger immediate posture collection

### Set Interval
`PUT /api/v1/posture/config/interval` - Set check frequency

## Traffic Flows (Admin Required)

### List Flows
`GET /api/v1/traffic-flows`
Query: since (ISO8601), until (ISO8601), time_range (15m/1h/6h/24h/7d/30d/365d), agent_id, protocol (tcp/udp/icmp), dst_port (int)
Adaptive table: <=2h uses raw (columns: rx_bytes, tx_bytes), <=7d uses 5min (rx_bytes_sum, tx_bytes_sum), >7d uses hourly.
Returns: flows array + table indicator

### Top Destinations
`GET /api/v1/traffic-flows/top-destinations`
Same query params. Returns top 10 by connection count.

### Top Sources
`GET /api/v1/traffic-flows/top-sources`

### By Agent
`GET /api/v1/traffic-flows/by-agent/{agent_id}`

### Summary
`GET /api/v1/traffic-flows/summary`
Returns: total flows, unique destinations, protocol breakdown (tcp/udp/icmp counts)

### Set Interval
`PUT /api/v1/traffic-flows/config/interval`

## Firewall (Admin Required)
`POST /api/v1/firewall/sync/{user_id}` - Sync rules. Request: {"interface_id": int}
`GET /api/v1/firewall/rules/{user_id}` - Get rules
`POST /api/v1/firewall/test` - Test access: {"user_id": "string", "destination_ip": "string", "protocol": "tcp", "port": int}
`GET /api/v1/firewall/status` (Auth)
`DELETE /api/v1/firewall/rules/{user_id}` - Clear rules

## Access Control
`GET/POST/PUT/DELETE /api/v1/access-control/rules` (Admin)

## Alerts
`POST /api/v1/alerts/create` - Request: {alert_type, title, message, severity, category, hostname, metadata}
`GET /api/v1/alerts/active` - Active alerts
`GET /api/v1/alerts/history` - Query: hours, category, severity
`GET /api/v1/alerts/statistics` - Alert stats
`POST /api/v1/alerts/acknowledge` - Request: {alert_id, acknowledged_by}
`POST /api/v1/alerts/resolve` - Request: {alert_id, method, resolved_by}
`POST /api/v1/alerts/auto-resolve` - Resolve old alerts

## Threat Intelligence (Admin Required)
`GET /api/v1/admin/threat-intel/lookup` Query: ip (required) - Single IP lookup
`POST /api/v1/admin/threat-intel/batch-lookup` - Request: {"ips": ["ip1","ip2",...]} (1-100 IPs)
Returns per-IP: is_malicious, threat_level, reputation. Plus from_cache/from_api/rate_limited counts.
`GET /api/v1/admin/threat-intel/settings` - Get config (enabled, cache_ttl_hours, api_provider)
`PUT /api/v1/admin/threat-intel/settings` - Update: {"cache_ttl_hours": 1-168}
`GET /api/v1/admin/threat-intel/status` - operational, cache_size, last_update
`DELETE /api/v1/admin/threat-intel/cache` - Clear cache
