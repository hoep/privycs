# WireGuard Peer Configuration Guide

**Version:** 0.7.1.76
**Date:** 2025-11-07
**Status:** Production Ready

## Overview

Privycs 2.0 supports comprehensive WireGuard peer configuration for multiple use cases:
- **Site-to-Site VPN** (router peers connecting entire networks)
- **Road Warrior Full Tunnel** (client peers routing all traffic through VPN)
- **Road Warrior Split Tunnel** (client peers routing only specific networks through VPN)

## Database Schema

### New Fields in `wireguard_peers` Table

```sql
-- Peer's own WireGuard VPN IP address
wg_interface_ip TEXT
-- Example: '10.100.111.1/32'
-- Used in [Interface] Address section of peer config

-- Networks behind this peer (for Site-to-Site VPN)
peer_networks TEXT
-- Example: '192.168.9.0/24,10.10.10.0/24,10.10.20.0/24'
-- Used in server-side config AllowedIPs for this peer

-- Networks behind the server (for peer config)
server_networks TEXT
-- Example: '10.100.111.0/24,172.16.0.0/12'
-- Used in peer-side config AllowedIPs to reach server networks
```

### Migrations Applied

- **051_add_wg_interface_ip_to_peers.sql** - Adds `wg_interface_ip` field
- **052_split_peer_networks.sql** - Adds `peer_networks` and `server_networks` fields

## Configuration Scenarios

### 1. Site-to-Site VPN (Router Peer)

**Use Case:** Connect two office networks via WireGuard tunnel

**Database Configuration:**
```json
{
  "peer_name": "Homesite Office",
  "peer_type": "router",
  "wg_interface_ip": "10.100.111.1/32",
  "peer_networks": "192.168.9.0/24,10.10.10.0/24,10.10.20.0/24,10.10.30.0/24",
  "server_networks": "10.100.111.0/24",
  "public_key": "FOkC3pKYQLWZlkpO1N6gQsJ+QVM1CBmdZyI4093DpXE=",
  "private_key_encrypted": "[encrypted]",
  "preshared_key_encrypted": "[encrypted]",
  "persistent_keepalive": 5
}
```

**Generated Peer Configuration (`/etc/wireguard/homesite.conf`):**
```ini
[Interface]
Address = 10.100.111.1/32
PrivateKey = ***REMOVED***
DNS = 10.100.10.8, 10.100.11.8

[Peer]
PublicKey = TDua4SbXmf7zkFXF1dPRMyHrv0EofVHb3P/qgJa5dxY=
PresharedKey = ***REMOVED***
AllowedIPs = 10.100.111.0/24
Endpoint = vpn1.example.com:51821
PersistentKeepalive = 5
```

**Server-Side Configuration (for this peer):**
```ini
[Peer]
PublicKey = FOkC3pKYQLWZlkpO1N6gQsJ+QVM1CBmdZyI4093DpXE=
PresharedKey = ***REMOVED***
AllowedIPs = 192.168.9.0/24, 10.10.10.0/24, 10.10.20.0/24, 10.10.30.0/24
```

**Traffic Flow:**
- Client → Server: Routes to server networks (10.100.111.0/24)
- Server → Client: Routes to peer networks (192.168.9.0/24, etc.)

---

### 2. Road Warrior - Full Tunnel

**Use Case:** Employee laptop routing all internet traffic through company VPN

**Database Configuration:**
```json
{
  "peer_name": "Employee Laptop",
  "peer_type": "client",
  "wg_interface_ip": "10.100.10.50/32",
  "allowed_ips": "0.0.0.0/0, ::/0",
  "public_key": "Abc123...",
  "private_key_encrypted": "[encrypted]",
  "persistent_keepalive": 25
}
```

**Generated Peer Configuration:**
```ini
[Interface]
Address = 10.100.10.50/32
PrivateKey = [decrypted]
DNS = 10.100.10.8, 10.100.11.8

[Peer]
PublicKey = TDua4SbXmf7zkFXF1dPRMyHrv0EofVHb3P/qgJa5dxY=
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = vpn1.example.com:51821
PersistentKeepalive = 25
```

