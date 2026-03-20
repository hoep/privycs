# API Reference

[Back to Index](README.md) | [Architecture](architecture.md) | [WebSocket Reference](websocket-reference.md)

---

## Overview

Privycs exposes **~400 HTTP REST API endpoints** via the gateway. All endpoints use JSON request/response bodies. Authentication is via JWT Bearer tokens unless marked as Public.

**Base URL**: `https://<gateway-host>/api/v1/`
**Auth Header**: `Authorization: Bearer <token>`

---

## Authentication & Authorization

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| POST | `/auth/login` | Public | Login with email/password |
| POST | `/auth/register` | Public | User registration |
| POST | `/auth/logout` | Auth | Logout + session invalidation |
| POST | `/auth/refresh` | Auth | Refresh JWT token |
| GET | `/auth/me` | Auth | Current user profile |
| GET | `/auth/status` | Auth | Auth status check |
| POST | `/auth/change-password` | Auth | Change password |
| POST | `/auth/mfa/totp` | Auth | Enable TOTP MFA |
| GET | `/auth/mfa/backup-code` | Auth | Generate backup codes |
| GET | `/auth/health` | Public | Auth system health |
| POST | `/auth/admin/session` | Admin | Admin session management |
| POST | `/auth/passkey/login/begin` | Public | Passkey login start |
| POST | `/auth/passkey/login/finish` | Public | Passkey login complete |
| GET | `/auth/profile` | Auth | Get user profile |

---

## OAuth Providers

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/oauth/providers` | Public | List enabled providers |
| GET | `/oauth/{provider}/login` | Public | Initiate OAuth flow |
| GET | `/oauth/{provider}/callback` | Public | Handle OAuth redirect |
| POST | `/oauth/{provider}/link` | Auth | Link OAuth to account |
| DELETE | `/oauth/{provider}/unlink` | Auth | Unlink OAuth |
| GET | `/admin/oauth/providers` | Admin | List all providers (admin) |
| POST | `/admin/oauth/providers` | Admin | Create provider |
| PUT | `/admin/oauth/providers/{id}` | Admin | Update provider |
| DELETE | `/admin/oauth/providers/{id}` | Admin | Delete provider |

---

## User Management

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/users` | Admin | List all users |
| POST | `/users` | Admin | Create user |
| GET | `/users/{id}` | Admin | Get user details |
| PUT | `/users/{id}` | Admin | Update user |
| DELETE | `/users/{id}` | Admin | Delete user |
| GET | `/users/groups` | Admin | List user groups |
| POST | `/users/groups` | Admin | Create group |
| PUT | `/users/groups/{id}` | Admin | Update group |
| DELETE | `/users/groups/{id}` | Admin | Delete group |
| GET | `/devices` | Admin | List devices |
| POST | `/devices` | Admin | Register device |
| DELETE | `/devices/{id}` | Admin | Remove device |

---

## Agent Management

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/agents` | Admin | List all agents |
| GET | `/agents/status` | Admin | Agent status (with agent_id field) |
| GET | `/agents/{id}` | Admin | Get agent details |
| PUT | `/agents/{id}` | Admin | Update agent config |
| DELETE | `/agents/{id}` | Admin | Remove agent |
| GET | `/admin/agent/{id}/health` | Admin | Agent health check |
| POST | `/admin/enrollment-tokens` | Admin | Create enrollment token |
| GET | `/admin/enrollment-tokens` | Admin | List tokens |
| DELETE | `/admin/enrollment-tokens/{id}` | Admin | Revoke token |

---

## WireGuard Interfaces

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/interfaces` | Auth | List all WG interfaces |
| POST | `/interfaces` | Admin | Create interface |
| GET | `/interfaces/{id}` | Auth | Get interface details |
| PUT | `/interfaces/{id}` | Admin | Update interface |
| DELETE | `/interfaces/{id}` | Admin | Delete interface |
| POST | `/interfaces/{id}/start` | Admin | Start interface |
| POST | `/interfaces/{id}/stop` | Admin | Stop interface |
| POST | `/interfaces/{id}/restart` | Admin | Restart interface |
| GET | `/interfaces/{id}/peers` | Auth | List interface peers |
| GET | `/vpn/interfaces/stats` | Auth | Interface statistics |

---

