# WebSocket Protocol Reference

Comprehensive reference for the Privycs WebSocket protocol used for real-time communication between agents, the gateway, and browser clients.

---

## Connection Parameters

| Parameter | Value |
|-----------|-------|
| Agent Endpoint | `/ws/agent` |
| Browser Endpoint | `/ws/metrics` |
| Transport | TLS 1.3+ |
| Send Buffer Size | 64 KB |
| Receive Buffer Size | 64 KB |
| Agent Ping Interval | Every 20 seconds |
| Gateway Ping Interval | Every 60 seconds |
| Pong Wait Timeout | 45 seconds (agent read deadline) |
| Handshake Timeout | 10 seconds |
| Auth Timeout | 10 seconds |
| Reconnect Strategy | Exponential backoff with jitter |

---

## Authentication

```mermaid
sequenceDiagram
    participant A as Agent
    participant G as Gateway
    participant DB as PostgreSQL

    A->>G: WebSocket Connect (TLS 1.3)
    G-->>A: Connection Upgraded
    A->>G: {type:"auth", agent_id, token, version}
    G->>DB: Validate agent credentials
    DB-->>G: Agent found
    G-->>A: {type:"auth", authenticated:true}
    A->>G: Route discovery
    G->>A: routing_sync (push routes)
    G->>A: dns_config_sync (push DNS)
    G->>A: domain_routing_sync (push domain rules)

    loop Every 20 seconds
        A->>G: WebSocket Ping
        G-->>A: WebSocket Pong
    end

    loop Every 30-60 seconds
        A->>G: metrics (system/VPN data)
        G->>DB: Store metrics
    end
```

### Agent Authentication

Agent sends immediately after WebSocket upgrade:
```json
{
  "type": "auth",
  "data": {
    "agent_id": "uuid-string",
    "location": "site-name",
    "token": "auth-token",
    "version": "1.0.0",
    "build_number": "42"
  }
}
```

Gateway validates the token against the database and responds:
```json
{
  "type": "auth",
  "data": {
    "authenticated": true,
    "agent_id": "uuid-string",
    "message": "Authentication successful"
  }
}
```

On authentication failure (invalid token, unknown agent, timeout):
```json
{
  "type": "auth",
  "data": {
    "authenticated": false,
    "message": "Invalid authentication token"
  }
}
```

The agent must receive `authenticated: true` within 10 seconds or the connection is terminated.

### Browser Authentication

Browser clients authenticate via JWT token passed as a query parameter or cookie. The gateway validates the JWT against the user session before upgrading the connection.

---

## Message Format

All messages follow this envelope structure:

```json
{
  "type": "message_type",
  "agentID": "agent-identifier",
  "timestamp": "2025-01-15T10:30:00Z",
  "data": { },
  "requestID": "optional-correlation-id"
}
```

| Field | Required | Description |
|-------|----------|-------------|
| `type` | Yes | Message type identifier (routing key) |
| `agentID` | Agent msgs | Agent UUID (set by agent or gateway) |
| `timestamp` | No | ISO 8601 timestamp |
| `data` | Yes | Message-specific payload object |
| `requestID` | No | Correlation ID for request-response patterns |

---

## Message Types: Gateway to Agent

### Core Control

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `command` | Execute a named command on the agent | `command`, `args`, `requestID` |
| `heartbeat` | Gateway heartbeat / keepalive | (empty or timestamp) |
| `config` | Full agent configuration push | `config` object |
| `system_config` | System-level configuration update | `settings` map |
| `encryption_key` | Deliver or rotate encryption key | `key` (base64) |
| `config_update` | Partial configuration update | `changes` map |
| `config_updated` | Acknowledge config was updated gateway-side | `status` |
| `config_applied` | Confirm config application request | `config_id` |

### WireGuard

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `overlay_config_update` | Push overlay WireGuard interface configuration | `interface_name`, `config`, `peers` |

### Firewall

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `get_active_firewall_rules` | Request current iptables rules | `requestID` |
| `remove_firewall_rule` | Remove a specific iptables rule | `rule`, `chain`, `table` |

### CrowdSec

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `crowdsec_service_control` | Start/stop/restart CrowdSec | `action` (start/stop/restart) |
| `crowdsec_settings_update` | Update CrowdSec configuration | `settings` map |

