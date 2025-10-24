# Sicherheitsüberwachung

## Sicherheitssysteme in Privycs

Privycs schützt Sie mit zwei leistungsstarken Systemen:

1. **CrowdSec**: Community-basierte Bedrohungserkennung
2. **Suricata IDS**: Intrusion Detection System

**Wo finde ich das?** Security (Schild-Symbol) in der Seitenleiste

---

## CrowdSec verstehen

**Was ist CrowdSec?**
Ein kollektives Sicherheitssystem. Wenn Server A angegriffen wird, schützt es automatisch Server B,C,D.

**Wie funktioniert es?**
1. Angriff wird erkannt (z.B. SSH Bruteforce)
2. IP wird lokal geblockt
3. IP wird an CrowdSec Cloud gemeldet
4. Alle anderen Privycs-Server erhalten Update
5. Angreifer ist überall geblockt

**Auto-Ban Regeln:**
- 5 fehlerhafte SSH-Logins → 4h Ban
- Port-Scanning → 24h Ban  
- HTTP-Angriffe → 12h Ban
- DDoS-Versuche → 7d Ban

---

## Suricata IDS

**Was ist Suricata?**
Ein Intrusion Detection System, das Netzwerk-Traffic analysiert.

**Was erkennt es?**
- Malware-Traffic
- Exploit-Versuche
- Ungewöhnliche Protokolle
- Command & Control Server
- Data Exfiltration

**Modi:**
- **IDS (Detect)**: Nur Warnen (Standard)
- **IPS (Prevent)**: Blockieren (Fortgeschritten)

**Empfehlung:** IDS-Modus lassen, bis Sie vertraut sind.

---

## Security Center Navigation

```
Security Center
──────────────────────────────────────────────
Metrics | Blocklists | Top Attackers | Countries | Decisions | Configuration
```

### Tab: Metrics

**Übersicht über Sicherheits-Metriken:**

```
┌────────────────────────────────────────┐
│ Security Metrics (All Agents)          │
├────────────────────────────────────────┤
│ Active Bans:       42                  │
│ Protected Agents:  3                   │
│ Total Alerts (1h): 15                  │
│ Blocked IPs:       1,234               │
│                                        │
│ IPv4 Bans: 1,180                       │
│ IPv6 Bans: 54                          │
└────────────────────────────────────────┘
```

**Interpretation:**
- **0-20 Bans**: Normal (Hintergrundrauschen)
- **20-100 Bans**: Erhöhte Aktivität
- **100+ Bans**: Angriff im Gange

### Tab: Blocklists

**Aktuell geblockte IPs:**

```
┌──────────────────────────────────────────────────────────────┐
│ Active Bans                                                  │
├──────────────────────────────────────────────────────────────┤
│ IP Address       Reason          Duration  Expires           │
├──────────────────────────────────────────────────────────────┤
│ 185.220.101.23   SSH Bruteforce  4h        in 2h 15m        │
│ 45.142.212.61    Port Scan       24h       in 18h 32m       │
│ 198.98.51.189    HTTP Attack     12h       in 8h 45m        │
└──────────────────────────────────────────────────────────────┘
```

**Aktionen:**
- **Unban**: IP manuell freigeben
- **Extend**: Ban-Dauer verlängern
- **Whitelist**: IP dauerhaft erlauben

### Tab: Top Attackers

**Die aktivsten Angreifer:**

```
┌──────────────────────────────────────────────────────────────┐
│ Top 10 Attackers (Last 24h)                                  │
├──────────────────────────────────────────────────────────────┤
│ Rank  IP Address       Attacks  Types                        │
├──────────────────────────────────────────────────────────────┤
│ #1    185.220.101.23   245      SSH, Port Scan               │
│ #2    45.142.212.61    189      HTTP, SQL Injection          │
│ #3    198.98.51.189    156      DDoS, Amplification          │
└──────────────────────────────────────────────────────────────┘
```

**Nützlich für:**
- Erkennen koordinierter Angriffe
- Whitelist-Entscheidungen
- Geo-Blocking Kandidaten

### Tab: Countries

**Angriffe nach Land:**

