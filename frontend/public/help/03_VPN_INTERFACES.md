# VPN-Schnittstellen (Interfaces)

## Was sind WireGuard Interfaces?

Ein **WireGuard Interface** ist eine virtuelle Netzwerk-Schnittstelle auf Ihrem Server, die als VPN-Eingangspunkt dient. 

**Analogie:** 
- Interface = Eingangstür eines Hotels
- Peers = Hotelgäste, die durch die Tür kommen
- Server = Das Hotel-Gebäude selbst

**Technisch:**
Ein Interface (z.B. `wg0`) ist ein Netzwerk-Adapter mit:
- Eigenem IP-Bereich (z.B. 10.8.0.0/24)
- Eigenem Port (z.B. 51820 UDP)
- Public/Private Key-Paar
- Liste von Peers (Clients)

**Warum ist das wichtig?** Ohne Interface können Clients sich nicht verbinden. Das Interface ist die Basis für alle VPN-Verbindungen.

**Wo finde ich das?** Klicken Sie in der Seitenleiste auf "Interfaces" (Globus-Symbol) oder gehen Sie zu `/interfaces`

---

## Interface-Typen verstehen

### 1. Full-Tunnel VPN (Road Warrior)

**Was ist das?**
Der **gesamte** Internet-Traffic des Clients läuft über das VPN.

**Wann nutzen?**
- Home-Office Mitarbeiter
- Mobile Geräte (Handy, Laptop)
- Sicherer Zugang zu Firmen-Ressourcen
- Umgehen von Geo-Restrictions

**Konfiguration:**
```
Interface IP: 10.8.0.1/24
Allowed IPs (Client): 0.0.0.0/0, ::/0
DNS: 1.1.1.1

Bedeutung:
0.0.0.0/0 = Gesamter IPv4-Traffic
::/0 = Gesamter IPv6-Traffic
```

**Vorteil:**
- Maximale Sicherheit (alles verschlüsselt)
- Zentrale Kontrolle über Internet-Zugang
- Einheitliche Security-Policies

**Nachteil:**
- Hohe Server-Last (viel Bandwidth)
- Langsamer für Client (alles durch VPN)
- Split-Tunneling nicht möglich

### 2. Site-to-Site VPN

**Was ist das?**
Verbindung zwischen zwei **Netzwerken** (z.B. Büro München ↔ Büro Berlin).

**Wann nutzen?**
- Mehrere Firmen-Standorte verbinden
- Datacenter mit Büro verbinden
- Hybrid Cloud Setup

**Konfiguration:**
```
München Interface:
IP: 10.100.0.1/30
Allowed IPs: 192.168.1.0/24 (Berlin Netzwerk)

Berlin Interface:
IP: 10.100.0.2/30
Allowed IPs: 192.168.2.0/24 (München Netzwerk)

Resultat:
München (192.168.2.x) kann Berlin (192.168.1.x) erreichen
```

**Vorteil:**
- Transparente Verbindung zwischen Standorten
- Wie ein großes LAN
- Ressourcen-Sharing (Fileserver, Drucker, etc.)

**Nachteil:**
- Komplexere Routing-Konfiguration
- Beide Seiten brauchen statische IPs oder DynDNS

### 3. Split-Tunnel VPN

**Was ist das?**
Nur **bestimmter** Traffic geht über VPN, Rest direkt ins Internet.

**Wann nutzen?**
- Zugriff auf Firmen-Intranet, aber Internet normal
- Bandbreite sparen
- Performance optimieren

**Konfiguration:**
```
Interface IP: 10.8.0.1/24
Allowed IPs (Client): 192.168.1.0/24, 10.0.0.0/8

Bedeutung:
Nur Traffic zu 192.168.1.x und 10.x.x.x geht über VPN
Alles andere (Google, YouTube, etc.) geht direkt
```

**Vorteil:**
- Geringere Server-Last
- Schneller für Client
- Flexibler

**Nachteil:**
- Weniger sicher (nur Firmen-Traffic verschlüsselt)
- Client kann VPN für Firmen-Zugang umgehen

---

