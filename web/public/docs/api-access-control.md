# Access Control API

Manage network access grants, user groups, and network groups. The access control system determines which users can reach which networks, with support for protocol-level filtering and time-based expiry.

---

## Grant Access

**`POST /api/v1/access-control`** -- Admin

| Field | Type | Description |
|-------|------|-------------|
| user_id | string | Target user (or use `user_group_id` or `applies_to_all_users`) |
| user_group_id | int | Target user group |
| applies_to_all_users | bool | Grant to all users |
| network_id | int | Target network (or use `network_group_id` or `applies_to_all_networks`) |
| network_group_id | int | Target network group |
| applies_to_all_networks | bool | Grant to all networks |
| access_type | string | `allow` or `deny` |
| allowed_protocols | array | `["tcp", "udp", "icmp"]` (empty = all) |
| allowed_ports | array | `[80, 443, 8080]` (empty = all) |
| priority | int | Higher priority rules override lower ones |
| expires_at | string | Optional ISO 8601 expiry timestamp |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/access-control" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"user_group_id": 1, "network_id": 5, "access_type": "allow", "allowed_protocols": ["tcp"], "allowed_ports": [80, 443]}'
```

---

## List All Grants

**`GET /api/v1/access-control`** -- Admin

Returns all access grants with resolved user and network names.

---

## Revoke Grant

**`DELETE /api/v1/access-control/{grant_id}`** -- Admin

---

## Resolve User Access

**`GET /api/v1/access-control/resolve/{user_id}/{network_id}`** -- Admin

Returns all applicable access rules for a user+network combination, showing which rules match and their priorities.

---

## Check User Access

**`GET /api/v1/access-control/check/{user_id}/{network_id}`** -- Admin

Returns a boolean `can_access` result after evaluating all rules.

```json
{
  "can_access": true,
  "matching_rule_id": 12,
  "access_type": "allow",
  "allowed_protocols": ["tcp"],
  "allowed_ports": [80, 443]
}
```

---

# User Groups

Organize users into groups for bulk access control.

## Create User Group

**`POST /api/v1/user-groups`** -- Admin

| Field | Type | Description |
|-------|------|-------------|
| group_name | string | Group display name |
| description | string | Optional description |

---

## List / Get / Update / Delete

**`GET /api/v1/user-groups`** -- Admin. Query: `active_only=true`.

**`GET /api/v1/user-groups/{group_id}`** -- Admin.

**`PUT /api/v1/user-groups/{group_id}`** -- Admin.

**`DELETE /api/v1/user-groups/{group_id}`** -- Admin.

---

## Group Members

**`POST /api/v1/user-groups/{group_id}/members`** -- Admin. Body: `{"user_id": "uuid"}`.

**`GET /api/v1/user-groups/{group_id}/members`** -- Admin.

**`DELETE /api/v1/user-groups/{group_id}/members/{user_id}`** -- Admin.

---

## Group Network Access

**`POST /api/v1/user-groups/{group_id}/network-access`** -- Admin. Body: `{"network_id": 5, "access_type": "allow"}`.

**`GET /api/v1/user-groups/{group_id}/network-access`** -- Admin.

**`DELETE /api/v1/user-groups/{group_id}/network-access/{network_id}`** -- Admin.

---

# Network Groups

Organize networks into logical groups (e.g. "Production", "Development", "DMZ").

## Create Network Group

**`POST /api/v1/network-groups`** -- Admin

| Field | Type | Description |
|-------|------|-------------|
| group_name | string | Group display name |
| description | string | Optional description |
| color | string | Optional hex color for UI display |
| icon | string | Optional icon name |

---

## CRUD Operations

**`GET /api/v1/network-groups`** -- Admin.

**`GET /api/v1/network-groups/{group_id}`** -- Admin.

**`PUT /api/v1/network-groups/{group_id}`** -- Admin.

**`DELETE /api/v1/network-groups/{group_id}`** -- Admin.

---

## Group Members (Networks)

**`POST /api/v1/network-groups/{group_id}/members`** -- Admin. Body: `{"network_id": 3}`.

**`GET /api/v1/network-groups/{group_id}/members`** -- Admin.

**`DELETE /api/v1/network-groups/{group_id}/members/{network_id}`** -- Admin.
