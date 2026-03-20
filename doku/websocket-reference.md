# WebSocket Reference

[Back to Index](README.md) | [Architecture](architecture.md) | [Agent Architecture](agent-architecture.md) | [API Reference](api-reference.md)

---

## Overview

Privycs uses persistent TLS WebSocket connections between agents and the gateway. **67+ unique message types** handle everything from VPN configuration to security events.

**Gateway Router**: `cmd/gateway/websocket_message_router.go`
**Agent Handler**: `cmd/agent/websocket_agent_connection.go`

---

## Connection Parameters

| Parameter | Value |
|-----------|-------|
| Transport | TLS 1.3+ WebSocket |
| Buffer Size | 64KB (send and receive) |
| Ping Interval | 20s (agent) / 60s (gateway) |
| Pong Wait | 45s (agent read deadline) |
| Handshake Timeout | 10s |
| Auth Timeout | 10s |
| Reconnect | Exponential backoff |

---

## Communication Patterns

### Request-Response (Legacy)
```
Gateway ---[command, request_id=123]---> Agent
Gateway <---[response, request_id=123]--- Agent
```

### Enterprise Command & Control
```
Gateway ---[command, command_id=UUID]---> Agent
Gateway <---[command_ack]--- Agent
Gateway <---[command_start]--- Agent
Gateway <---[command_complete]--- Agent
```

### Event Streaming
```
Agent ---[peer_connected]---> Gateway
Agent ---[crowdsec_alert]---> Gateway
Agent ---[posture_report]---> Gateway
```

### Configuration Push
```
Gateway ---[routing_sync]---> Agent
Gateway <---[routing_sync ack]--- Agent
```

---

## Message Catalog

### Authentication

| Type | Direction | Purpose | Key Fields |
|------|-----------|---------|------------|
| `auth` | Both | Agent authenticates; gateway responds | `agent_id`, `location`, `token`, `version` / `authenticated`, `message` |
| `enroll_auth` | G->A | Enrollment authentication | `enrollment_code`, `device_name` |

### Heartbeat & Status

| Type | Direction | Purpose | Key Fields |
|------|-----------|---------|------------|
| `heartbeat` | Both | Connection keepalive | `status: "alive"` |
| `status` | A->G | System status report | `cpu_usage`, `memory_usage`, `disk_usage`, `uptime_seconds` |

### Command & Response

| Type | Direction | Purpose | Key Fields |
|------|-----------|---------|------------|
| `command` | G->A | Execute command on agent | `command`, `arguments`, `timeout`, `command_id` |
| `response` | A->G | Command result | `request_id`, `success`, `result`, `error` |
| `command_ack` | A->G | Command received (Enterprise C&C) | `command_id` |
| `command_start` | A->G | Execution started | `command_id` |
| `command_complete` | A->G | Execution finished | `command_id`, `status`, `result`, `error` |

### Metrics

| Type | Direction | Purpose | Key Fields |
|------|-----------|---------|------------|
| `metrics` | A->G | VPN/system metrics | `metric_type`, `data` dict |
| `agent_log` | A->G | Single log entry | `level`, `message`, `timestamp` |
| `agent_log_batch` | A->G | Batch of log entries | `logs` array |
| `site_latency` | A->G | Gateway latency measurement | `latency_ms`, `jitter_ms`, `packet_loss_percent` |

### Configuration

| Type | Direction | Purpose | Key Fields |
|------|-----------|---------|------------|
| `config` | G->A | Agent config (log level, debug) | `log_level`, `enable_debug` |
| `system_config` | G->A | System-level config | `hostname`, `mtu`, `kernel_parameters` |
| `config_update` | G->A | Interface config update | `interface_name`, `config_data` |
| `config_updated` | A->G | Config update acknowledged | `success`, `interface_name` |
| `encryption_key` | G->A | Push encryption key | `key_id`, `algorithm`, `key_material` |

### WireGuard

