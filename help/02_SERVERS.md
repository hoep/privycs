# Server-Verwaltung

## Was ist ein Server/Agent in Privycs?

Ein **Server** (auch "Agent" genannt) ist ein Linux-Computer, auf dem die Privycs-Software läuft. Dieser Server:

- Stellt VPN-Verbindungen bereit (WireGuard, OpenVPN)
- Überwacht Sicherheitsbedrohungen (CrowdSec, Suricata)
- Leitet Netzwerk-Traffic weiter (Routing)
- Sendet Metriken an die Privycs-Zentrale (CPU, RAM, Traffic)

**Beispiele für Server:**
- **VPN-Gateway**: Haupteingang für Remote-Mitarbeiter
- **Site-Gateway**: Verbindet Büro München mit Büro Berlin
- **Security-Gateway**: Überwacht und filtert Internet-Traffic
- **Routing-Node**: Verbindet verschiedene Netzwerke miteinander

**Warum ist das wichtig?** Ohne Server können Sie keine VPN-Verbindungen bereitstellen. Server sind die Basis Ihrer VPN-Infrastruktur.

**Wo finde ich das?** Klicken Sie in der Seitenleiste auf "Servers" (Server-Symbol)

---

## Server-Übersicht

### Die Server-Liste

Wenn Sie auf "Servers" klicken, sehen Sie eine Tabelle aller Ihrer Server:

```
┌──────────────────────────────────────────────────────────────┐
│ Servers                                          [Add Server] │
├──────────────────────────────────────────────────────────────┤
│ Name            Status    Location  CPU   RAM   Uptime       │
├─────────────────────────────────────────────────────────────┤
│ vpn-gateway-01  ● Online  Munich    35%   8%    45d 12h      │
│ vpn-gateway-02  ● Online  Berlin    42%   12%   23d 6h       │
│ vpn-gateway-03  ○ Offline Hamburg   -     -     -            │
└──────────────────────────────────────────────────────────────┘
```

### Spalten-Erklärung

**Name:**
- Ihr gewählter Name für den Server
- Sollte eindeutig und aussagekräftig sein
- Beispiele: `vpn-gateway-01`, `munich-vpn`, `site-to-site-berlin`

**Status:**
- ● **Grün (Online)**: Server verbunden und funktioniert
- ○ **Grau (Offline)**: Server nicht erreichbar
- ⚠️ **Gelb (Warning)**: Server verbunden, aber Probleme (z.B. hohe CPU)
- ❌ **Rot (Error)**: Server verbunden, aber kritische Fehler

**Location:**
- Optionaler Standort-Name
- Hilft bei geografischer Organisation
- Beispiele: Munich, Berlin, Datacenter-1, AWS-eu-central-1

**CPU:**
- Prozessor-Auslastung in Prozent
- **Grün (0-70%)**: Normal
- **Gelb (70-85%)**: Erhöht
- **Rot (85-100%)**: Kritisch

**RAM:**
- Arbeitsspeicher-Auslastung in Prozent
- Gleiche Farbcodierung wie CPU

**Uptime:**
- Wie lange läuft der Server ohne Neustart
- Format: `XXd XXh` (Tage und Stunden)
- Beispiel: `45d 12h` = 45 Tage und 12 Stunden

---

## Server hinzufügen (Schritt-für-Schritt)

### Voraussetzungen

**Bevor Sie beginnen, benötigen Sie:**

1. **Linux-Server** mit:
   - Ubuntu 20.04+, Debian 11+, CentOS 8+, oder Rocky Linux 8+
   - Mindestens 2 CPU Cores
   - Mindestens 2GB RAM (4GB empfohlen)
   - Mindestens 20GB Festplatte
   - Root-Zugriff (sudo)

2. **Netzwerk-Anforderungen:**
   - Öffentliche IP-Adresse (für VPN-Clients) oder
   - Private IP (für Site-to-Site VPN)
   - Offene Firewall-Ports (siehe unten)

3. **SSH-Zugang:**
   - Zugriff via SSH auf den Server
   - Root oder sudo-Berechtigung

### Firewall-Ports

**Diese Ports müssen geöffnet sein:**

| Port | Protokoll | Zweck | Wichtigkeit |
|------|-----------|-------|-------------|
| 51820 | UDP | WireGuard VPN | Kritisch |
| 1194 | UDP/TCP | OpenVPN (optional) | Optional |
| 443 | TCP | Privycs Agent → Gateway | Kritisch |
| 22 | TCP | SSH Management | Empfohlen |

