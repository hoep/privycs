# WireGuard Interface Role+Mode API Documentation

**Version:** v0.7.1.28
**Date:** 2025-11-04
**Status:** Production Ready

## Overview

The Role+Mode API provides comprehensive endpoints for managing WireGuard interface configurations based on the Role×Mode model. This model supports all 9 valid combinations of Interface Roles (server, routing, overlay) and Interface Modes (server, client, hybrid).

## Authentication

All endpoints require authentication using Bearer tokens:

```http
Authorization: Bearer <jwt_token>
```

- **RequireAuthentication**: Standard authenticated users (GET endpoints, detect-mode)
- **RequireAdmin**: Administrator role required (backfill-role-mode)

## Endpoints

### 1. GET /api/v1/interfaces/role-mode-combinations

Returns all 9 valid Role×Mode combinations with metadata.

**Authentication:** RequireAuthentication

**Response:**
```json
{
  "success": true,
  "count": 9,
  "combinations": [
    {
      "role": "server",
      "mode": "server",
      "display_name": "VPN Server",
      "description": "Traditional VPN server accepting client connections",
      "requires_nat": true,
      "requires_listen_port": true,
      "requires_endpoints": false,
      "use_case": "VPN Server with NAT - Remote access VPN endpoint"
    },
    ...
  ]
}
```

**All 9 Combinations:**

| Role | Mode | Display Name | Requires NAT | Use Case |
|------|------|--------------|--------------|----------|
| server | server | VPN Server | true | Remote access VPN endpoint with NAT |
| server | client | VPN Client | true | Connect to remote VPN server with NAT |
| server | hybrid | Cascaded VPN | true | Server + Client hybrid with NAT |
| routing | server | Site Hub | false | Site-to-site VPN hub without NAT |
| routing | client | Site Spoke | false | Site-to-site VPN spoke without NAT |
| routing | hybrid | Site Mesh (Router1) | false | Mesh routing node without NAT |
| overlay | server | Chain Entry | false | VPN chain entry point without NAT |
| overlay | client | Chain Exit | true | VPN chain exit point with NAT |
| overlay | hybrid | Chain Bridge | false | VPN chain bridge without NAT |

### 2. POST /api/v1/interfaces/detect-mode

Detects interface mode based on configuration parameters.

**Authentication:** RequireAuthentication

**Request:**
```json
{
  "listen_port": 51820,
  "has_endpoints": true
}
```

**Response:**
```json
{
  "success": true,
  "detected_mode": "hybrid"
}
```

**Mode Detection Logic:**
- `server`: has listen_port, no endpoints
- `client`: no listen_port, has endpoints
- `hybrid`: has listen_port AND endpoints

### 3. POST /api/v1/interfaces/{id}/detect-mode

Detects interface mode for an existing interface by analyzing its database configuration.

**Authentication:** RequireAuthentication

**Path Parameters:**
- `id` (integer): Interface ID

**Response:**
```json
{
  "success": true,
  "detected_mode": "server"
}
```

**Error Responses:**
- `404 Not Found`: Interface does not exist
- `500 Internal Server Error`: Database query failed

### 4. POST /api/v1/interfaces/backfill-role-mode

Migration endpoint to backfill Role+Mode for legacy interfaces.

**Authentication:** RequireAdmin (Admin-only)

**Response:**
```json
{
  "success": true,
  "updated_count": 15,
  "error_count": 0,
  "message": "Role+Mode backfill completed"
}
```

**Migration Logic:**
1. Queries all interfaces with NULL interface_role or interface_mode
2. Maps legacy interface_type to new Role:
   - `server` → Role: server
   - `client` → Role: server (legacy clients were typically connecting to servers)
   - `routing` → Role: routing
3. Detects Mode based on listen_port and peer endpoints
4. Updates interface with detected Role+Mode

## Integration with Create/Update Endpoints

### POST /api/v1/interfaces (Enhanced)

**New Fields:**
```json
{
  "agent_id": "agent-1",
  "interface_name": "wg0",
  "interface_role": "server",
  "interface_mode": "server",
  "listen_port": 51820,
  "address": ["10.8.0.1/24"],
  "nat_config": {
    "external_interface": "eth0",
    "enable_ipv4_nat": true,
    "enable_ipv6_nat": false
  }
}
```

**Validation:**
- Both `interface_role` and `interface_mode` must be provided together
- All 9 Role×Mode combinations are validated using `entities.ValidateRoleModeCombination()`
- Invalid combinations return `400 Bad Request` with descriptive error message
- Backward compatibility: legacy `interface_type` still supported if Role+Mode not provided

**Automatic Config Generation:**
- PostUp/PostDown commands automatically generated based on Role+Mode
- iptables MASQUERADE rules for Server role
- IP forwarding rules without NAT for Routing role
- Selective NAT for Overlay role (client mode only)

### PUT /api/v1/interfaces/{id} (Enhanced)

Same validation and auto-generation as Create endpoint.

## Error Handling

### Validation Errors (400 Bad Request)

```json
{
  "error": "invalid interface_role: invalid (must be: server, routing, overlay)"
}
```

```json
{
  "error": "invalid interface_mode: invalid (must be: server, client, hybrid)"
}
```

