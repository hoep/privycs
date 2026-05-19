# Unified VPN API

Manage VPN interfaces and connections across all protocols (WireGuard, OpenVPN, IPSec) through a unified API. All endpoints require authentication. Endpoints marked **(Admin)** require an administrative role.

---

## Interfaces

### List All Interfaces

Returns all VPN interfaces across all protocols and agents. Supports optional query parameters to filter by protocol, agent, or role.

**`GET /api/v1/vpn/interfaces`** &mdash; Requires Authentication

| Query Parameter | Type | Description |
|---|---|---|
| `protocol` | string | Filter by protocol: `wireguard`, `openvpn`, `ipsec` |
| `agent_id` | string | Filter by agent ID |
| `role` | string | Filter by role: `overlay_clients`, `overlay_exits`, `shielded_clients` |

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/interfaces?protocol=wireguard&agent_id=ag_01h8x" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "interfaces": [
    {
      "id": "intf_7f3a2b",
      "protocol": "wireguard",
      "name": "wg0",
      "agent_id": "ag_01h8x",
      "agent_name": "gateway-eu-1",
      "role": "overlay_clients",
      "status": "running",
      "listen_port": 51820,
      "address": "10.100.10.1/24",
      "peer_count": 14,
      "rx_bytes": 1482937600,
      "tx_bytes": 3291054080,
      "autostart": true,
      "created_at": "2025-11-02T08:15:00Z"
    }
  ],
  "total": 1
}
```

---

### Interface Statistics

**`GET /api/v1/vpn/interfaces/stats`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/interfaces/stats" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "total_interfaces": 8,
  "by_protocol": {
    "wireguard": 4,
    "openvpn": 2,
    "ipsec": 2
  },
  "by_status": {
    "running": 6,
    "stopped": 2
  },
  "total_connections": 47,
  "total_rx_bytes": 12948376000,
  "total_tx_bytes": 29471028000
}
```

---

### Get Interface by Protocol

Returns full details for a single interface identified by protocol and ID.

**`GET /api/v1/vpn/interfaces/{protocol}/{id}`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/interfaces/wireguard/intf_7f3a2b" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "id": "intf_7f3a2b",
  "protocol": "wireguard",
  "name": "wg0",
  "agent_id": "ag_01h8x",
  "status": "running",
  "listen_port": 51820,
  "address": "10.100.10.1/24",
  "mtu": 1420,
  "dns": ["10.100.10.150"],
  "peer_count": 14,
  "autostart": true,
  "rx_bytes": 1482937600,
  "tx_bytes": 3291054080,
  "last_handshake": "2026-04-11T09:42:18Z"
}
```

---

### Create Interface

Creates a new VPN interface on the specified agent.

**`POST /api/v1/vpn/interfaces`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/vpn/interfaces" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "protocol": "wireguard",
    "agent_id": "ag_01h8x",
    "name": "wg1",
    "listen_port": 51821,
    "address": "10.100.11.1/24",
    "mtu": 1420,
    "role": "overlay_clients",
    "autostart": true
  }'
```

```json
{
  "id": "intf_9c4d1e",
  "protocol": "wireguard",
  "name": "wg1",
  "status": "stopped",
  "message": "Interface created successfully"
}
```

---

### Update Interface

Updates an existing VPN interface configuration.

**`PUT /api/v1/vpn/interfaces/{protocol}/{id}`** &mdash; Requires Admin

```bash
curl -s -X PUT "YOUR_API_URL/api/v1/vpn/interfaces/wireguard/intf_7f3a2b" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "mtu": 1380,
    "dns": ["10.100.10.150", "1.1.1.1"]
  }'
```

```json
{
  "id": "intf_7f3a2b",
  "message": "Interface updated successfully"
}
```

---

### Delete Interface

Permanently removes a VPN interface and all associated connections.

**`DELETE /api/v1/vpn/interfaces/{protocol}/{id}`** &mdash; Requires Admin

```bash
curl -s -X DELETE "YOUR_API_URL/api/v1/vpn/interfaces/wireguard/intf_9c4d1e" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "message": "Interface deleted successfully"
}
```

---

## Interface Control

### Start / Stop / Restart Interface

Controls the operational state of a VPN interface on the agent.

**`POST /api/v1/vpn/interfaces/{protocol}/{id}/start`** &mdash; Requires Admin

**`POST /api/v1/vpn/interfaces/{protocol}/{id}/stop`** &mdash; Requires Admin