### Suricata

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `suricata_install` | Install Suricata on the agent | `version` (optional) |
| `suricata_start` | Start Suricata service | (none) |
| `suricata_stop` | Stop Suricata service | (none) |
| `suricata_restart` | Restart Suricata service | (none) |
| `suricata_get_status` | Request Suricata service status | `requestID` |
| `suricata_get_alerts` | Request recent Suricata alerts | `count`, `requestID` |
| `suricata_reload_rules` | Reload Suricata rule files | (none) |
| `suricata_config_update` | Update Suricata configuration | `config` map |
| `suricata_update_home_net` | Update HOME_NET variable | `home_net` (CIDR list) |

### Routing and Network

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `routing_sync` | Synchronize routing table rules | `routes` array |
| `domain_routing_sync` | Sync domain-based routing rules | `domains`, `dns_servers` |
| `domain_routing_test` | Test domain routing resolution | `domain`, `requestID` |
| `network_access_sync` | Sync network access control rules | `rules` array |

### DNS

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `dns_config_sync` | Synchronize DNS configuration (dnsmasq, CoreDNS) | `config`, `zones`, `forwarders` |
| `dns_test` | Test DNS resolution | `domain`, `server`, `requestID` |
| `service_dns_sync` | Sync service-specific DNS records | `records` array |
| `service_health_check` | Request health check for a service | `service_name`, `url`, `requestID` |
| `log_rotation_config_sync` | Sync log rotation configuration | `config` map |

### OpenVPN (20 types)

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `create_openvpn_interface` | Create new OpenVPN server interface | `config`, `interface_name` |
| `update_openvpn_interface` | Update OpenVPN interface configuration | `interface_name`, `config` |
| `delete_openvpn_interface` | Delete OpenVPN interface and config files | `interface_name` |
| `start_openvpn_interface` | Start OpenVPN service | `interface_name` |
| `stop_openvpn_interface` | Stop OpenVPN service | `interface_name` |
| `restart_openvpn_interface` | Restart OpenVPN service | `interface_name` |
| `reload_openvpn_interface` | Reload OpenVPN config (SIGHUP) | `interface_name` |
| `status_openvpn_interface` | Request OpenVPN status | `interface_name`, `requestID` |
| `set_openvpn_autostart` | Enable/disable auto-start on boot | `interface_name`, `enabled` |
| `create_openvpn_client` | Generate client certificate and config | `interface_name`, `client_name` |
| `delete_openvpn_client` | Remove client certificate | `interface_name`, `client_name` |
| `disconnect_openvpn_client` | Force-disconnect a connected client | `interface_name`, `client_name` |
| `revoke_openvpn_cert` | Revoke client certificate | `interface_name`, `client_name` |
| `regenerate_openvpn_cert` | Regenerate client certificate | `interface_name`, `client_name` |
| `update_openvpn_crl` | Update certificate revocation list | `interface_name` |
| `create_openvpn_ca` | Create certificate authority | `interface_name`, `ca_cn` |
| `generate_openvpn_dh` | Generate Diffie-Hellman parameters | `interface_name` |
| `generate_openvpn_tls_auth` | Generate TLS auth key | `interface_name` |

### IPSec / strongSwan (14 types)

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `create_ipsec_interface` | Create IPSec interface configuration | `config`, `interface_name` |
| `update_ipsec_interface` | Update IPSec interface | `interface_name`, `config` |
| `delete_ipsec_interface` | Delete IPSec interface | `interface_name` |
| `start_ipsec_interface` | Start strongSwan for interface | `interface_name` |
| `stop_ipsec_interface` | Stop strongSwan for interface | `interface_name` |
| `restart_ipsec_interface` | Restart strongSwan | `interface_name` |
| `ipsec_get_status` | Request IPSec status | `requestID` |
| `ipsec_get_stats` | Request IPSec statistics | `requestID` |
| `ipsec_list_sas` | List active Security Associations | `requestID` |
| `ipsec_list_conns` | List configured connections | `requestID` |
| `ipsec_load_cert` | Deploy certificate to swanctl/x509/ | `cert_data`, `filename` |
| `ipsec_load_key` | Deploy private key to swanctl/private/ | `key_data`, `filename` |
| `ipsec_load_shared` | Deploy shared secret | `secret_data`, `id` |
| `ipsec_add_connection` | Add a new swanctl connection | `connection` config |
| `ipsec_remove_connection` | Remove a swanctl connection | `connection_name` |
| `ipsec_initiate` | Initiate an SA | `child_sa_name` |
| `ipsec_terminate` | Terminate an SA | `child_sa_name` |