## Interface erstellen (Schritt-für-Schritt)

### Voraussetzungen

- Mindestens ein verbundener Server
- Server-Status: Online
- WireGuard auf Server installiert

### Schritt 1: Interface-Wizard starten

1. Klicken Sie in der Seitenleiste auf **"Interfaces"**
2. Klicken Sie auf den blauen Button **"Add Interface"** (oben rechts)

Sie sehen nun den Interface-Wizard:

```
┌────────────────────────────────────────┐
│ Create VPN Interface                   │
├────────────────────────────────────────┤
│ Step 1 of 6: Select Server             │
└────────────────────────────────────────┘
```

### Schritt 2: Server auswählen

```
┌────────────────────────────────────────┐
│ Select Server                          │
├────────────────────────────────────────┤
│ ○ vpn-gateway-01    Munich    ● Online│
│ ○ vpn-gateway-02    Berlin    ● Online│
│ ○ vpn-gateway-03    Hamburg   ○ Offline│
│                                        │
│ [Cancel]                      [Next >] │
└────────────────────────────────────────┘
```

Wählen Sie einen **Online** Server aus. Offline-Server können Sie nicht auswählen.

**Tipp:** Wählen Sie den Server geografisch nah zu Ihren Benutzern (München für Süd-Deutschland, Berlin für Nord-Deutschland).

### Schritt 3: Protokoll wählen

```
┌────────────────────────────────────────┐
│ Select VPN Protocol                    │
├────────────────────────────────────────┤
│ ● WireGuard (Recommended)              │
│   Modern, fast, secure                 │
│                                        │
│ ○ OpenVPN                              │
│   Legacy, broader device support       │
│                                        │
│ ○ Multi-Protocol                       │
│   Both WireGuard and OpenVPN           │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Empfehlung:** Wählen Sie **WireGuard**.

**Warum WireGuard?**
- Schneller (bis zu 2x schneller als OpenVPN)
- Sicherer (moderne Kryptografie)
- Einfacher (weniger Konfiguration)
- Weniger Code (weniger Angriffsfläche)

**Wann OpenVPN?**
- Alte Geräte, die WireGuard nicht unterstützen
- Corporate-Umgebungen mit OpenVPN-Vorgabe
- TCP-basiert (funktioniert auch hinter strengen Firewalls)

### Schritt 4: Interface-Typ wählen

```
┌────────────────────────────────────────┐
│ Select Interface Type                  │
├────────────────────────────────────────┤
│ ● Full-Tunnel (Road Warrior)           │
│   All client traffic through VPN       │
│   Use case: Remote employees, mobile   │
│                                        │
│ ○ Site-to-Site                         │
│   Connect two networks                 │
│   Use case: Office to office           │
│                                        │
│ ○ Split-Tunnel                         │
│   Only specific traffic through VPN    │
│   Use case: Corporate intranet access  │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

Wählen Sie basierend auf Ihrem Use-Case (siehe "Interface-Typen verstehen" oben).

### Schritt 5: Basis-Konfiguration

```
┌────────────────────────────────────────┐
│ Basic Configuration                    │
├────────────────────────────────────────┤
│ Interface Name: wg0                    │
│ (wg0, wg1, wg2, ...)                   │
│                                        │
│ Display Name: Client VPN               │
│ (Human-readable name)                  │
│                                        │
│ Listen Port: 51820                     │
│ (UDP port, 1024-65535)                 │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Interface Name:**
- Linux-Adapter Name
- Muss mit `wg` beginnen
- Standard: `wg0` (erstes Interface), `wg1` (zweites), etc.
- **Wichtig:** Muss eindeutig auf dem Server sein

**Display Name:**
- Anzeigename in Privycs
- Frei wählbar, Leerzeichen erlaubt
- Beispiele: "Client VPN", "Site-to-Site Berlin", "Mobile Devices"

**Listen Port:**
- UDP-Port für WireGuard
- Standard: 51820
- Muss auf Server-Firewall geöffnet sein
- **Wichtig:** Muss eindeutig pro Server sein (nicht 2x 51820)

**Tipp:** Wenn Sie mehrere Interfaces haben:
```
wg0 → Port 51820 (Client VPN)
wg1 → Port 51821 (Site-to-Site Berlin)
wg2 → Port 51822 (Site-to-Site München)
```

### Schritt 6: Netzwerk-Konfiguration

```
┌────────────────────────────────────────┐
│ Network Configuration                  │
├────────────────────────────────────────┤
│ Interface IP Address:                  │
│ 10.8.0.1/24                            │
│ (Server IP in VPN network)             │
│                                        │
│ IP Range for Clients:                  │
│ 10.8.0.2 - 10.8.0.254                  │
│ (254 addresses available)              │
│                                        │
│ DNS Servers for Clients:               │
│ Primary:   1.1.1.1  (Cloudflare)       │
│ Secondary: 1.0.0.1  (Cloudflare)       │
│ [Change DNS]                           │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Interface IP Address:**
- IP-Adresse des Servers im VPN-Netzwerk
- Muss im privaten IP-Bereich sein
- Standard: 10.8.0.1/24

