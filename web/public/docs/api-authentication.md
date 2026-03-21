# Authentication, MFA & OAuth API

## Overview
Base URL: `/api/v1`. Authentication via JWT Bearer token in `Authorization` header. All responses are JSON.

## Login
`POST /api/v1/auth/login` (Public)

**Request:**
```json
{"email": "string", "password": "string"}
```

**Response (No MFA):**
```json
{
  "success": true,
  "token": "jwt-access-token",
  "refresh_token": "jwt-refresh-token",
  "user": {
    "id": "string",
    "email": "string",
    "first_name": "string",
    "last_name": "string",
    "avatar": "string",
    "role": "admin|manager|user|viewer",
    "is_active": true,
    "mfa_enabled": true,
    "totp_enabled": true,
    "passkey_enabled": true,
    "created_at": "ISO8601",
    "updated_at": "ISO8601"
  }
}
```

**Response (MFA Required):**
```json
{
  "success": true,
  "token": "intermediate-token",
  "requires_mfa": true,
  "available_methods": ["passkey", "totp"],
  "preferred_method": "passkey"
}
```

**Status Codes:**
- 200: Success
- 401: Invalid credentials
- 400: Missing fields

Also sets cross-domain cookie `auth-token` (HttpOnly, Secure, SameSite=Lax, MaxAge=86400).

## Logout
`POST /api/v1/auth/logout` (Auth Required)

No request body.

**Response:**
```json
{"success": true, "message": "Logged out successfully"}
```

## Refresh Token
`POST /api/v1/auth/refresh` (Public)

**Request:**
```json
{"refresh_token": "string"}
```

**Response:** Same as login response with new tokens.

## Register
`POST /api/v1/auth/register` (Public)

**Request:**
```json
{
  "email": "string",
  "password": "string",
  "first_name": "string",
  "last_name": "string"
}
```

All 4 fields required. User created as inactive (requires admin activation).

**Response:**
```json
{"success": true, "message": "Account created successfully!"}
```

**Status Codes:**
- 201: Created
- 409: Email exists

## Profile
`GET /api/v1/auth/profile` (Auth Required)

Returns full user object.

## Auth Status
`GET /api/v1/auth/status` (Optional Auth)

**Response:**
```json
{
  "authenticated": true,
  "user": {...},
  "security_level": "basic|enhanced|maximum"
}
```

- `basic`: Password-only authentication
- `enhanced`: TOTP MFA verified
- `maximum`: Passkey (WebAuthn) verified

## Change Password
`POST /api/v1/auth/change-password` (Auth Required)

**Request:**
```json
{"current_password": "string", "new_password": "string"}
```

Minimum 8 characters. Revokes all other sessions on success.

## Auth Health
`GET /api/v1/auth/health` (Public)

Returns auth system health status.

---

## TOTP MFA

### Setup TOTP
`POST /api/v1/user/mfa/totp/setup` (Auth Required)

**Response:**
```json
{
  "qr_code_url": "otpauth://totp/Privycs:user@example.com?secret=BASE32KEY&issuer=Privycs",
  "manual_entry_key": "BASE32KEY",
  "backup_codes": ["code1", "code2", "code3", "code4", "code5"]
}
```

### Verify Setup
`POST /api/v1/user/mfa/totp/verify` (Auth Required)

**Request:**
```json
{"code": "123456"}
```

Confirms TOTP setup by validating a code from the authenticator app.

### Disable TOTP
`POST /api/v1/user/mfa/totp/disable` (Auth Required)

**Request:**
```json
{"code": "123456"}
```

Requires a valid TOTP code to disable.

### TOTP Status
`GET /api/v1/user/mfa/totp/status` (Auth Required)

**Response:**
```json
{
  "totp_enabled": true,
  "mfa_enabled": true,
  "has_backup_codes": true
}
```

### Backup Codes
`GET /api/v1/user/mfa/backup-codes` (Auth Required)

**Response:**
```json
{"backup_codes": ["code1", "code2", "code3", "code4", "code5"]}
```

### TOTP Login Challenge
`POST /api/v1/auth/mfa/totp` (Intermediate Token Required)

**Request:**
```json
{"code": "123456"}
```

**Response:** Full login response with additional fields:
- `mfa_verified`: true
- `security_level`: "enhanced"

### Backup Code Challenge
`POST /api/v1/auth/mfa/backup-code` (Intermediate Token Required)

**Request:**
```json
{"code": "backup-code-value"}
```

Same response format as TOTP challenge.

---

## WebAuthn / Passkeys

### Begin Registration
`POST /api/v1/user/passkey/register/begin` (Auth Required)