```
┌────────────────────────────────────────┐
│ Attacks by Country (Last 7 Days)       │
├────────────────────────────────────────┤
│ Country        Attacks    % of Total   │
├────────────────────────────────────────┤
│ 🇨🇳 China       1,245      42%          │
│ 🇷🇺 Russia        856      29%          │
│ 🇺🇸 USA           423      14%          │
│ 🇳🇱 Netherlands   234       8%          │
└────────────────────────────────────────┘
```

**Geo-Blocking aktivieren:**
1. Wählen Sie Länder
2. "Block Selected Countries"
3. Bestätigen

**Achtung:** Blockieren Sie keine Länder, in denen echte Benutzer sind!

### Tab: Configuration

**CrowdSec Einstellungen:**

```
┌────────────────────────────────────────┐
│ CrowdSec Configuration                 │
├────────────────────────────────────────┤
│ [✓] Enable CrowdSec                    │
│ [✓] Share detections with cloud        │
│                                        │
│ Ban Durations:                         │
│ SSH Bruteforce:    4 hours             │
│ Port Scan:         24 hours            │
│ HTTP Attack:       12 hours            │
│ Critical:          7 days              │
│                                        │
│ Thresholds:                            │
│ SSH failures:      5 attempts          │
│ Port scan speed:   50 ports/min        │
└────────────────────────────────────────┘
```

**Suricata Einstellungen:**

```
┌────────────────────────────────────────┐
│ Suricata Configuration                 │
├────────────────────────────────────────┤
│ [✓] Enable Suricata IDS                │
│ [ ] Enable IPS mode (block threats)    │
│                                        │
│ Ruleset: Emerging Threats Open        │
│ Update: Daily at 3:00 AM               │
│                                        │
│ Alert Threshold: Medium                │
│ [Low] [Medium] [High] [Critical]       │
└────────────────────────────────────────┘
```

---

## Manuelle Aktionen

### IP manuell blockieren

1. Security → Blocklists
2. "Add Manual Ban"
3. IP eingeben: `123.45.67.89`
4. Dauer: `24h` oder `permanent`
5. Grund: "Suspicious activity"
6. "Ban IP"

### IP freigeben (Unban)

1. Security → Blocklists
2. IP suchen
3. "Unban" klicken
4. Bestätigen

**Wann nutzen?**
- Falsch-positive (legitime IP geblockt)
- Ban-Dauer abgelaufen, aber noch aktiv
- Testing

### IP dauerhaft erlauben (Whitelist)

1. Security → Configuration → Whitelist
2. "Add IP to Whitelist"
3. IP eingeben
4. Beschreibung: "Office Static IP"
5. "Add"

**Achtung:** Whitelisted IPs werden NIE geblockt, auch bei Angriffen!

---

## Alerts verstehen

Siehe separates Dokument: **07_ALERTS.md**

---

## Best Practices

### 1. Regelmäßige Reviews

**Täglich:**
- Top Attackers checken
- Neue Critical Alerts prüfen

**Wöchentlich:**
- Blocklist durchsehen (Falsch-Positive?)
- Geo-Stats analysieren

**Monatlich:**
- Whitelist aufräumen
- CrowdSec-Config optimieren

### 2. Whitelist pflegen

**Immer whitelisten:**
- Eigene Office-IPs
- VPN-Server-IPs (wichtig!)
- Monitoring-Systeme
- Backup-Server

### 3. Geo-Blocking mit Bedacht

**NUR blockieren wenn:**
- Sie 100% sicher sind, keine User dort
- Viele Angriffe aus diesem Land
- Als temporäre Maßnahme

**NICHT blockieren:**
- USA (viele Cloud-Dienste)
- EU-Länder (Mitarbeiter könnten reisen)
- Ihr eigenes Land

### 4. IPS-Modus testen

**Bevor Sie IPS aktivieren:**
1. IDS Logs 1 Woche sammeln
2. Falsch-Positive analysieren
3. Whitelist optimieren
4. IPS in Test-Umgebung aktivieren
5. Erst dann Production

### 5. Incident Response Plan

**Bei Major Attack:**
1. Security → Top Attackers ansehen
2. Geo-Blocking für Top-Länder (temporär)
3. Ban-Durations erhöhen (4h → 24h)
4. Alerts → Details sammeln
5. Team informieren
6. Post-Mortem nach Angriff

---

**Nächster Schritt:** 07_ALERTS.md für Alert-Management

**Version:** 1.0  
**Stand:** Oktober 2025
