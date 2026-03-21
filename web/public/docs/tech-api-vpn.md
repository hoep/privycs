# VPN API Reference

## WireGuard Interfaces

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/interfaces | List all (filterable by agent_id) |
| POST | /api/v1/interfaces | Create |
| GET | /api/v1/interfaces/{id} | Get interface |
| PUT | /api/v1/interfaces/{id} | Update interface |
| DELETE | /api/v1/interfaces/{id} | Delete interface |
| POST | /api/v1/interfaces/{id}/start | Start interface |
| POST | /api/v1/interfaces/{id}/stop | Stop interface |
| POST | /api/v1/interfaces/{id}/restart | Restart interface |
| GET | /api/v1/interfaces/{id}/peers | List peers for interface |
| GET | /api/v1/vpn/interfaces/stats | Interface statistics |

## WireGuard Peers

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/peers | List (filterable by interface_id) |
| POST | /api/v1/interfaces/{id}/peers | Create peer |
| GET | /api/v1/peers/{id} | Get peer |
| PUT | /api/v1/peers/{id} | Update peer |
| DELETE | /api/v1/peers/{id} | Delete peer |
| POST | /api/v1/wireguard/generate-keypair | Generate WireGuard keypair |
| POST | /api/v1/wireguard/generate-psk | Generate pre-shared key |
| GET | /api/v1/peers/templates | List peer templates |
| POST | /api/v1/peers/templates | Create peer template |
| PUT | /api/v1/peers/templates/{id} | Update peer template |
| DELETE | /api/v1/peers/templates/{id} | Delete peer template |
| GET | /api/v1/peers/{id}/bypass-networks | List bypass networks |
| POST | /api/v1/peers/{id}/bypass-networks | Add bypass network |
| DELETE | /api/v1/peers/{id}/bypass-networks/{nid} | Remove bypass network |

## OpenVPN

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/openvpn/interfaces | List OpenVPN interfaces |
| POST | /api/v1/openvpn/interfaces | Create OpenVPN interface |
| GET | /api/v1/openvpn/interfaces/{id} | Get interface |
| PUT | /api/v1/openvpn/interfaces/{id} | Update interface |
| DELETE | /api/v1/openvpn/interfaces/{id} | Delete interface |
| POST | /api/v1/openvpn/interfaces/{id}/start | Start interface |
| POST | /api/v1/openvpn/interfaces/{id}/stop | Stop interface |
| GET | /api/v1/openvpn/interfaces/{id}/clients | List clients |
| POST | /api/v1/openvpn/interfaces/{id}/clients | Create client |
| GET | /api/v1/openvpn/clients/{id} | Get client |
| PUT | /api/v1/openvpn/clients/{id} | Update client |
| DELETE | /api/v1/openvpn/clients/{id} | Delete client |
| POST | /api/v1/openvpn/clients/{id}/disconnect | Disconnect client |
| POST | /api/v1/openvpn/clients/{id}/revoke | Revoke client |
| GET | /api/v1/openvpn/clients/{id}/config | Download .ovpn config |
| GET | /api/v1/openvpn/cas | List CAs |
| POST | /api/v1/openvpn/cas | Create CA |
| DELETE | /api/v1/openvpn/cas/{id} | Delete CA |
| GET | /api/v1/openvpn/clients/templates | List client templates |
| POST | /api/v1/openvpn/clients/templates | Create client template |
| PUT | /api/v1/openvpn/clients/templates/{id} | Update client template |
| DELETE | /api/v1/openvpn/clients/templates/{id} | Delete client template |

