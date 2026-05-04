# Authentication, MFA, API Keys and OAuth API

Base URL: `https://YOUR_API_URL/api/v1`

Endpoints for user authentication, token management, API key management, multi-factor authentication and OAuth provider integration.

---

## Authentication Methods

The Privycs API supports two authentication methods:

1. **JWT Bearer Token** -- Obtained via login endpoint. Used by the web UI and browser-based clients. Includes session management and MFA support.
2. **API Key** -- Persistent key starting with `pvcs_`. Used by desktop/mobile apps and automation. No session, no MFA challenge. Scoped permissions (read, write, admin).

Both methods use the same `Authorization: Bearer` header:

```bash
# JWT Token
curl -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."

# API Key
curl -H "Authorization: Bearer ***REMOVED***"
```

The API automatically detects the authentication method by the `pvcs_` prefix.

---

## Request Correlation: `X-Request-ID`

Every HTTP response from the gateway carries an `X-Request-ID`
header — a short identifier (16-character hex by default) that
correlates a single request with every log line it produces, across
goroutine boundaries and handler layers. Quote this ID when filing
support tickets and incident reports.

**Echoed back from your value if you provide one.** If your client
or proxy already stamps requests with a trace ID (e.g. an APM tool,
or your own frontend), send it as `X-Request-ID` and the gateway
will honour the value verbatim instead of generating a new one.
This lets you keep a single ID end-to-end across your client, the
gateway, and the agent's downstream commands.

```bash
# Server-generated ID (typical case)
curl -is "YOUR_API_URL/api/v1/auth/profile" \
  -H "Authorization: Bearer YOUR_JWT" | grep X-Request-ID
# X-Request-ID: bca9042ace5b936b

# Client-supplied ID (honoured verbatim)
curl -is "YOUR_API_URL/api/v1/auth/profile" \
  -H "Authorization: Bearer YOUR_JWT" \
  -H "X-Request-ID: my-trace-2026050407" | grep X-Request-ID
# X-Request-ID: my-trace-2026050407
```

**Validation rules** for client-supplied IDs (to prevent log
injection): alphanumeric plus `-` and `_`, max 64 characters. Values
that don't match the safe pattern are silently replaced with a
freshly-generated server ID.

The header is also persisted into command-tracking maps for
WebSocket round-trips, so a single request that triggers an agent
command (e.g. PUT a routing rule) can be traced through both the
HTTP layer and the gateway-to-agent WebSocket layer using the same
ID.

---

## API Key Management

### Create API Key

**`POST /api/v1/auth/api-keys`** -- Authenticated User

Creates a new API key for the authenticated user. The full key is returned only once -- store it securely.

```bash
curl -s -X POST "YOUR_API_URL/api/v1/auth/api-keys" \
  -H "Authorization: Bearer YOUR_JWT" \
  -H "Content-Type: application/json" \
  -d '{"name": "Desktop App", "scopes": ["read"]}'
```

```json
{
  "success": true,
  "key": "***REMOVED***",
  "id": "63e69371-...",
  "name": "Desktop App",
  "prefix": "pvcs_a70",
  "scopes": ["read"]
}
```

| Field | Type | Description |
|-------|------|-------------|
| name | string | Human-readable key name (required) |
| scopes | string[] | Permissions: `read`, `write`, `admin` (default: `["read"]`) |
| expires_in_days | int | Days until expiration (optional, null = never) |
| user_id | string | Admin only: create key for another user (UUID) |

Only admin users can create keys with `admin` scope. Admin users can create keys for other users by passing `user_id`. The target user must exist and be active.

### List API Keys

**`GET /api/v1/auth/api-keys`** -- Authenticated User

Returns all API keys for the authenticated user. Admin users see all keys.

### Revoke API Key

**`DELETE /api/v1/auth/api-keys/{id}`** -- Authenticated User

Soft-deletes an API key. The key becomes immediately invalid.

---

### Login

Authenticate with email and password. Returns JWT tokens for API access, or an MFA challenge if multi-factor authentication is enabled.

`POST /api/v1/auth/login` -- Public

**Request Body:**
```json
{"email": "string", "password": "string"}
```

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "your@email.com", "password": "your-password"}'
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/login');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
    CURLOPT_POSTFIELDS => json_encode([
        'email' => 'your@email.com',
        'password' => 'your-password'
    ])
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
$token = $response['token'];
echo "Token: $token\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/auth/login',
    'Content-Type' => 'application/json',
    Content => encode_json({email => 'your@email.com', password => 'your-password'})
);
my $data = decode_json($res->decoded_content);
my $token = $data->{token};
print "Token: $token\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ email: 'your@email.com', password: 'your-password' })
});
const { token, refresh_token } = await response.json();
console.log('Token:', token);
```

---

### Logout

Invalidate the current session and revoke the active token.

`POST /api/v1/auth/logout` -- Auth Required

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/auth/logout \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/logout');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN'
    ]
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
echo "Logged out successfully\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/auth/logout',
    'Authorization' => 'Bearer YOUR_TOKEN'
);
my $data = decode_json($res->decoded_content);
print "Logged out successfully\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/logout', {
  method: 'POST',
  headers: { 'Authorization': 'Bearer YOUR_TOKEN' }
});
const data = await response.json();
console.log('Logged out successfully');
```

