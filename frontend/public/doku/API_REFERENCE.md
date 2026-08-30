# API Reference

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production API
**Compliance:** Enterprise-Grade REST API

---

## Table of Contents

1. [Overview](#overview)
2. [Authentication](#authentication)
3. [API Conventions](#api-conventions)
4. [Authentication Endpoints](#authentication-endpoints)
5. [WireGuard Management](#wireguard-management)
6. [Routing Management](#routing-management)
7. [Security and Threats](#security-and-threats)
8. [Monitoring and Metrics](#monitoring-and-metrics)
9. [User Management](#user-management)
10. [System and Health](#system-and-health)
11. [Error Handling](#error-handling)
12. [Rate Limiting](#rate-limiting)
13. [WebSocket Protocol](#websocket-protocol)

---

## Overview

The Privycs 2.0 REST API provides programmatic access to all platform functionality. The API follows RESTful principles, uses JSON for request and response bodies, and implements JWT-based authentication.

### Base URL

```
Production:  https://api.privycs.example.com
Development: http://localhost:8080
```

### API Versioning

Current version: `v1`

All API endpoints are prefixed with `/api/v1/` unless otherwise specified.

### Content Type

```http
Content-Type: application/json
Accept: application/json
```

### Related Documentation

- [Platform Overview](PLATFORM_OVERVIEW.md) - System architecture
- [WireGuard Management](WIREGUARD_MANAGEMENT.md) - VPN documentation
- [Threat Detection](THREAT_DETECTION.md) - Security monitoring
- [Routing Architecture](ROUTING_CONCEPTS.md) - Routing system

---

## Authentication

### Overview

Privycs API uses JWT (JSON Web Tokens) for authentication. After successful login, you receive an access token and refresh token.

**Token types:**
- **Access Token:** Short-lived (24 hours), used for API requests
- **Refresh Token:** Long-lived (30 days), used to obtain new access tokens

### Authentication Flow

```
1. POST /api/v1/auth/login
   → Returns access_token + refresh_token

2. Use access_token in Authorization header:
   → Authorization: Bearer {access_token}

3. When access_token expires:
   → POST /api/v1/auth/refresh with refresh_token
   → Returns new access_token

4. On logout:
   → POST /api/v1/auth/logout
   → Invalidates tokens
```

### Authorization Header

**Format:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### Token Payload

**Access token claims:**
```json
{
  "user_id": "uuid-123",
  "email": "user@example.com",
  "role": "admin",
  "session_id": "session-uuid-456",
  "mfa_verified": true,
  "auth_method": "password",
  "exp": 1729766400,
  "iat": 1729680000
}
```

### Authentication Methods

1. **Password Authentication**
2. **OAuth (Google, GitHub)**
3. **TOTP Multi-Factor Authentication**
4. **Passkey (WebAuthn)**
5. **API Key** -- send as `Authorization: Bearer pvcs_...`

### Roles

Authorization is decided by the role of the authenticated **user**. An API key
inherits the role of the user it belongs to, so a key does not widen what its
owner may do.

| Role | May do |
|---|---|
| `admin` | Everything: read, write, manage. |
| `api` | **Read-only.** Reaches the read-only data endpoints (agent metrics, per-peer bandwidth) and nothing else. Intended for machine consumers -- a dashboard, a status tile, a monitoring probe. |
| `user` | Self-service endpoints for the own account and the own devices. |
| `system` | Internal gateway/agent traffic. Not for external callers. |

A read-only consumer should be given a user with role `api` and an API key with
the `read` scope. It will receive `403 Insufficient permissions` on every
writing endpoint, which is intended: displaying a value must not require
administrative rights over the VPN platform.

---

## API Conventions

### HTTP Methods

```
GET    - Retrieve resource(s)
POST   - Create new resource
PUT    - Update existing resource (full update)
PATCH  - Update existing resource (partial update)
DELETE - Remove resource
```

### Standard Response Format

**Success response (2xx):**
```json
{
  "success": true,
  "data": {
    // Response data
  },
  "timestamp": "2025-10-23T12:00:00Z"
}
```

**Error response (4xx, 5xx):**
```json
{
  "success": false,
  "error": {
    "code": "INVALID_REQUEST",
    "message": "Validation failed",
    "details": {
      "field": "email",
      "issue": "Invalid email format"
    }
  },
  "timestamp": "2025-10-23T12:00:00Z"
}
```

### HTTP Status Codes

```
200 OK                - Request successful
201 Created           - Resource created
202 Accepted          - Request accepted (async processing)
204 No Content        - Success with no response body

400 Bad Request       - Invalid request format/parameters
401 Unauthorized      - Authentication required or failed
403 Forbidden         - Insufficient permissions
404 Not Found         - Resource not found
409 Conflict          - Resource conflict (e.g., duplicate)
422 Unprocessable     - Validation error
429 Too Many Requests - Rate limit exceeded

500 Internal Error    - Server error
502 Bad Gateway       - Upstream service error
503 Service Unavailable - Service temporarily down
```

### Pagination

**Query parameters:**
```
?page=1&limit=50&sort=created_at&order=desc
```

**Response format:**
```json
{
  "success": true,
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 50,
    "total": 523,
    "total_pages": 11,
    "has_next": true,
    "has_prev": false
  }
}
```

### Filtering

**Query parameters:**
```
?filter[status]=active&filter[severity]=critical&filter[created_after]=2025-10-20
```

### Timestamps

All timestamps use ISO 8601 format with UTC timezone:
```
2025-10-23T12:00:00Z
```

---

## Authentication Endpoints

### Login (Password)

**Endpoint:** `POST /api/v1/auth/login`

**Description:** Authenticate user with email and password

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePassword123!"
}
```

**Response (200):**
```json
{
  "success": true,
  "user": {
    "id": "uuid-123",
    "email": "user@example.com",
    "full_name": "John Doe",
    "role": "admin"
  },
  "access_token": "eyJhbGci...",
  "refresh_token": "eyJhbGci...",
  "token_type": "Bearer",
  "expires_in": 86400,
  "mfa_required": false,
  "mfa_enabled": true,
  "totp_enabled": true,
  "passkey_enabled": false
}
```

**Response (401) - MFA Required:**
```json
{
  "success": false,
  "mfa_required": true,
  "mfa_token": "temp-mfa-token-xyz",
  "message": "MFA verification required"
}
```

**Errors:**
- `400` - Invalid request format
- `401` - Invalid credentials
- `429` - Too many failed attempts (account locked)

---

### Login (OAuth)

**Google OAuth:** `POST /api/v1/auth/oauth/google`

**GitHub OAuth:** `POST /api/v1/auth/oauth/github`

**Request:**
```json
{
  "code": "oauth-authorization-code",
  "redirect_uri": "https://app.example.com/auth/callback"
}
```

**Response (200):**
```json
{
  "success": true,
  "user": {
    "id": "uuid-456",
    "email": "user@gmail.com",
    "full_name": "Jane Smith",
    "role": "user",
    "oauth_provider": "google"
  },
  "access_token": "eyJhbGci...",
  "refresh_token": "eyJhbGci...",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

---

### MFA (TOTP)

**Endpoint:** `POST /api/v1/auth/mfa/totp`

**Description:** Verify TOTP code for MFA

**Request:**
```json
{
  "mfa_token": "temp-mfa-token-xyz",
  "totp_code": "123456"
}
```

**Response (200):**
```json
{
  "success": true,
  "access_token": "eyJhbGci...",
  "refresh_token": "eyJhbGci...",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

**Errors:**
- `401` - Invalid TOTP code
- `400` - MFA token expired

---

### MFA (Passkey)

**Endpoint:** `POST /api/v1/auth/mfa/passkey`

**Description:** Verify WebAuthn passkey for MFA

**Request:**
```json
{
  "mfa_token": "temp-mfa-token-xyz",
  "credential": {
    "id": "credential-id-base64",
    "rawId": "raw-credential-id-base64",
    "response": {
      "authenticatorData": "auth-data-base64",
      "clientDataJSON": "client-data-base64",
      "signature": "signature-base64"
    },
    "type": "public-key"
  }
}
```

**Response (200):**
```json
{
  "success": true,
  "access_token": "eyJhbGci...",
  "refresh_token": "eyJhbGci...",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

---

### Refresh Token

**Endpoint:** `POST /api/v1/auth/refresh`

**Description:** Obtain new access token using refresh token

**Request:**
```json
{
  "refresh_token": "eyJhbGci..."
}
```

**Response (200):**
```json
{
  "success": true,
  "access_token": "eyJhbGci...",
  "token_type": "Bearer",
  "expires_in": 86400
}
```

**Errors:**
- `401` - Invalid or expired refresh token

---

### Logout

**Endpoint:** `POST /api/v1/auth/logout`

**Description:** Invalidate current session and tokens

**Headers:**
```http
Authorization: Bearer {access_token}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

## WireGuard Management

### List Interfaces

**Endpoint:** `GET /api/v1/wireguard/interfaces`

**Description:** List all WireGuard interfaces

**Headers:**
```http
Authorization: Bearer {access_token}
```

**Query Parameters:**
```
?agent_id=uuid        - Filter by agent
?status=active        - Filter by status
?interface_type=full_tunnel - Filter by type
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "ifc-uuid-123",
      "agent_id": "agent-uuid-456",
      "interface_name": "wg0",
      "interface_type": "full_tunnel",
      "listen_port": 51820,
      "public_key": "base64-public-key",
      "address": ["10.8.0.1/24"],
      "dns": ["1.1.1.1", "1.0.0.1"],
      "status": "active",
      "peer_count": 5,
      "rx_bytes": 1048576000,
      "tx_bytes": 524288000,
      "created_at": "2025-10-20T10:00:00Z",
      "updated_at": "2025-10-23T12:00:00Z"
    }
  ]
}
```

---

### Get Interface

**Endpoint:** `GET /api/v1/wireguard/interfaces/{id}`

**Description:** Get specific interface details

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "ifc-uuid-123",
    "agent_id": "agent-uuid-456",
    "interface_name": "wg0",
    "interface_type": "full_tunnel",
    "listen_port": 51820,
    "public_key": "base64-public-key",
    "address": ["10.8.0.1/24"],
    "dns": ["1.1.1.1", "1.0.0.1"],
    "mtu": 1420,
    "table_id": 254,
    "post_up": "iptables -A FORWARD -i wg0 -j ACCEPT",
    "post_down": "iptables -D FORWARD -i wg0 -j ACCEPT",
    "status": "active",
    "peer_count": 5,
    "peers": [
      {
        "id": "peer-uuid-789",
        "peer_name": "John's Laptop",
        "public_key": "peer-public-key",
        "allowed_ips": ["10.8.0.2/32"],
        "endpoint": null,
        "is_connected": true,
        "last_handshake": "2025-10-23T11:58:30Z",
        "rx_bytes": 104857600,
        "tx_bytes": 52428800
      }
    ],
    "created_at": "2025-10-20T10:00:00Z"
  }
}
```

---

### Create Interface

**Endpoint:** `POST /api/v1/wireguard/interfaces`

**Description:** Create new WireGuard interface

**Request:**
```json
{
  "agent_id": "agent-uuid-456",
  "interface_name": "wg1",
  "interface_type": "site_to_site",
  "address": ["10.9.0.1/24"],
  "listen_port": 51821,
  "dns": ["8.8.8.8", "8.8.4.4"],
  "mtu": 1420,
  "post_up": "iptables -A FORWARD -i wg1 -j ACCEPT; iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE",
  "post_down": "iptables -D FORWARD -i wg1 -j ACCEPT; iptables -t nat -D POSTROUTING -o eth0 -j MASQUERADE"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "ifc-uuid-789",
    "interface_name": "wg1",
    "public_key": "generated-public-key-base64",
    "status": "inactive",
    "created_at": "2025-10-23T12:00:00Z"
  }
}
```

---

### Update Interface

**Endpoint:** `PUT /api/v1/wireguard/interfaces/{id}`

**Description:** Update interface configuration

**Request:**
```json
{
  "dns": ["1.1.1.1", "1.0.0.1"],
  "mtu": 1380
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Interface updated successfully",
  "restart_required": true
}
```

---

### Delete Interface

**Endpoint:** `DELETE /api/v1/wireguard/interfaces/{id}`

**Description:** Delete WireGuard interface

**Response (200):**
```json
{
  "success": true,
  "message": "Interface deleted successfully"
}
```

---

### Start Interface

**Endpoint:** `POST /api/v1/wireguard/interfaces/{id}/start`

**Description:** Start WireGuard interface (wg-quick up)

**Response (200):**
```json
{
  "success": true,
  "message": "Interface start command sent successfully",
  "request_id": "cmd-1729680000000000000"
}
```

---

### Stop Interface

**Endpoint:** `POST /api/v1/wireguard/interfaces/{id}/stop`

**Description:** Stop WireGuard interface (wg-quick down)

**Response (200):**
```json
{
  "success": true,
  "message": "Interface stop command sent successfully",
  "request_id": "cmd-1729680000000000001"
}
```

---

### Restart Interface

**Endpoint:** `POST /api/v1/wireguard/interfaces/{id}/restart`

**Description:** Restart WireGuard interface

**Response (200):**
```json
{
  "success": true,
  "message": "Interface restart command sent successfully",
  "request_id": "cmd-1729680000000000002"
}
```

---

### List Peers

**Endpoint:** `GET /api/v1/wireguard/peers`

**Description:** List all peers

**Query Parameters:**
```
?interface_id=uuid    - Filter by interface
?peer_type=client     - Filter by type
?is_connected=true    - Filter by connection status
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "peer-uuid-123",
      "interface_id": "ifc-uuid-456",
      "peer_name": "John's Laptop",
      "public_key": "peer-public-key-base64",
      "allowed_ips": ["10.8.0.2/32"],
      "endpoint": null,
      "persistent_keepalive": null,
      "peer_type": "client",
      "is_connected": true,
      "last_handshake": "2025-10-23T11:58:30Z",
      "rx_bytes": 104857600,
      "tx_bytes": 52428800,
      "latency_ms": 45.2,
      "created_at": "2025-10-20T11:00:00Z"
    }
  ]
}
```

---

### Create Peer

**Endpoint:** `POST /api/v1/wireguard/peers`

**Description:** Add new peer to interface

**Request:**
```json
{
  "interface_id": "ifc-uuid-456",
  "peer_name": "Jane's Phone",
  "public_key": "peer-public-key-base64",
  "allowed_ips": ["10.8.0.3/32"],
  "peer_type": "client"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "peer-uuid-789",
    "peer_name": "Jane's Phone",
    "public_key": "peer-public-key-base64",
    "allowed_ips": ["10.8.0.3/32"],
    "is_connected": false,
    "created_at": "2025-10-23T12:00:00Z"
  }
}
```

---

### Update Peer

**Endpoint:** `PUT /api/v1/wireguard/peers/{id}`

**Description:** Update peer configuration

**Request:**
```json
{
  "peer_name": "Jane's Updated Phone",
  "allowed_ips": ["10.8.0.3/32", "10.8.0.10/32"],
  "persistent_keepalive": 25
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Peer updated successfully",
  "restart_required": true
}
```

---

### Delete Peer

**Endpoint:** `DELETE /api/v1/wireguard/peers/{id}`

**Description:** Remove peer from interface

**Response (200):**
```json
{
  "success": true,
  "message": "Peer deleted successfully"
}
```

---

## Routing Management

### List Networks

**Endpoint:** `GET /api/v1/routing/networks`

**Description:** List all network catalog entries

**Query Parameters:**
```
?network_type=office  - Filter by type
?is_active=true       - Filter by status
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "net-uuid-123",
      "network_name": "Munich Office LAN",
      "network_cidr": "192.168.50.0/24",
      "network_type": "office",
      "location": "Munich, Germany",
      "vlan_id": 100,
      "tags": ["production", "europe", "office-network"],
      "description": "Munich branch office local network",
      "is_active": true,
      "created_at": "2025-10-15T10:00:00Z"
    }
  ]
}
```

---

### Create Network

**Endpoint:** `POST /api/v1/routing/networks`

**Description:** Create new network catalog entry

**Request:**
```json
{
  "network_name": "Berlin Office LAN",
  "network_cidr": "192.168.60.0/24",
  "network_type": "office",
  "location": "Berlin, Germany",
  "vlan_id": 160,
  "tags": ["office", "berlin", "germany"],
  "description": "Berlin branch office local network"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "net-uuid-456",
    "network_name": "Berlin Office LAN",
    "network_cidr": "192.168.60.0/24",
    "created_at": "2025-10-23T12:00:00Z"
  }
}
```

---

### List Route Templates

**Endpoint:** `GET /api/v1/routing/templates`

**Description:** List all route templates

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "tpl-uuid-123",
      "template_name": "Route to Munich Office",
      "destination_network_id": "net-uuid-123",
      "destination_cidr": "192.168.50.0/24",
      "gateway": "10.100.111.10",
      "interface_name": "wgRouter1",
      "metric": 100,
      "routing_table_id": 254,
      "failover_enabled": false,
      "tags": ["office", "production"],
      "created_at": "2025-10-15T11:00:00Z"
    }
  ]
}
```

---

### Create Route Template

**Endpoint:** `POST /api/v1/routing/templates`

**Description:** Create new route template

**Request:**
```json
{
  "template_name": "Route to Berlin Office",
  "destination_network_id": "net-uuid-456",
  "gateway": "10.100.111.20",
  "interface_name": "wgRouter1",
  "metric": 100,
  "routing_table_id": 254,
  "description": "Standard route to Berlin office via WireGuard"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "tpl-uuid-789",
    "template_name": "Route to Berlin Office",
    "created_at": "2025-10-23T12:00:00Z"
  }
}
```

---

### List Agent Groups

**Endpoint:** `GET /api/v1/routing/groups`

**Description:** List all agent groups

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "grp-uuid-123",
      "group_name": "Production Web Servers",
      "description": "All production web/frontend servers",
      "tags": ["production", "web", "frontend"],
      "member_count": 4,
      "is_active": true,
      "created_at": "2025-10-10T10:00:00Z"
    }
  ]
}
```

---

### Create Agent Group

**Endpoint:** `POST /api/v1/routing/groups`

**Description:** Create new agent group

**Request:**
```json
{
  "group_name": "Berlin Office Access Required",
  "description": "Agents that require access to Berlin office",
  "tags": ["berlin-access", "production"]
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "grp-uuid-456",
    "group_name": "Berlin Office Access Required",
    "member_count": 0,
    "created_at": "2025-10-23T12:00:00Z"
  }
}
```

---

### Add Agent to Group

**Endpoint:** `POST /api/v1/routing/groups/{id}/members`

**Description:** Add agent to group

**Request:**
```json
{
  "agent_id": "agent-uuid-789"
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Agent added to group successfully"
}
```

---

### List Route Assignments

**Endpoint:** `GET /api/v1/routing/assignments`

**Description:** List all route assignments

**Query Parameters:**
```
?template_id=uuid     - Filter by template
?target_type=group    - Filter by target type
?enabled=true         - Filter by status
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "asn-uuid-123",
      "route_template_id": "tpl-uuid-456",
      "template_name": "Route to Berlin Office",
      "target_type": "group",
      "target_id": "grp-uuid-789",
      "target_name": "Berlin Office Access Required",
      "override_gateway": null,
      "override_metric": null,
      "enabled": true,
      "created_at": "2025-10-23T12:00:00Z",
      "created_by": "user@example.com"
    }
  ]
}
```

---

### Create Route Assignment

**Endpoint:** `POST /api/v1/routing/assignments`

**Description:** Assign route template to agent or group

**Request:**
```json
{
  "route_template_id": "tpl-uuid-456",
  "target_type": "group",
  "target_id": "grp-uuid-789",
  "enabled": true
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "asn-uuid-012",
    "route_template_id": "tpl-uuid-456",
    "target_type": "group",
    "target_id": "grp-uuid-789",
    "enabled": true,
    "created_at": "2025-10-23T12:00:00Z"
  },
  "message": "Route assignment created and synced to agents"
}
```

---

### Get Agent Routes

**Endpoint:** `GET /api/v1/routing/agents/{agentId}/routes`

**Description:** Get all routes for specific agent (kernel routes)

**Response (200):**
```json
{
  "success": true,
  "data": {
    "agent_id": "agent-uuid-123",
    "total_routes": 127,
    "managed_routes": 15,
    "protected_routes": 112,
    "routes": [
      {
        "destination": "192.168.50.0/24",
        "gateway": "10.100.111.10",
        "interface": "wgRouter1",
        "metric": 100,
        "table_id": 254,
        "is_managed": true,
        "template_id": "tpl-uuid-123",
        "last_synced": "2025-10-23T11:00:00Z"
      }
    ]
  }
}
```

---

## Security and Threats

### List Threat Alerts

**Endpoint:** `GET /api/v1/threats/alerts`

**Description:** List Suricata alerts

**Query Parameters:**
```
?severity=critical    - Filter by severity
?category_id=ACCESS-001 - Filter by taxonomy category
?source_ip=192.0.2.10 - Filter by source IP
?start_time=2025-10-23T00:00:00Z - Filter by time range
?limit=100            - Limit results
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "alert-uuid-123",
      "agent_id": "agent-uuid-456",
      "alert_id": "suricata-20251023120000-1234567890",
      "timestamp": "2025-10-23T12:00:00Z",
      "signature": "ET SCAN Potential SSH Scan",
      "signature_id": 2001219,
      "severity": "high",
      "category": "Attempted Information Leak",
      "source_ip": "192.0.2.10",
      "source_port": 54321,
      "dest_ip": "10.0.0.5",
      "dest_port": 22,
      "proto": "TCP",
      "taxonomy": {
        "domain": "RECONNAISSANCE",
        "category_id": "RECON-001",
        "category_name": "Network Scanning",
        "mitre_tactic": "TA0043"
      },
      "geoip": {
        "country": "CN",
        "country_name": "China",
        "asn": "AS4134"
      }
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 100,
    "total": 523
  }
}
```

---

### Get Alert Details

**Endpoint:** `GET /api/v1/threats/alerts/{id}`

**Description:** Get specific alert details

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "alert-uuid-123",
    "alert_id": "suricata-20251023120000-1234567890",
    "timestamp": "2025-10-23T12:00:00Z",
    "signature": "ET SCAN Potential SSH Scan",
    "severity": "high",
    "source_ip": "192.0.2.10",
    "dest_ip": "10.0.0.5",
    "taxonomy": {
      "domain": "RECONNAISSANCE",
      "category_id": "RECON-001",
      "category_name": "Network Scanning",
      "mitre_tactic_id": "TA0043",
      "mitre_technique_id": "T1595"
    },
    "geoip": {
      "country": "CN",
      "city": "Beijing",
      "latitude": 39.9042,
      "longitude": 116.4074
    },
    "payload_printable": "SSH-2.0-OpenSSH_7.4\\r\\n",
    "related_alerts": 42,
    "created_at": "2025-10-23T12:00:01Z"
  }
}
```

---

### Get Threat Statistics

**Endpoint:** `GET /api/v1/threats/statistics`

**Description:** Get threat statistics

**Query Parameters:**
```
?period=24h           - Time period (1h, 24h, 7d, 30d)
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "period": "24h",
    "total_alerts": 1523,
    "critical_alerts": 12,
    "high_alerts": 145,
    "medium_alerts": 876,
    "low_alerts": 490,
    "active_bans": 38,
    "unique_source_ips": 247,
    "top_categories": [
      {
        "category_id": "RECON-001",
        "category_name": "Network Scanning",
        "count": 512
      },
      {
        "category_id": "ACCESS-001",
        "category_name": "Brute Force Attack (SSH)",
        "count": 289
      }
    ],
    "top_attacker_ips": [
      {
        "ip": "192.0.2.10",
        "country": "CN",
        "alert_count": 127,
        "is_banned": true
      }
    ]
  }
}
```

---

### List CrowdSec Decisions

**Endpoint:** `GET /api/v1/crowdsec/decisions`

**Description:** List active ban decisions

**Query Parameters:**
```
?status=active        - Filter by status
?decision_type=ban    - Filter by type
?ip_address=192.0.2.10 - Filter by IP
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "dec-uuid-123",
      "decision_id": "12345",
      "ip_address": "192.0.2.10",
      "decision_type": "ban",
      "origin": "crowdsec",
      "scenario": "crowdsecurity/ssh-bf",
      "duration": "4h",
      "is_active": true,
      "created_at": "2025-10-23T12:00:00Z",
      "expires_at": "2025-10-23T16:00:00Z"
    }
  ]
}
```

---

### Create Manual Ban

**Endpoint:** `POST /api/v1/crowdsec/decisions`

**Description:** Manually ban IP address

**Request:**
```json
{
  "ip_address": "198.51.100.10",
  "decision_type": "ban",
  "duration": "24h",
  "reason": "Manual investigation - suspected malicious activity",
  "scope": "Ip"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "dec-uuid-456",
    "ip_address": "198.51.100.10",
    "decision_type": "ban",
    "duration": "24h",
    "expires_at": "2025-10-24T12:00:00Z",
    "created_at": "2025-10-23T12:00:00Z"
  },
  "message": "Ban decision created and synced to all agents"
}
```

---

### Remove Ban

**Endpoint:** `DELETE /api/v1/crowdsec/decisions/{id}`

**Description:** Remove ban decision

**Response (200):**
```json
{
  "success": true,
  "message": "Ban decision removed successfully"
}
```

---

### GeoIP Lookup

**Endpoint:** `GET /api/v1/threats/geoip/{ip}`

**Description:** Lookup GeoIP information for IP address

**Response (200):**
```json
{
  "success": true,
  "data": {
    "ip": "192.0.2.10",
    "country_code": "CN",
    "country_name": "China",
    "city": "Beijing",
    "latitude": 39.9042,
    "longitude": 116.4074,
    "asn": "AS4134",
    "org": "Chinanet",
    "is_blocked": true,
    "threat_level": "high"
  }
}
```

---

## Monitoring and Metrics

### Dashboard Statistics

**Endpoint:** `GET /api/v1/dashboard/stats`

**Description:** Get dashboard overview statistics

**Response (200):**
```json
{
  "success": true,
  "data": {
    "agents": {
      "total": 12,
      "online": 11,
      "offline": 1
    },
    "interfaces": {
      "total": 18,
      "active": 16,
      "inactive": 2
    },
    "peers": {
      "total": 127,
      "connected": 89,
      "disconnected": 38
    },
    "threats": {
      "alerts_24h": 1523,
      "critical_alerts": 12,
      "active_bans": 38
    },
    "traffic": {
      "rx_bytes_24h": 104857600000,
      "tx_bytes_24h": 52428800000
    }
  }
}
```

---

### System Metrics

**Endpoint:** `GET /api/v1/metrics/system`

**Description:** Get system resource metrics

**Query Parameters:**
```
?agent_id=uuid        - Specific agent
?start_time=timestamp - Time range start
?end_time=timestamp   - Time range end
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "agent_id": "agent-uuid-123",
    "timestamp": "2025-10-23T12:00:00Z",
    "cpu": {
      "usage_percent": 23.5,
      "load_average": [1.2, 1.5, 1.8]
    },
    "memory": {
      "total_mb": 16384,
      "used_mb": 8192,
      "free_mb": 8192,
      "usage_percent": 50.0
    },
    "disk": {
      "total_gb": 500,
      "used_gb": 250,
      "free_gb": 250,
      "usage_percent": 50.0
    },
    "network": {
      "rx_bytes_per_sec": 1048576,
      "tx_bytes_per_sec": 524288
    }
  }
}
```

---

### VPN Metrics

**Endpoint:** `GET /api/v1/metrics/vpn`

**Description:** Get VPN connection metrics

**Response (200):**
```json
{
  "success": true,
  "data": {
    "total_interfaces": 18,
    "active_interfaces": 16,
    "total_peers": 127,
    "connected_peers": 89,
    "total_rx_bytes": 1048576000000,
    "total_tx_bytes": 524288000000,
    "average_latency_ms": 45.2,
    "connection_health": "excellent"
  }
}
```

---

### Per-Peer Bandwidth

**Endpoint:** `GET /api/v1/agents/{agentId}/peers/bandwidth`

**Description:** Newest bandwidth sample for every WireGuard peer of one agent --
one entry per peer, both directions. On a site-to-site agent that is one entry
per remote site, which makes a single call enough to render a status tile.

**Authorization:** `admin` or `api` role (read-only endpoint).

**Response (200):**
```json
{
  "success": true,
  "count": 2,
  "agentId": "agent-wireguard-branch",
  "data": [
    {
      "peer_public_key": "h3DaBBnLn1MtLdf7s0QdDj+bV4pFvVoQWDrTx6z+3Gw=",
      "peer_name": "Site Alpha",
      "peer_name_resolved": true,
      "interface_name": "wg0",
      "time": "2026-08-30T19:08:40Z",
      "rx_rate_bytes_per_sec": 8030,
      "tx_rate_bytes_per_sec": 2069,
      "rx_bytes": 4877474208,
      "tx_bytes": 1403095144,
      "last_handshake_seconds_ago": 60,
      "latency_ms": 109
    },
    {
      "peer_public_key": "yTwlL2KZpxzY7RR2MTDTd4Yf9OOVHTFZi2GODl+fNGw=",
      "peer_name": "10.8.0.7/32",
      "peer_name_resolved": false,
      "interface_name": "wg0",
      "time": "2026-08-30T19:08:40Z",
      "rx_rate_bytes_per_sec": 0,
      "tx_rate_bytes_per_sec": 0,
      "rx_bytes": 0,
      "tx_bytes": 0,
      "last_handshake_seconds_ago": 3600,
      "latency_ms": 0
    }
  ]
}
```

**Fields:**

| Field | Meaning |
|---|---|
| `peer_public_key` | Identifier. Not unique across interfaces -- the same device may be peered into several overlays. |
| `peer_name` | Display label. **Never empty.** |
| `peer_name_resolved` | `false` when `peer_name` is a substitute (see below) rather than the peer's configured name. |
| `interface_name` | Interface the sample was measured on. May carry a namespace suffix (`X@ns-X`) for overlay peers. |
| `rx_rate_bytes_per_sec` / `tx_rate_bytes_per_sec` | Current rate per direction. |
| `rx_bytes` / `tx_bytes` | Lifetime counters. Reset when the interface restarts. |
| `last_handshake_seconds_ago` | Age of the last WireGuard handshake. A large value means the peer is quiet or gone. |
| `latency_ms` | Measured round-trip time, `0` when unknown. |

`peer_name` falls back, in order, to the peer's configured name, its
`allowed_ips`, its `endpoint`, and finally a short key prefix. It is never the
bare public key alone, so a consumer can always render it. Check
`peer_name_resolved` if you want to style substituted labels differently.

**Empty result:** an agent with no peer samples returns `200` with
`"data": []` -- never `null`.

**Errors:** `400` when `agentId` is missing, `503` when the database is
unavailable, `500` on a query failure.

---

## User Management

### List Users

**Endpoint:** `GET /api/v1/users`

**Description:** List all users (admin only)

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "user-uuid-123",
      "email": "admin@example.com",
      "full_name": "System Administrator",
      "role": "admin",
      "mfa_enabled": true,
      "totp_enabled": true,
      "passkey_enabled": false,
      "is_active": true,
      "last_login": "2025-10-23T10:00:00Z",
      "created_at": "2025-01-01T00:00:00Z"
    }
  ]
}
```