## WireGuard Peers

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/peers` | Auth | List all peers (filterable by interface_id) |
| POST | `/interfaces/{id}/peers` | Admin | Create peer |
| GET | `/peers/{id}` | Auth | Get peer details |
| PUT | `/peers/{id}` | Admin | Update peer |
| DELETE | `/peers/{id}` | Admin | Delete peer |
| POST | `/wireguard/generate-keypair` | Admin | Generate WG key pair |
| POST | `/wireguard/generate-psk` | Admin | Generate preshared key |
| GET | `/peers/templates` | Auth | List peer templates |
| POST | `/peers/templates` | Admin | Create template |
| PUT | `/peers/templates/{id}` | Admin | Update template |
| DELETE | `/peers/templates/{id}` | Admin | Delete template |
| GET | `/peers/{id}/bypass-networks` | Auth | List bypass networks |
| POST | `/peers/{id}/bypass-networks` | Admin | Add bypass network |
| DELETE | `/peers/{id}/bypass-networks/{nid}` | Admin | Remove bypass |

---

## OpenVPN

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/openvpn/interfaces` | Auth | List interfaces |
| POST | `/openvpn/interfaces` | Admin | Create interface |
| GET | `/openvpn/interfaces/{id}` | Auth | Get details |
| PUT | `/openvpn/interfaces/{id}` | Admin | Update |
| DELETE | `/openvpn/interfaces/{id}` | Admin | Delete |
| POST | `/openvpn/interfaces/{id}/start` | Admin | Start |
| POST | `/openvpn/interfaces/{id}/stop` | Admin | Stop |
| GET | `/openvpn/clients` | Auth | List all clients |
| POST | `/openvpn/interfaces/{id}/clients` | Admin | Create client |
| GET | `/openvpn/clients/{id}` | Auth | Get client |
| PUT | `/openvpn/clients/{id}` | Admin | Update client |
| DELETE | `/openvpn/clients/{id}` | Admin | Delete client |
| POST | `/openvpn/clients/{id}/disconnect` | Admin | Disconnect |
| POST | `/openvpn/clients/{id}/revoke` | Admin | Revoke certificate |
| GET | `/openvpn/clients/{id}/config` | Auth | Download .ovpn config |
| GET | `/openvpn/cas` | Auth | List CAs |
| POST | `/openvpn/cas` | Admin | Create CA |
| GET | `/openvpn/cas/{id}` | Auth | Get CA details |
| DELETE | `/openvpn/cas/{id}` | Admin | Delete CA |
| GET | `/openvpn/clients/templates` | Auth | List templates |
| POST | `/openvpn/clients/templates` | Admin | Create template |

---

## IPSec/IKEv2

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/ipsec/interfaces` | Auth | List interfaces |
| POST | `/ipsec/interfaces` | Admin | Create interface |
| GET | `/ipsec/interfaces/{id}` | Auth | Get details |
| PUT | `/ipsec/interfaces/{id}` | Admin | Update |
| DELETE | `/ipsec/interfaces/{id}` | Admin | Delete |
| POST | `/ipsec/interfaces/{id}/start` | Admin | Start |
| POST | `/ipsec/interfaces/{id}/stop` | Admin | Stop |
| GET | `/ipsec/connections` | Auth | List connections (peers) |
| POST | `/ipsec/interfaces/{id}/connections` | Admin | Create connection |
| GET | `/ipsec/connections/{id}` | Auth | Get connection |
| PUT | `/ipsec/connections/{id}` | Admin | Update |
| DELETE | `/ipsec/connections/{id}` | Admin | Delete |
| GET | `/ipsec/certificates` | Auth | List certificates |
| POST | `/ipsec/certificates` | Admin | Issue certificate |
| GET | `/ipsec/certificates/{id}/download` | Auth | Download certificate |
| DELETE | `/ipsec/certificates/{id}` | Admin | Revoke certificate |
| GET | `/ipsec/eap-users` | Auth | List EAP users |
| POST | `/ipsec/eap-users` | Admin | Create EAP user |
| DELETE | `/ipsec/eap-users/{id}` | Admin | Delete EAP user |
| GET | `/ipsec/templates` | Auth | List templates |
| POST | `/ipsec/templates` | Admin | Create template |
| GET | `/ipsec/connections/{id}/mobile-profile` | Auth | Download iOS/Android profile |

---

## Unified VPN

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/vpn/unified/interfaces` | Auth | All interfaces (all protocols) |
| GET | `/vpn/unified/connections` | Auth | All connections |
| GET | `/vpn/unified/exits` | Auth | All overlay exits |
| GET | `/vpn/unified/stats` | Auth | Unified statistics |

---