---

### Refresh Token

Exchange a refresh token for a new access token without re-authenticating.

`POST /api/v1/auth/refresh` -- Public

**Request Body:**
```json
{"refresh_token": "string"}
```

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "your-refresh-token"}'
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/refresh');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
    CURLOPT_POSTFIELDS => json_encode([
        'refresh_token' => 'your-refresh-token'
    ])
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
$newToken = $response['token'];
echo "New token: $newToken\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/auth/refresh',
    'Content-Type' => 'application/json',
    Content => encode_json({refresh_token => 'your-refresh-token'})
);
my $data = decode_json($res->decoded_content);
my $newToken = $data->{token};
print "New token: $newToken\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/refresh', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ refresh_token: 'your-refresh-token' })
});
const { token, refresh_token } = await response.json();
console.log('New token:', token);
```

---

### Register

Create a new user account. Returns a confirmation message upon success.

`POST /api/v1/auth/register` -- Public

**Request Body:**
```json
{"email": "string", "password": "string", "first_name": "string", "last_name": "string"}
```

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "your@email.com", "password": "your-password", "first_name": "John", "last_name": "Doe"}'
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/register');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => ['Content-Type: application/json'],
    CURLOPT_POSTFIELDS => json_encode([
        'email' => 'your@email.com',
        'password' => 'your-password',
        'first_name' => 'John',
        'last_name' => 'Doe'
    ])
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
echo "User created: " . $response['message'] . "\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/auth/register',
    'Content-Type' => 'application/json',
    Content => encode_json({
        email => 'your@email.com',
        password => 'your-password',
        first_name => 'John',
        last_name => 'Doe'
    })
);
my $data = decode_json($res->decoded_content);
print "User created: " . $data->{message} . "\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/register', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({
    email: 'your@email.com',
    password: 'your-password',
    first_name: 'John',
    last_name: 'Doe'
  })
});
const data = await response.json();
console.log('User created:', data.message);
```

---

### Get Profile

Retrieve the authenticated user's profile information including role, MFA status and account details.

`GET /api/v1/auth/profile` -- Auth Required

**Examples:**

```curl
curl -X GET https://YOUR_API_URL/api/v1/auth/profile \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/profile');
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN'
    ]
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
echo "Email: " . $response['user']['email'] . "\n";
echo "Name: " . $response['user']['first_name'] . " " . $response['user']['last_name'] . "\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->get(
    'https://YOUR_API_URL/api/v1/auth/profile',
    'Authorization' => 'Bearer YOUR_TOKEN'
);
my $data = decode_json($res->decoded_content);
print "Email: " . $data->{user}{email} . "\n";
print "Name: " . $data->{user}{first_name} . " " . $data->{user}{last_name} . "\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/profile', {
  headers: { 'Authorization': 'Bearer YOUR_TOKEN' }
});
const { user } = await response.json();
console.log('Email:', user.email);
console.log('Name:', user.first_name, user.last_name);
```

---

### Change Password

Update the password for the authenticated user. Requires the current password for verification and revokes all other sessions on success.

`POST /api/v1/auth/change-password` -- Auth Required