---

### Get Current User

**Endpoint:** `GET /api/v1/users/me`

**Description:** Get current user profile

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "user-uuid-123",
    "email": "user@example.com",
    "full_name": "John Doe",
    "role": "user",
    "mfa_enabled": true,
    "totp_enabled": true,
    "passkey_enabled": false,
    "settings": {
      "language": "en",
      "timezone": "UTC",
      "theme": "dark"
    },
    "last_login": "2025-10-23T10:00:00Z",
    "created_at": "2025-05-15T08:30:00Z"
  }
}
```

---

### Update User Profile

**Endpoint:** `PUT /api/v1/users/me`

**Description:** Update current user profile

**Request:**
```json
{
  "full_name": "John Updated Doe",
  "settings": {
    "language": "de",
    "timezone": "Europe/Berlin",
    "theme": "light"
  }
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Profile updated successfully"
}
```

---

### Change Password

**Endpoint:** `POST /api/v1/users/me/password`

**Description:** Change password

**Request:**
```json
{
  "current_password": "OldPassword123!",
  "new_password": "NewSecurePassword456!"
}
```

**Response (200):**
```json
{
  "success": true,
  "message": "Password changed successfully"
}
```

---

## System and Health

### Health Check

**Endpoint:** `GET /health` or `GET /api/health`

**Description:** Check system health (no authentication required)

**Response (200):**
```json
{
  "status": "healthy",
  "version": "0.6.2.1",
  "timestamp": "2025-10-23T12:00:00Z",
  "uptime_seconds": 86400,
  "components": {
    "database": "healthy",
    "websocket": "healthy",
    "agents": {
      "total": 12,
      "connected": 11
    }
  }
}
```

---

### System Status

**Endpoint:** `GET /api/status`

**Description:** Get detailed system status (authentication required)

**Response (200):**
```json
{
  "success": true,
  "data": {
    "version": "0.6.2.1",
    "uptime_seconds": 86400,
    "agents_connected": 11,
    "database": {
      "status": "healthy",
      "connections": 45,
      "max_connections": 100
    },
    "websocket": {
      "status": "healthy",
      "connections": 67,
      "messages_per_second": 123
    },
    "resources": {
      "cpu_usage": 23.5,
      "memory_usage_mb": 512,
      "goroutines": 234
    }
  }
}
```

---

### System Activity Log

**Endpoint:** `GET /api/v1/activity`

**Description:** Get system activity events

**Query Parameters:**
```
?user_id=uuid         - Filter by user
?event_type=login     - Filter by type
?start_time=timestamp - Time range
?limit=100            - Limit results
```

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "event-uuid-123",
      "user_id": "user-uuid-456",
      "user_email": "admin@example.com",
      "event_type": "interface_start",
      "resource_type": "wireguard_interface",
      "resource_id": "ifc-uuid-789",
      "description": "Started WireGuard interface wg0",
      "ip_address": "203.0.113.50",
      "user_agent": "Mozilla/5.0...",
      "success": true,
      "timestamp": "2025-10-23T12:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 100,
    "total": 2543
  }
}
```