**Traffic Flow:**
- All traffic (internet + company networks) routes through VPN
- Split DNS: company domains resolved by internal DNS

---

### 3. Road Warrior - Split Tunnel

**Use Case:** Employee laptop accessing only company networks via VPN, internet direct

**Database Configuration:**
```json
{
  "peer_name": "Remote Developer",
  "peer_type": "client",
  "wg_interface_ip": "10.100.10.75/32",
  "allowed_ips": "10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12",
  "public_key": "Xyz789...",
  "private_key_encrypted": "[encrypted]",
  "persistent_keepalive": 25
}
```

**Generated Peer Configuration:**
```ini
[Interface]
Address = 10.100.10.75/32
PrivateKey = [decrypted]
DNS = 10.100.10.8, 10.100.11.8

[Peer]
PublicKey = TDua4SbXmf7zkFXF1dPRMyHrv0EofVHb3P/qgJa5dxY=
AllowedIPs = 10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12
Endpoint = vpn1.example.com:51821
PersistentKeepalive = 25
```

**Traffic Flow:**
- Company networks (10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12) → VPN
- Internet traffic → Direct (not through VPN)
- Optimal performance for large file downloads, video conferencing

---

## API Response Structure

### GET `/api/v1/wireguard/peers/{peer_id}/client-config`

**Router Peer Response:**
```json
{
  "success": true,
  "config": {
    "peer_id": "3940",
    "peer_name": "Homesite",
    "peer_type": "router",
    "peer_address": "10.100.111.1/32",
    "peer_public_key": "FOkC3pKYQLWZlkpO1N6gQsJ+QVM1CBmdZyI4093DpXE=",
    "peer_private_key": "***REMOVED***",
    "preshared_key": "***REMOVED***",
    "allowed_ips": "10.100.111.0/24",
    "peer_networks": "192.168.9.0/24,10.10.10.0/24,10.10.20.0/24,10.10.30.0/24",
    "server_networks": "10.100.111.0/24",
    "server_public_key": "TDua4SbXmf7zkFXF1dPRMyHrv0EofVHb3P/qgJa5dxY=",
    "server_endpoint": "vpn1.example.com",
    "server_port": 51821,
    "interface_id": 86,
    "interface_name": "wgRouter1",
    "dns": "10.100.10.8, 10.100.11.8",
    "persistent_keepalive": 5
  }
}
```

**Client Peer Response (Split Tunnel):**
```json
{
  "success": true,
  "config": {
    "peer_id": "1234",
    "peer_name": "Remote Developer",
    "peer_type": "client",
    "peer_address": "10.100.10.75/32",
    "peer_public_key": "Xyz789...",
    "peer_private_key": "[decrypted]",
    "allowed_ips": "10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12",
    "server_public_key": "TDua4SbXmf7zkFXF1dPRMyHrv0EofVHb3P/qgJa5dxY=",
    "server_endpoint": "vpn1.example.com",
    "server_port": 51821,
    "interface_id": 42,
    "interface_name": "wgMain",
    "dns": "10.100.10.8, 10.100.11.8",
    "persistent_keepalive": 25
  }
}
```

## Configuration Logic

### Peer Address Determination

```go
// Priority order for [Interface] Address field:
1. Use wg_interface_ip if set (PREFERRED - always populate this)
2. Fallback for legacy client peers: use first allowed_ip if it's a host IP (/32)
3. For router peers without wg_interface_ip: manual configuration required
```

### AllowedIPs Determination

```go
// For router peers:
if peer_type == "router" {
    // Use server_networks → what networks this peer can reach through server
    allowed_ips = server_networks
}

// For client peers:
if peer_type == "client" {
    // Use allowed_ips as-is → supports both full tunnel and split tunnel
    allowed_ips = allowed_ips  // No modification
}
```

## Best Practices

### 1. Always Set `wg_interface_ip`