**Achtung:** Port 51820 und 443 sind OBLIGATORISCH. Ohne diese kann der Server nicht funktionieren.

### Schritt 1: Add Server Button klicken

1. Gehen Sie zu: Servers (Seitenleiste)
2. Klicken Sie auf den blauen Button **"Add Server"** (oben rechts)

Sie sehen nun den "Add Server" Dialog:

```
┌────────────────────────────────────────┐
│ Add Server                             │
├────────────────────────────────────────┤
│                                        │
│ Server Name: [________________]        │
│                                        │
│ Location (optional): [____________]    │
│                                        │
│ Description (optional):                │
│ [_________________________________]    │
│                                        │
│ [Cancel]            [Generate Script]  │
└────────────────────────────────────────┘
```

### Schritt 2: Server-Informationen eingeben

**Server Name (Pflichtfeld):**
- Eindeutiger Name für Ihren Server
- Nur Buchstaben, Zahlen, Bindestriche
- Keine Leerzeichen, Umlaute
- Beispiele: `vpn-gateway-01`, `munich-main`, `site-berlin`

**Location (optional):**
- Wo steht der Server?
- Beispiele: `Munich Office`, `AWS Frankfurt`, `Hetzner FSN1`
- Hilft bei der Organisation großer Server-Flotten

**Description (optional):**
- Zusätzliche Informationen
- Beispiele: `Main VPN gateway for remote employees`, `Site-to-Site to Berlin HQ`

**Tipp:** Wählen Sie sprechende Namen. In 6 Monaten wissen Sie sonst nicht mehr, was `server-01` war.

### Schritt 3: Installation Script generieren

Klicken Sie auf **"Generate Script"**.

Sie sehen nun das Installation Script:

```
┌──────────────────────────────────────────────────────────┐
│ Server Installation Script                              │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ Copy this script and run it on your Linux server:       │
│                                                          │
│ ┌────────────────────────────────────────────────────┐ │
│ │ curl -sSL https://privycs.example.com/install.sh | │ │
│ │ sudo bash -s -- \                                  │ │
│ │   --token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9... │ │
│ │   --gateway https://privycs.example.com            │ │
│ │   --name vpn-gateway-01                            │ │
│ └────────────────────────────────────────────────────┘ │
│                                                          │
│ Installation Token (valid for 24h):                     │
│ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...                │
│                                                          │
│ [Copy Script]                              [Done]       │
└──────────────────────────────────────────────────────────┘
```

**Wichtig:** Dieser Token ist nur 24 Stunden gültig. Wenn Sie länger brauchen, generieren Sie einen neuen.

### Schritt 4: Script auf Server ausführen

**Auf Ihrem Linux-Server:**

1. **SSH-Verbindung herstellen:**
```bash
ssh root@ihr-server.example.com
```

2. **Installation Script ausführen:**
```bash
curl -sSL https://privycs.example.com/install.sh | sudo bash -s -- \
  --token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9... \
  --gateway https://privycs.example.com \
  --name vpn-gateway-01
```

3. **Installation läuft:**
```
[Privycs] Installing Privycs Agent...
[1/8] Detecting system...                      ✓ Ubuntu 22.04
[2/8] Installing dependencies...               ✓ Done
[3/8] Installing WireGuard...                  ✓ Done
[4/8] Installing CrowdSec...                   ✓ Done
[5/8] Installing Suricata...                   ✓ Done
[6/8] Configuring Privycs Agent...             ✓ Done
[7/8] Connecting to Gateway...                 ✓ Connected
[8/8] Starting services...                     ✓ Running

✅ Privycs Agent successfully installed!

Server Name: vpn-gateway-01
Agent ID: agent-abc123def456
Gateway: https://privycs.example.com
Status: Connected ●

Next steps:
1. Check server status in Privycs Dashboard
2. Create WireGuard interfaces
3. Add VPN peers
```

**Tipp:** Die Installation dauert 3-5 Minuten. Warten Sie, bis alle 8 Schritte abgeschlossen sind.

### Schritt 5: Server-Status überprüfen

**In Privycs:**

