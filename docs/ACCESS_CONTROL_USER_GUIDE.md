# Access Control System - User Guide

**Version:** 1.0.0
**Date:** 2025-10-24
**Status:** PRODUCTION READY

---

## Overview

Das Privycs Access Control System ermöglicht granulare Kontrolle über Netzwerkzugriffe auf Kernel-Ebene (iptables) mit automatischer Firewall-Synchronisierung bei VPN-Verbindungen.

### Architektur

```
User Groups → Network Access Grants → VPN Peers → Firewall Rules
     ↓              ↓                      ↓             ↓
  Mehrere        Netzwerk            User mit       iptables
   User         Zugriffe            VPN IP          Rules
```

---

## 1. User Groups verwalten

### 1.1 User Group erstellen

**Navigation:** Access Control → User Groups → "Create Group"

**Felder:**
- **Group Name:** Eindeutiger Name (z.B. "Engineering", "Admins", "Contractors")
- **Description:** Optionale Beschreibung der Gruppe
- **Active:** Status der Gruppe (aktiv/inaktiv)

**Beispiel:**
```
Group Name: Engineering
Description: Development and Engineering team members
Active: ✓
```

### 1.2 User zu Group zuweisen

**Navigation:** Access Control → User Groups → [Group Name] (Eye Icon)

**Detail View zeigt:**
- **Group Members:** Alle User in dieser Gruppe
- **Network Access:** Alle Netzwerk-Zugriffe für diese Gruppe

**User hinzufügen:**
1. Klicke "Add Member" Button
2. Wähle User aus Dropdown
3. Bestätige mit "Add Member"

**User entfernen:**
1. Klicke Trash Icon neben User
2. Bestätige Entfernung

**Wichtig:** User können in mehreren Groups sein!

---

## 2. VPN Peers verwalten

### 2.1 VPN Peer erstellen

**Navigation:** Access Control → VPN Peers → "Add Peer"

**Felder:**
- **Peer Name:** Eindeutiger Name (z.B. "john-laptop", "jane-phone")
- **VPN IP Address:** IP aus VPN-Subnet (z.B. 10.8.0.10)
- **Interface:** WireGuard Interface (z.B. wg0)
- **Public Key:** WireGuard Public Key des Clients
- **Allowed IPs:** Comma-separated CIDRs (z.B. 10.8.0.10/32)
- **Persistent Keepalive:** Sekunden (default: 25)

**Beispiel:**
```
Peer Name: john-laptop
VPN IP: 10.8.0.10
Interface: wg0
Public Key: ABC123...XYZ789=
Allowed IPs: 10.8.0.10/32
Persistent Keepalive: 25
```

### 2.2 Peer zu User zuweisen

**Optionen:**

**Option A: Beim Erstellen**
- Bei "Add Peer" kann direkt ein User ausgewählt werden
- User Dropdown zeigt alle verfügbaren Users

**Option B: Über User Management**
- Navigation: Users → [User Detail] → VPN Peers Tab
- Zeigt alle Peers des Users
- "Add Peer" erstellt neuen Peer für diesen User

### 2.3 Peer Status

**Status Badges:**
- **Connected:** Grün - Last handshake < 5 Minuten
- **Active:** Gelb - Peer aktiv, aber nicht verbunden
- **Inactive:** Grau - Peer deaktiviert

**Last Handshake:**
- Zeigt letzte erfolgreiche Verbindung
- Format: "2m ago", "5h ago", "3d ago"

---

## 3. Network Access Grants

### 3.1 Access Typen

**Full Access:**
- Alle Protocols und Ports erlaubt
- iptables: `ACCEPT` für gesamtes Netzwerk

**SSH Only:**
- Nur TCP Port 22
- iptables: `ACCEPT tcp --dport 22`, Rest `DROP`

**Web Only:**
- Nur TCP Ports 80, 443
- iptables: `ACCEPT tcp --dport 80,443`, Rest `DROP`

**RDP Only:**
- Nur TCP Port 3389
- iptables: `ACCEPT tcp --dport 3389`, Rest `DROP`

**Custom:**
- Eigene Protocols + Ports
- Beispiel: tcp ports 22,80,443 + udp port 53

### 3.2 User Network Access gewähren

**Navigation:** Access Control → Network Access Matrix → "Grant Access"

**Felder:**
- **User:** Select User
- **Network:** Select Network (zeigt CIDR)
- **Access Type:** full/ssh_only/web_only/rdp_only/custom
- **Expiration:** Optional - Auto-revoke nach Datum

**Beispiel:**
```
User: john@example.com
Network: Production Network (192.168.1.0/24)
Access Type: SSH Only
Expiration: 2025-12-31 23:59
```