---

## Error Handling

### Error Response Format

```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Human-readable error message",
    "details": {
      "field": "specific_field",
      "issue": "specific_issue"
    }
  },
  "timestamp": "2025-10-23T12:00:00Z"
}
```

### Common Error Codes

```
INVALID_REQUEST         - Malformed request
VALIDATION_ERROR        - Input validation failed
AUTHENTICATION_REQUIRED - No authentication provided
INVALID_CREDENTIALS     - Incorrect username/password
EXPIRED_TOKEN          - JWT token expired
INSUFFICIENT_PERMISSIONS - User lacks required permissions
RESOURCE_NOT_FOUND      - Requested resource doesn't exist
RESOURCE_CONFLICT       - Duplicate or conflicting resource
RATE_LIMIT_EXCEEDED     - Too many requests
INTERNAL_SERVER_ERROR   - Unexpected server error
SERVICE_UNAVAILABLE     - Service temporarily down
```

### Validation Errors

**Example (400):**
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": {
      "errors": [
        {
          "field": "email",
          "issue": "Invalid email format"
        },
        {
          "field": "password",
          "issue": "Password must be at least 12 characters"
        }
      ]
    }
  }
}
```

---

## Rate Limiting

### Rate Limit Headers

```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 995
X-RateLimit-Reset: 1729680000
```

### Rate Limit Configuration

**Default limits:**
```
Authenticated requests: 1000 req/hour
Unauthenticated requests: 100 req/hour
Login attempts: 5 req/15min
```

### Rate Limit Exceeded (429)

```json
{
  "success": false,
  "error": {
    "code": "RATE_LIMIT_EXCEEDED",
    "message": "Rate limit exceeded",
    "details": {
      "limit": 1000,
      "reset_at": "2025-10-23T13:00:00Z"
    }
  }
}
```

---

## WebSocket Protocol

### WebSocket Endpoints

**Agent WebSocket:** `ws://gateway:8080/ws/agent`