### Kill Switch

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `killswitch.enable` | Enable kill switch (block non-VPN traffic) | `interface_name`, `allowed_ips` |
| `killswitch.disable` | Disable kill switch (restore normal routing) | `interface_name` |
| `killswitch.update` | Update kill switch rules | `interface_name`, `allowed_ips` |

### Overlay Namespace Management

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `overlay_namespace_create` | Create network namespace for overlay | `namespace`, `interface`, `config` |
| `overlay_namespace_activate` | Activate overlay namespace | `namespace` |
| `overlay_namespace_deactivate` | Deactivate overlay namespace | `namespace` |
| `overlay_namespace_delete` | Delete overlay namespace | `namespace` |
| `overlay_namespace_sync` | Full sync of namespace state | `namespaces` array |
| `overlay_namespace_list` | Request list of namespaces | `requestID` |
| `autostart_overlay_peers_response` | Response to autostart query | `peers` array |

### OpenVPN Overlay Namespace

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `ovpn_overlay_namespace_create` | Create OpenVPN overlay namespace | `namespace`, `config` |
| `ovpn_overlay_start` | Start OpenVPN in overlay namespace | `namespace` |
| `ovpn_overlay_stop` | Stop OpenVPN in overlay namespace | `namespace` |
| `ovpn_overlay_activate` | Activate OpenVPN overlay | `namespace` |
| `ovpn_overlay_deactivate` | Deactivate OpenVPN overlay | `namespace` |
| `ovpn_overlay_namespace_delete` | Delete OpenVPN overlay namespace | `namespace` |
| `ovpn_overlay_list` | List OpenVPN overlay namespaces | `requestID` |
| `ovpn_overlay_status` | Get OpenVPN overlay status | `namespace`, `requestID` |
| `ovpn_overlay_config_sync` | Sync OpenVPN overlay config | `namespace`, `config` |
| `ovpn_overlay_rename` | Rename OpenVPN overlay namespace | `old_name`, `new_name` |

### Client Routing

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `setup_overlay_client_routing` | Configure routing for overlay clients | `interface_name`, `namespace`, `exit_node` |
| `update_bypass_networks` | Update split tunnel bypass networks | `interface_name`, `networks` |
| `remove_overlay_client_routing` | Remove overlay client routing rules | `interface_name`, `namespace` |
| `get_overlay_client_routing_status` | Request routing status | `interface_name`, `requestID` |
| `setup_ipsec_overlay_client_routing` | Configure IPSec overlay routing | `interface_name`, `pool_subnet` |
| `update_ipsec_bypass_networks` | Update IPSec bypass networks | `interface_name`, `networks` |
| `rotate_round_robin_exit` | Rotate exit node in round-robin | `interface_name` |

### Posture

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `posture_sync` | Request posture report from agent | (none) |
| `posture_config` | Push posture collection configuration | `interval`, `fields` |
| `posture_enforcement` | Push enforcement rules | `rules` array (block/quarantine) |

### Traffic Analysis

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `traffic_flow_config` | Configure traffic flow collection | `interval`, `enabled` |

### Backup

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `agent_backup.create` | Create agent backup | `backup_type` |
| `agent_backup.list` | List available backups | `requestID` |
| `agent_backup.download` | Download a backup | `backup_id`, `requestID` |
| `agent_backup.restore` | Restore from backup | `backup_id` |
| `agent_backup.delete` | Delete a backup | `backup_id` |

### Agent Updates

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `agent_binary_update` | Push binary update to agent | `version`, `binary_data` (base64), `checksum` |

### NAT Traversal

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `tcp_tunnel_config_sync` | Sync TCP tunnel configuration | `config` |
| `tcp_tunnels_sync` | Sync active TCP tunnels | `tunnels` array |

### Logging

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `log_config_update` | Update agent log level/rotation | `level`, `max_size`, `max_files` |

---

## Message Types: Agent to Gateway

### Authentication and Health

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `auth` | Initial authentication request | `agent_id`, `location`, `token`, `version`, `build_number` |
| `enroll_auth` | Agent enrollment authentication | `agent_id`, `enrollment_token` |
| `heartbeat` | Periodic keepalive signal | `timestamp`, `uptime` |
| `status` | Agent status report | `version`, `services`, `uptime` |