### 3.3 Group Network Access gewähren

**Navigation:** Access Control → User Groups → [Group] → "Grant Access"

**Vorteil:** Alle Group Members erhalten automatisch Zugriff!

**Hierarchie:**
- Direct User Access: Priority 1
- Group Access: Priority 2
- Direct Access überschreibt Group Access bei Konflikten

**Beispiel:**
```
Group: Engineering
Network: Development Network (10.10.0.0/24)
Access Type: Full Access
→ Alle Engineering Group Members bekommen Full Access
```

---

## 4. Firewall Rule Synchronisierung

### 4.1 Automatische Synchronisierung

**WireGuard Connect Hook:**
```bash
# /etc/wireguard/wg0.conf
PostUp = /path/to/scripts/wireguard-user-connect.sh
PostDown = /path/to/scripts/wireguard-user-disconnect.sh
```

**Ablauf bei VPN Connect:**
1. User verbindet via WireGuard
2. Hook Script: Lookup User by Public Key
3. Query Network Access Grants (Direct + Group)
4. Generate iptables Rules
5. Apply Rules via `iptables-restore`
6. Log Connection Event

**Beispiel Rules:**
```bash
# Full Access zu 192.168.1.0/24
iptables -A PRIVYCS_USER_john -s 10.8.0.10 -d 192.168.1.0/24 -j ACCEPT

# SSH Only zu 10.10.0.0/24
iptables -A PRIVYCS_USER_john -s 10.8.0.10 -d 10.10.0.0/24 -p tcp --dport 22 -j ACCEPT
iptables -A PRIVYCS_USER_john -s 10.8.0.10 -d 10.10.0.0/24 -j DROP

# Default Deny
iptables -A PRIVYCS_USER_john -s 10.8.0.10 -j DROP
```

### 4.2 Manuelle Synchronisierung

**API Endpoint:**
```bash
POST /api/v1/firewall/sync/{user_id}
{
  "interface_id": 1
}
```

**Response:**
```json
{
  "success": true,
  "rules_applied_count": 15,
  "message": "Firewall rules synchronized successfully"
}
```

---

## 5. Workflow Beispiele

### 5.1 Neuer Developer Onboarding

**Schritt 1: User Group Membership**
```
Access Control → User Groups → "Engineering" → Add Member
Select: john@example.com
```

**Schritt 2: VPN Peer erstellen**
```
Access Control → VPN Peers → Add Peer
Peer Name: john-laptop
VPN IP: 10.8.0.10
User: john@example.com
Public Key: [generiert via wg genkey]
```

**Schritt 3: Network Access (automatisch via Group)**
```
Engineering Group hat bereits:
- Development Network (10.10.0.0/24): Full Access
- Staging Network (10.20.0.0/24): Full Access

→ john bekommt automatisch diese Zugriffe!
```

**Schritt 4: Client Config Download**
```
GET /api/v1/wireguard/users/john-id/config/download
→ wireguard-john.conf

AllowedIPs = 10.10.0.0/24, 10.20.0.0/24
(nur Networks mit Access!)
```

**Schritt 5: User verbindet**
```
wg-quick up wireguard-john.conf
→ Automatische Firewall Rule Sync
→ Access zu Dev + Staging Networks
```

### 5.2 Temporary Contractor Access

**Schritt 1: Contractor Group**
```
Group Name: Contractors
Description: External contractors with temporary access
```

**Schritt 2: Limited Network Access**
```
Access Control → Groups → Contractors → Grant Access
Network: DMZ Network (172.16.0.0/24)
Access Type: Web Only (Ports 80, 443)
Expiration: 2025-11-01 (30 Tage)
```

**Schritt 3: Contractor User + Peer**
```
Add Member: contractor@external.com
Add Peer: contractor-laptop (10.8.0.50)
```

**Ergebnis:**
- Zugriff nur zu DMZ Network
- Nur Ports 80, 443
- Auto-revoke nach 30 Tagen
- Firewall Rules werden automatisch entfernt nach Expiration

### 5.3 Production Access (Strict)

**Schritt 1: Production Admin Group**
```
Group: Production-Admins
Members: alice@company.com, bob@company.com
```

**Schritt 2: Production Network Access**
```
Network: Production Network (192.168.100.0/24)
Access Type: SSH Only
No Expiration (permanent)
```

**Schritt 3: Emergency Full Access (Individual)**
```
User: alice@company.com (Direct Grant)
Network: Production Network
Access Type: Full Access
Expiration: Today + 1 hour

→ Überschreibt Group "SSH Only" für alice
→ bob behält nur SSH Access
```