1. Gehen Sie zu: Servers
2. Ihr neuer Server sollte nun als **"Online"** (grün) erscheinen
3. Klicken Sie auf den Server-Namen für Details

**Wenn Server offline bleibt:**
- Warten Sie 30 Sekunden (Verbindungsaufbau dauert etwas)
- Prüfen Sie Firewall-Regeln (Port 443 TCP muss offen sein)
- Prüfen Sie Server-Logs: `sudo journalctl -u privycs-agent -f`

---

## Server-Detail-Ansicht

Wenn Sie auf einen Server-Namen klicken, sehen Sie die Server-Detail-Seite:

```
┌──────────────────────────────────────────────────────────────┐
│ Server: vpn-gateway-01                    [Edit] [Delete]    │
├──────────────────────────────────────────────────────────────┤
│ Overview | Config | Routing | Monitoring | Logs              │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  [Detail-Inhalt je nach Tab]                                 │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

### Tab 1: Overview (Übersicht)

**Was sehen Sie hier?**

#### Server-Informationen
```
┌─────────────────────────────────────┐
│ Server Information                  │
├─────────────────────────────────────┤
│ Name:           vpn-gateway-01      │
│ Agent ID:       agent-abc123def456  │
│ Status:         ● Online            │
│ Location:       Munich Office       │
│ IP Address:     89.123.45.67        │
│ Hostname:       vpn-gw-01.local     │
│ Uptime:         45d 12h 34m         │
│ Last Seen:      2 minutes ago       │
└─────────────────────────────────────┘
```

**Status-Bedeutungen:**
- **● Online (Grün)**: Server läuft, alles ok
- **○ Offline (Grau)**: Server nicht erreichbar seit > 5 Minuten
- **⚠️ Warning (Gelb)**: Server läuft, aber Performance-Probleme
- **❌ Error (Rot)**: Server läuft, aber kritische Fehler

**Last Seen:**
- **"Just now"**: Verbindung ist live
- **"2 minutes ago"**: Letzte Verbindung vor 2 Minuten (noch ok)
- **"15 minutes ago"**: Verbindungsprobleme (prüfen!)
- **"2 hours ago"**: Server wahrscheinlich offline

#### System-Metriken
```
┌─────────────────────────────────────┐
│ System Metrics                      │
├─────────────────────────────────────┤
│ Operating System: Ubuntu 22.04 LTS  │
│ Kernel:          5.15.0-76-generic  │
│ Architecture:    x86_64             │
│                                     │
│ CPU:             Intel Xeon 4 Cores │
│ CPU Usage:       35% ✓              │
│                                     │
│ RAM:             16GB Total         │
│ RAM Usage:       8.9% (1.4GB) ✓     │
│                                     │
│ Disk:            100GB SSD          │
│ Disk Usage:      45% (45GB) ✓       │
│                                     │
│ Network:         eth0: 1 Gbps       │
└─────────────────────────────────────┘
```

**Tipp:** Grüne Häkchen ✓ bedeuten, dass die Werte im normalen Bereich sind.

#### Installierte Dienste
```
┌─────────────────────────────────────┐
│ Services Status                     │
├─────────────────────────────────────┤
│ Privycs Agent    ● Running          │
│ WireGuard        ● Running (wg0)    │
│ CrowdSec         ● Running          │
│ Suricata IDS     ● Running          │
│ iptables         ● Active (42 rules)│
└─────────────────────────────────────┘
```

**Service-Status:**
- **● Running (Grün)**: Dienst läuft
- **○ Stopped (Grau)**: Dienst gestoppt (absichtlich oder Fehler)
- **⚠️ Warning (Gelb)**: Dienst läuft, aber Probleme
- **❌ Failed (Rot)**: Dienst crashed

**Aktionen bei Failed:**
1. Klicken Sie auf "Restart Service"
2. Warten Sie 10 Sekunden
3. Wenn weiterhin Failed: Logs Tab → Fehler suchen

#### VPN-Interfaces
```
┌─────────────────────────────────────┐
│ VPN Interfaces                      │
├─────────────────────────────────────┤
│ wg0  ● Active  10.8.0.1/24  12 Peers│
│ wg1  ○ Down    10.9.0.1/24   0 Peers│
└─────────────────────────────────────┘
```

**Was bedeutet das?**
- **wg0 Active**: Interface läuft, 12 Clients verbunden
- **wg1 Down**: Interface existiert, aber ist gestoppt

**Tipp:** Klicken Sie auf ein Interface, um zur Interface-Detail-Seite zu springen.

#### Aktuelle Peers
```
┌─────────────────────────────────────┐
│ Connected Peers                     │
├─────────────────────────────────────┤
│ laptop-max         Last seen: 1m ago│
│ iphone-sarah       Last seen: 5m ago│
│ macbook-tom        Last seen: 2h ago│
└─────────────────────────────────────┘
```

**Last Seen Bedeutung:**
- **< 3 minutes**: Peer ist online
- **3-10 minutes**: Peer wahrscheinlich online (Keepalive-Intervall)
- **> 10 minutes**: Peer offline oder schläft

### Tab 2: Config (Konfiguration)

Im Config-Tab sehen Sie **weitere Untertabs**:

```
Config
───────────────────────────────────────────────────────
Endpoints | System | Monitoring | VPN | Firewall | Security | Routing | Drift | History
```

#### Config → Endpoints

**Was sind Endpoints?**
Die Adressen, unter denen der Server erreichbar ist.

```
┌─────────────────────────────────────┐
│ Public Endpoints                    │
├─────────────────────────────────────┤
│ IPv4: 89.123.45.67                  │
│ IPv6: 2a01:4f8:c2c:123::1           │
│                                     │
│ DNS Name: vpn.example.com           │
│           vpn-gw-01.example.com     │
│                                     │
│ WireGuard Port: 51820 (UDP)         │
│ OpenVPN Port:   1194 (UDP)          │
└─────────────────────────────────────┘
```

**Warum ist das wichtig?** VPN-Clients müssen wissen, wo sie sich verbinden sollen. Die Endpoint-Adresse wird in der Peer-Konfiguration benutzt.

**Typische Konfiguration:**
- **Feste IP**: `89.123.45.67:51820`
- **DNS Name**: `vpn.example.com:51820` (besser, weil IP ändern kann)
- **DynDNS**: `home-router.dyndns.org:51820` (für Home-Server)

#### Config → System

**System-weite Einstellungen:**

```
┌─────────────────────────────────────┐
│ System Configuration                │
├─────────────────────────────────────┤
│ Hostname: vpn-gw-01.local           │
│ Timezone: Europe/Berlin (UTC+2)     │
│ NTP Servers: 0.de.pool.ntp.org      │
│                                     │
│ Automatic Updates:                  │
│ [✓] Security Updates                │
│ [✓] Privycs Agent Updates           │
│ [ ] Kernel Updates (manual)         │
│                                     │
│ Monitoring Intervals:               │
│ Metrics: Every 30s                  │
│ Logs:    Every 60s                  │
│                                     │
│ [Save Configuration]                │
└─────────────────────────────────────┘
```

**Tipp:** Aktivieren Sie "Security Updates" immer. Kernel Updates sollten manuell in Wartungsfenstern gemacht werden.

#### Config → VPN

**WireGuard-spezifische Einstellungen:**

```
┌─────────────────────────────────────┐
│ VPN Configuration                   │
├─────────────────────────────────────┤
│ IP Forwarding:                      │
│ [✓] IPv4 Forwarding                 │
│ [✓] IPv6 Forwarding                 │
│                                     │
│ Default MTU: 1420                   │
│ Keepalive: 25 seconds               │
│                                     │
│ DNS Servers for Clients:            │
│ Primary:   1.1.1.1 (Cloudflare)     │
│ Secondary: 1.0.0.1 (Cloudflare)     │
│                                     │
│ [Save Configuration]                │
└─────────────────────────────────────┘
```

**IP Forwarding:** MUSS aktiviert sein, sonst kann Server keinen Traffic weiterleiten.
**MTU:** Maximum Transmission Unit - Standard 1420 für WireGuard (passt)
**Keepalive:** Wie oft Clients "Ich bin noch da" senden (25s ist gut)

#### Config → Firewall

**Firewall-Regeln verwalten:**

```
┌─────────────────────────────────────────────────────┐
│ Firewall Rules (iptables)                           │
├─────────────────────────────────────────────────────┤
│ [✓] Enable Firewall                                 │
│                                                     │
│ Default Policy:                                     │
│ INPUT:   DROP (Deny all, allow explicit)           │
│ FORWARD: DROP (Deny all, allow explicit)           │
│ OUTPUT:  ACCEPT (Allow all outgoing)               │
│                                                     │
│ ┌─────────────────────────────────────────────────┐│
│ │ Rule | Source      | Dest Port | Action        ││
│ ├──────┼─────────────┼───────────┼───────────────┤│
│ │ 1    | Any         | 22 (SSH)  | ACCEPT        ││
│ │ 2    | Any         | 51820 UDP | ACCEPT        ││
│ │ 3    | 10.8.0.0/24 | Any       | ACCEPT        ││
│ │ 4    | Any         | Any       | DROP (logged) ││
│ └─────────────────────────────────────────────────┘│
│                                                     │
│ NAT (MASQUERADE):                                   │
│ [✓] Enable NAT for VPN clients (10.8.0.0/24)       │
│                                                     │
│ [Add Rule]  [Import Rules]  [Export Rules]         │
└─────────────────────────────────────────────────────┘
```

**Wichtige Default-Regeln:**
1. **SSH (22)**: Damit Sie sich anmelden können
2. **WireGuard (51820 UDP)**: Damit VPN funktioniert
3. **VPN-Netzwerk (10.8.0.0/24)**: Damit Clients Internet haben
4. **Default DROP**: Alles andere wird blockiert (sicher!)

**Achtung:** Wenn Sie Regel 1 (SSH) löschen, können Sie sich nicht mehr anmelden!

#### Config → Security

**CrowdSec und Suricata Einstellungen:**

```
┌─────────────────────────────────────┐
│ Security Configuration              │
├─────────────────────────────────────┤
│ CrowdSec:                           │
│ [✓] Enable CrowdSec                 │
│ [✓] Auto-Ban after 5 attempts       │
│ [✓] Share data with CrowdSec Cloud  │
│ Ban Duration: 4 hours               │
│                                     │
│ Suricata IDS:                       │
│ [✓] Enable Suricata                 │
│ [✓] Log all alerts                  │
│ [ ] Block mode (IPS)                │
│ Ruleset: ET Open + Custom           │
│                                     │
│ Geo-Blocking:                       │
│ [ ] Enable Geo-Blocking             │
│ Block Countries: [Select...]        │
│                                     │
│ [Save Configuration]                │
└─────────────────────────────────────┘
```

**Empfehlungen:**
- **CrowdSec**: Immer aktiviert lassen
- **Auto-Ban**: Ja, aber nicht zu streng (5 Versuche ist gut)
- **Suricata IDS**: Ja, aber Block-Mode nur wenn Sie wissen was Sie tun
- **Geo-Blocking**: Nur wenn nötig (kann echte Benutzer aussperren)

### Tab 3: Monitoring

**Echtzeit-Monitoring und Metriken:**

```
┌──────────────────────────────────────────────────────────┐
│ System Monitoring                                        │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ CPU Usage (Last 24h)                                     │
│ ┌────────────────────────────────────────────────────┐  │
│ │ 100% ┤                    ╱╲                        │  │
│ │      │                   ╱  ╲                       │  │
│ │  50% ┤     ╱╲          ╱    ╲                      │  │
│ │      │    ╱  ╲        ╱      ╲                     │  │
│ │   0% ┴────────────────────────────────────────     │  │
│ └────────────────────────────────────────────────────┘  │
│                                                          │
│ RAM Usage (Last 24h)                                     │
│ [Ähnliches Diagramm]                                     │
│                                                          │
│ Network Traffic (Last 24h)                               │
│ [RX/TX Diagramm]                                         │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

