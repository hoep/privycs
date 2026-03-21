# Users and Agents API

Endpoints for user management, agent registration, enrollment tokens, and the Privycs Connect client enrollment flow.

---

## List Users

Retrieve a paginated list of all users.

`GET /api/v1/users?page=1&page_size=50` **Admin**

| Parameter | Type | Description |
|-----------|------|-------------|
| `page` | integer | Page number (default: 1) |
| `page_size` | integer | Results per page (default: 50) |

```bash
curl -X GET "YOUR_API_URL/api/v1/users?page=1&page_size=50" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$params = http_build_query([
    'page'      => 1,
    'page_size' => 50,
]);

$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => "YOUR_API_URL/api/v1/users?$params",
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$data = json_decode($response, true);
foreach ($data['users'] as $user) {
    echo $user['email'] . ' (' . $user['role'] . ")\n";
}
echo "Total: " . $data['total'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;
use URI;

my $uri = URI->new('YOUR_API_URL/api/v1/users');
$uri->query_form(page => 1, page_size => 50);

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(GET => $uri->as_string);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $data = decode_json($res->content);
    for my $user (@{$data->{users}}) {
        print "$user->{email} ($user->{role})\n";
    }
    print "Total: $data->{total}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const params = new URLSearchParams({ page: 1, page_size: 50 });

const response = await fetch(`YOUR_API_URL/api/v1/users?${params}`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const data = await response.json();
data.users.forEach((u) => console.log(u.email, u.role));
console.log("Total:", data.total);
```

---

## Create User

Create a new user account with a specified role.

`POST /api/v1/users` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `first_name` | string | User first name |
| `last_name` | string | User last name |
| `email` | string | Email address (must be unique) |
| `password` | string | Initial password |
| `role` | string | User role: `admin`, `user`, or `viewer` |

```bash
curl -X POST "YOUR_API_URL/api/v1/users" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Jane",
    "last_name": "Doe",
    "email": "jane.doe@example.com",
    "password": "SecurePass123!",
    "role": "user"
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/users',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'first_name' => 'Jane',
        'last_name'  => 'Doe',
        'email'      => 'jane.doe@example.com',
        'password'   => 'SecurePass123!',
        'role'       => 'user',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$user = json_decode($response, true);
echo "Created user: " . $user['id'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/users'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    first_name => 'Jane',
    last_name  => 'Doe',
    email      => 'jane.doe@example.com',
    password   => 'SecurePass123!',
    role       => 'user',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $user = decode_json($res->content);
    print "Created user: $user->{id}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/users`, {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    first_name: "Jane",
    last_name: "Doe",
    email: "jane.doe@example.com",
    password: "SecurePass123!",
    role: "user",
  }),
});
const user = await response.json();
console.log("Created user:", user.id);
```

---

## Toggle User Active

Enable or disable a user account. Disabled users cannot authenticate.

`POST /api/v1/users/{id}/toggle-active` **Admin**

```bash
curl -X POST "YOUR_API_URL/api/v1/users/42/toggle-active" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$userId = 42;

$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => "YOUR_API_URL/api/v1/users/$userId/toggle-active",
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$user = json_decode($response, true);
echo "User active: " . ($user['is_active'] ? 'yes' : 'no') . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $user_id = 42;
my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => "YOUR_API_URL/api/v1/users/$user_id/toggle-active"
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $user = decode_json($res->content);
    print "User active: ", $user->{is_active} ? "yes" : "no", "\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const userId = 42;

const response = await fetch(
  `YOUR_API_URL/api/v1/users/${userId}/toggle-active`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
    },
  }
);
const user = await response.json();
console.log("User active:", user.is_active);
```

---

## User Stats

Retrieve aggregate user statistics including total counts by role and active status.

`GET /api/v1/users/stats` **Admin**

```bash
curl -X GET "YOUR_API_URL/api/v1/users/stats" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/users/stats',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$stats = json_decode($response, true);
echo "Total users: " . $stats['total'] . "\n";
echo "Active: " . $stats['active'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/users/stats'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $stats = decode_json($res->content);
    print "Total users: $stats->{total}\n";
    print "Active: $stats->{active}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/users/stats`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const stats = await response.json();
console.log("Total users:", stats.total);
console.log("Active:", stats.active);
```

---

## List Agents

Retrieve all registered agents.

`GET /api/v1/agents` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/agents" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/agents',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$agents = json_decode($response, true);
foreach ($agents as $agent) {
    echo $agent['hostname'] . ' (' . $agent['id'] . ")\n";
}
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/agents'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $agents = decode_json($res->content);
    for my $a (@$agents) {
        print "$a->{hostname} ($a->{id})\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/agents`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const agents = await response.json();
agents.forEach((a) => console.log(a.hostname, a.id));
```

---

## Agent Status

Retrieve the connection status for all agents, including online/offline state and last seen timestamps.

`GET /api/v1/agents/status` **Auth**

```bash
curl -X GET "YOUR_API_URL/api/v1/agents/status" \
  -H "Authorization: Bearer YOUR_TOKEN"
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/agents/status',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
    ],
]);
$response = curl_exec($ch);
curl_close($ch);

$statuses = json_decode($response, true);
foreach ($statuses as $s) {
    echo $s['hostname'] . ': ' . $s['status'] . ' (last seen: ' . $s['last_seen'] . ")\n";
}
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    GET => 'YOUR_API_URL/api/v1/agents/status'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');