---

## 6. API Integration

### 6.1 Grant Access Programmatically

```typescript
import { grantNetworkAccess } from '@/services/networkAccessApi'

await grantNetworkAccess('user-id', {
  network_id: 'network-id',
  access_type: 'ssh_only',
  expires_at: '2025-12-31T23:59:59Z'
})
```

### 6.2 Bulk Grant Access

```typescript
import { bulkGrantAccess } from '@/services/networkAccessApi'

await bulkGrantAccess({
  user_ids: ['user1', 'user2', 'user3'],
  network_id: 'network-id',
  access_type: 'web_only',
  expires_at: '2025-11-01T00:00:00Z'
})
```

### 6.3 List Expiring Access

```typescript
import { listExpiringAccess } from '@/services/networkAccessApi'

const expiring = await listExpiringAccess(7) // Next 7 days
// Returns all access grants expiring in next 7 days
```

---

## 7. Best Practices

### 7.1 Group-Based Access (Empfohlen)

**DO:**
- Erstelle Groups für Teams/Departments
- Verwalte Network Access über Groups
- Direct User Access nur für Exceptions

**WARUM:**
- Zentrales Management
- Konsistente Policies
- Einfache Onboarding/Offboarding

### 7.2 Access Type Selection

**Full Access:**
- Nur für Admin Groups
- Production Access vermeiden

**SSH Only:**
- Server Management
- Database Access (Port 5432 via Custom)

**Web Only:**
- Application Access
- Monitoring Dashboards

**Custom:**
- Specific Application Requirements
- Minimales Privilege Principle

### 7.3 Expiration Dates

**Empfehlung:**
- Contractors: 30-90 Tage
- Temporary Access: 1-7 Tage
- Emergency Access: 1-4 Stunden
- Permanent: Nur für Core Teams

### 7.4 Peer Naming Convention

**Format:** `{username}-{device}-{number}`

**Beispiele:**
- john-laptop-1
- jane-phone-2
- bob-desktop-1

**Vorteile:**
- Einfache Identifikation
- Multi-Device Support
- Audit Trail

---

## 8. Monitoring & Audit

### 8.1 Network Access Audit Log

**Navigation:** Access Control → Audit Log (coming soon)

**Logged Events:**
- User Connect/Disconnect
- Network Access Granted/Revoked
- Firewall Rule Changes
- Access Expiration

### 8.2 Active Connections

**VPN Peers View:**
- Status: Connected/Active/Inactive
- Last Handshake Time
- Endpoint IP:Port

**Firewall Status:**
```
GET /api/v1/firewall/status
{
  "active": true,
  "total_users": 50,
  "applied_rules": 150,
  "expired_rules": 5
}
```

---

## 9. Troubleshooting

### 9.1 User kann nicht auf Network zugreifen

**Prüfe:**
1. VPN Peer Status: Connected?
2. Network Access Grant vorhanden?
3. Access Type erlaubt benötigte Ports?
4. Expiration Date nicht abgelaufen?
5. Firewall Rules synced?

**Debug:**
```bash
# Check User Firewall Rules
GET /api/v1/firewall/rules/{user_id}

# Manual Sync
POST /api/v1/firewall/sync/{user_id}

# Check iptables
sudo iptables -L PRIVYCS_USER_{userid} -v -n
```

### 9.2 Group Access funktioniert nicht

**Prüfe:**
1. User ist Group Member?
2. Group ist Active?
3. Group hat Network Access Grant?
4. Kein Direct User Access überschreibt?

### 9.3 Peer verbindet nicht

**Prüfe:**
1. Public Key korrekt?
2. VPN IP unique?
3. Allowed IPs korrekt?
4. WireGuard Interface läuft?

**WireGuard Debug:**
```bash
wg show wg0
# Check if peer is listed

journalctl -u wg-quick@wg0 -f
# Watch connection logs
```

---

## 10. Security Considerations

### 10.1 Zero Trust Prinzip

- Jede VPN Connection = Firewall Sync
- Keine impliziten Zugriffe
- Default Deny für alle Traffic

### 10.2 Least Privilege

- Minimale Netzwerk-Zugriffe
- Restriktive Access Types
- Kurze Expiration Dates

### 10.3 Audit Trail

- Alle Access Changes geloggt
- Connection Events aufgezeichnet
- Firewall Rule History

---

**Ende User Guide**

Für technische Details siehe:
- NETWORK_ACCESS_CONTROL.md (Architecture)
- DATA_PLANE_ACCESS_CONTROL_TODO.md (Implementation)
- API Documentation: /api/v1/ endpoints