**Häufige Bereiche:**
```
10.8.0.0/24   → 254 Clients (klein)
10.8.0.0/16   → 65.534 Clients (groß)
172.16.0.0/12 → Alternative zu 10.x.x.x
```

**IP Range für Clients:**
- Wird automatisch berechnet aus Interface IP
- 10.8.0.1/24 → Clients bekommen 10.8.0.2 bis 10.8.0.254
- Erste IP (.1) ist immer der Server
- Letzte IP (.255) ist Broadcast

**DNS Servers:**
- Welche DNS-Server Clients nutzen sollen
- **Cloudflare (1.1.1.1)**: Schnell, privat, empfohlen
- **Google (8.8.8.8)**: Schnell, aber Google trackt
- **Quad9 (9.9.9.9)**: Sicherheits-fokussiert, blockiert Malware-Domains
- **Eigener DNS**: z.B. 192.168.1.1 (Firmen-DNS)

**Tipp:** Für Split-Tunnel VPN nutzen Sie Firmen-DNS, damit interne Domains auflösen.

### Schritt 7: Erweiterte Optionen (optional)

```
┌────────────────────────────────────────┐
│ Advanced Options                       │
├────────────────────────────────────────┤
│ MTU: 1420                              │
│ (Maximum Transmission Unit)            │
│                                        │
│ Persistent Keepalive: 25 seconds       │
│ (Keep connection alive)                │
│                                        │
│ IP Forwarding:                         │
│ [✓] Enable IPv4 Forwarding             │
│ [✓] Enable IPv6 Forwarding             │
│                                        │
│ Firewall (NAT):                        │
│ [✓] Enable MASQUERADE for VPN traffic  │
│                                        │
│ [< Back]             [Create Interface]│
└────────────────────────────────────────┘
```

**MTU (Maximum Transmission Unit):**
- Maximale Paketgröße
- Standard: 1420 (optimal für WireGuard)
- **Nicht ändern** außer Sie wissen, was Sie tun
- Zu groß: Pakete werden fragmentiert (langsam)
- Zu klein: Overhead steigt (langsam)

**Persistent Keepalive:**
- Wie oft Client "Ich bin noch da" sendet
- Standard: 25 Sekunden (gut)
- **Warum?** Hält Verbindung durch NAT/Firewall offen
- 0 = Aus (nur für Server-zu-Server)
- 15-30 Sekunden = Normal (Mobile/Laptops)

**IP Forwarding:**
- MUSS aktiviert sein für VPN
- IPv4: Für normale IPv4-Clients
- IPv6: Für IPv6-Unterstützung

**MASQUERADE (NAT):**
- MUSS aktiviert sein für Internet-Zugang
- Übersetzt VPN-IPs (10.8.0.x) zu Server-IP
- Ohne MASQUERADE: Clients haben kein Internet

**Achtung:** Alle 4 Optionen sollten AKTIVIERT sein (Standard).

### Schritt 8: Zusammenfassung und Erstellen

