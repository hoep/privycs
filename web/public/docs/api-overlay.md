# Overlay and Shield API

Manage overlay network providers, exit points, shield connections, and routing policies. All endpoints require authentication. Endpoints marked **(Admin)** require an administrative role.

---

## Overlay Providers

### Import Provider

**`POST /api/v1/overlay/providers/import`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/providers/import" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Mullvad SE",
    "type": "wireguard",
    "config": "[Interface]\nPrivateKey=...\nAddress=10.66.212.40/32\nDNS=10.64.0.1\n\n[Peer]\nPublicKey=...\nEndpoint=185.213.154.68:51820\nAllowedIPs=0.0.0.0/0"
  }'
```

```json
{
  "id": "prov_c1d2e3",
  "name": "Mullvad SE",
  "type": "wireguard",
  "country": "SE",
  "status": "inactive",
  "message": "Provider imported successfully"
}
```

---

### List Providers

Returns all configured overlay providers.

**`GET /api/v1/overlay/providers`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/overlay/providers" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "providers": [
    {
      "id": "prov_c1d2e3",
      "name": "Mullvad SE",
      "type": "wireguard",
      "country": "SE",
      "city": "Stockholm",
      "status": "active",
      "health": "healthy",
      "latency_ms": 18,
      "created_at": "2026-03-15T10:20:00Z"
    }
  ],
  "total": 1
}
```

---

### Activate / Deactivate Provider

**`POST /api/v1/overlay/providers/{id}/activate`** &mdash; Requires Admin

**`POST /api/v1/overlay/providers/{id}/deactivate`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/providers/prov_c1d2e3/activate" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "id": "prov_c1d2e3",
  "status": "active",
  "message": "Provider activated successfully"
}
```

---

### Health Check Provider

Runs an on-demand health check against the provider endpoint.

**`POST /api/v1/overlay/providers/{id}/health-check`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/providers/prov_c1d2e3/health-check" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "id": "prov_c1d2e3",
  "health": "healthy",
  "latency_ms": 21,
  "packet_loss_percent": 0.0,
  "checked_at": "2026-04-11T09:50:00Z"
}
```

---

### Delete Provider

Removes an overlay provider. The provider must be deactivated first.

**`DELETE /api/v1/overlay/providers/{id}`** &mdash; Requires Admin

```bash
curl -s -X DELETE "YOUR_API_URL/api/v1/overlay/providers/prov_c1d2e3" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "message": "Provider deleted successfully"
}
```

---

## Routing Policy

### Get Routing Policy

Returns the current overlay routing policy that determines how client traffic is routed through exit points.

**`GET /api/v1/overlay/routing-policy`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/overlay/routing-policy" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "mode": "geo_nearest",
  "fallback": "direct",
  "exclude_domains": ["*.local", "10.0.0.0/8"],
  "updated_at": "2026-04-01T12:00:00Z"
}
```

---

### Set Routing Policy

Updates the overlay routing policy.

**`PUT /api/v1/overlay/routing-policy`** &mdash; Requires Admin

```bash
curl -s -X PUT "YOUR_API_URL/api/v1/overlay/routing-policy" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "mode": "round_robin",
    "fallback": "block",
    "exclude_domains": ["*.local", "10.0.0.0/8", "192.168.0.0/16"]
  }'
```

```json
{
  "mode": "round_robin",
  "fallback": "block",
  "message": "Routing policy updated"
}
```

---

## Active Shields

### List Active Shields

Returns all currently active shield connections protecting client traffic.

**`GET /api/v1/overlay/shields`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/overlay/shields" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "shields": [
    {
      "id": "shld_a1b2c3",
      "client_id": "conn_a1b2c3",
      "client_name": "laptop-alice",
      "exit_id": "exit_aa11bb",
      "exit_name": "Frankfurt DE",
      "protocol": "wireguard",
      "status": "active",
      "rx_bytes": 52428800,
      "tx_bytes": 104857600,
      "connected_since": "2026-04-11T07:15:00Z"
    }
  ],
  "total": 1
}
```

---

### Shield Details

**`GET /api/v1/overlay/shields/{id}`** &mdash; Requires Authentication

Returns full details for a specific shield connection including latency and traffic counters.

---

### Change Shield Exit

Switches the exit point for an active shield connection without dropping the client.