**Request Body:**
```json
{"current_password": "string", "new_password": "string"}
```

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/auth/change-password \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"current_password": "your-password", "new_password": "new-secure-password"}'
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/change-password');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Content-Type: application/json',
        'Authorization: Bearer YOUR_TOKEN'
    ],
    CURLOPT_POSTFIELDS => json_encode([
        'current_password' => 'your-password',
        'new_password' => 'new-secure-password'
    ])
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
echo "Password changed successfully\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/auth/change-password',
    'Content-Type' => 'application/json',
    'Authorization' => 'Bearer YOUR_TOKEN',
    Content => encode_json({
        current_password => 'your-password',
        new_password => 'new-secure-password'
    })
);
my $data = decode_json($res->decoded_content);
print "Password changed successfully\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/change-password', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer YOUR_TOKEN'
  },
  body: JSON.stringify({
    current_password: 'your-password',
    new_password: 'new-secure-password'
  })
});
const data = await response.json();
console.log('Password changed successfully');
```

---

### Auth Status

Check the current authentication status. Returns session info and security level if authenticated, or anonymous status if no token is provided.

`GET /api/v1/auth/status` -- Optional Auth

**Examples:**

```curl
curl -X GET https://YOUR_API_URL/api/v1/auth/status \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/status');
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN'
    ]
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
echo "Authenticated: " . ($response['authenticated'] ? 'yes' : 'no') . "\n";
echo "Security level: " . $response['security_level'] . "\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->get(
    'https://YOUR_API_URL/api/v1/auth/status',
    'Authorization' => 'Bearer YOUR_TOKEN'
);
my $data = decode_json($res->decoded_content);
print "Authenticated: " . ($data->{authenticated} ? 'yes' : 'no') . "\n";
print "Security level: " . $data->{security_level} . "\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/status', {
  headers: { 'Authorization': 'Bearer YOUR_TOKEN' }
});
const data = await response.json();
console.log('Authenticated:', data.authenticated);
console.log('Security level:', data.security_level);
```

---

### TOTP MFA Setup

Initialize TOTP-based multi-factor authentication for the authenticated user. Returns a shared secret, provisioning URI for authenticator apps and one-time backup codes.

`POST /api/v1/user/mfa/totp/setup` -- Auth Required

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/user/mfa/totp/setup \
  -H "Authorization: Bearer YOUR_TOKEN"
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/user/mfa/totp/setup');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Authorization: Bearer YOUR_TOKEN'
    ]
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
echo "Secret: " . $response['manual_entry_key'] . "\n";
echo "QR URI: " . $response['qr_code_url'] . "\n";
echo "Backup codes: " . implode(', ', $response['backup_codes']) . "\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/user/mfa/totp/setup',
    'Authorization' => 'Bearer YOUR_TOKEN'
);
my $data = decode_json($res->decoded_content);
print "Secret: " . $data->{manual_entry_key} . "\n";
print "QR URI: " . $data->{qr_code_url} . "\n";
print "Backup codes: " . join(', ', @{$data->{backup_codes}}) . "\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/user/mfa/totp/setup', {
  method: 'POST',
  headers: { 'Authorization': 'Bearer YOUR_TOKEN' }
});
const { manual_entry_key, qr_code_url, backup_codes } = await response.json();
console.log('Secret:', manual_entry_key);
console.log('QR URI:', qr_code_url);
console.log('Backup codes:', backup_codes);
```

---

### TOTP Verify

Complete the MFA challenge by submitting a 6-digit TOTP code. Uses the intermediate token received from the login response when MFA is required.

`POST /api/v1/auth/mfa/totp` -- Intermediate Token

**Request Body:**
```json
{"code": "string"}
```

**Examples:**

```curl
curl -X POST https://YOUR_API_URL/api/v1/auth/mfa/totp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{"code": "123456"}'
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/auth/mfa/totp');
curl_setopt_array($ch, [
    CURLOPT_POST => true,
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER => [
        'Content-Type: application/json',
        'Authorization: Bearer YOUR_TOKEN'
    ],
    CURLOPT_POSTFIELDS => json_encode([
        'code' => '123456'
    ])
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
$token = $response['token'];
echo "Authenticated token: $token\n";
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->post(
    'https://YOUR_API_URL/api/v1/auth/mfa/totp',
    'Content-Type' => 'application/json',
    'Authorization' => 'Bearer YOUR_TOKEN',
    Content => encode_json({code => '123456'})
);
my $data = decode_json($res->decoded_content);
my $token = $data->{token};
print "Authenticated token: $token\n";
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/auth/mfa/totp', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer YOUR_TOKEN'
  },
  body: JSON.stringify({ code: '123456' })
});
const { token, refresh_token } = await response.json();
console.log('Authenticated token:', token);
```

---

### OAuth Providers List

Retrieve the list of configured OAuth providers available for authentication. Returns provider names, button styling and authorization URLs.

`GET /api/v1/oauth/providers` -- Public

**Examples:**

```curl
curl -X GET https://YOUR_API_URL/api/v1/oauth/providers
```

```php
<?php
$ch = curl_init('https://YOUR_API_URL/api/v1/oauth/providers');
curl_setopt_array($ch, [
    CURLOPT_RETURNTRANSFER => true
]);
$response = json_decode(curl_exec($ch), true);
curl_close($ch);
foreach ($response['providers'] as $provider) {
    echo "Provider: " . $provider['name'] . " (" . $provider['provider_type'] . ")\n";
}
```

```perl
use LWP::UserAgent;
use JSON;
my $ua = LWP::UserAgent->new;
my $res = $ua->get('https://YOUR_API_URL/api/v1/oauth/providers');
my $data = decode_json($res->decoded_content);
for my $provider (@{$data->{providers}}) {
    print "Provider: " . $provider->{name} . " (" . $provider->{provider_type} . ")\n";
}
```

```javascript
const response = await fetch('https://YOUR_API_URL/api/v1/oauth/providers');
const { providers } = await response.json();
providers.forEach(p => console.log('Provider:', p.name, `(${p.provider_type})`));
```
