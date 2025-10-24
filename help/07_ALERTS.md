# Benachrichtigungen und Alerts

## Was sind Security Alerts?

Alerts sind Sicherheitswarnungen von CrowdSec und Suricata, die Sie über erkannte Bedrohungen informieren.

**Wo finde ich das?** Alerts (Glocken-Symbol) in der Seitenleiste

---

## Alert-Typen

### CrowdSec Alerts
- SSH Bruteforce
- HTTP Angriffe
- Port Scans
- DDoS Versuche

### Suricata Alerts
- Malware Detection
- Exploit Attempts
- Command & Control Traffic
- Data Exfiltration

---

## Alerts-Übersicht

```
┌──────────────────────────────────────────────────────────────┐
│ Security Alerts                    [Filters ▼] [Search]      │
├──────────────────────────────────────────────────────────────┤
│ Time     Source IP       Type          Severity  Agent       │
├──────────────────────────────────────────────────────────────┤
│ 14:32:15 185.220.101.23  SSH Brute    High      gateway-01   │
│ 14:28:42 45.142.212.61   Port Scan    Medium    gateway-01   │
│ 14:15:09 198.98.51.189   HTTP Attack  High      gateway-02   │
│ 14:05:33 192.241.234.167 DNS Amplif.  Critical  gateway-01   │
└──────────────────────────────────────────────────────────────┘
```

### Filter-Optionen

**Nach Zeitraum:**
- Last Hour
- Last 24 Hours
- Last 7 Days
- Custom Range

**Nach Severity:**
- Critical
- High  
- Medium
- Low
- All

**Nach Alert-Typ:**
- CrowdSec only
- Suricata only
- All types

**Nach Agent:**
- Alle Alerts (default)
- Pro Server

---

## Alert-Details

Klicken Sie auf Alert für vollständige Informationen:

```
┌────────────────────────────────────────┐
│ Alert Details                          │
├────────────────────────────────────────┤
│ Type: SSH Bruteforce Attack            │
│ Severity: High                         │
│ Source IP: 185.220.101.23              │
│ Agent: vpn-gateway-01                  │
│ Timestamp: 2025-10-24 14:32:15         │
│                                        │
│ Attack Details:                        │
│ • 47 failed login attempts             │
│ • Usernames tried: root, admin, user   │
│ • Duration: 2 minutes                  │
│ • Protocol: SSH (Port 22)              │
│                                        │
│ Response:                              │
│ ✓ IP banned for 4 hours               │
│ ✓ Shared with CrowdSec Cloud           │
│                                        │
│ GeoIP Info:                            │
│ Country: Russia                        │
│ City: Moscow                           │
│ ASN: AS12345 (Example ISP)             │
│                                        │
│ [Ban IP] [Whitelist IP] [Ignore]       │
└────────────────────────────────────────┘
```

---

## Auf Alerts reagieren

### Critical Alerts

**Sofort handeln:**
1. Alert-Details ansehen
2. Ist IP bereits geblockt? (sollte auto-ban)
3. Wenn nicht: Manuell bannen
4. Andere Admins informieren
5. Logs prüfen (erfolgreicher Login?)

### High Alerts

**Zeitnah prüfen (< 1h):**
1. Alert durchlesen
2. Bei Serie: Geo-Blocking erwägen
3. Dokumentieren

### Medium/Low Alerts

**Bei Gelegenheit prüfen:**
- Normale Internet-Aktivität
- Automatisierte Scans
- Kein Handlungsbedarf (meist)

---

## Alert-Export

**Für Compliance/Archiv:**

1. Alerts → "Export" Button
2. Format wählen: CSV, JSON, PDF
3. Zeitraum: Last 30 Days
4. "Download"

**Verwendung:**
- Compliance-Reports
- Audit-Trail
- Forensische Analyse
- Management-Präsentationen

---

**Nächster Schritt:** 08_USERS.md für Benutzerverwaltung

**Version:** 1.0
**Stand:** Oktober 2025