**Was sehen Sie?**
- **CPU-Spitzen**: Wann war Server ausgelastet?
- **RAM-Trends**: Steigt RAM kontinuierlich? (Memory Leak?)
- **Network-Traffic**: Wann ist Haupt-Traffic-Zeit?

**Tipp:** Nutzen Sie diese Diagramme für Kapazitätsplanung. Wenn CPU oft > 80%, brauchen Sie einen stärkeren Server.

### Tab 4: Logs

**Server-Logs in Echtzeit ansehen:**

```
┌──────────────────────────────────────────────────────────┐
│ Server Logs                          [Download] [Clear]  │
├──────────────────────────────────────────────────────────┤
│ Filter: [All Logs ▼] Search: [________________] [Filter] │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ 2025-10-24 14:32:15 [INFO] WireGuard interface wg0 up   │
│ 2025-10-24 14:32:10 [INFO] Peer laptop-max connected    │
│ 2025-10-24 14:28:42 [WARN] High CPU usage: 87%          │
│ 2025-10-24 14:15:09 [ERROR] Failed to start wg1         │
│ 2025-10-24 14:05:33 [INFO] CrowdSec banned 45.142.212.x │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

**Log-Level:**
- **[INFO]**: Normale Informationen (z.B. "Peer connected")
- **[WARN]**: Warnungen (z.B. "High CPU", "Slow DNS")
- **[ERROR]**: Fehler (z.B. "Service failed", "Connection lost")
- **[CRITICAL]**: Kritische Fehler (z.B. "Out of memory", "Disk full")

**Filter-Optionen:**
- **All Logs**: Alles anzeigen
- **Privycs Agent**: Nur Agent-Logs
- **WireGuard**: Nur VPN-Logs
- **CrowdSec**: Nur Security-Logs
- **Suricata**: Nur IDS-Logs
- **System**: Nur System-Logs (kernel, systemd)

**Tipp:** Bei Problemen:
1. Filter auf ERROR/CRITICAL setzen
2. Zeitraum eingrenzen (z.B. letzte Stunde)
3. Nach Keywords suchen (z.B. "failed", "error", Peer-Name)

---

## Server-Status überwachen

### Status-Indikatoren

**Grün (● Online):**
```
Alles ok:
- Server ist verbunden
- Alle Services laufen
- Metriken im normalen Bereich
- Letzter Kontakt < 3 Minuten
```

**Gelb (⚠️ Warning):**
```
Server läuft, aber:
- CPU/RAM > 80%
- Disk > 90%
- Ein Service hat Probleme
- Letzter Kontakt 3-10 Minuten
```

**Rot (❌ Error):**
```
Kritische Probleme:
- Wichtiger Service crashed
- CPU/RAM > 95%
- Disk > 98%
- Massive Fehler in Logs
```

**Grau (○ Offline):**
```
Server nicht erreichbar:
- Letzter Kontakt > 10 Minuten
- Netzwerk-Problem
- Server heruntergefahren
- Agent crashed
```

### Automatische Checks

Privycs prüft automatisch alle 30 Sekunden:

1. **Connectivity**: Ist Server erreichbar?
2. **Services**: Laufen alle Dienste?
3. **Resources**: CPU, RAM, Disk im grünen Bereich?
4. **VPN Status**: Funktionieren Interfaces?
5. **Security**: Läuft CrowdSec/Suricata?

**Bei Problemen:**
- **Notification**: Sie erhalten eine Benachrichtigung
- **Alert**: Alert wird im Alert-Center angezeigt
- **Dashboard**: Server wird als Warning/Error markiert

---

## Server entfernen

**Achtung:** Das Entfernen eines Servers ist unwiderruflich!

### Schritt-für-Schritt

1. **Server-Detail öffnen:**
   - Servers → [Server auswählen]

2. **Delete-Button klicken:**
   - Oben rechts: "Delete" Button (rot)

3. **Bestätigung:**
```
┌────────────────────────────────────────┐
│ ⚠️ Delete Server                       │
├────────────────────────────────────────┤
│ Are you sure you want to delete this   │
│ server?                                │
│                                        │
│ Server: vpn-gateway-01                 │
│ Interfaces: 2 (will be deleted)        │
│ Peers: 12 (will be deleted)            │
│                                        │
│ This action cannot be undone!          │
│                                        │
│ Type server name to confirm:           │
│ [________________]                     │
│                                        │
│ [Cancel]              [Delete Server]  │
└────────────────────────────────────────┘
```

4. **Server-Name eingeben** zur Bestätigung

5. **"Delete Server" klicken**

**Was passiert?**
- Server wird aus Privycs entfernt
- Alle Interfaces auf diesem Server gelöscht
- Alle Peers auf diesen Interfaces gelöscht
- Agent auf dem Server wird **NICHT** deinstalliert

**Nachdem Server gelöscht:**

**Option A: Agent auch deinstallieren**
```bash
# Auf dem Linux-Server via SSH:
sudo /opt/privycs/uninstall.sh
```

**Option B: Server später wieder hinzufügen**
```bash
# Agent läuft weiter, kann mit neuem Token reconnected werden
sudo /opt/privycs/agent reconnect --token NEUER_TOKEN
```

---

## Troubleshooting: Server offline

### Problem: Server zeigt "Offline"

**Mögliche Ursachen und Lösungen:**

#### Ursache 1: Netzwerk-Problem

**Symptome:**
- Server war online, jetzt plötzlich offline
- Ping funktioniert nicht: `ping 89.123.45.67`

**Lösung:**
1. Prüfen Sie Ihre Internet-Verbindung
2. Prüfen Sie Firewall (Port 443 TCP muss offen sein)
3. Prüfen Sie Server-Firewall: `sudo ufw status` oder `sudo iptables -L`

#### Ursache 2: Privycs Agent gestoppt

**Symptome:**
- Server ist per SSH erreichbar
- Aber Privycs zeigt "Offline"

**Lösung:**
```bash
# SSH zum Server
ssh root@ihr-server.example.com