## Overlay Providers

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/overlay/providers` | Auth | List providers |
| POST | `/overlay/providers` | Admin | Add provider |
| PUT | `/overlay/providers/{id}` | Admin | Update |
| DELETE | `/overlay/providers/{id}` | Admin | Delete |
| POST | `/overlay/providers/{id}/link` | Admin | Link to interface |
| GET | `/overlay/exit-pool` | Auth | Exit pool config |
| PUT | `/overlay/exit-pool` | Admin | Update pool config |

---

## Site-to-Site

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/site-to-site/links` | Auth | List S2S links |
| POST | `/site-to-site/links` | Admin | Create quick S2S link |
| GET | `/site-to-site/links/{id}` | Auth | Get link details |
| DELETE | `/site-to-site/links/{id}` | Admin | Delete link |
| GET | `/site-to-site/links/{id}/status` | Auth | Link status |
| GET | `/site-to-site/available-agents` | Auth | Agents available for S2S |

---

## Connectivity & Routing

### Networks

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/networks` | Auth | List networks |
| POST | `/networks` | Admin | Create network |
| PUT | `/networks/{id}` | Admin | Update |
| DELETE | `/networks/{id}` | Admin | Delete |
| GET | `/network-groups` | Auth | List groups |
| POST | `/network-groups` | Admin | Create group |

### Domain Routing

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/domain-routing/rules` | Auth | List rules |
| POST | `/domain-routing/rules` | Admin | Create rule |
| PUT | `/domain-routing/rules/{id}` | Admin | Update |
| DELETE | `/domain-routing/rules/{id}` | Admin | Delete |
| POST | `/domain-routing/test` | Admin | Test routing rules |
| GET | `/domain-routing/templates` | Auth | List templates |

### Route Templates & Assignments

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/route-templates` | Auth | List templates |
| POST | `/route-templates` | Admin | Create |
| GET | `/route-assignments` | Auth | List assignments |
| POST | `/route-assignments` | Admin | Create assignment |

### Service Discovery

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/services` | Auth | List services |
| POST | `/services` | Admin | Register service |
| PUT | `/services/{id}` | Admin | Update |
| DELETE | `/services/{id}` | Admin | Delete |

---

## Web Access

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/web-access/stats` | Auth | Dashboard statistics |
| GET | `/web-access/domains` | Auth | List domains |
| POST | `/web-access/domains` | Admin | Add domain |
| PUT | `/web-access/domains/{id}` | Admin | Update domain |
| DELETE | `/web-access/domains/{id}` | Admin | Delete domain |
| GET | `/web-access/resources` | Auth | List resources |
| POST | `/web-access/resources` | Admin | Create resource |
| PUT | `/web-access/resources/{id}` | Admin | Update |
| DELETE | `/web-access/resources/{id}` | Admin | Delete |
| POST | `/web-access/resources/{id}/toggle` | Admin | Enable/disable |

---

## Security - CrowdSec

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/admin/agent/{id}/crowdsec/status` | Admin | Service status |
| POST | `/admin/agent/{id}/crowdsec/install` | Admin | Deploy CrowdSec |
| POST | `/admin/agent/{id}/crowdsec/start` | Admin | Start service |
| POST | `/admin/agent/{id}/crowdsec/stop` | Admin | Stop service |
| POST | `/admin/agent/{id}/crowdsec/restart` | Admin | Restart service |
| GET | `/admin/agent/{id}/crowdsec/alerts` | Admin | Get alerts |
| GET | `/admin/agent/{id}/crowdsec/decisions` | Admin | Get decisions |
| GET | `/admin/agent/{id}/crowdsec/statistics` | Admin | Get statistics |
| POST | `/admin/agent/{id}/crowdsec/whitelist` | Admin | Update whitelist |
| GET | `/admin/crowdsec/decisions/history` | Admin | Decision history (all agents) |
| GET | `/admin/crowdsec/stream/{session_id}` | Admin | Deploy progress stream |

### Decision History Query Parameters
- `from` (ISO 8601), `to`, `interval` (1h/1d/1W/1M/1Y), `origin` (crowdsec/suricata), `agent_id`

---

## Security - Suricata

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/admin/agent/{id}/suricata/status` | Admin | Service status |
| POST | `/admin/agent/{id}/suricata/install` | Admin | Deploy Suricata |
| POST | `/admin/agent/{id}/suricata/start` | Admin | Start service |
| POST | `/admin/agent/{id}/suricata/stop` | Admin | Stop service |
| POST | `/admin/agent/{id}/suricata/restart` | Admin | Restart |
| GET | `/admin/suricata/alerts` | Admin | Alerts (all agents) |
| POST | `/admin/agent/{id}/suricata/update-rules` | Admin | Update rulesets |
| POST | `/admin/agent/{id}/suricata/reload-rules` | Admin | Reload rules |
| POST | `/admin/agent/{id}/suricata/home-net` | Admin | Update HOME_NET |

---

## Device Posture

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/posture/policies` | Admin | List policies |
| POST | `/posture/policies` | Admin | Create policy |
| GET | `/posture/policies/{id}` | Admin | Get policy |
| PUT | `/posture/policies/{id}` | Admin | Update policy |
| DELETE | `/posture/policies/{id}` | Admin | Delete policy |
| GET | `/posture/policies/{id}/rules` | Admin | List rules |
| POST | `/posture/policies/{id}/rules` | Admin | Add rule |
| DELETE | `/posture/policies/{id}/rules/{rid}` | Admin | Delete rule |
| GET | `/posture/reports` | Admin | All agent reports |
| GET | `/posture/reports/{agent_id}` | Admin | Agent posture detail |
| GET | `/posture/compliance/summary` | Admin | Compliant/non-compliant counts |
| POST | `/posture/check/{agent_id}` | Admin | Trigger manual check |
| PUT | `/posture/config/interval` | Admin | Set check interval |