```
┌────────────────────────────────────────┐
│ Summary                                │
├────────────────────────────────────────┤
│ Server:        vpn-gateway-01          │
│ Protocol:      WireGuard               │
│ Type:          Full-Tunnel             │
│ Interface:     wg0                     │
│ Display Name:  Client VPN              │
│ Port:          51820 UDP               │
│ IP Address:    10.8.0.1/24             │
│ Client IPs:    10.8.0.2 - 10.8.0.254   │
│ DNS:           1.1.1.1, 1.0.0.1        │
│                                        │
│ [< Back]         [Create & Deploy]     │
└────────────────────────────────────────┘
```

Prüfen Sie alle Angaben. Klicken Sie **"Create & Deploy"**.

**Was passiert jetzt?**

```
[Privycs] Deploying interface...
[1/5] Generating WireGuard keys...        ✓
[2/5] Creating interface configuration... ✓
[3/5] Deploying to server...              ✓
[4/5] Starting WireGuard interface...     ✓
[5/5] Configuring firewall rules...       ✓

✅ Interface wg0 successfully deployed!

You can now add peers to this interface.
```

**Dauer:** 10-30 Sekunden

---

## Interface-Liste

Nach Erstellen sehen Sie Ihr Interface in der Liste:

```
┌──────────────────────────────────────────────────────────────┐
│ VPN Interfaces                          [Add Interface]      │
├──────────────────────────────────────────────────────────────┤
│ Name  Type        Server           IP          Port  Peers   │
├──────────────────────────────────────────────────────────────┤
│ wg0   Full-Tunnel vpn-gateway-01  10.8.0.1/24 51820 12 ● Up │
│ wg1   Site-to-Site vpn-gateway-01 10.9.0.1/30 51821  1 ● Up │
│ wg2   Split-Tunnel vpn-gateway-02 10.10.0.1/24 51820 5 ○ Down│
└──────────────────────────────────────────────────────────────┘
```

**Status-Symbole:**
- **● Up (Grün)**: Interface läuft, empfängt Verbindungen
- **○ Down (Grau)**: Interface gestoppt
- **⚠️ Warning (Gelb)**: Interface läuft, aber Probleme
- **❌ Error (Rot)**: Interface failed

**Peers-Anzahl:**
- Wie viele Clients auf diesem Interface konfiguriert sind
- **Aktive:** Grün hinterlegt
- **Inaktive:** Grau hinterlegt

---

## Interface-Detail-Ansicht

Klicken Sie auf einen Interface-Namen für Details:

```
┌──────────────────────────────────────────────────────────────┐
│ Interface: wg0 (Client VPN)          [Edit] [Delete] [Export]│
├──────────────────────────────────────────────────────────────┤
│ Overview | Peers | Configuration | Statistics | Logs         │
└──────────────────────────────────────────────────────────────┘
```

### Tab: Overview

**Interface-Informationen:**
```
┌─────────────────────────────────────┐
│ Interface Details                   │
├─────────────────────────────────────┤
│ Name:          wg0                  │
│ Display Name:  Client VPN           │
│ Server:        vpn-gateway-01       │
│ Type:          Full-Tunnel          │
│ Status:        ● Up                 │
│ Uptime:        45d 12h 34m          │
│                                     │
│ IP Address:    10.8.0.1/24          │
│ Listen Port:   51820 UDP            │
│ Public Key:    abc123def456...      │
│                                     │
│ Total Peers:   12                   │
│ Active Peers:  8                    │
│ Traffic RX:    234.5 GB             │
│ Traffic TX:    189.2 GB             │
└─────────────────────────────────────┘
```

**Aktionen:**
- **Start/Stop**: Interface starten oder stoppen
- **Restart**: Interface neu starten (bei Problemen)
- **Rebuild**: Konfiguration neu generieren

### Tab: Peers

Liste aller Peers (Clients) auf diesem Interface:

```
┌──────────────────────────────────────────────────────────────┐
│ Peers on wg0                                   [Add Peer]    │
├──────────────────────────────────────────────────────────────┤
│ Name           IP          Last Seen    RX      TX    Status │
├──────────────────────────────────────────────────────────────┤
│ laptop-max     10.8.0.2    1m ago      1.2 GB  0.8 GB ● On  │
│ iphone-sarah   10.8.0.3    5m ago      0.5 GB  0.2 GB ● On  │
│ macbook-tom    10.8.0.4    2h ago      0.1 GB  0.1 GB ○ Off │
└──────────────────────────────────────────────────────────────┘
```