# Agent-Status prüfen
sudo systemctl status privycs-agent

# Wenn gestoppt: Starten
sudo systemctl start privycs-agent

# Auto-Start aktivieren
sudo systemctl enable privycs-agent
```

#### Ursache 3: Server neu gestartet

**Symptome:**
- Uptime ist sehr kurz (< 10 Minuten)
- Server geht kurz offline, dann online

**Lösung:**
- Normal nach Update/Wartung
- Agent startet automatisch neu
- Warten Sie 1-2 Minuten

#### Ursache 4: Zu wenig RAM

**Symptome:**
- Server geht immer wieder offline
- Logs zeigen "Out of memory"
- System sehr langsam

**Lösung:**
```bash
# RAM-Nutzung prüfen
free -h

# Wenn > 90% voll:
# Option A: Dienste neustarten (kurzfristig)
sudo systemctl restart privycs-agent

# Option B: Mehr RAM installieren (langfristig)
```

#### Ursache 5: Festplatte voll

**Symptome:**
- Disk Usage 98%+
- Logs zeigen "No space left on device"

**Lösung:**
```bash
# Festplatten-Nutzung prüfen
df -h

# Log-Dateien rotieren
sudo journalctl --vacuum-time=7d

# Alte Logs löschen
sudo find /var/log -type f -name "*.log" -mtime +30 -delete
```

### Problem: Server verbindet nicht initial

**Nach Installation zeigt Server "Offline":**

#### Check 1: Installation erfolgreich?

```bash
# Auf dem Server:
sudo systemctl status privycs-agent