my $res = $ua->request($req);
if ($res->is_success) {
    my $statuses = decode_json($res->content);
    for my $s (@$statuses) {
        print "$s->{hostname}: $s->{status} (last seen: $s->{last_seen})\n";
    }
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/agents/status`, {
  headers: {
    Authorization: "Bearer YOUR_TOKEN",
  },
});
const statuses = await response.json();
statuses.forEach((s) =>
  console.log(`${s.hostname}: ${s.status} (last seen: ${s.last_seen})`)
);
```

---

## Create Enrollment Token

Generate a one-time or limited-use enrollment token for agent registration.

`POST /api/v1/admin/enrollment-tokens` **Admin**

| Field | Type | Description |
|-------|------|-------------|
| `label` | string | Descriptive label for the token |
| `location` | string | Intended deployment location |
| `expiry_hours` | integer | Token validity in hours (default: 24) |
| `max_uses` | integer | Maximum number of enrollments (default: 1) |

```bash
curl -X POST "YOUR_API_URL/api/v1/admin/enrollment-tokens" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "label": "DC-Frankfurt-01",
    "location": "Frankfurt Datacenter",
    "expiry_hours": 24,
    "max_uses": 1
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/admin/enrollment-tokens',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Authorization: Bearer YOUR_TOKEN',
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'label'        => 'DC-Frankfurt-01',
        'location'     => 'Frankfurt Datacenter',
        'expiry_hours' => 24,
        'max_uses'     => 1,
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$token = json_decode($response, true);
echo "Enrollment token: " . $token['token'] . "\n";
echo "Expires: " . $token['expires_at'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/admin/enrollment-tokens'
);
$req->header('Authorization' => 'Bearer YOUR_TOKEN');
$req->header('Content-Type'  => 'application/json');
$req->content(encode_json({
    label        => 'DC-Frankfurt-01',
    location     => 'Frankfurt Datacenter',
    expiry_hours => 24,
    max_uses     => 1,
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $token = decode_json($res->content);
    print "Enrollment token: $token->{token}\n";
    print "Expires: $token->{expires_at}\n";
} else {
    die "Request failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(
  `YOUR_API_URL/api/v1/admin/enrollment-tokens`,
  {
    method: "POST",
    headers: {
      Authorization: "Bearer YOUR_TOKEN",
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      label: "DC-Frankfurt-01",
      location: "Frankfurt Datacenter",
      expiry_hours: 24,
      max_uses: 1,
    }),
  }
);
const token = await response.json();
console.log("Enrollment token:", token.token);
console.log("Expires:", token.expires_at);
```

---

## Connect Client Enroll

Enroll a new Privycs Connect client using an enrollment token. This endpoint is authenticated via the enrollment token itself, not a user JWT.

`POST /api/v1/connect/enroll` **Token Auth**

| Field | Type | Description |
|-------|------|-------------|
| `token` | string | Enrollment token |
| `hostname` | string | Client hostname |
| `os` | string | Operating system, e.g. `linux`, `darwin`, `windows` |
| `arch` | string | CPU architecture, e.g. `amd64`, `arm64` |

```bash
curl -X POST "YOUR_API_URL/api/v1/connect/enroll" \
  -H "Content-Type: application/json" \
  -d '{
    "token": "enroll-abc123xyz",
    "hostname": "workstation-01",
    "os": "linux",
    "arch": "amd64"
  }'
```
```php
<?php
$ch = curl_init();
curl_setopt_array($ch, [
    CURLOPT_URL            => 'YOUR_API_URL/api/v1/connect/enroll',
    CURLOPT_RETURNTRANSFER => true,
    CURLOPT_POST           => true,
    CURLOPT_HTTPHEADER     => [
        'Content-Type: application/json',
    ],
    CURLOPT_POSTFIELDS     => json_encode([
        'token'    => 'enroll-abc123xyz',
        'hostname' => 'workstation-01',
        'os'       => 'linux',
        'arch'     => 'amd64',
    ]),
]);
$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

echo "HTTP $httpCode\n";
$enrollment = json_decode($response, true);
echo "Client ID: " . $enrollment['client_id'] . "\n";
echo "Config: " . $enrollment['config_path'] . "\n";
```
```perl
use LWP::UserAgent;
use JSON;

my $ua  = LWP::UserAgent->new();
my $req = HTTP::Request->new(
    POST => 'YOUR_API_URL/api/v1/connect/enroll'
);
$req->header('Content-Type' => 'application/json');
$req->content(encode_json({
    token    => 'enroll-abc123xyz',
    hostname => 'workstation-01',
    os       => 'linux',
    arch     => 'amd64',
}));

my $res = $ua->request($req);
if ($res->is_success) {
    my $enrollment = decode_json($res->content);
    print "Client ID: $enrollment->{client_id}\n";
    print "Config: $enrollment->{config_path}\n";
} else {
    die "Enrollment failed: " . $res->status_line;
}
```
```javascript
const response = await fetch(`YOUR_API_URL/api/v1/connect/enroll`, {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
  },
  body: JSON.stringify({
    token: "enroll-abc123xyz",
    hostname: "workstation-01",
    os: "linux",
    arch: "amd64",
  }),
});
const enrollment = await response.json();
console.log("Client ID:", enrollment.client_id);
console.log("Config:", enrollment.config_path);
```