**Response:** WebAuthn `options` object containing:
- `challenge`: Base64URL-encoded challenge
- `rp`: Relying party (id, name)
- `user`: User entity (id, name, displayName)
- `pubKeyCredParams`: Supported algorithms
- `authenticatorSelection`: Platform/cross-platform preferences
- `timeout`: Ceremony timeout in milliseconds
- `attestation`: Attestation conveyance preference

### Finish Registration
`POST /api/v1/user/passkey/register/finish` (Auth Required)

**Request:**
```json
{
  "session_id": "string",
  "name": "iPhone",
  "credential": {
    "id": "base64url-credential-id",
    "rawId": "base64url-raw-id",
    "type": "public-key",
    "response": {
      "attestationObject": "base64url",
      "clientDataJSON": "base64url"
    }
  }
}
```

### Begin Login
`POST /api/v1/auth/passkey/login/begin` (Public)

**Request:**
```json
{"user_id": "string", "usernameless": false}
```

For discoverable credentials (usernameless/resident keys):
```json
{"usernameless": true}
```

### Finish Login
`POST /api/v1/auth/passkey/login/finish` (Public)

**Response:** Full login response with additional fields:
- `security_level`: "maximum"
- `passkey_used`: true

### List Passkeys
`GET /api/v1/user/passkey/list` (Auth Required)

**Response:**
```json
{
  "passkeys": [
    {
      "id": "string",
      "name": "iPhone",
      "credential_id": "base64url",
      "sign_count": 42,
      "created_at": "ISO8601",
      "last_used": "ISO8601"
    }
  ]
}
```

### Delete Passkey
`DELETE /api/v1/user/passkey/{id}` (Auth Required)

---

## OAuth Providers

### List Providers (Login Page)
`GET /api/v1/oauth/providers` (Public)

**Query Parameters:**
- `enabled_only`: true (default) - Only return enabled providers

**Response:** Array of providers with `button_text`, `button_color`, `icon_url`. The `client_secret` field is excluded from public responses.

### Start OAuth Flow
`GET /api/v1/oauth/authorize/{provider}` (Public)

**Query Parameters:**
- `redirect_uri`: Frontend callback URL
- `mode`: `signup` (optional, for new account creation)

**Response:** 307 redirect to provider authorization URL with CSRF state parameter.

### OAuth Callback
`GET /api/v1/oauth/callback/{provider}` (Public)

**Query Parameters:**
- `code`: Authorization code from provider
- `state`: CSRF state token

Validates CSRF state, exchanges code for token, fetches user info, creates or links account, sets `auth-token` cookie, and redirects to frontend.

### Admin: CRUD Providers

**List Full Configs:**
`GET /api/v1/oauth/providers/config` (Admin)

Returns full provider configurations including secrets.

**Create Provider:**
`POST /api/v1/oauth/providers` (Admin)

**Request:**
```json
{
  "name": "Google",
  "provider_type": "google|github|microsoft|custom",
  "client_id": "string",
  "client_secret": "string",
  "auth_url": "https://accounts.google.com/o/oauth2/auth",
  "token_url": "https://oauth2.googleapis.com/token",
  "user_info_url": "https://www.googleapis.com/oauth2/v2/userinfo",
  "scopes": ["openid", "email", "profile"],
  "button_text": "Sign in with Google",
  "button_color": "#4285F4",
  "enabled": true,
  "pkce_enabled": true
}
```

**Update Provider:**
`PUT /api/v1/oauth/providers/{id}` (Admin)

Same request body as create. All fields optional.

**Delete Provider:**
`DELETE /api/v1/oauth/providers/{id}` (Admin)

**Test Provider Connectivity:**
`POST /api/v1/oauth/providers/{id}/test` (Admin)

Tests that the provider's auth_url, token_url, and user_info_url are reachable.

### User OAuth Accounts

**List Linked Accounts:**
`GET /api/v1/oauth/accounts` (Auth)

Returns all OAuth accounts linked to the authenticated user.

**Unlink Account:**
`DELETE /api/v1/oauth/accounts/{account_id}` (Auth)

---

## JWT Token Structure

**Claims:**

| Claim | Type | Description |
|-------|------|-------------|
| `user_id` | string | User UUID |
| `email` | string | User email address |
| `role` | string | User role (admin/manager/user/viewer) |
| `session_id` | string | Unique session identifier |
| `mfa_verified` | bool | Whether MFA was completed |
| `mfa_methods` | string[] | Available MFA methods |
| `passkey_used` | bool | Whether passkey was used for login |
| `security_level` | string | "basic", "enhanced", or "maximum" |
| `ip_address` | string | Client IP at login time |
| `user_agent` | string | Client user agent at login time |
| `exp` | int | Token expiration (Unix timestamp) |
| `iat` | int | Token issued at (Unix timestamp) |
| `iss` | string | Token issuer |

## Error Response Format

All error responses follow this structure:

```json
{
  "success": false,
  "error": "error_code",
  "message": "Human-readable message"
}
```