### System Metrics

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `metrics` | System metrics (alias for system_metrics) | See System Metrics Collector |
| `system_metrics` | CPU, memory, disk, network, load data | `cpu_percent`, `memory`, `disk`, `load`, `network_interfaces` |
| `agent_log` | Single log entry | `level`, `message`, `source` |
| `agent_log_batch` | Batch of log entries | `logs` array |
| `site_latency` | Latency measurement to gateway | `latency_ms`, `jitter_ms`, `packet_loss_percent` |

### WireGuard VPN

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `wireguard_interface_sync` | Full interface state sync | `interfaces` array (name, peers, config) |
| `peer_traffic` | Per-peer traffic statistics | `interface`, `peers` (bytes rx/tx) |
| `peer_connected` | Peer connection detected (kernel monitor) | `interface`, `public_key`, `endpoint` |
| `peer_disconnected` | Peer disconnection detected | `interface`, `public_key`, `reason` |

### OpenVPN Events

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `openvpn_status_update` | OpenVPN service status change | `interface_name`, `status`, `clients` |
| `openvpn_client_connect` | Client connected to OpenVPN | `interface_name`, `common_name`, `real_address`, `virtual_address` |
| `openvpn_client_disconnect` | Client disconnected from OpenVPN | `interface_name`, `common_name`, `duration`, `bytes` |
| `openvpn_client_stats` | Per-client traffic stats | `interface_name`, `clients` array |
| `openvpn_status_sync` | Full OpenVPN status sync | `interfaces` array |
| `openvpn_config_sync` | OpenVPN configuration sync | `interface_name`, `config` |
| `openvpn_client_ip_changed` | Client virtual IP changed | `interface_name`, `common_name`, `old_ip`, `new_ip` |

### IPSec Events

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `ipsec_client_connected` | IPSec client SA established | `identity`, `ip`, `sa_name`, `child_sa` |
| `ipsec_client_disconnected` | IPSec client SA terminated | `identity`, `ip`, `reason` |
| `ipsec_metrics` | IPSec performance metrics | `sas`, `bytes_in`, `bytes_out`, `rekeys` |
| `ipsec_client_ip_changed` | IPSec client IP reassignment | `identity`, `old_ip`, `new_ip` |

### CrowdSec (12 types)

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `crowdsec_status_update` | CrowdSec service status change | `status`, `version` |
| `crowdsec_metrics` | CrowdSec operational metrics | `active_decisions`, `total_alerts`, `parsers`, `acquisition` |
| `crowdsec_alert` | Single CrowdSec alert | `scenario`, `source_ip`, `severity` |
| `crowdsec_decision` | New CrowdSec decision (ban/captcha) | `ip`, `scenario`, `duration`, `type` |
| `crowdsec_decisions_full_sync` | Full decision list sync | `decisions` array |
| `crowdsec_install_progress` | Installation progress updates | `step`, `total_steps`, `message`, `progress_percent` |
| `crowdsec_check_update_response` | Update availability check result | `update_available`, `current_version`, `latest_version` |
| `crowdsec_perform_update_response` | Update execution result | `success`, `new_version`, `message` |
| `crowdsec_settings_update_response` | Settings update acknowledgment | `success`, `message` |
| `whitelist_file_update` | CrowdSec whitelist file changed | `entries` array |

### Suricata (10 types)

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `suricata_status_update` | Suricata service status change | `status`, `version`, `rules_loaded` |
| `suricata_install_progress` | Installation progress updates | `step`, `total_steps`, `message`, `progress_percent` |
| `suricata_alert` | Batched Suricata alerts (up to 10) | `alerts` array (signature, src/dst, proto) |
| `suricata_check_update_response` | Update availability check | `update_available`, `current_version` |
| `suricata_check_ruleset_update_response` | Ruleset update check | `updates_available`, `rulesets` |
| `suricata_update_rules_response` | Rule update result | `success`, `rules_updated`, `message` |
| `suricata_home_net_update_result` | HOME_NET update result | `success`, `home_net` |

### Routing Acknowledgments

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `routing_sync` | Routing sync acknowledgment | `status`, `routes_applied` |
| `domain_routing_ack` | Domain routing sync acknowledgment | `status`, `domains_configured` |
| `domain_routing_test_plan` | Planned test steps | `steps` array |
| `domain_routing_test_progress` | Test step progress | `step`, `result` |
| `domain_routing_test_response` | Final test results | `results` array, `success` |
| `network_access_ack` | Network access sync acknowledgment | `status`, `rules_applied` |