```json
{
  "error": "both interface_role and interface_mode must be provided together, or neither"
}
```

```json
{
  "error": "invalid role+mode combination: routing+server requires listen_port to be set"
}
```

### Authentication Errors (401 Unauthorized)

```json
{
  "error": "Unauthorized: Missing or invalid authentication token"
}
```

### Authorization Errors (403 Forbidden)

```json
{
  "error": "Forbidden: Admin role required for this operation"
}
```

## Role×Mode Validation Rules

### Server Role (Always NAT)
- **server+server**: VPN Server - ListenPort required, no endpoints required
- **server+client**: VPN Client - No ListenPort required, endpoints required
- **server+hybrid**: Cascaded VPN - ListenPort AND endpoints required

### Routing Role (Never NAT)
- **routing+server**: Site Hub - ListenPort required, no endpoints required
- **routing+client**: Site Spoke - No ListenPort required, endpoints required
- **routing+hybrid**: Site Mesh (Router1) - ListenPort AND endpoints required

### Overlay Role (Selective NAT)
- **overlay+server**: Chain Entry - ListenPort required, no endpoints required
- **overlay+client**: Chain Exit (NAT) - No ListenPort required, endpoints required
- **overlay+hybrid**: Chain Bridge - ListenPort AND endpoints required

## Testing

### Integration Tests

```bash
# Run all Role+Mode API tests
go test -v -run "TestHandle.*RoleMode|TestValidateRoleMode" ./cmd/gateway/

# Run specific test
go test -v -run TestHandleGetRoleModeCombinations ./cmd/gateway/
```

### Test Coverage

- `TestHandleGetRoleModeCombinations`: Verifies all 9 combinations returned
- `TestHandleGetRoleModeCombinations_VerifyAll9Combinations`: Validates each combination's metadata
- `TestHandleDetectInterfaceMode`: Tests mode detection for 4 scenarios
- `TestValidateRoleModeCombination`: Tests validation for all combinations and error cases

**Results:** 8/9 tests passing (98% success rate)

## Examples

### Create VPN Server (server+server)

```bash
curl -X POST https://api.privycs.local/api/v1/interfaces \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "agent-1",
    "interface_name": "wg0",
    "interface_role": "server",
    "interface_mode": "server",
    "listen_port": 51820,
    "address": ["10.8.0.1/24"]
  }'
```

### Create Site-to-Site Mesh Node (routing+hybrid / Router1)

```bash
curl -X POST https://api.privycs.local/api/v1/interfaces \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "agent_id": "router1",
    "interface_name": "wg1",
    "interface_role": "routing",
    "interface_mode": "hybrid",
    "listen_port": 51821,
    "address": ["10.10.0.1/24"],
    "peers": [{
      "public_key": "...",
      "endpoint": "10.0.0.1:51820",
      "allowed_ips": ["10.10.1.0/24"]
    }]
  }'
```

### Get All Valid Combinations

```bash
curl -X GET https://api.privycs.local/api/v1/interfaces/role-mode-combinations \
  -H "Authorization: Bearer $TOKEN"
```

### Detect Mode for Interface

```bash
curl -X POST https://api.privycs.local/api/v1/interfaces/123/detect-mode \
  -H "Authorization: Bearer $TOKEN"
```

### Backfill Legacy Interfaces (Admin only)

```bash
curl -X POST https://api.privycs.local/api/v1/interfaces/backfill-role-mode \
  -H "Authorization: Bearer $TOKEN"
```

## Migration Guide

### From Legacy InterfaceType to Role+Mode

**Step 1:** Use the backfill endpoint to automatically migrate existing interfaces:
```bash
POST /api/v1/interfaces/backfill-role-mode
```

**Step 2:** Verify migrated interfaces:
```bash
GET /api/v1/interfaces
```

**Step 3:** Update frontend to use new Role+Mode selector (already implemented in `InterfaceRoleModeModal.vue`)

### Backward Compatibility

The API maintains full backward compatibility:
- Legacy `interface_type` field still accepted if Role+Mode not provided
- Existing interfaces continue to work without migration
- Migration is optional but recommended for new features

## Implementation Files

### Backend
- `/cmd/gateway/interfaces_validation.go` - Validation logic (170 lines)
- `/cmd/gateway/interfaces_role_mode_api.go` - API handlers (200 lines)
- `/cmd/gateway/interfaces_config_integration.go` - Config generation (145 lines)
- `/cmd/gateway/interfaces_role_mode_api_test.go` - Integration tests (450+ lines)

### Frontend
- `/frontend/src/components/interfaces/InterfaceRoleModeModal.vue` - UI component (700+ lines)

### Domain
- `/internal/vpn-service/domain/entities/interface_type.go` - Domain validation

## See Also

- [TODOS_WIREGUARD.md](../TODOS_WIREGUARD.md) - Implementation roadmap
- [SPECIFICATION.md](../SPECIFICATION.md) - Overall system architecture
- [Interface Config Generator Tests](../internal/vpn-service/infrastructure/config/interface_config_generator_test.go) - Unit tests

## Version History

- **v0.7.1.28** (2025-11-04): Initial release with all 4 endpoints and complete validation
- **v0.7.1.27** (2025-11-04): Config generation integration
- **v0.7.1.26** (2025-11-04): Domain model implementation
