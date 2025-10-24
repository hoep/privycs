# Best Practices für Privycs

## Architektur-Empfehlungen

### 1. Server-Dimensionierung

**Kleine Installation (1-50 Peers):**
```
CPU: 2 Cores
RAM: 4 GB
Disk: 40 GB SSD
Netzwerk: 100 Mbps
```

**Mittlere Installation (50-200 Peers):**
```
CPU: 4 Cores
RAM: 8 GB
Disk: 80 GB SSD
Netzwerk: 500 Mbps
```

**Große Installation (200-1000 Peers):**
```
CPU: 8 Cores
RAM: 16 GB
Disk: 160 GB SSD
Netzwerk: 1 Gbps
```

**Enterprise (1000+ Peers):**
```
Mehrere Server mit Load-Balancing
Dedizierte Monitoring-Server
Georedundanz
```

---

## Sicherheits-Best-Practices

### 1. Netzwerk-Segmentierung

**Trennen Sie:**
```
Production Network: 10.10.0.0/16
Development Network: 10.20.0.0/16
Management Network: 10.99.0.0/24
Guest Network: 10.50.0.0/24
```

**Routing-Regeln:**
- Production darf NICHT Development erreichen
- Management darf alles erreichen
- Guest darf nur Internet (kein internes Netz)

### 2. Firewall-Härten

**Minimale Regel-Set:**
```
INPUT:
- Port 22 (SSH) nur von Management-IPs
- Port 51820 (WireGuard) von überall
- Port 443 (HTTPS) von überall
- Alles andere: DROP

FORWARD:
- VPN → Internet: ACCEPT
- VPN → VPN: ACCEPT nach Regeln
- Alles andere: DROP
```

### 3. SSH-Härtung

```bash
# /etc/ssh/sshd_config
PermitRootLogin no
PasswordAuthentication no
PubkeyAuthentication yes
Port 2222  # Non-standard port
```

**SSH-Keys statt Passwörter:**
```bash
ssh-keygen -t ed25519 -C "admin@privycs"
ssh-copy-id -i ~/.ssh/id_ed25519.pub user@server
```

### 4. Geo-Blocking strategisch

**Empfehlung:**
- NICHT alle Nicht-EU-Länder blocken
- Nur bekannte Angreifer-Hotspots

**Typische Kandidaten (mit Vorsicht):**
- Nordkorea (KP)
- Iran (IR) - wenn keine User dort
- Venezuela (VE) - viele Botnets

**NIEMALS blocken:**
- Eigenes Land
- EU (Mitarbeiter reisen)
- USA (Cloud-Dienste)

---

## Performance-Optimierung

### 1. MTU Tuning

**Problem:** Fragmentierung reduziert Performance

**Optimale MTU:**
```
Standard Ethernet: 1500
WireGuard Overhead: -80
Optimal MTU: 1420 (Standard, passt meist)
```

**Bei Problemen:**
```
1420 → 1380 testen
1380 → 1280 testen
```

### 2. TCP BBR

**Aktivieren für bessere Performance:**
```bash
echo "net.core.default_qdisc=fq" | sudo tee -a /etc/sysctl.conf
echo "net.ipv4.tcp_congestion_control=bbr" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### 3. Kernel-Parameter

```bash
# /etc/sysctl.conf
net.core.netdev_max_backlog = 5000
net.core.rmem_max = 16777216
net.core.wmem_max = 16777216
net.ipv4.tcp_rmem = 4096 87380 16777216
net.ipv4.tcp_wmem = 4096 65536 16777216
```

### 4. Multi-Threading

**WireGuard nutzt multi-core:**
```bash
# Prüfen
cat /proc/cpuinfo | grep processor | wc -l

# 4+ Cores: Optimal für 100+ Peers
```

---

## Backup-Strategie

### 1. Was sichern?

**Obligatorisch:**
```
/etc/privycs/           # Konfiguration
/etc/wireguard/         # WireGuard Configs
/var/lib/crowdsec/      # CrowdSec Daten
Privycs PostgreSQL DB   # Datenbank
```

**Optional:**
```
/var/log/privycs/       # Logs (für Forensik)
/opt/privycs/           # Binary (kann neu installiert werden)
```

### 2. Backup-Zeitplan

```
Täglich:
03:00 AM - Automatisches Backup
Retention: 7 Tage

Wöchentlich:
Sonntag 02:00 AM - Archiv-Backup
Retention: 4 Wochen

Monatlich:
1. Sonntag 01:00 AM - Langzeit-Backup
Retention: 12 Monate
```

### 3. Backup-Test

**Monatlich:**
```
1. Test-VM aufsetzen
2. Backup einspielen
3. Prüfen: Läuft Privycs?
4. Prüfen: Sind Daten vollständig?
5. Dokumentieren
```

### 4. Offline-Backup

**Kritisch:**
- Mindestens 1 Backup offline (USB-Disk)
- Physisch getrennt vom Server
- Vor Ransomware geschützt

---

## Monitoring & Alerting

### 1. Kritische Metriken

**Überwachen Sie:**
```
CPU > 80% für > 10 Min → Warning
RAM > 90% → Critical
Disk > 85% → Warning
Disk > 95% → Critical

Server Offline > 5 Min → Critical
Interface Down > 2 Min → Critical