**Details:** Siehe Dokument "04_VPN_PEERS.md"

### Tab: Configuration

**Konfigurationsdatei anzeigen:**

```
┌────────────────────────────────────────┐
│ WireGuard Configuration                │
├────────────────────────────────────────┤
│ [Interface]                            │
│ PrivateKey = aBcDeFgHiJkLmNoPqRsTuVwXyZ│
│ Address = 10.8.0.1/24                  │
│ ListenPort = 51820                     │
│ PostUp = iptables -A FORWARD -i wg0 ...│
│ PostDown = iptables -D FORWARD -i wg0..│
│                                        │
│ [Peer] # laptop-max                    │
│ PublicKey = xYzAbCdEfGhIjKlMnOpQrStUvW │
│ AllowedIPs = 10.8.0.2/32               │
│                                        │
│ [Peer] # iphone-sarah                  │
│ PublicKey = qWeRtYuIoPaSdFgHjKlZxCvBnM │
│ AllowedIPs = 10.8.0.3/32               │
│                                        │
│ [Download Config] [Copy to Clipboard]  │
└────────────────────────────────────────┘
```

**Wofür?**
- Debugging
- Manuelle Konfiguration auf Server
- Import in andere Tools

### Tab: Statistics

**Traffic-Statistiken:**

Zeigt Diagramme für:
- Bandwidth (RX/TX über Zeit)
- Aktive Peers (Anzahl über Zeit)
- Datenvolumen pro Peer
- Uptime-Historie

**Tipp:** Nutzen Sie dies für Capacity-Planning. Wenn ständig > 80% Auslastung, brauchen Sie ein zweites Interface oder stärkeren Server.

### Tab: Logs

**Interface-spezifische Logs:**

```
2025-10-24 14:32:15 [INFO] Interface wg0 started
2025-10-24 14:32:10 [INFO] Peer laptop-max connected
2025-10-24 14:28:42 [WARN] High traffic: 850 Mbps
2025-10-24 14:15:09 [ERROR] Failed to add peer: Invalid key
2025-10-24 14:05:33 [INFO] Peer iphone-sarah disconnected
```

---

## Interface starten/stoppen

### Interface stoppen

**Wann?**
- Wartungsarbeiten
- Temporär Zugang sperren
- Konfiguration ändern

**Wie?**
1. Interfaces → [Interface wählen]
2. Klicken Sie auf **"Stop"** Button (oben rechts)
3. Bestätigen Sie

**Was passiert?**
- Interface wird heruntergefahren
- Alle Peers werden getrennt
- Keine neuen Verbindungen möglich
- Konfiguration bleibt erhalten

**Achtung:** Benutzer verlieren sofort VPN-Verbindung!

### Interface starten

**Wie?**
1. Interfaces → [Gestopptes Interface wählen]
2. Klicken Sie auf **"Start"** Button
3. Warten Sie 5-10 Sekunden

**Was passiert?**
- Interface startet
- Peers können sich wieder verbinden
- Firewall-Regeln werden angelegt

---

## Konfiguration exportieren/importieren

### Export

**Wofür?**
- Backup der Konfiguration
- Migration auf anderen Server
- Manuelle Konfiguration von Clients

**Wie?**
1. Interfaces → [Interface wählen]
2. Klicken Sie auf **"Export"** Button
3. Datei wird heruntergeladen: `wg0.conf`

**Inhalt:**
```
[Interface]
PrivateKey = ...
Address = 10.8.0.1/24
ListenPort = 51820
...

[Peer]
PublicKey = ...
AllowedIPs = 10.8.0.2/32
...
```

### Import

**Wofür?**
- Bestehende Konfiguration übernehmen
- Schnelles Setup
- Migration von anderem VPN-System