**Frontend WebSocket:** `ws://gateway:8080/ws/metrics`

### Connection Establishment

**Agent connection:**
```
1. Connect to /ws/agent
2. Send authentication in header:
   Authorization: Bearer {agent_token}
3. Gateway validates and registers agent
4. Bidirectional communication established
```

**Frontend connection:**
```
1. Connect to /ws/metrics
2. Send authentication:
   Authorization: Bearer {user_access_token}
3. Gateway validates JWT
4. Subscribe to real-time updates
```

### Message Format

**Base structure:**
```json
{
  "type": "message_type",
  "agent_id": "agent-uuid",
  "timestamp": "2025-10-23T12:00:00Z",
  "request_id": "optional-tracking-id",
  "data": {}
}
```

### Message Types

**Agent → Gateway:**
```
suricata_alert              - Security alert
suricata_status_update      - Suricata metrics
crowdsec_metrics            - CrowdSec metrics
crowdsec_decisions_full_sync - Decision sync
wireguard_status_update     - Interface status
wireguard_peer_metrics      - Peer statistics
routing_agent_routes        - Kernel routes
system_metrics              - System resources
```

**Gateway → Agent:**
```
command                     - Execute command
wireguard_interface_create  - Create interface
routing_sync                - Sync routes
config_update               - Update configuration
```