**`POST /api/v1/vpn/interfaces/{protocol}/{id}/restart`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/vpn/interfaces/wireguard/intf_7f3a2b/restart" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "id": "intf_7f3a2b",
  "status": "running",
  "message": "Interface restarted successfully"
}
```

---

### Set Autostart

Enables or disables automatic startup of the interface when the agent boots.

**`PUT /api/v1/vpn/interfaces/{protocol}/{id}/autostart`** &mdash; Requires Admin

```bash
curl -s -X PUT "YOUR_API_URL/api/v1/vpn/interfaces/wireguard/intf_7f3a2b/autostart" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"autostart": true}'
```

```json
{
  "id": "intf_7f3a2b",
  "autostart": true,
  "message": "Autostart updated"
}
```

---

## Connections

### List All Connections

Returns all VPN connections (peers, clients, tunnels) across all protocols.

**`GET /api/v1/vpn/connections`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/connections?protocol=wireguard" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "connections": [
    {
      "id": "conn_a1b2c3",
      "protocol": "wireguard",
      "interface_id": "intf_7f3a2b",
      "name": "laptop-alice",
      "status": "connected",
      "allowed_ips": "10.100.10.2/32",
      "endpoint": "203.0.113.42:48291",
      "last_handshake": "2026-04-11T09:41:52Z"
    }
  ]
}
```

---

### Get / Create / Update / Delete Connection

Standard CRUD operations for individual VPN connections.

**`GET /api/v1/vpn/connections/{protocol}/{id}`** &mdash; Requires Authentication

**`POST /api/v1/vpn/connections`** &mdash; Requires Admin

**`PUT /api/v1/vpn/connections/{protocol}/{id}`** &mdash; Requires Admin

**`DELETE /api/v1/vpn/connections/{protocol}/{id}`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/vpn/connections" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "protocol": "wireguard",
    "interface_id": "intf_7f3a2b",
    "name": "phone-bob",
    "allowed_ips": "10.100.10.3/32",
    "tunnel_type": "full",
    "persistent_keepalive": 25
  }'
```

```json
{
  "id": "conn_d4e5f6",
  "protocol": "wireguard",
  "name": "phone-bob",
  "public_key": "xYzAbCdEfGhIjKlMnOpQrStUvWxYz0123456789=",
  "allowed_ips": "10.100.10.3/32",
  "message": "Connection created successfully"
}
```

---

### Download Connection Config

Downloads the client configuration file for a specific connection.

**`GET /api/v1/vpn/connections/{protocol}/{id}/config`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/connections/wireguard/conn_a1b2c3/config" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -o client-wg0.conf
```

Returns the configuration file as `application/octet-stream` with a `Content-Disposition` header.

---

### Bulk Delete Connections

Deletes multiple connections across protocols in a single request. Supports orphan cleanup: WireGuard peers not present in the config file and revoked OpenVPN clients are deleted directly from the database without contacting the agent.

**`POST /api/v1/vpn/connections/bulk-delete`** &mdash; Admin

| Field | Type | Description |
|-------|------|-------------|
| connection_ids | array | Array of `{"protocol": "wireguard", "id": 123}` objects |

Maximum 500 connections per request.

```bash
curl -s -X POST "YOUR_API_URL/api/v1/vpn/connections/bulk-delete" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "connection_ids": [
      {"protocol": "wireguard", "id": 1001},
      {"protocol": "openvpn", "id": 2005},
      {"protocol": "ipsec", "id": 3012}
    ]
  }'
```

**Response:**

```json
{
  "total": 3,
  "success": 2,
  "failed": 1,
  "results": [
    {"protocol": "wireguard", "id": 1001, "success": true, "method": "db_direct"},
    {"protocol": "openvpn", "id": 2005, "success": true, "method": "agent"},
    {"protocol": "ipsec", "id": 3012, "success": false, "error": "agent not connected"}
  ]
}
```

The `method` field indicates how the deletion was performed:
- `agent` -- connection was removed via agent command (peer removed from config, namespace cleaned up)
- `db_direct` -- orphaned entry deleted directly from database (WireGuard peer not in config file, or revoked OpenVPN certificate)

---

## Exit Points

### List Exit Points

Returns all available VPN exit points for overlay routing across
WireGuard, OpenVPN, and IPSec.

**`GET /api/v1/vpn/exits`** &mdash; Requires Authentication

**Query parameters**

| Parameter | Type | Description |
|---|---|---|
| `protocol` | string | Filter by protocol: `wireguard`, `openvpn`, `ipsec` |
| `interface_id` | int | Filter by direct interface |
| `health_status` | string | Filter by health: `healthy`, `degraded`, `unhealthy`, `offline` |
| `country_code` | string | Two-letter country code (e.g. `DE`, `US`) |
| `search` | string | Free-text match against `exit_name`, `city`, `country_code` |
| `page` | int | Pagination, default `1` |
| `page_size` | int | Page size, default `20`, capped at `500` |

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/exits?protocol=wireguard" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "exits": [
    {
      "id": 42,
      "exit_name": "fra-edge-01",
      "protocol": "wireguard",
      "country_code": "DE",
      "city": "Frankfurt",
      "endpoint": "203.0.113.10:51820",
      "health_status": "healthy",
      "is_connected": true,
      "latency_ms": 12,
      "interface_id": 7,
      "interface_name": "wg-overlay",
      "agent_id": "agent_a1b2c3",
      "dns_only": false,
      "created_at": "2026-04-22T08:14:00Z",
      "updated_at": "2026-05-04T07:55:11Z"
    }
  ],
  "total": 1,
  "page": 1,
  "page_size": 20,
  "total_pages": 1
}
```

#### `dns_only` field

When `true`, the exit is excluded from the standard overlay-routing
selection paths (geo, latency, round-robin, failover, and the
cross-protocol cleanup worker) and remains available only for DNS
routing policies. The unified view renders a small `DNS` badge on
exit rows where `dns_only` is true. WireGuard and OpenVPN exits both
expose the field; IPSec rows currently report `false` (the
`unified_provider_exits` view hardcodes the value pending an IPSec
schema decision).

To flip the flag for a WireGuard exit, send
`PUT /api/v1/peers/{id}` with `{"dns_only": true}`. For OpenVPN
exits, see the [OpenVPN API](api-openvpn.md). The unified-view edit
button routes to the right surface for each protocol.

---

### Exit Point Statistics

**`GET /api/v1/vpn/exits/stats`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/vpn/exits/stats" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "total_exits": 5,
  "active_exits": 4,
  "total_connected_clients": 31,
  "average_load_percent": 28
}
```