**✓ CORRECT:**
```sql
INSERT INTO wireguard_peers (
    peer_name, peer_type, wg_interface_ip, allowed_ips, ...
) VALUES (
    'Employee Laptop', 'client', '10.100.10.50/32', '0.0.0.0/0', ...
);
```

**✗ WRONG:**
```sql
INSERT INTO wireguard_peers (
    peer_name, peer_type, allowed_ips, ...
) VALUES (
    'Employee Laptop', 'client', '10.0.0.0/8', ...
);
-- wg_interface_ip is NULL, fallback logic tries to use 10.0.0.0/8 as Address (INCORRECT!)
```

### 2. Router Peer Configuration

**Required Fields:**
- `peer_type = 'router'`
- `wg_interface_ip` - peer's VPN IP (e.g., 10.100.111.1/32)
- `peer_networks` - networks behind this peer (used in server config)
- `server_networks` - networks behind server (used in peer config)

### 3. Split Tunnel Configuration

**Client Peer with Split Tunnel:**
```sql
UPDATE wireguard_peers SET
    wg_interface_ip = '10.100.10.75/32',
    allowed_ips = '10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12'
WHERE id = 1234 AND peer_type = 'client';
```

**Result:**
- Address = 10.100.10.75/32 (from wg_interface_ip)
- AllowedIPs = 10.0.0.0/8, 192.168.0.0/16, 172.16.0.0/12 (from allowed_ips)

## Troubleshooting

### Issue: Router peer has networks in Address field

**Symptom:**
```ini
[Interface]
Address = 192.168.9.0/24,10.10.10.0/24  # WRONG!
```

**Solution:**
```sql
-- Set proper wg_interface_ip
UPDATE wireguard_peers
SET wg_interface_ip = '10.100.111.1/32',
    peer_networks = '192.168.9.0/24,10.10.10.0/24',
    server_networks = '10.100.111.0/24'
WHERE id = 3940;
```

### Issue: Split tunnel client shows incorrect Address

**Symptom:**
```ini
[Interface]
Address = 10.0.0.0/8  # Network range instead of host IP!
```

**Solution:**
```sql
-- Explicitly set wg_interface_ip
UPDATE wireguard_peers
SET wg_interface_ip = '10.100.10.75/32'
WHERE id = 1234;
```

## Testing

### Verify Router Peer Configuration

```bash
#!/bin/bash
TOKEN=$(curl -s -X POST http://localhost:8090/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"Testuser007#"}' | jq -r '.token')

curl -s http://localhost:8090/api/v1/wireguard/peers/3940/client-config \
  -H "Authorization: Bearer $TOKEN" | jq '.config | {
    peer_type,
    peer_address,
    allowed_ips,
    peer_networks,
    server_networks
  }'
```

**Expected Output:**
```json
{
  "peer_type": "router",
  "peer_address": "10.100.111.1/32",
  "allowed_ips": "10.100.111.0/24",
  "peer_networks": "192.168.9.0/24,10.10.10.0/24,10.10.20.0/24,10.10.30.0/24",
  "server_networks": "10.100.111.0/24"
}
```

## Migration Notes

### Existing Peers

The migrations automatically handle existing peers:

**Migration 051:**
- Populates `wg_interface_ip` for client peers from first `allowed_ip` (if it's a host IP)
- Router peers need manual configuration

**Migration 052:**
- Migrates `allowed_ips` → `peer_networks` for router peers
- Client peers keep `allowed_ips` unchanged

### Manual Updates Required

For router peers created before v0.7.1.76:
```sql
-- Example: Homesite router peer
UPDATE wireguard_peers SET
    wg_interface_ip = '10.100.111.1/32',
    server_networks = '10.100.111.0/24'
WHERE id = 3940 AND peer_type = 'router';
```

---

## References

- Migrations: `/migrations/051_add_wg_interface_ip_to_peers.sql`, `052_split_peer_networks.sql`
- Implementation: `/cmd/gateway/wireguard_client_config.go`
- API Documentation: OpenAPI specification (coming soon)

**Last Updated:** 2025-11-07 by Claude Code
**Version:** v0.7.1.76 (Build #411)