**Wie?**
1. Interfaces → **"Import Configuration"** Button
2. Wählen Sie `.conf` Datei
3. Privycs parsed die Datei automatisch
4. Wizard wird mit Werten aus Datei vorausgefüllt
5. Prüfen Sie Werte
6. **"Create & Deploy"**

**Tipp:** Funktioniert auch mit Konfigurationen von anderen WireGuard-Systemen.

---

## Häufige Probleme

### Problem: Interface startet nicht

**Symptome:**
- Status bleibt "Down"
- Logs zeigen Fehler

**Lösungen:**

**1. Port bereits belegt:**
```
Error: Address already in use
```
→ Lösung: Anderen Port wählen (z.B. 51821 statt 51820)

**2. IP-Konflikt:**
```
Error: RTNETLINK answers: File exists
```
→ Lösung: Anderen IP-Bereich wählen (z.B. 10.9.0.0/24)

**3. WireGuard nicht installiert:**
```
Error: wireguard-tools not found
```
→ Lösung: Server → Config → Dienste → WireGuard installieren

### Problem: Clients können sich nicht verbinden

**Checkliste:**

1. **Interface läuft?**
   - Status muss "● Up" sein
   - Wenn "Down": Starten

2. **Firewall offen?**
   - Port 51820 UDP muss erreichbar sein
   - Test: `nc -zvu SERVER_IP 51820`

3. **Richtige Endpoint-Adresse?**
   - Client-Config muss richtige Server-IP haben
   - DNS-Name muss auflösen

4. **Peer hinzugefügt?**
   - Peer muss in Interface-Peer-Liste sein
   - Public Keys müssen übereinstimmen

### Problem: VPN verbindet, aber kein Internet

**Ursache 1: NAT nicht aktiviert**
```
Lösung:
Interface → Config → "Enable MASQUERADE" aktivieren
Interface neu starten
```

**Ursache 2: IP Forwarding deaktiviert**
```
Lösung:
Server → Config → VPN → IP Forwarding aktivieren
```

**Ursache 3: Firewall blockiert**
```
Lösung:
Server → Config → Firewall → FORWARD-Regel hinzufügen:
Source: 10.8.0.0/24
Action: ACCEPT
```

---

## Best Practices

### 1. Interface-Planung

**Empfohlene Struktur:**
```
wg0 → Client VPN (Mitarbeiter)
      IP: 10.8.0.0/24
      Port: 51820

wg1 → Site-to-Site (Standort A)
      IP: 10.100.1.0/30
      Port: 51821

wg2 → Site-to-Site (Standort B)
      IP: 10.100.2.0/30
      Port: 51822

wg3 → Guest WiFi VPN (eingeschränkt)
      IP: 10.99.0.0/24
      Port: 51823
```

### 2. IP-Bereiche nicht überlappen

**Falsch:**
```
wg0: 10.8.0.0/24  ← Überlapp!
wg1: 10.8.0.0/24  ← Überlapp!
```

**Richtig:**
```
wg0: 10.8.0.0/24
wg1: 10.9.0.0/24
```

### 3. DNS sinnvoll wählen

**Für Full-Tunnel (gesamtes Internet über VPN):**
```
DNS: 1.1.1.1, 1.0.0.1 (Cloudflare - schnell und privat)
```

**Für Split-Tunnel (nur Firmen-Netzwerk):**
```
DNS: 192.168.1.1 (Firmen-DNS - damit interne Domains auflösen)
```

### 4. Dokumentation

Dokumentieren Sie jedes Interface:
```
Interface: wg0
Zweck: Mitarbeiter-VPN für Remote-Arbeit
Erstellt: 2025-10-01
Port: 51820
IP-Bereich: 10.8.0.0/24 (254 IPs)
Max. Clients: 200 (Reserve für Wachstum)
DNS: Cloudflare (1.1.1.1)
Notizen: Full-Tunnel, alle Mitarbeiter nutzen dies
```

---

**Nächster Schritt:** Lesen Sie "04_VPN_PEERS.md" um zu lernen, wie Sie Clients (Peers) hinzufügen.

**Version:** 1.0
**Stand:** Oktober 2025