## IPSec/IKEv2

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/ipsec/interfaces | List IPSec interfaces |
| POST | /api/v1/ipsec/interfaces | Create IPSec interface |
| GET | /api/v1/ipsec/interfaces/{id} | Get interface |
| PUT | /api/v1/ipsec/interfaces/{id} | Update interface |
| DELETE | /api/v1/ipsec/interfaces/{id} | Delete interface |
| POST | /api/v1/ipsec/interfaces/{id}/start | Start interface |
| POST | /api/v1/ipsec/interfaces/{id}/stop | Stop interface |
| GET | /api/v1/ipsec/interfaces/{id}/connections | List connections |
| POST | /api/v1/ipsec/interfaces/{id}/connections | Create connection |
| GET | /api/v1/ipsec/connections/{id} | Get connection |
| PUT | /api/v1/ipsec/connections/{id} | Update connection |
| DELETE | /api/v1/ipsec/connections/{id} | Delete connection |
| GET | /api/v1/ipsec/certificates | List certificates |
| POST | /api/v1/ipsec/certificates | Create certificate |
| DELETE | /api/v1/ipsec/certificates/{id} | Revoke certificate |
| GET | /api/v1/ipsec/certificates/{id}/download | Download certificate |
| GET | /api/v1/ipsec/eap-users | List EAP users |
| POST | /api/v1/ipsec/eap-users | Create EAP user |
| DELETE | /api/v1/ipsec/eap-users/{id} | Delete EAP user |
| GET | /api/v1/ipsec/templates | List IPSec templates |
| POST | /api/v1/ipsec/templates | Create IPSec template |
| GET | /api/v1/ipsec/connections/{id}/mobile-profile | Download mobile profile |

## Unified VPN

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/vpn/unified/interfaces | All interfaces across protocols |
| GET | /api/v1/vpn/unified/connections | All connections across protocols |
| GET | /api/v1/vpn/unified/exits | All exit nodes |
| GET | /api/v1/vpn/unified/stats | Aggregated VPN statistics |

## Overlay Providers

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/overlay/providers | List providers |
| POST | /api/v1/overlay/providers | Create provider |
| PUT | /api/v1/overlay/providers/{id} | Update provider |
| DELETE | /api/v1/overlay/providers/{id} | Delete provider |
| POST | /api/v1/overlay/providers/{id}/link | Link provider |
| GET | /api/v1/overlay/exit-pool | Get exit pool |
| PUT | /api/v1/overlay/exit-pool | Update exit pool |

## Site-to-Site

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/site-to-site/links | List links |
| POST | /api/v1/site-to-site/links | Create link |
| GET | /api/v1/site-to-site/links/{id} | Get link |
| DELETE | /api/v1/site-to-site/links/{id} | Delete link |
| GET | /api/v1/site-to-site/links/{id}/status | Link status |
| GET | /api/v1/site-to-site/available-agents | Available agents |

## Connectivity

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/networks | List networks |
| POST | /api/v1/networks | Create network |
| PUT | /api/v1/networks/{id} | Update network |
| DELETE | /api/v1/networks/{id} | Delete network |
| GET | /api/v1/network-groups | List network groups |
| POST | /api/v1/network-groups | Create network group |
| GET | /api/v1/domain-routing/rules | List domain routing rules |
| POST | /api/v1/domain-routing/rules | Create rule |
| PUT | /api/v1/domain-routing/rules/{id} | Update rule |
| DELETE | /api/v1/domain-routing/rules/{id} | Delete rule |
| POST | /api/v1/domain-routing/test | Test domain routing |
| GET | /api/v1/services | List services |
| POST | /api/v1/services | Create service |
| PUT | /api/v1/services/{id} | Update service |
| DELETE | /api/v1/services/{id} | Delete service |
| GET | /api/v1/route-templates | List route templates |
| POST | /api/v1/route-templates | Create route template |
| GET | /api/v1/route-assignments | List route assignments |
| POST | /api/v1/route-assignments | Create route assignment |

## Web Access

| Method | Path | Description |
|--------|------|-------------|
| GET | /api/v1/web-access/stats | Web access statistics |
| GET | /api/v1/web-access/domains | List domains |
| POST | /api/v1/web-access/domains | Create domain |
| PUT | /api/v1/web-access/domains/{id} | Update domain |
| DELETE | /api/v1/web-access/domains/{id} | Delete domain |
| GET | /api/v1/web-access/resources | List resources |
| POST | /api/v1/web-access/resources | Create resource |
| PUT | /api/v1/web-access/resources/{id} | Update resource |
| DELETE | /api/v1/web-access/resources/{id} | Delete resource |
| POST | /api/v1/web-access/resources/{id}/toggle | Toggle resource |
