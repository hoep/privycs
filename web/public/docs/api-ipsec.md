# IPSec / IKEv2 API

## Interfaces

### List
`GET /api/v1/ipsec/interfaces` (Auth)
Query: agent_id, status, type, role, limit, offset

### Get
`GET /api/v1/ipsec/interfaces/{id}` (Auth)

### Create
`POST /api/v1/ipsec/interfaces` (Admin)
Request fields:
- agent_id (string, required)
- interface_name (string, required)
- interface_type (string) - roadwarrior, site-to-site, hub-spoke, overlay_providers, overlay_clients
- interface_role, interface_mode (string)
- listen_port (int) - IKE port, default 500/4500
- local_id (string) - IKE local identity
- remote_id (string) - IKE remote identity
- local_addrs (string[]) - Local addresses
- remote_addrs (string[]) - Remote addresses or %any
- address (string) - Interface CIDR
- virtual_ip_pool (string) - Client IP pool e.g. "10.100.126.0/24"
- push_dns (string[])
- push_routes (string[])
- ike_version (int) - 1 or 2 (always use 2)
- ike_proposals (string[]) - e.g. ["aes256-sha256-modp2048"]
- ike_lifetime (string) - e.g. "4h"
- dpd_delay (string) - e.g. "30s"
- dpd_timeout (string) - e.g. "120s"
- esp_proposals (string[]) - e.g. ["aes256gcm16"]
- esp_lifetime (string) - e.g. "1h"
- local_ts (string[]) - Local traffic selectors
- remote_ts (string[]) - Remote traffic selectors
- auth_method (string, required) - pubkey, psk, eap, eap-tls, eap-mschapv2
- ca_id (int) - Certificate Authority
- local_cert_id (int) - Server certificate
- psk (string) - Pre-shared key
- eap_identity (string)
- eap_method (string)
- mobike (bool) - IKEv2 Mobility
- encap (bool) - UDP encapsulation
- autostart (bool)

### Update
`PUT /api/v1/ipsec/interfaces/{id}` (Admin)
All fields optional (pointer types for partial update).

### Delete / Start / Stop / Restart
`DELETE/POST /api/v1/ipsec/interfaces/{id}[/start|stop|restart]` (Admin)

### Status / Autostart
`GET /api/v1/ipsec/interfaces/{id}/status` (Admin)
`PUT /api/v1/ipsec/interfaces/{id}/autostart` (Admin)

## EAP Users
`GET /api/v1/ipsec/interfaces/{id}/eap-users` (Auth)
`POST /api/v1/ipsec/interfaces/{id}/eap-users` (Admin) - Request: {"username": "string", "password": "string"}
`DELETE /api/v1/ipsec/eap-users/{id}` (Admin)

## Connections (Peers)
`GET /api/v1/ipsec/connections` (Auth) - Query: interface_id, is_connected, limit, offset
`GET /api/v1/ipsec/connections/{id}` (Auth)
`POST /api/v1/ipsec/interfaces/{id}/connections` (Admin)
Request: interface_id (int), connection_name (string), device_type (string), remote_id (string), remote_address (string), local_ts[], remote_ts[], peer_networks[], server_networks[]
`PUT /api/v1/ipsec/connections/{id}` (Admin)
`DELETE /api/v1/ipsec/connections/{id}` (Admin)
`POST /api/v1/ipsec/connections/{id}/initiate` (Admin)
`POST /api/v1/ipsec/connections/{id}/terminate` (Admin)

## PKI
`GET/POST /api/v1/ipsec/ca` - List/Create CAs
Create: {"agent_id": "string", "name": "string", "common_name": "string", "key_type": "rsa|ecdsa", "key_size": 2048|4096, "validity_days": 3650}
`GET/DELETE /api/v1/ipsec/ca/{id}`
`GET /api/v1/ipsec/ca/{id}/certificates` - List certs. Query: type (client/server)
`POST /api/v1/ipsec/ca/{id}/certificates` - Issue cert: {"common_name": "string", "certificate_type": "client|server", "validity_days": 365}
`DELETE /api/v1/ipsec/certificates/{id}` - Revoke
`GET /api/v1/ipsec/certificates/{id}/download` - Download PEM
`GET /api/v1/ipsec/ca/{id}/crl` - Get CRL

## Mobile Profiles
`GET /api/v1/ipsec/connections/{id}/profile/ios` - Apple .mobileconfig
`GET /api/v1/ipsec/connections/{id}/profile/android` - strongSwan .sswan
`GET /api/v1/ipsec/connections/{id}/profile/windows` - Setup .cmd
`GET /api/v1/ipsec/connections/{id}/profile/linux` - Setup .sh
`GET /api/v1/ipsec/connections/{id}/profile/pkcs12` - PKCS#12 .p12
`GET /api/v1/ipsec/interfaces/{id}/profile/windows-eap` - Windows EAP profile

## Templates
CRUD at /api/v1/ipsec/templates and /api/v1/ipsec/interfaces/{id}/templates

## Overlay Providers & Exits
CRUD at /api/v1/ipsec/overlay/providers and /api/v1/ipsec/overlay/exits
`POST /api/v1/ipsec/overlay/exits/{id}/connect|disconnect`

## Bypass Networks
`GET/POST/DELETE /api/v1/ipsec/connections/{id}/bypass-networks`

## Client Routing
`POST/DELETE/GET /api/v1/ipsec/connections/{id}/routing`
