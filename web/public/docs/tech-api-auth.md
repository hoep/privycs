# Authentication & User API

## Authentication Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/v1/auth/login | Email/password login. Returns JWT + refresh token. May return requires_mfa=true. |
| POST | /api/v1/auth/register | User registration |
| POST | /api/v1/auth/logout | Session invalidation |
| POST | /api/v1/auth/refresh | Token refresh |
| GET | /api/v1/auth/me | Current user profile |
| GET | /api/v1/auth/status | Auth status |
| POST | /api/v1/auth/change-password | Change password |
| POST | /api/v1/auth/mfa/totp | TOTP verification |
| GET | /api/v1/auth/mfa/backup-code | Generate backup codes |
| GET | /api/v1/auth/health | Auth health check |

## Passkey/WebAuthn

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/v1/auth/passkey/login/begin | Initiate challenge |
| POST | /api/v1/auth/passkey/login/finish | Complete login |

## OAuth

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/oauth/providers | List enabled providers |
| GET | /api/v1/oauth/{provider}/login | Start OAuth flow |
| GET | /api/v1/oauth/{provider}/callback | Handle redirect |
| POST | /api/v1/oauth/{provider}/link | Link to account |
| DELETE | /api/v1/oauth/{provider}/unlink | Unlink |

Admin CRUD:

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/admin/oauth/providers | List all providers |
| POST | /api/v1/admin/oauth/providers | Create provider |
| PUT | /api/v1/admin/oauth/providers/{id} | Update provider |
| DELETE | /api/v1/admin/oauth/providers/{id} | Delete provider |

## User Management (RequireAdmin)

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/users | List users |
| POST | /api/v1/users | Create user |
| GET | /api/v1/users/{id} | Get user |
| PUT | /api/v1/users/{id} | Update user |
| DELETE | /api/v1/users/{id} | Delete user |
| GET | /api/v1/users/groups | List groups |
| POST | /api/v1/users/groups | Create group |
| PUT | /api/v1/users/groups/{id} | Update group |
| DELETE | /api/v1/users/groups/{id} | Delete group |
| GET | /api/v1/devices | List devices |

## Agent Management (RequireAdmin)

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/agents | List agents |
| GET | /api/v1/agents/status | Agent status (has agent_id field) |
| GET | /api/v1/agents/{id} | Get agent |
| PUT | /api/v1/agents/{id} | Update agent |
| DELETE | /api/v1/agents/{id} | Delete agent |
| POST | /api/v1/admin/enrollment-tokens | Create token |
| GET | /api/v1/admin/enrollment-tokens | List tokens |