### DNS

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `dns_config_ack` | DNS config sync acknowledgment | `status`, `message` |
| `dns_metrics` | DNS query metrics (CoreDNS/dnsmasq) | `queries_total`, `cache_hits`, `upstream_latency` |
| `dns_test_result` | DNS test resolution result | `domain`, `resolved_ips`, `latency_ms`, `server` |
| `service_health_result` | Service health check result | `service_name`, `healthy`, `latency_ms`, `status_code` |
| `service_dns_sync_ack` | Service DNS sync acknowledgment | `status` |
| `log_rotation_config_ack` | Log rotation config acknowledgment | `status` |
| `log_rotation_status` | Current log rotation status | `files`, `total_size` |

### Overlay and Shield

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `get_autostart_overlay_peers` | Request autostart peer list | `interface_name` |
| `ovpn_overlay_status_update` | OpenVPN overlay status change | `namespace`, `status` |
| `ovpn_overlay_sync` | Full OpenVPN overlay state sync | `namespaces` array |
| `ovpn_overlay_activated` | OpenVPN overlay activated | `namespace` |
| `ovpn_overlay_deactivated` | OpenVPN overlay deactivated | `namespace` |
| `ovpn_overlay_health_check` | OpenVPN overlay health check result | `namespace`, `healthy`, `latency` |
| `overlay_shield_metrics` | Shield metrics for overlay peers | `peers` array (latency, bandwidth, loss, transfer) |
| `peer_health_report` | Agent-side overlay peer health (replaces DirectHealthChecker) | `peers` array (`peer_name`, `health_status`, `is_connected`, `latency_ms`, `exit_type`) |
| `domain_routing_learned_ips` | Learned IPs from DNS/conntrack for domain routing | `groups` map (group_id -> IP array, merged with DB via UNION) |

### System Events

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `drift_detected` | Configuration drift detected | `interface`, `expected`, `actual`, `fields` |
| `interface_state_change` | Network interface state change | `interface`, `old_state`, `new_state` |
| `route_discovery` | Agent routing table report | `routes` array, `rules` array |
| `system_activity_event` | System activity (login, process, etc.) | `event_type`, `details` |

### Agent Updates

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `update_check_result` | Update availability check result | `update_available`, `current`, `latest` |
| `upgrade_output` | Live upgrade command output | `line`, `stream` (stdout/stderr) |
| `upgrade_complete` | Upgrade finished | `success`, `new_version`, `message` |
| `agent_binary_update_status` | Binary update progress/result | `status`, `progress`, `message` |

### Configuration Acknowledgments

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `config_applied` | Configuration successfully applied | `config_id`, `status` |
| `config_updated` | Configuration update acknowledged | `status`, `message` |

### Command Execution

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `command_ack` | Command received acknowledgment | `requestID`, `status` |
| `command_start` | Command execution started | `requestID`, `command` |
| `command_complete` | Command execution finished | `requestID`, `exit_code`, `stdout`, `stderr` |
| `response` | Generic command response | `requestID`, `data` |

### Posture

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `posture_report` | Device posture assessment report | `os`, `kernel`, `firewall`, `encryption`, `antivirus`, `updates`, 15+ fields |

### Traffic Analysis

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `traffic_flow_report` | Aggregated traffic flow data | `flows` array (proto, src, dst, port, bytes, packets) |

### Backup

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `agent_backup_status` | Backup operation status | `backup_id`, `status`, `message` |
| `agent_backup_list` | List of available backups | `backups` array (id, type, size, created_at) |
| `agent_backup_data` | Backup data payload | `backup_id`, `data` (base64) |
| `agent_backup_delete_result` | Backup deletion result | `backup_id`, `success` |

### Security

| Type | Purpose | Key Payload Fields |
|------|---------|-------------------|
| `security_metrics_update` | Unified security metrics | `crowdsec_status`, `suricata_status`, `alerts`, `decisions` |

---

## Request-Response Pattern

Some message types follow a request-response pattern using the `requestID` field for correlation:

1. Gateway sends a command with a unique `requestID`
2. Agent processes the command
3. Agent responds with the same `requestID` in the response message
4. Gateway correlates the response to the original request