# Sollte zeigen: active (running)
# Wenn nicht: Logs prüfen
sudo journalctl -u privycs-agent -n 50
```

#### Check 2: Gateway erreichbar?

```bash
# Auf dem Server:
curl https://privycs.example.com/health

# Sollte zeigen: {"status":"ok"}
# Wenn nicht: DNS/Firewall-Problem
```

#### Check 3: Token noch gültig?

Token ist nur 24h gültig. Wenn abgelaufen:
1. Privycs → Servers → [Server] → "Regenerate Token"
2. Neuen Token auf Server eintragen:
```bash
sudo /opt/privycs/agent reconnect --token NEUER_TOKEN
```

#### Check 4: Firewall blockiert?

```bash
# Ausgehende Verbindung auf Port 443 testen
nc -zv privycs.example.com 443

# Sollte zeigen: Connection succeeded
# Wenn nicht: Firewall-Regel hinzufügen
```

---

## Best Practices für Server-Management

### 1. Naming Convention

**Empfohlene Namen-Schema:**
```
[function]-[location]-[number]

Beispiele:
vpn-gateway-munich-01
vpn-gateway-berlin-02
site-to-site-aws-01
security-gateway-office-01
```

**Warum?** In 6 Monaten bei 20 Servern wissen Sie noch, was was ist.

### 2. Regelmäßige Updates

**Update-Zeitplan:**
```
Täglich:     Security Updates (automatisch)
Wöchentlich: Privycs Agent Updates (automatisch)
Monatlich:   Kernel Updates (manuell, Wartungsfenster)
```

**Wartungsfenster planen:**
- Jeden 1. Sonntag im Monat, 2:00 Uhr nachts
- Benutzer vorher informieren
- Backup vor Update
- Rollback-Plan bereit haben

### 3. Monitoring einrichten

**Was überwachen?**
- CPU > 80% für > 10 Minuten → Alert
- RAM > 90% → Alert
- Disk > 85% → Warning, > 95% → Alert
- Server offline > 5 Minuten → Alert

**E-Mail-Benachrichtigungen:**
Settings → Email & SMTP → Notifications aktivieren

### 4. Backup-Strategie

**Was sichern?**
```
/etc/privycs/          - Konfiguration
/etc/wireguard/        - WireGuard Configs
/var/lib/crowdsec/     - CrowdSec Daten
```

**Wie oft?**
- Täglich: Automatisches Backup
- Vor Updates: Manuelles Backup
- Retention: 30 Tage

**Backup-Command:**
```bash
sudo /opt/privycs/scripts/backup.sh
```

### 5. Security Hardening

**Minimale Maßnahmen:**
```
[✓] SSH nur mit Key (kein Passwort)
[✓] Firewall aktiviert (nur nötige Ports offen)
[✓] Automatic Security Updates
[✓] Fail2ban oder CrowdSec
[✓] Root-Login deaktiviert
[✓] Regelmäßige Log-Analyse
```

**Empfohlene Maßnahmen:**
```
[✓] 2FA für SSH
[✓] Intrusion Detection (Suricata)
[✓] File Integrity Monitoring (AIDE)
[✓] SELinux oder AppArmor
[✓] VPN für Management (kein direktes SSH aus Internet)
```

### 6. Dokumentation

**Pro Server dokumentieren:**
```
Server: vpn-gateway-munich-01
─────────────────────────────
IP:        89.123.45.67
Provider:  Hetzner
Location:  Hetzner FSN1-DC14
vCPU:      4 Cores
RAM:       8GB
Disk:      80GB SSD
OS:        Ubuntu 22.04 LTS