---

## Traffic Flows

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/traffic-flows` | Admin | List flows (paginated, filtered) |
| GET | `/traffic-flows/top-destinations` | Admin | Top 10 destinations |
| GET | `/traffic-flows/top-sources` | Admin | Top 10 sources |
| GET | `/traffic-flows/by-agent/{agent_id}` | Admin | Per-agent flows |
| GET | `/traffic-flows/summary` | Admin | Totals, protocol breakdown |
| GET | `/traffic-flows/protocols` | Admin | Protocol distribution |

### Query Parameters
- `agent_id`, `protocol` (tcp/udp/icmp), `since` (ISO 8601), `until`, `dst_ip`, `dst_port`, `limit`, `offset`

### Adaptive Table Selection
- <= 2h: raw timeseries (columns: `rx_bytes`, `tx_bytes`)
- <= 7d: 5-minute aggregation (columns: `rx_bytes_sum`, `tx_bytes_sum`)
- \> 7d: hourly aggregation

---

## Access Control

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/access-control/rules` | Auth | List ACL rules |
| POST | `/access-control/rules` | Admin | Create rule |
| PUT | `/access-control/rules/{id}` | Admin | Update |
| DELETE | `/access-control/rules/{id}` | Admin | Delete |
| GET | `/firewall/rules/{agent_id}` | Admin | Agent firewall rules |
| DELETE | `/firewall/rules/{agent_id}/{rule_id}` | Admin | Remove rule |

---

## Settings

### Data Retention

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/settings/data-retention` | Admin | Get config |
| PUT | `/settings/data-retention` | Admin | Update config |
| GET | `/settings/data-retention/presets` | Admin | Available presets |
| GET | `/settings/data-retention/storage` | Admin | Current storage |
| GET | `/settings/data-retention/storage/history` | Admin | Storage trends |
| GET | `/settings/data-retention/tables` | Admin | Per-table config |
| PUT | `/settings/data-retention/tables/{name}` | Admin | Update table config |
| POST | `/settings/data-retention/cleanup` | Admin | Manual cleanup |
| POST | `/settings/data-retention/aggregate` | Admin | Manual aggregation |

### DNS

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/settings/dns` | Admin | Get DNS config |
| PUT | `/settings/dns` | Admin | Update DNS config |

### Email

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/settings/email` | Admin | Get SMTP config |
| PUT | `/settings/email` | Admin | Update SMTP |
| POST | `/settings/email/test` | Admin | Send test email |

### Notifications

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/settings/notifications/thresholds` | Admin | Get thresholds |
| PUT | `/settings/notifications/thresholds` | Admin | Update thresholds |
| GET | `/settings/notifications/pushover` | Admin | Pushover config |
| PUT | `/settings/notifications/pushover` | Admin | Update Pushover |

### Threat Intelligence

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/settings/threat-intel` | Admin | Get config |
| PUT | `/settings/threat-intel` | Admin | Update config |

---

## Monitoring

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/metrics` | Public | Prometheus exposition format |
| GET | `/admin/agent/{id}/metrics/system` | Admin | System metrics history |
| GET | `/admin/agent/{id}/metrics/vpn` | Admin | VPN metrics history |
| GET | `/admin/agent/{id}/metrics/network` | Admin | Network metrics history |
| GET | `/admin/agent/{id}/metrics/security` | Admin | Security metrics history |
| GET | `/admin/agent/{id}/metrics/latency` | Admin | Latency history |

---

## System

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/system/health` | Public | System health check |
| GET | `/system/version` | Public | Version info |
| POST | `/admin/agent/{id}/update` | Admin | Push agent update |
| POST | `/admin/agent/{id}/backup` | Admin | Trigger backup |
| GET | `/admin/agent/{id}/backups` | Admin | List backups |
| POST | `/admin/agent/{id}/backup/{bid}/restore` | Admin | Restore backup |