---

## Key Management

### Generate WireGuard Key Pair

Generates a new WireGuard private/public key pair. The private key is returned once and is not stored.

**`POST /api/v1/vpn/protocols/wireguard/keypair`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/vpn/protocols/wireguard/keypair" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "private_key": "oG7EQTX5K3YFPx1mN+rBvSYiJkLmDeFgHiAbCdEfQ=",
  "public_key": "aBcDeFgHiJkLmNoPqRsTuVwXyZ0123456789+abc="
}
```

---

## Digital Twins

A digital twin is a managed clone of a source interface (any protocol, including all peers/clients/connections) on another agent. The clone is server-side read-only -- the gateway rejects edits to the clone and its entities -- and is kept converged with its source by the autosync subsystem (event-driven, with a periodic backstop). The source is the single point of change.

### Create a Twin (clone onto another agent)

Clones an existing interface onto a target agent and records the twin link. Addresses are re-homed into the target subnet while the host identity is preserved. Runs as a migration job; poll the job for completion.

**`POST /api/v1/interfaces/twin`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces/twin" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "interface_id": 42,
    "source_agent_id": "ag_01h8x",
    "target_agent_id": "ag_07p2k",
    "protocol": "wireguard",
    "name_override": "wg-twin",
    "address_override": "10.100.20.1/24",
    "autosync": true
  }'
```

```json
{
  "success": true,
  "job": { "id": "job_3f1a", "status": "pending" }
}
```

---

### Marry Two Existing Interfaces

Links an already-existing interface as the managed clone of a source, without cloning. Refused (409) if the target is already a clone or is itself a twin source.

**`POST /api/v1/interfaces/twin/link`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces/twin/link" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "source_interface_id": 42,
    "clone_interface_id": 77,
    "protocol": "wireguard",
    "autosync": true
  }'
```

```json
{ "success": true, "twin_id": 5 }
```

---

### Twin Status

Reports whether a clone interface is part of a twin and its autosync state. Useful for UIs that do not carry the unified payload's twin fields.

**`GET /api/v1/interfaces/twin/status?protocol={p}&clone_interface_id={id}`** &mdash; Requires Admin

```bash
curl -s "YOUR_API_URL/api/v1/interfaces/twin/status?protocol=wireguard&clone_interface_id=77" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "success": true,
  "linked": true,
  "twin_id": 5,
  "autosync": true,
  "source_interface_id": 42,
  "protocol": "wireguard"
}
```

---

### Toggle Autosync

Enables or disables autosync on an existing twin at any time (no re-link required).

**`POST /api/v1/interfaces/twin/autosync`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces/twin/autosync" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "protocol": "wireguard", "clone_interface_id": 77, "autosync": false }'
```

```json
{ "success": true, "autosync": false }
```

---

### Unlink a Twin (release-only)

Removes the twin relationship. The clone interface and all its peers/clients/connections are kept intact and become editable again immediately; autosync stops. Nothing is deleted.

**`POST /api/v1/interfaces/twin/unlink`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/interfaces/twin/unlink" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{ "protocol": "wireguard", "clone_interface_id": 77 }'
```

```json
{ "success": true, "message": "twin unlinked; clone interface released and left intact" }
```

---

### Autosync Settings

Global, hot-tunable settings for the twin autosync subsystem (single row). Values are clamped to the documented minimums; the response echoes the effective (clamped, env-applied) values. See the [Settings Reference](settings.md) for field semantics.

**`GET /api/v1/interfaces/twin/settings`** &mdash; Requires Admin
**`PUT /api/v1/interfaces/twin/settings`** &mdash; Requires Admin

```bash
curl -s -X PUT "YOUR_API_URL/api/v1/interfaces/twin/settings" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "autosync_enabled": true,
    "backstop_enabled": true,
    "backstop_interval_min": 15,
    "event_debounce_s": 10,
    "max_per_tick": 25,
    "delete_confirm_passes": 2
  }'
```

```json
{
  "success": true,
  "settings": {
    "autosync_enabled": true,
    "backstop_enabled": true,
    "backstop_interval_min": 15,
    "event_debounce_s": 10,
    "max_per_tick": 25,
    "delete_confirm_passes": 2
  }
}
```