Zweck:     VPN Gateway für Remote-Mitarbeiter
Kontakt:   Max Mustermann (max@example.com)
SSH-Key:   /keys/vpn-gw-munich-01.pem

Interfaces:
- wg0: Client VPN (10.8.0.0/24)
- wg1: Site-to-Site Berlin (10.9.0.0/24)

Wartung:
Letzte Updates: 2025-10-01
Nächste Wartung: 2025-11-03 02:00
```

---

## Häufige Fragen

### Wie viele Server kann ich haben?

**Antwort:** Unbegrenzt. Privycs skaliert horizontal. Große Installationen haben 100+ Server.

### Kann ich Server in Cloud betreiben?

**Antwort:** Ja! Funktioniert mit:
- AWS EC2
- Azure VMs
- Google Cloud Compute
- Hetzner Cloud
- DigitalOcean Droplets
- Eigenen Servern (on-premise)

### Braucht jeder Server eine öffentliche IP?

**Antwort:** Kommt drauf an:
- **VPN-Gateway für Clients**: Ja, öffentliche IP nötig
- **Site-to-Site im internen Netz**: Nein, private IP reicht
- **Behind NAT**: Möglich, aber Port-Forwarding einrichten

### Kann ich Windows Server nutzen?

**Antwort:** Nein, aktuell nur Linux:
- Ubuntu 20.04+
- Debian 11+
- CentOS 8+ / Rocky Linux 8+
- Fedora 35+
- Arch Linux (experimentell)

**Geplant:** Windows Server Support für Version 2.1

### Wie viel RAM braucht ein Server?

**Antwort:** Abhängig von Nutzung:
```
Kleine Installation (1-10 Peers):
- Minimum: 1GB RAM
- Empfohlen: 2GB RAM

Mittlere Installation (10-100 Peers):
- Minimum: 2GB RAM
- Empfohlen: 4GB RAM

Große Installation (100-1000 Peers):
- Minimum: 4GB RAM
- Empfohlen: 8-16GB RAM

Enterprise (1000+ Peers):
- Minimum: 8GB RAM
- Empfohlen: 16-32GB RAM
```

### Kann ich Server nachträglich umbenennen?

**Antwort:** Ja:
1. Servers → [Server] → Edit Button
2. Neuen Namen eingeben
3. Save

**Achtung:** Konfigurationsdateien auf dem Server ändern sich nicht automatisch.

---

**Nächster Schritt:** Lesen Sie "03_VPN_INTERFACES.md" um zu lernen, wie Sie VPN-Interfaces erstellen.

**Version:** 1.0
**Stand:** Oktober 2025
