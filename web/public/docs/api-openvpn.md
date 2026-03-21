# OpenVPN API

## Interfaces

### List
`GET /api/v1/openvpn/interfaces` (Auth)
Query: agent_id, status, type, role, limit, offset

### Get
`GET /api/v1/openvpn/interfaces/{id}` (Auth)

### Create
`POST /api/v1/openvpn/interfaces` (Admin)
Request fields:
- agent_id (string, required)
- interface_name (string, required)
- interface_type (string) - server, client, p2p
- interface_role, interface_mode (string)
- listen_address (string) - Bind address
- listen_port (int, required) - Default 1194
- protocol (string, required) - udp, tcp, udp6, tcp6
- device_type (string) - tun or tap
- topology (string) - subnet or net30
- server_network (string, required) - e.g. "10.8.0.0/24"
- server_network_ipv6 (string)
- push_routes (string[]) - Networks pushed to clients
- push_dns (string[]) - DNS servers
- push_options (string[]) - Additional push directives
- ca_id (int) - Certificate Authority ID
- auth_type (string)
- cipher (string) - e.g. "AES-256-GCM"
- auth_digest (string) - e.g. "SHA256"
- tls_version_min (string) - e.g. "1.2"
- keepalive_interval, keepalive_timeout (int) - Seconds
- max_clients (int)
- duplicate_cn (bool) - Allow same CN
- client_to_client (bool) - Inter-client routing
- compress (string) - lzo, lz4, or empty
- tun_mtu (int)
- description (string)
- log_verbosity (int) - 0-11
- management_port (int) - TCP management interface
- autostart (bool)
- overlay_provider_interface_id (int)
- overlay_routing_policy (string)

### Update
`PUT /api/v1/openvpn/interfaces/{id}` (Admin)

### Delete
`DELETE /api/v1/openvpn/interfaces/{id}` (Admin)

### Start/Stop/Restart/Reload
`POST /api/v1/openvpn/interfaces/{id}/start|stop|restart|reload` (Admin)

### Status
`GET /api/v1/openvpn/interfaces/{id}/status` (Admin)

### Set Autostart
`PUT /api/v1/openvpn/interfaces/{id}/autostart` (Admin)

## Clients

### List
`GET /api/v1/openvpn/clients` (Auth)
Query: interface_id, user_id, limit, offset

### Get
`GET /api/v1/openvpn/clients/{id}` (Auth)

### Create
`POST /api/v1/openvpn/interfaces/{id}/clients` (Admin)
Request: client_name (required), client_type, user_id, static_ip, static_ip_ipv6, push_routes[], iroutes[], persistent_tunnel (bool), certificate_days_valid (int)

### Update
`PUT /api/v1/openvpn/clients/{id}` (Admin)

### Delete
`DELETE /api/v1/openvpn/clients/{id}` (Admin)

### Disconnect
`POST /api/v1/openvpn/clients/{id}/disconnect` (Admin)

### Revoke Certificate
`POST /api/v1/openvpn/clients/{id}/revoke` (Admin)

### Regenerate Certificate
`POST /api/v1/openvpn/clients/{id}/regenerate-cert` (Admin)

### Download Config
`GET /api/v1/openvpn/clients/{id}/config` (Auth)
Returns .ovpn file (text/plain)

### Preview Config
`GET /api/v1/openvpn/clients/{id}/config/preview` (Auth)

### QR Code
`GET /api/v1/openvpn/clients/{id}/qrcode` (Auth)
Returns QR code image.

## PKI (Certificate Authorities)

### List CAs
`GET /api/v1/openvpn/cas` (Auth)

### Create CA
`POST /api/v1/openvpn/cas` (Admin)

### Get CA
`GET /api/v1/openvpn/cas/{id}` (Auth)

### Delete CA
`DELETE /api/v1/openvpn/cas/{id}` (Admin)

### Rename CA
`PATCH /api/v1/openvpn/cas/{id}/rename` (Admin)

### Update CRL
`POST /api/v1/openvpn/cas/{id}/update-crl` (Admin)

### Get CRL
`GET /api/v1/openvpn/cas/{id}/crl` (Auth)

### Generate DH Parameters
`POST /api/v1/openvpn/cas/{id}/generate-dh` (Admin)

### Generate TLS Auth Key
`POST /api/v1/openvpn/cas/{id}/generate-tls-auth` (Admin)

## Client Templates
CRUD at /api/v1/openvpn/client-templates and /api/v1/openvpn/interfaces/{id}/templates

## Analytics
`GET /api/v1/openvpn/metrics` (Auth)
`GET /api/v1/openvpn/clients/{id}/stats` (Auth)
`GET /api/v1/openvpn/interfaces/{id}/stats` (Auth)
`GET /api/v1/openvpn/interfaces/{id}/top-clients` (Auth)
`GET /api/v1/openvpn/interfaces/{id}/connection-history` (Auth)