**`POST /api/v1/overlay/shields/{id}/change-exit`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/shields/shld_a1b2c3/change-exit" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"exit_id": "exit_bb22cc"}'
```

```json
{
  "id": "shld_a1b2c3",
  "previous_exit": "exit_aa11bb",
  "new_exit": "exit_bb22cc",
  "message": "Exit changed successfully"
}
```

---

## Exit Points and Statistics

**`GET /api/v1/overlay/exits`** &mdash; Requires Authentication. Returns all exit points with status and client counts.

**`GET /api/v1/overlay/shields/stats`** &mdash; Requires Authentication. Returns aggregate shield statistics.

```bash
curl -s -X GET "YOUR_API_URL/api/v1/overlay/shields/stats" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "active_shields": 12,
  "total_rx_bytes": 2147483648,
  "total_tx_bytes": 4294967296,
  "exits_in_use": 3,
  "average_latency_ms": 19
}
```

---

## OpenVPN Overlay Providers

CRUD and toggle operations for OpenVPN-based overlay providers. Same semantics as WireGuard providers above.

**`GET /api/v1/overlay/openvpn/providers`** &mdash; Requires Authentication

**`POST /api/v1/overlay/openvpn/providers`** &mdash; Requires Admin

**`PUT /api/v1/overlay/openvpn/providers/{id}`** &mdash; Requires Admin

**`DELETE /api/v1/overlay/openvpn/providers/{id}`** &mdash; Requires Admin

**`POST /api/v1/overlay/openvpn/providers/{id}/toggle`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/openvpn/providers" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "NordVPN US East",
    "config_file": "client\ndev tun\nproto udp\nremote us-east.vpn.example.com 1194\n...",
    "username": "user123",
    "password": "pass456"
  }'
```

```json
{
  "id": "ovpn_prov_d4e5f6",
  "name": "NordVPN US East",
  "status": "inactive",
  "message": "OpenVPN provider created"
}
```

---

## OpenVPN Overlay Exits

Manage OpenVPN-specific exit points and their operational state.

**`GET /api/v1/overlay/openvpn/exits`** &mdash; Requires Authentication

**`POST /api/v1/overlay/openvpn/exits`** &mdash; Requires Admin

**`PUT /api/v1/overlay/openvpn/exits/{id}`** &mdash; Requires Admin

**`DELETE /api/v1/overlay/openvpn/exits/{id}`** &mdash; Requires Admin

**`POST /api/v1/overlay/openvpn/exits/{id}/activate`** &mdash; Requires Admin

**`POST /api/v1/overlay/openvpn/exits/{id}/deactivate`** &mdash; Requires Admin

**`GET /api/v1/overlay/openvpn/exits/{id}/status`** &mdash; Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/overlay/openvpn/exits/ovpn_exit_g7h8/status" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```json
{
  "id": "ovpn_exit_g7h8",
  "name": "US East OpenVPN",
  "status": "active",
  "connected_clients": 5,
  "uptime_seconds": 864000
}
```

---

## Exit Templates

Reusable exit point configuration templates.

**`GET /api/v1/overlay/exit-templates`** &mdash; Requires Authentication

**`POST /api/v1/overlay/exit-templates`** &mdash; Requires Admin

**`PUT /api/v1/overlay/exit-templates/{id}`** &mdash; Requires Admin

**`DELETE /api/v1/overlay/exit-templates/{id}`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/exit-templates" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "EU Standard WireGuard", "protocol": "wireguard", "mtu": 1380, "dns": ["10.64.0.1"]}'
```

```json
{
  "id": "tmpl_i9j0k1",
  "name": "EU Standard WireGuard",
  "protocol": "wireguard",
  "message": "Template created"
}
```

---

## Interface-Exit Assignments

Link exit points to VPN interfaces for overlay routing.

**`POST /api/v1/overlay/assignments`** &mdash; Requires Admin

**`GET /api/v1/overlay/assignments`** &mdash; Requires Authentication

**`DELETE /api/v1/overlay/assignments/{id}`** &mdash; Requires Admin

```bash
curl -s -X POST "YOUR_API_URL/api/v1/overlay/assignments" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"interface_id": "intf_7f3a2b", "exit_id": "exit_aa11bb"}'
```

```json
{
  "id": "asgn_l2m3n4",
  "interface_id": "intf_7f3a2b",
  "exit_id": "exit_aa11bb",
  "message": "Assignment created"
}
```