Security: Critical Alert → Immediate
```

### 2. Alert-Kanäle

**Empfohlene Kombination:**
```
Critical: E-Mail + SMS
High: E-Mail
Medium: E-Mail (zusammengefasst)
Low: Dashboard nur
```

### 3. Externe Monitoring

**Zusätzlich zu Privycs:**
```
Uptime Monitoring: UptimeRobot, Pingdom
Server Monitoring: Netdata, Prometheus
Log Aggregation: Loki, ELK Stack
```

---

## Disaster Recovery

### 1. Recovery Time Objective (RTO)

**Ziel:** < 4 Stunden

**Plan:**
```
Schritt 1 (0-30 Min): Problem identifizieren
Schritt 2 (30-60 Min): Backup beschaffen
Schritt 3 (60-120 Min): Neuer Server aufsetzen
Schritt 4 (120-180 Min): Backup einspielen
Schritt 5 (180-240 Min): Testen & Freigeben
```

### 2. Recovery Point Objective (RPO)

**Ziel:** < 24 Stunden Datenverlust

**Umsetzung:**
- Tägliche Backups
- Transaktions-Logs (für < 1h RPO)

### 3. Failover-Szenarien

**Szenario 1: Server total ausgefallen**
```
1. Neuen Server provisionieren
2. Privycs Agent installieren
3. Backup einspielen
4. DNS auf neue IP ändern
5. Clients reconnecten automatisch
```

**Szenario 2: Gateway ausgefallen, Server läuft**
```
1. Gateway-Container neu starten
2. Oder: Backup Gateway aktivieren
3. Clients müssen nichts tun
```

---

## Capacity Planning

### 1. Wachstum vorhersagen

**Alle 3 Monate prüfen:**
```
Aktuelle Peers: 150
Wachstum: +20% pro Quartal
In 1 Jahr: 150 * 1.2^4 = 311 Peers

→ Bei 200+ Peers: Zweiten Server einplanen
```

### 2. Bandwidth-Planung

**Faustregel:**
```
Pro Peer (Office-Arbeit): 5 Mbps durchschnittlich
Pro Peer (Peak): 20 Mbps

100 Peers: 500 Mbps Durchschnitt, 2 Gbps Peak
→ Server braucht 1 Gbps Uplink minimum
```

### 3. Kostenplanung

**Monatlich:**
```
Server (4 Core, 8GB): 30 EUR/Monat
Bandwidth (500 Mbps): 20 EUR/Monat
Backup-Storage: 10 EUR/Monat
Total: 60 EUR/Monat für 100 Peers
→ 0.60 EUR pro Peer
```

---

## Compliance

### 1. GDPR

**Obligatorisch:**
```
[✓] Audit Logging aktiviert
[✓] Data Retention Policies definiert
[✓] User Consent Management
[✓] Data Subject Rights (Export/Delete)
[✓] Breach Notification < 72h
```

**Dokumentieren:**
- Wer hat welche Daten?
- Warum werden sie gespeichert?
- Wie lange werden sie aufbewahrt?
- Wer hat Zugriff?

### 2. Log Retention

**Empfohlen:**
```
Security Logs: 1 Jahr
Audit Logs: 7 Jahre (je nach Branche)
Access Logs: 90 Tage
System Logs: 30 Tage
```

### 3. Zugriffskontrolle

**Prinzip der geringsten Berechtigung:**
```
Admins: 1-2 Personen
Operators: IT-Team
Viewers: Management, Compliance
```

---

## Maintenance Windows

### 1. Regelmäßige Wartung

**Monatlich (1. Sonntag, 02:00-04:00 AM):**
```
1. System-Updates einspielen
2. Kernel-Updates (Neustart erforderlich)
3. Privycs Updates
4. Backup-Test
5. Log-Rotation
6. Performance-Check
```

**Vorbereitung:**
```
1 Woche vorher: Benutzer informieren
3 Tage vorher: Backup erstellen
1 Tag vorher: Rollback-Plan bereit
Am Tag: Change-Management-Ticket
```

### 2. Emergency Maintenance

**Kritische Security-Patches:**
```
Zeitfenster: Sofort (außerhalb Business Hours wenn möglich)
Notification: 1h vorher (oder "in progress" bei Zero-Day)
Rollback: Innerhalb 30 Min möglich
```

---

## Team-Organisation

### 1. Rollen-Definition

**Admin (Tier 3):**
- Alle Rechte
- Incident Response Lead
- Architektur-Entscheidungen

**Operator (Tier 2):**
- Server/VPN-Management
- User-Support (Tier 2)
- Monitoring

**Viewer (Tier 1):**
- Basic Support
- Nur Lese-Zugriff
- Ticket-Erstellung

### 2. On-Call Rotation

**Empfehlung:**
```
Woche 1: Admin A
Woche 2: Admin B
Woche 3: Operator A
Woche 4: Operator B
```

**Verantwortung:**
- Critical Alerts beantworten (< 15 Min)
- Incidents koordinieren
- Dokumentation aktualisieren

### 3. Dokumentations-Pflege

**Pflichtdokumente:**
```
Network Topology (Diagramm)
Server Inventory (Liste)
Runbooks (Schritt-für-Schritt)
Incident Response Plan
Disaster Recovery Plan
```

**Aktualisierung:** Bei jeder Änderung!

---

## Zusammenfassung

**Die wichtigsten 10 Regeln:**

1. ✅ Immer HTTPS/TLS (nie HTTP)
2. ✅ MFA für alle Admins
3. ✅ Tägliche Backups + monatlicher Test
4. ✅ Firewall auf Minimum (Least Privilege)
5. ✅ Monitoring & Alerting
6. ✅ Regelmäßige Updates (Security sofort)
7. ✅ Audit Logging aktiviert
8. ✅ Dokumentation aktuell halten
9. ✅ Capacity Planning (alle 3 Monate)
10. ✅ Incident Response Plan haben

**Bei Fragen:** support@privycs.com oder Community Forum

---

**Herzlichen Glückwunsch!** Sie haben alle Dokumentationen gelesen. Sie sind nun ein Privycs-Experte!

**Version:** 1.0
**Stand:** Oktober 2025