**Gateway → Frontend:**
```
suricata_alert              - Broadcast alert
crowdsec_decision           - Broadcast ban
metrics_update              - System metrics
interface_status_change     - Interface event
```

### Example Messages

**Suricata Alert (Agent → Gateway):**
```json
{
  "type": "suricata_alert",
  "agent_id": "agent-uuid-123",
  "timestamp": "2025-10-23T12:00:00Z",
  "data": {
    "alert_id": "suricata-20251023120000-1234567890",
    "signature": "ET SCAN Potential SSH Scan",
    "source_ip": "192.0.2.10",
    "dest_ip": "10.0.0.5",
    "severity": "high"
  }
}
```

**Command (Gateway → Agent):**
```json
{
  "type": "command",
  "request_id": "cmd-123456789",
  "timestamp": "2025-10-23T12:00:00Z",
  "data": {
    "command": "start_wireguard_interface",
    "arguments": {
      "interface": "wg0"
    }
  }
}
```

**Response (Agent → Gateway):**
```json
{
  "type": "command_response",
  "request_id": "cmd-123456789",
  "timestamp": "2025-10-23T12:00:01Z",
  "data": {
    "success": true,
    "message": "Interface wg0 started successfully"
  }
}
```

---

**Version:** 0.6.2.1
**Last Updated:** October 23, 2025
**Status:** Production API

For platform overview, see [PLATFORM_OVERVIEW.md](PLATFORM_OVERVIEW.md).

For WireGuard details, see [WIREGUARD_MANAGEMENT.md](WIREGUARD_MANAGEMENT.md).

For security monitoring, see [THREAT_DETECTION.md](THREAT_DETECTION.md).

For routing system, see [ROUTING_CONCEPTS.md](ROUTING_CONCEPTS.md).