| Type | Direction | Purpose | Key Fields |
|------|-----------|---------|------------|
| `wireguard_interface_sync` | A->G | Interface state sync (encrypted) | `interface_name`, `public_key`, `private_key_encrypted`, `peers` |
| `peer_traffic` | A->G | Peer traffic metrics | `interface_name`, `peer_public_key`, `rx_bytes`, `tx_bytes`, `is_connected` |
| `peer_connected` | A->G | Peer connection event | `interface_name`, `peer_public_key`, `endpoint_ip` |
| `peer_disconnected` | A->G | Peer disconnection event | `interface_name`, `peer_public_key` |

### OpenVPN Interface Commands (G->A)

| Type | Purpose |
|------|---------|
| `openvpn_create_interface` | Create new interface |
| `openvpn_update_interface` | Update interface config |
| `openvpn_delete_interface` | Delete interface |
| `openvpn_start` | Start interface |
| `openvpn_stop` | Stop interface |
| `openvpn_restart` | Restart interface |
| `openvpn_reload` | Reload configuration |
| `openvpn_status` | Query status |
| `openvpn_set_autostart` | Set boot autostart |

### OpenVPN Client Commands (G->A)

| Type | Purpose |
|------|---------|
| `openvpn_create_client` | Generate client certificate |
| `openvpn_delete_client` | Delete client |
| `openvpn_disconnect_client` | Disconnect active client |
| `openvpn_revoke_cert` | Revoke certificate |
| `openvpn_regenerate_cert` | Regenerate certificate |
| `openvpn_update_crl` | Update revocation list |
| `openvpn_create_ca` | Create Certificate Authority |
| `openvpn_generate_dh` | Generate DH parameters |
| `openvpn_generate_tls_auth` | Generate TLS auth key |

### OpenVPN Events (A->G)

| Type | Purpose | Key Fields |
|------|---------|------------|
| `openvpn_status_update` | Interface status change | `interface_name`, `status` |
| `openvpn_status_sync` | Full client sync | `interface_name`, `clients` array |
| `openvpn_client_connect` | Client connected | `client_name`, `virtual_ip`, `endpoint_ip` |
| `openvpn_client_disconnect` | Client disconnected | `client_name` |
| `openvpn_client_stats` | Client traffic stats | `bytes_received`, `bytes_sent` |
| `openvpn_config_sync` | Config state sync | `config`, `clients` array |
| `openvpn_client_ip_changed` | Client IP changed (MOBIKE) | `previous_ip`, `new_ip` |

### IPSec Interface Commands (G->A)

| Type | Purpose |
|------|---------|
| `ipsec_create_interface` | Create IPSec connection |
| `ipsec_update_interface` | Update configuration |
| `ipsec_delete_interface` | Delete connection |
| `ipsec_start` | Start charon/connection |
| `ipsec_stop` | Stop connection |
| `ipsec_restart` | Restart connection |
| `ipsec_get_status` | Query status |
| `ipsec_get_stats` | Get statistics |
| `ipsec_list_sas` | List Security Associations |
| `ipsec_list_conns` | List configured connections |

### IPSec Certificate Commands (G->A)

| Type | Purpose | Key Fields |
|------|---------|------------|
| `ipsec_load_cert` | Load certificate | `cert_data` (PEM), `cert_type` (server/client/ca) |
| `ipsec_load_key` | Load private key | `key_data` (PEM encrypted) |
| `ipsec_load_shared` | Load PSK | `psk_name`, `psk_value` |

### IPSec Child SA Commands (G->A)

| Type | Purpose |
|------|---------|
| `ipsec_add_connection` | Add Child SA config |
| `ipsec_remove_connection` | Remove Child SA |
| `ipsec_initiate` | Start IKE handshake |
| `ipsec_terminate` | Terminate SA |

### IPSec Events (A->G)

| Type | Purpose | Key Fields |
|------|---------|------------|
| `ipsec_client_connected` | SA established | `remote_id`, `virtual_ip`, `endpoint_ip` |
| `ipsec_client_disconnected` | SA terminated | `remote_id` |
| `ipsec_client_ip_changed` | Client IP changed (MOBIKE) | `previous_ip`, `new_ip`, `virtual_ip` |
| `ipsec_metrics` | Traffic metrics | `bytes_in`, `bytes_out`, `packets_in`, `packets_out` |

