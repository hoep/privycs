# Connect & Self-Service API

Manage Privycs Connect client enrollment and user self-service config downloads. Admin endpoints manage enrollment tokens. Client endpoints use token-based authentication for initial enrollment and JWT for subsequent requests. Self-service endpoints support API Key authentication for desktop/mobile clients.

---

## User Self-Service Config API

These endpoints allow authenticated users to list and download their own VPN configurations. Authentication via JWT (browser) or API Key (desktop/mobile apps). Users can only access configurations assigned to their account.

### List My Configs

**`GET /api/v1/connect/my-configs`** -- User (JWT or API Key)

Returns all VPN configurations assigned to the authenticated user across all protocols.

```bash
curl -s "YOUR_API_URL/api/v1/connect/my-configs" \
  -H "Authorization: Bearer pvcs_YOUR_API_KEY"
```

```json
{
  "success": true,
  "user": "alice@example.com",
  "count": 12,
  "configs": [
    {
      "id": 13836,
      "peer_name": "Alice Laptop",
      "protocol": "wireguard",
      "interface_name": "wgMobile1",
      "agent_id": "agent-main",
      "vpn_ip": "10.100.110.5",
      "status": "active",
      "last_handshake": "2026-04-13 14:25:35+02"
    },
    {
      "id": 456,
      "peer_name": "Alice Laptop OpenVPN",
      "protocol": "openvpn",
      "interface_name": "ovnMobile1",
      "agent_id": "agent-main",
      "vpn_ip": "10.100.120.5",
      "status": "active"
    }
  ]
}
```

Only peers with stored private keys (WireGuard), non-revoked certificates (OpenVPN), and active connections (IPSec) are returned.

### Download Specific Config

**`GET /api/v1/connect/my-configs/{protocol}-{id}`** -- User (JWT or API Key)

Downloads a complete VPN configuration with all secrets (private key, preshared key, certificates). The response is identical to the admin download button in the web UI.

| Parameter | Format | Example |
|-----------|--------|---------|
| protocol-id | `wireguard-{id}` | `wireguard-13836` |
| protocol-id | `openvpn-{id}` | `openvpn-456` |
| protocol-id | `ipsec-{id}` | `ipsec-789` |

**Query Parameters:**

| Parameter | Values | Description |
|-----------|--------|-------------|
| format | `ios` (default), `android` | IPSec profile format (.mobileconfig or .sswan) |

**WireGuard Example:**

```bash
curl -s "YOUR_API_URL/api/v1/connect/my-configs/wireguard-13836" \
  -H "Authorization: Bearer pvcs_YOUR_API_KEY"
```

```json
{
  "success": true,
  "config": {
    "peer_name": "Alice Laptop",
    "peer_address": "10.100.110.5/32, fd42:42:42::5/128",
    "peer_private_key": "BASE64_PRIVATE_KEY",
    "peer_public_key": "BASE64_PUBLIC_KEY",
    "preshared_key": "BASE64_PSK",
    "server_public_key": "BASE64_SERVER_KEY",
    "server_endpoint": "vpn.example.com",
    "server_port": 51820,
    "allowed_ips": "10.10.10.0/24,10.20.10.0/24,...",
    "dns": "10.100.10.150",
    "mtu": 1420,
    "persistent_keepalive": 25
  }
}
```

**OpenVPN Example:**

```bash
curl -s "YOUR_API_URL/api/v1/connect/my-configs/openvpn-456" \
  -H "Authorization: Bearer pvcs_YOUR_API_KEY"
```

```json
{
  "success": true,
  "protocol": "openvpn",
  "name": "Alice Laptop OpenVPN",
  "filename": "Alice Laptop OpenVPN.ovpn",
  "config": "client\ndev tun\nproto udp\n..."
}
```

**Security:**

- Ownership is verified via the `user_id` column -- users cannot download configs belonging to other users (returns 403 "Access denied")
- Private keys are decrypted from AES-256-GCM encrypted storage using the agent encryption key
- All data is transmitted over TLS
- API key usage is logged (request count, last used timestamp)

---

## Create Enrollment Token (Admin)

**`POST /api/v1/connect/enrollment-tokens`** -- Admin

| Field | Type | Description |
|-------|------|-------------|
| enrollment_name | string | Human-readable name for the token |
| expires_in_hours | int | Token validity in hours (default: 24) |
| max_uses | int | Maximum enrollment count (0 = unlimited) |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/connect/enrollment-tokens" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"enrollment_name": "Office Laptops", "expires_in_hours": 48, "max_uses": 10}'
```

```json
{
  "id": 5,
  "token": "pvcs_enroll_a1b2c3d4e5f6...",
  "enrollment_name": "Office Laptops",
  "expires_at": "2026-04-13T12:00:00Z",
  "max_uses": 10,
  "current_uses": 0
}
```

---

## List Enrollment Tokens (Admin)

**`GET /api/v1/connect/enrollment-tokens`** -- Admin

Returns all tokens with usage statistics and expiry status.

---

## Revoke Token (Admin)

**`DELETE /api/v1/connect/enrollment-tokens/{id}`** -- Admin

Immediately invalidates the token. Already-enrolled clients keep their access.

---

## Generate QR Code (Admin)

**`POST /api/v1/connect/enroll/qr`** -- Admin

Generates a QR code encoding `privycs://enroll?gateway=X&token=Y` for mobile enrollment.

| Field | Type | Description |
|-------|------|-------------|
| enrollment_name | string | Name for the generated token |
| expires_in_hours | int | Optional, default: 24 |

```json
{
  "qr_code": "data:image/png;base64,iVBOR...",
  "token": "pvcs_enroll_x9y8z7...",
  "enrollment_url": "privycs://enroll?gateway=vpn.company.com&token=pvcs_enroll_x9y8z7..."
}
```

---

## Enroll Client

**`POST /api/v1/connect/enroll`** -- No authentication required (token-based)

| Field | Type | Description |
|-------|------|-------------|
| enrollment_token | string | Token from admin |
| client_info | object | `{name, os, arch}` |

```bash
privycs-connect enroll --gateway vpn.company.com --token pvcs_enroll_a1b2c3...
```

Returns a client JWT and WireGuard configuration.

---

## Enroll V2 (Multi-Protocol)

**`POST /api/v1/connect/enroll/v2`** -- No authentication required

| Field | Type | Description |
|-------|------|-------------|
| enrollment_token | string | Token from admin |
| protocol | string | `wireguard`, `openvpn`, or `ipsec` |
| client_info | object | `{name, os, arch}` |

Returns configurations for the requested protocol.

---

## Get Config (Connect JWT)

**`GET /api/v1/connect/config/{protocol}`** -- Requires Connect JWT

Returns the current configuration for the specified protocol. Used for config refresh after server-side changes.

---

## Version Check

**`GET /api/v1/connect/version-check`** -- No authentication required

```json
{
  "version": "0.8.1.59",
  "checksum": "sha256:a1b2c3d4...",
  "download_url": "https://www.privycs.com/downloads/privycs-connect-linux-amd64"
}
```

Used by `privycs-connect update` to check for new versions and verify binary integrity.

---

## Install Script

**`GET /install.sh`** -- No authentication required

Returns the interactive installation script. Usage:

```bash
curl -sL https://vpn.company.com/install.sh | sudo bash
```

---

## Binary Download

**`GET /api/v1/connect/download/{os}/{arch}`** -- Requires download authentication

Downloads the privycs-connect binary for the specified platform.
