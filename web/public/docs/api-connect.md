# Connect Enrollment API

Manage Privycs Connect client enrollment. Admin endpoints manage enrollment tokens. Client endpoints use token-based authentication for initial enrollment and JWT for subsequent requests.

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