### Overlay & Multi-Hop

| Type | Direction | Purpose |
|------|-----------|---------|
| `overlay_config_update` | G->A | Push overlay peer config |
| `autostart_overlay_peers_response` | G->A | List of autostart peers |
| `get_autostart_overlay_peers` | A->G | Request autostart list |
| `ovpn_overlay_status_update` | A->G | OpenVPN exit status change |
| `ovpn_overlay_sync` | A->G | Full OpenVPN exit sync |
| `ovpn_overlay_health_check` | A->G | Exit health status |
| `overlay_shield_metrics` | A->G | Shield visualization data |

### Namespace Management (Commands)

WireGuard namespaces: `overlay_namespace_create`, `_activate`, `_deactivate`, `_delete`, `_sync`, `_list`

OpenVPN namespaces: `ovpn_overlay_namespace_create`, `ovpn_overlay_start`, `_stop`, `_activate`, `_deactivate`, `_namespace_delete`, `_list`, `_status`, `_config_sync`, `_rename`

### Client Routing (Commands)

| Type | Purpose |
|------|---------|
| `setup_overlay_client_routing` | Setup policy-based routing |
| `update_bypass_networks` | Update bypass CIDRs |
| `remove_overlay_client_routing` | Remove overlay routing |
| `get_overlay_client_routing_status` | Query routing status |
| `setup_ipsec_overlay_client_routing` | Setup IPSec routing |
| `update_ipsec_bypass_networks` | Update IPSec bypasses |
| `rotate_round_robin_exit` | Rotate to next exit |

### Routing & DNS

| Type | Direction | Purpose |
|------|-----------|---------|
| `routing_sync` | G->A / A->G | Push routes / acknowledge |
| `domain_routing_sync` | G->A | Push domain-based routes |
| `domain_routing_test` | G->A | Test domain resolution |
| `domain_routing_test_progress` | A->G | Test progress streaming |
| `network_access_sync` | G->A | Push access control rules |
| `service_dns_sync` | G->A | Push service DNS entries |
| `dns_config_sync` | G->A | Push CoreDNS configuration |
| `dns_test` | G->A | Test DNS resolution |
| `dns_test_result` | A->G | DNS test results |
| `dns_metrics` | A->G | CoreDNS statistics |
| `service_health_check` | G->A | Check service health |
| `service_health_result` | A->G | Health check results |

### Firewall

| Type | Direction | Purpose |
|------|-----------|---------|
| `get_active_firewall_rules` | G->A | Query iptables rules |
| `active_firewall_rules_response` | A->G | Return rules |
| `remove_firewall_rule` | G->A | Delete specific rule |
| `remove_firewall_rule_response` | A->G | Confirm removal |
| `killswitch.enable` | G->A | Enable network kill switch |
| `killswitch.disable` | G->A | Disable kill switch |
| `killswitch.update` | G->A | Update kill switch whitelist |

### CrowdSec (12 types)

| Type | Direction | Purpose |
|------|-----------|---------|
| `crowdsec_service_control` | G->A | Start/stop/restart |
| `crowdsec_settings_update` | G->A | Update configuration |
| `crowdsec_status_update` | A->G | Status change |
| `crowdsec_metrics` | A->G | Metrics report |
| `crowdsec_alert` | A->G | Alert event |
| `crowdsec_decision` | A->G | Ban/whitelist decision |
| `crowdsec_decisions_full_sync` | A->G | Full decision sync |
| `crowdsec_check_update_response` | A->G | Update availability |
| `crowdsec_perform_update_response` | A->G | Update result |
| `crowdsec_settings_update_response` | A->G | Settings update confirm |
| `crowdsec_install_progress` | A->G | Installation progress (7 steps) |
| `whitelist_file_update` | A->G | Whitelist file change detected |