Example flow:
```
Gateway -> Agent: {"type": "dns_test", "requestID": "abc-123", "data": {"domain": "example.com"}}
Agent -> Gateway: {"type": "dns_test_result", "requestID": "abc-123", "data": {"resolved_ips": ["93.184.216.34"]}}
```

Not all message types use this pattern. Many are fire-and-forget (metrics, events, status updates).

---

## Connection Lifecycle

### Agent Connection

1. Agent resolves gateway hostname and establishes TCP connection
2. TLS 1.3 handshake (certificate validation)
3. WebSocket upgrade on `/ws/agent`
4. Agent sends `auth` message within 10 seconds
5. Gateway validates token, responds with auth result
6. On success: agent enters message loop, sends `route_discovery`
7. Gateway starts 60-second ping interval
8. Agent starts 20-second ping interval

### Disconnection and Reconnect

1. Connection loss detected (pong timeout, write error, or read error)
2. Agent cleans up resources (stops message handler)
3. Agent enters exponential backoff loop:
   - Initial delay: 1 second
   - Maximum delay: 5 minutes
   - Jitter: random 0-50% of delay added
4. On each attempt: full connection sequence (TCP -> TLS -> WS -> Auth)
5. On success: resume normal operation, re-send `route_discovery`
6. Gateway marks agent as reconnected, dispatches pending commands

### Gateway-Side Connection Management

- `UpdateAgentLastSeen()` called on every received message (not just heartbeats)
- Agent status transitions: `connected` -> `disconnected` (after pong timeout)
- Flapping detection: `shouldSuppressFlapping()` prevents rapid connect/disconnect notifications
- Cooldown keys: `agent_status:{agent_id}` for both connect and disconnect events

---

## Browser WebSocket (`/ws/metrics`)

Browser clients connect to `/ws/metrics` for real-time dashboard updates. The gateway acts as a relay:

1. Agent sends metrics/events to gateway via `/ws/agent`
2. Gateway processes and stores data
3. Gateway broadcasts relevant updates to connected browser clients via `/ws/metrics`

Browser clients receive a subset of message types:
- `system_metrics` (CPU, memory, disk, network)
- `peer_connected` / `peer_disconnected`
- `wireguard_interface_sync`
- `crowdsec_alert` / `crowdsec_decision`
- `suricata_alert`
- `site_latency`
- `overlay_shield_metrics`
- `security_metrics_update`
- `traffic_flow_report`
- Agent status changes (connected/disconnected)

Browser clients cannot send commands directly to agents. All commands go through the REST API, which then dispatches via the gateway's WebSocket connection to the appropriate agent.

---

## Error Handling

### Message-Level Errors

When a command fails, the agent sends a response with error details:
```json
{
  "type": "command_complete",
  "requestID": "abc-123",
  "data": {
    "exit_code": 1,
    "stderr": "wg-quick: `wg0' is not a WireGuard interface",
    "success": false,
    "error": "interface not found"
  }
}
```

### Connection-Level Errors

| Error | Handling |
|-------|----------|
| TLS handshake failure | Retry with backoff (may indicate cert expiry) |
| Auth timeout (10s) | Reconnect with backoff |
| Auth rejected | Log error, reconnect with longer backoff |
| Pong timeout (45s) | Close connection, reconnect |
| Write error | Close connection, reconnect |
| Read error | Close connection, reconnect |
| Server close (1000/1001) | Reconnect with standard backoff |
| Abnormal close (1006) | Reconnect with standard backoff |

---

## Performance Considerations

### Message Throughput

- System metrics: 1 message per 30 seconds per agent
- VPN metrics: 1 message per 60 seconds per agent
- Security metrics: 1 message per 10 seconds per agent
- Kernel monitor: Event-driven (0-N per 5-second check)
- Suricata alerts: Batched (up to 10 per message, 5-second flush)
- Total baseline: approximately 8-10 messages per minute per agent

### Buffer Management

- 64 KB send and receive buffers per connection
- Large messages (backup data, binary updates) may exceed buffer size and require chunking
- Gateway maintains per-agent send queue; slow consumers may have messages dropped

### Scaling

- Each agent maintains exactly one WebSocket connection to the gateway
- Gateway tracks all connected agents in memory (map keyed by agent_id)
- Browser connections are multiplexed per user session
- No message broker between gateway and agents (direct WebSocket only)
