# Users & Agents API

## User Management (Admin Required)

### List Users
`GET /api/v1/users` (Admin)

**Query Parameters:**

| Parameter | Default | Description |
|-----------|---------|-------------|
| `page` | 1 | Page number |
| `page_size` | 50 | Results per page |
| `sort` | created_at | Sort field |
| `order` | DESC | Sort order (DESC/ASC) |

**Response:**
```json
{
  "users": [
    {
      "id": "string",
      "email": "string",
      "first_name": "string",
      "last_name": "string",
      "role": "admin|manager|user|viewer",
      "is_active": true,
      "mfa_enabled": true,
      "passkeys_enabled": true,
      "oauth_enabled": true,
      "oauth_providers": ["google", "github"],
      "created_at": "ISO8601",
      "last_login_at": "ISO8601",
      "login_count": 42,
      "is_online": true,
      "session_count": 2
    }
  ],
  "total_count": 100,
  "page": 1,
  "page_size": 50
}
```

### Get User
`GET /api/v1/users/{id}` (Admin)

Returns single user object.

### Create User
`POST /api/v1/users` (Admin)

**Request:**
```json
{
  "first_name": "string",
  "last_name": "string",
  "email": "string",
  "password": "string",
  "role": "admin|manager|user|viewer"
}
```

**Status Codes:**
- 201: Created
- 409: Email exists

### Update User
`PUT /api/v1/users/{id}` (Admin)

**Request (all fields optional):**
```json
{
  "first_name": "string",
  "last_name": "string",
  "email": "string",
  "role": "string",
  "is_active": true
}
```

### Update Role
`PUT /api/v1/users/{id}/role` (Admin)

**Request:**
```json
{"role": "admin|manager|user|viewer"}
```

Cannot remove own admin role (403).

### Toggle Active
`POST /api/v1/users/{id}/toggle-active` (Admin)

No request body. Toggles the user's `is_active` status.

Cannot deactivate self (403).

### Delete User
`DELETE /api/v1/users/{id}` (Admin)

Cannot delete self (403).

### User Stats
`GET /api/v1/users/stats` (Admin)

**Response:**
```json
{
  "total_users": 150,
  "active_users": 142,
  "online_users": 23,
  "users_by_role": {
    "admin": 3,
    "manager": 12,
    "user": 120,
    "viewer": 15
  },
  "mfa_enabled_users": 89,
  "passkey_users": 34,
  "recent_signups": 7,
  "unverified_users": 4
}
```

### User Avatar

**Get Avatar:**
`GET /api/v1/user/avatar` (Auth)

Returns the current user's avatar.

**Upload Avatar:**
`POST /api/v1/user/avatar` (Auth)

**Request:**
```json
{
  "avatar": "base64-encoded-image-data",
  "mimeType": "image/png"
}
```

**Delete Avatar:**
`DELETE /api/v1/user/avatar` (Auth)

---

## Agent Management (Admin Required)

### List Agents
`GET /api/v1/agents` (Auth)

Returns all registered agents.

### Agent Status
`GET /api/v1/agents/status` (Auth)

Returns agents with `agent_id` field (used for filtering).

### Agent Detail
`GET /api/v1/agents/{id}` (Auth)

### Update Agent
`PUT /api/v1/agents/{id}` (Admin)

### Delete Agent
`DELETE /api/v1/agents/{id}` (Admin)

### Agent Health
`GET /api/v1/admin/agent/{id}/health` (Admin)

---

## Enrollment Tokens

### Create Token
`POST /api/v1/admin/enrollment-tokens` (Admin)

**Request:**
```json
{
  "label": "string (required)",
  "location": "string",
  "expiry_hours": 24,
  "max_uses": 1,
  "tags": ["production", "datacenter-eu"]
}
```

**Response:** Token object with plaintext token value (only returned once at creation time).

### List Tokens
`GET /api/v1/admin/enrollment-tokens` (Admin)

Returns tokens with stats:
- `active`: Number of active (unused, unexpired) tokens
- `used`: Number of fully consumed tokens
- `expired`: Number of expired tokens

### Revoke Token
`DELETE /api/v1/admin/enrollment-tokens/{id}` (Admin)

**Query Parameters:**
- `purge`: `true` for permanent deletion (default: soft revoke)

### Install Script
`GET /api/v1/admin/enrollment-tokens/{id}/install-script` (Token Auth)

Returns bash install script as `text/plain`.

**Status Codes:**
- 200: Script returned
- 410: Token expired or revoked

---

## Connect Enrollment (Privycs Connect Client)

### Create Connect Token
`POST /api/v1/connect/enrollment-tokens` (Admin)

**Request:**
```json
{
  "label": "string",
  "interface_id": 1,
  "peer_type": "connect_client",
  "tunnel_type": "full|split",
  "server_networks": "10.0.0.0/8",
  "dns_override": "10.100.10.150",
  "expires_in_hours": 24,
  "max_uses": 1
}
```

### List Connect Tokens
`GET /api/v1/connect/enrollment-tokens` (Admin)

**Query Parameters:**
- `interface_id`: Filter by interface ID

### Revoke Connect Token
`DELETE /api/v1/connect/enrollment-tokens/{id}` (Admin)

**Query Parameters:**
- `permanent`: `true` for permanent deletion (default: soft revoke)

### Enroll Device
`POST /api/v1/connect/enroll` (Public, Token Auth)

**Request:**
```json
{
  "token": "enrollment-token-string",
  "hostname": "my-laptop",
  "os": "linux|darwin|windows",
  "arch": "amd64|arm64",
  "version": "1.0.0"
}
```

**Response:** Full WireGuard configuration, JWT connect_token for ongoing authentication, and NAT traversal information.

### Refresh Credentials
`GET /api/v1/connect/refresh` (Connect JWT Auth)

Returns fresh NAT traversal credentials.

### Download Binary
`GET /api/v1/connect/download/{os}/{arch}` (Public)

**Path Parameters:**
- `os`: `linux`, `darwin`, or `windows`
- `arch`: `amd64` or `arm64`

Returns binary as `application/octet-stream`.

### Install Script
`GET /install.sh` (Public)

Returns auto-generated install script that detects OS/arch and downloads the appropriate binary.