### Suricata (16 types)

| Type | Direction | Purpose |
|------|-----------|---------|
| `suricata_install` | G->A | Install Suricata |
| `suricata_start/stop/restart` | G->A | Service control |
| `suricata_get_status` | G->A | Query status |
| `suricata_get_alerts` | G->A | Query alerts |
| `suricata_reload_rules` | G->A | Hot-reload rules |
| `suricata_config_update` | G->A | Update configuration |
| `suricata_update_home_net` | G->A | Update HOME_NET |
| `suricata_status_update` | A->G | Status change |
| `suricata_check_update_response` | A->G | Update availability |
| `suricata_check_ruleset_update_response` | A->G | Ruleset update availability |
| `suricata_update_rules_response` | A->G | Rules update result |
| `suricata_home_net_update_result` | A->G | HOME_NET update result |
| `suricata_alert` | A->G | IDS alert event |
| `suricata_install_progress` | A->G | Installation progress |

### Device Posture

| Type | Direction | Purpose |
|------|-----------|---------|
| `posture_sync` | G->A | Sync posture requirements |
| `posture_config` | G->A | Configure posture checks |
| `posture_enforcement` | G->A | Enforce compliance (warn/block/quarantine) |
| `posture_report` | A->G | Report device compliance state |

### Traffic Flows

| Type | Direction | Purpose |
|------|-----------|---------|
| `traffic_flow_config` | G->A | Configure flow monitoring |
| `traffic_flow_report` | A->G | Report network flows |

### System Management

| Type | Direction | Purpose |
|------|-----------|---------|
| `drift_detected` | A->G | Configuration drift found |
| `interface_state_change` | A->G | Interface link state changed |
| `route_discovery` | A->G | Kernel routes discovered at startup |
| `system_activity_event` | A->G | Service start/stop, reboot events |
| `update_check_result` | A->G | Package update availability |
| `upgrade_output` | A->G | Upgrade progress |
| `upgrade_complete` | A->G | Upgrade finished |
| `agent_binary_update` | G->A | Push new agent binary |
| `agent_binary_update_status` | A->G | Binary update progress |

### Agent Backup (9 types)

| Type | Direction | Purpose |
|------|-----------|---------|
| `agent_backup.create` | G->A | Create backup |
| `agent_backup.list` | G->A | List backups |
| `agent_backup.download` | G->A | Download backup |
| `agent_backup.restore` | G->A | Restore from backup |
| `agent_backup.delete` | G->A | Delete backup |
| `agent_backup_status` | A->G | Operation status |
| `agent_backup_list` | A->G | Available backups list |
| `agent_backup_data` | A->G | Backup data (streamed) |
| `agent_backup_delete_result` | A->G | Deletion result |

### Log Management

| Type | Direction | Purpose |
|------|-----------|---------|
| `log_config_update` | G->A | Update logging config |
| `log_rotation_config_sync` | G->A | Push log rotation settings |
| `log_rotation_config_ack` | A->G | Acknowledge rotation config |
| `log_rotation_status` | A->G | Rotation status |

### NAT Traversal

| Type | Direction | Purpose |
|------|-----------|---------|
| `tcp_tunnel_config_sync` | G->A | Push TCP tunnel config |
| `tcp_tunnels_sync` | G->A | Sync tunnel list |

---

## Message Count by Category

| Category | Count |
|----------|-------|
| Auth & Heartbeat | 4 |
| Command & Response | 5 |
| Metrics & Logging | 7 |
| Configuration | 5 |
| WireGuard | 4 |
| OpenVPN (all) | 24 |
| IPSec (all) | 18 |
| Overlay & Multi-Hop | 25+ |
| Routing & DNS | 12 |
| Firewall & Kill Switch | 7 |
| CrowdSec | 12 |
| Suricata | 16 |
| Device Posture | 4 |
| Traffic Flows | 2 |
| System Management | 7 |
| Agent Backup | 9 |
| Log Management | 4 |
| NAT Traversal | 2 |
| **Total** | **~165 cases** |
