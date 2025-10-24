# VPN-Clients (Peers) verwalten

## Was sind Peers?

Ein **Peer** ist ein Client-Gerät (Laptop, Handy, Tablet, etc.), das sich mit Ihrem VPN verbindet.

**Analogie:**
- Interface = Hotel-Eingang
- Peer = Hotelgast mit Zimmerschlüssel
- Public Key = Der Zimmerschlüssel (eindeutig pro Gast)

**Technisch:**
Ein Peer hat:
- Eigene VPN-IP-Adresse (z.B. 10.8.0.2/32)
- Public/Private Key-Paar (WireGuard-Identität)
- Allowed IPs (welche Netzwerke er erreichen darf)
- Optional: Endpoint (für Site-to-Site)

**Warum ist das wichtig?** Ohne Peer können Benutzer sich nicht mit dem VPN verbinden. Jeder Benutzer braucht seinen eigenen Peer.

**Wo finde ich das?** Klicken Sie in der Seitenleiste auf "Peers" (Benutzer-Symbol) oder gehen Sie zu `/peers`

---

## Peer-Liste

```
┌──────────────────────────────────────────────────────────────┐
│ VPN Peers                                      [Add Peer]    │
├──────────────────────────────────────────────────────────────┤
│ Name        Interface  IP         Last Seen    Status  ⚡    │
├──────────────────────────────────────────────────────────────┤
│ laptop-max  wg0        10.8.0.2   Just now     ● Online [✓] │
│ iphone-sara wg0        10.8.0.3   5m ago       ● Online [✓] │
│ macbook-tom wg0        10.8.0.4   2h ago       ○ Offline [ ]│
│ site-berlin wg1        10.9.0.2   Just now     ● Online [✓] │
└──────────────────────────────────────────────────────────────┘
```

**Spalten:**
- **Name**: Ihr gewählter Name (z.B. "laptop-max-mustermann")
- **Interface**: Auf welchem Interface (wg0, wg1, etc.)
- **IP**: VPN-IP des Peers
- **Last Seen**: Wann war letzte Verbindung
- **Status**: Online (grün) oder Offline (grau)
- **⚡ (Aktionen)**: Quick-Actions (Edit, Delete, Download Config)

**Last Seen Bedeutung:**
- **"Just now"** / **< 3 Min**: Peer ist definitiv online
- **3-10 Min**: Peer wahrscheinlich online (Keepalive-Intervall)
- **> 10 Min**: Peer offline oder Gerät schläft

---

## Peer hinzufügen (Schritt-für-Schritt)

### Voraussetzungen

- Mindestens ein Interface muss existieren
- Interface muss "Up" (aktiv) sein
- Freie IP-Adresse im Interface-Bereich verfügbar

### Schritt 1: Add Peer Button

1. Klicken Sie auf **"Peers"** in der Seitenleiste
2. Klicken Sie auf **"Add Peer"** (blauer Button oben rechts)

### Schritt 2: Interface wählen

```
┌────────────────────────────────────────┐
│ Create Peer                            │
├────────────────────────────────────────┤
│ Select Interface:                      │
│ ● wg0 - Client VPN (10.8.0.0/24)      │
│   12 peers, 242 IPs free              │
│                                        │
│ ○ wg1 - Site-to-Site (10.9.0.0/30)    │
│   1 peer, 1 IP free                   │
│                                        │
│ [Cancel]                      [Next >] │
└────────────────────────────────────────┘
```

Wählen Sie das Interface, auf dem der Peer verbinden soll.

**Tipp:** "IPs free" zeigt, wie viele Clients noch hinzugefügt werden können.

### Schritt 3: Basis-Informationen

```
┌────────────────────────────────────────┐
│ Peer Information                       │
├────────────────────────────────────────┤
│ Peer Name: *                           │
│ [laptop-max-mustermann]                │
│ (Unique, descriptive name)             │
│                                        │
│ Description (optional):                │
│ [Max Mustermann's work laptop]         │
│                                        │
│ User Assignment (optional):            │
│ [Select User...]  ▼                    │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Peer Name (Pflicht):**
- Eindeutiger Name für den Peer
- Nur Buchstaben, Zahlen, Bindestriche
- Keine Leerzeichen, Umlaute
- **Empfehlung**: `gerät-vorname-nachname`
  - `laptop-max-mustermann`
  - `iphone-sarah-schmidt`
  - `macbook-tom-weber`

**Description:**
- Optionale Beschreibung
- Beispiele:
  - "Max Mustermann's work laptop (ThinkPad X1)"
  - "Sarah's iPhone 13 Pro"
  - "Tom's MacBook Pro for home office"

**User Assignment:**
- Welchem Benutzer gehört dieser Peer?
- Optional, aber empfohlen für Audit-Trail
- Ermöglicht später Filterung: "Alle Peers von Max zeigen"

### Schritt 4: IP-Konfiguration

```
┌────────────────────────────────────────┐
│ IP Configuration                       │
├────────────────────────────────────────┤
│ VPN IP Address:                        │
│ ● Auto-assign next free IP             │
│   Suggested: 10.8.0.2/32               │
│                                        │
│ ○ Manual IP selection                  │
│   IP: [10.8.0.__]/32                   │
│                                        │
│ Allowed IPs (Routing):                 │
│ [0.0.0.0/0, ::/0]                      │
│                                        │
│ Presets: [Full Tunnel ▼]              │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**VPN IP Address:**

**Option A: Auto-assign (Empfohlen)**
- Privycs wählt automatisch die nächste freie IP
- Keine Konflikte möglich
- Einfach und schnell

**Option B: Manual**
- Sie wählen spezifische IP
- Nützlich für:
  - Site-to-Site (feste IPs für Server)
  - Spezielle Firewall-Regeln pro IP
  - IP-basiertes Access Control

**Achtung:** Bei Manuell:
- IP muss im Interface-Bereich sein (10.8.0.0/24 → 10.8.0.2-254)
- IP darf nicht bereits vergeben sein
- IP .1 ist immer der Server (nicht verwenden)

**Allowed IPs (Routing):**

Bestimmt, welche Netzwerke der Peer über VPN erreichen kann.

**Presets:**

**1. Full Tunnel** (gesamter Traffic über VPN):
```
Allowed IPs: 0.0.0.0/0, ::/0

Bedeutung:
0.0.0.0/0 = Gesamtes IPv4-Internet
::/0 = Gesamtes IPv6-Internet

Resultat:
Alle Internet-Verbindungen gehen über VPN
```

**2. Split Tunnel** (nur Firmen-Netzwerk über VPN):
```
Allowed IPs: 192.168.1.0/24, 10.0.0.0/8

Bedeutung:
Nur Traffic zu 192.168.1.x und 10.x.x.x geht über VPN
Alles andere (Google, YouTube, etc.) geht direkt

Resultat:
Zugriff auf Firmen-Intranet, aber Internet bleibt schnell
```

**3. Custom** (eigene Definition):
```
Allowed IPs: 192.168.1.0/24, 172.16.0.0/12

Sie bestimmen exakt, welche Netzwerke erreichbar sind
```

**Tipp:** Für normale Remote-Mitarbeiter: "Full Tunnel" für maximale Sicherheit.

### Schritt 5: Erweiterte Optionen

```
┌────────────────────────────────────────┐
│ Advanced Options                       │
├────────────────────────────────────────┤
│ Persistent Keepalive:                  │
│ [25] seconds                           │
│ (0 = disabled, 15-30 recommended)      │
│                                        │
│ Endpoint (for Site-to-Site):           │
│ [____________________]                 │
│ (Leave empty for client peers)         │
│                                        │
│ Pre-Shared Key (PSK):                  │
│ [✓] Generate PSK (quantum-resistant)   │
│                                        │
│ Expiry (optional):                     │
│ [ ] Peer expires on: [Select Date]     │
│                                        │
│ [< Back]              [Create Peer]    │
└────────────────────────────────────────┘
```

**Persistent Keepalive:**
- Wie oft Peer "Ich bin noch da" Signal sendet
- **0**: Aus (nur für Site-to-Site Server-zu-Server)
- **15-30**: Normal (Mobile Devices, Laptops)
- **< 15**: Sehr frequent (mehr Batterie-Verbrauch)
- **> 30**: Selten (VPN kann abbrechen bei NAT)

**Empfehlung:** 25 Sekunden (Standard)

**Endpoint:**
- Nur für Site-to-Site VPN relevant
- Format: `server-ip:port` (z.B. `89.123.45.67:51820`)
- Für normale Client-Peers: **Leer lassen**

**Pre-Shared Key (PSK):**
- Zusätzliche Verschlüsselung (neben WireGuard Keys)
- **Post-Quantum Security**: Schützt gegen zukünftige Quantencomputer
- **Empfehlung**: Aktivieren (kein Nachteil, mehr Sicherheit)

**Expiry:**
- Peer läuft nach Datum ab
- Nützlich für:
  - Temporäre Mitarbeiter (Praktikanten)
  - Gäste mit zeitlich begrenztem Zugang
  - Test-Accounts
- Peer wird automatisch deaktiviert nach Ablauf

### Schritt 6: Zusammenfassung

```
┌────────────────────────────────────────┐
│ Summary                                │
├────────────────────────────────────────┤
│ Name:          laptop-max-mustermann   │
│ Interface:     wg0 (Client VPN)        │
│ VPN IP:        10.8.0.2/32             │
│ Allowed IPs:   0.0.0.0/0, ::/0         │
│ Keepalive:     25 seconds              │
│ PSK:           Enabled                 │
│                                        │
│ Configuration will be auto-generated   │
│                                        │
│ [< Back]              [Create Peer]    │
└────────────────────────────────────────┘
```

Klicken Sie **"Create Peer"**.

**Was passiert?**
```
[Privycs] Creating peer...
[1/4] Generating WireGuard keys...        ✓
[2/4] Assigning IP address...             ✓
[3/4] Adding peer to interface...         ✓
[4/4] Generating client configuration...  ✓

✅ Peer created successfully!

Download configuration:
[QR Code]  [Download .conf]  [Copy to Clipboard]
```

---

## Peer-Konfiguration herunterladen

Nach Erstellen sehen Sie 3 Optionen:

### Option 1: QR Code

```
┌────────────────────────────────────────┐
│ QR Code for Mobile Devices            │
├────────────────────────────────────────┤
│                                        │
│     ████ ▄▄▄▄▄ █▀█ █▄█▀▀ ▄▄▄▄▄ ████   │
│     ████ █   █ █▄▀ ▀█▀█▀ █   █ ████   │
│     ████ █▄▄▄█ ▀ █ ▄ ██▀ █▄▄▄█ ████   │
│     ...                                │
│                                        │
│ Scan with WireGuard app:               │
│ 1. Open WireGuard app on phone         │
│ 2. Tap "+" → "Scan QR Code"            │
│ 3. Scan this code                      │
│ 4. Name tunnel and save                │
│                                        │
│ [Download PNG]                         │
└────────────────────────────────────────┘
```

**Für:** iPhone, Android Phones
**App:** WireGuard (kostenlos im App Store / Play Store)

**Schritt-für-Schritt (Handy):**
1. WireGuard App öffnen
2. "+" Button → "Create from QR code"
3. Kamera auf QR Code richten
4. Tunnel-Name: "Company VPN" (oder eigener Name)
5. "Create Tunnel" → Fertig!

**Tipp:** QR Code als PNG speichern und per E-Mail an Benutzer senden (sicher, da Privat-Key enthalten ist - nur verschlüsselt senden oder persönlich übergeben).

### Option 2: Download .conf Datei

**Für:** Windows, macOS, Linux Laptops/Desktops

**Datei:** `laptop-max-mustermann.conf`

**Inhalt:**
```
[Interface]
PrivateKey = cOmPlExPrIvAtEkEy123456789aBcDeF=
Address = 10.8.0.2/32
DNS = 1.1.1.1, 1.0.0.1

[Peer]
PublicKey = sErVeRpUbLiCkEy987654321FeDcBa=
PresharedKey = pSkKeY111222333444555666777888=
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

**Installation auf Computer:**

**Windows:**
1. WireGuard für Windows installieren (wireguard.com/install/)
2. WireGuard öffnen
3. "Import Tunnel(s) from File"
4. `.conf` Datei auswählen
5. "Activate" klicken

**macOS:**
1. WireGuard für macOS installieren (App Store)
2. WireGuard öffnen
3. "Import Tunnel from File"
4. `.conf` Datei auswählen
5. Toggle auf "On"

**Linux:**
1. WireGuard installieren: `sudo apt install wireguard`
2. Config kopieren: `sudo cp laptop-max.conf /etc/wireguard/wg0.conf`
3. VPN starten: `sudo wg-quick up wg0`
4. Auto-Start: `sudo systemctl enable wg-quick@wg0`

### Option 3: Copy to Clipboard

Kopiert die Konfiguration in die Zwischenablage. Nützlich für:
- Einfügen in E-Mail (verschlüsselt!)
- Manuelles Erstellen der .conf Datei
- Troubleshooting

**Achtung:** Private Key ist enthalten! Nicht in öffentlichen Channels teilen!

---

## Peer-Status überwachen

### Peer-Detail-Ansicht

Klicken Sie auf einen Peer-Namen für Details:

```
┌──────────────────────────────────────────────────────────────┐
│ Peer: laptop-max-mustermann           [Edit] [Delete] [⚙️]   │
├──────────────────────────────────────────────────────────────┤
│ Overview | Traffic | Configuration | Activity Log            │
└──────────────────────────────────────────────────────────────┘
```

### Tab: Overview

```
┌─────────────────────────────────────┐
│ Peer Information                    │
├─────────────────────────────────────┤
│ Name:          laptop-max-mustermann│
│ User:          Max Mustermann       │
│ Interface:     wg0 (Client VPN)     │
│ VPN IP:        10.8.0.2/32          │
│ Status:        ● Online             │
│ Public Key:    abc123...            │
│                                     │
│ Connection Details:                 │
│ Endpoint:      78.54.123.45:43210   │
│               (Client's real IP)    │
│ Last Handshake: 45 seconds ago      │
│ Online Since:  Oct 24, 14:32        │
│ Session Time:  2h 15m               │
│                                     │
│ Traffic (Current Session):          │
│ Received (RX): 245.8 MB             │
│ Sent (TX):     189.2 MB             │
│ Total:         435.0 MB             │
│                                     │
│ Traffic (All Time):                 │
│ Total RX:      12.4 GB              │
│ Total TX:       8.9 GB              │
│ Total:         21.3 GB              │
└─────────────────────────────────────┘
```

**Status-Indikatoren:**

**● Online (Grün):**
- Last Handshake < 3 Minuten
- Peer sendet aktiv Traffic
- Verbindung stabil

**⚠️ Idle (Gelb):**
- Last Handshake 3-10 Minuten
- Verbindung besteht, aber kein Traffic
- Normal bei inaktiven Geräten

**○ Offline (Grau):**
- Last Handshake > 10 Minuten
- Peer hat VPN getrennt
- Gerät ausgeschaltet oder WLAN verloren

**Endpoint:**
- Echte IP-Adresse des Clients (hinter NAT)
- Ändert sich bei Standortwechsel (z.B. Home → Office)
- Port ist zufällig (NAT-Port)

**Last Handshake:**
- Wann war letzte Kommunikation
- WireGuard sendet regelmäßig Keepalive (alle 25s)
- < 1 Minute = Definitiv aktiv
- 1-3 Minuten = Wahrscheinlich aktiv
- > 3 Minuten = Idle oder offline

### Tab: Traffic

**Traffic-Diagramme:**

```
┌──────────────────────────────────────────────────────────────┐
│ Traffic Statistics                                           │
├──────────────────────────────────────────────────────────────┤
│ Bandwidth (Last 24h)                                         │
│ ┌────────────────────────────────────────────────────────┐  │
│ │ 10 MB/s ┤              ╱╲                               │  │
│ │         │             ╱  ╲                              │  │
│ │  5 MB/s ┤   ╱╲      ╱    ╲      ╱╲                     │  │
│ │         │  ╱  ╲    ╱      ╲    ╱  ╲                    │  │
│ │  0 MB/s ┴─────────────────────────────────────────     │  │
│ │         0h    6h    12h   18h   24h                    │  │
│ └────────────────────────────────────────────────────────┘  │
│                                                              │
│ Total Data Transfer (Last 30 Days)                          │
│ ┌────────────────────────────────────────────────────────┐  │
│ │ Day      RX       TX       Total                       │  │
│ ├──────────────────────────────────────────────────────┤  │
│ │ Oct 24   1.2 GB   0.8 GB   2.0 GB                     │  │
│ │ Oct 23   0.9 GB   0.5 GB   1.4 GB                     │  │
│ │ Oct 22   1.5 GB   1.1 GB   2.6 GB                     │  │
│ │ ...                                                    │  │
│ └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
```

**Nutzung:**
- Erkennen von Traffic-Mustern
- Identifizieren von Heavy-Users
- Capacity-Planning

**Typische Werte:**
- **Office-Arbeit**: 0.5-2 GB/Tag
- **Video-Konferenzen**: 2-5 GB/Tag
- **Streaming**: 5-20 GB/Tag
- **Torrents**: 50+ GB/Tag (gegen Policy?)

### Tab: Configuration

Zeigt die Peer-Konfiguration (wie oben bei "Download .conf").

**Aktionen:**
- **Re-download**: Config erneut herunterladen
- **QR Code**: Erneut QR Code generieren
- **Reset Keys**: Neue Keys generieren (alte Config ungültig!)

### Tab: Activity Log

```
┌──────────────────────────────────────────────────────────────┐
│ Activity Log                                                 │
├──────────────────────────────────────────────────────────────┤
│ 2025-10-24 16:45:22 [INFO] Peer disconnected                │
│ 2025-10-24 14:32:15 [INFO] Peer connected from 78.54.123.45 │
│ 2025-10-24 14:30:10 [INFO] Peer added to interface wg0      │
│ 2025-10-23 18:12:05 [INFO] Peer disconnected                │
│ 2025-10-23 08:45:33 [INFO] Peer connected from 78.54.123.45 │
└──────────────────────────────────────────────────────────────┘
```

**Was wird geloggt?**
- Peer hinzugefügt/gelöscht
- Verbindungen (Connect/Disconnect)
- IP-Änderungen (Roaming)
- Konfiguration geändert
- Fehler (z.B. Auth failed)

**Tipp:** Nutzen Sie dies für Troubleshooting oder Compliance (Wer hat wann verbunden?).

---

## Peer bearbeiten

### Was kann geändert werden?

**Änderbar:**
- ✅ Name
- ✅ Description
- ✅ User Assignment
- ✅ Allowed IPs
- ✅ Keepalive
- ✅ Expiry Date
- ✅ Enabled/Disabled Status

**NICHT änderbar (nach Erstellung):**
- ❌ VPN IP-Adresse (löschen und neu erstellen)
- ❌ Public/Private Keys (Reset Keys = neue Config)
- ❌ Interface (Peer verschieben = löschen und neu erstellen)

### Schritt-für-Schritt

1. Peers → [Peer wählen]
2. Klicken Sie **"Edit"** Button
3. Ändern Sie gewünschte Felder
4. **"Save Changes"**

**Achtung:** Wenn Sie "Allowed IPs" ändern:
- Peer muss Config neu herunterladen
- Alte Config funktioniert nicht mehr richtig
- Benachrichtigen Sie Benutzer!

---

## Peer temporär deaktivieren

**Wann?**
- Benutzer im Urlaub
- Temporärer Zugang sperren (Security-Incident)
- Gestohlenes Gerät
- Mitarbeiter ausgeschieden (dauerhaft: löschen)

**Wie?**
1. Peers → [Peer wählen]
2. Toggle **"Enabled"** auf "Disabled"
3. Bestätigen

**Was passiert?**
- Peer wird aus WireGuard-Config entfernt
- Bestehende Verbindungen werden getrennt
- Neue Verbindungen werden abgelehnt
- Peer bleibt in Liste (kann reaktiviert werden)

**Reaktivieren:**
- Toggle zurück auf "Enabled"
- Peer kann sofort wieder verbinden

---

## Peer löschen

**Achtung:** Unwiderruflich! Config wird ungültig!

**Wann?**
- Mitarbeiter dauerhaft ausgeschieden
- Gerät entsorgt/ersetzt
- Test-Peer nicht mehr benötigt

**Wie?**
1. Peers → [Peer wählen]
2. Klicken Sie **"Delete"** Button (rot)
3. Bestätigen: Peer-Name eingeben

**Was passiert?**
- Peer wird aus WireGuard-Config entfernt
- VPN-IP wird freigegeben (kann neu vergeben werden)
- Alle Traffic-Statistiken gelöscht
- Config-Datei funktioniert nicht mehr

**Tipp:** Vor Löschen: Traffic-Statistiken exportieren (für Compliance/Archiv).

---

## Bulk-Operationen

### Mehrere Peers auf einmal erstellen

**Nützlich für:**
- Neue Abteilung (20 Mitarbeiter)
- Schulung (30 Teilnehmer)
- Event (100 Gäste)

**Wie?**
1. Peers → **"Bulk Create"** Button
2. CSV-Datei hochladen oder Liste eingeben

**CSV-Format:**
```csv
name,description,user_email,allowed_ips
laptop-max-mustermann,Max's Laptop,max@example.com,0.0.0.0/0
iphone-sarah-schmidt,Sarah's iPhone,sarah@example.com,0.0.0.0/0
macbook-tom-weber,Tom's MacBook,tom@example.com,0.0.0.0/0
```

3. **"Import & Create"**
4. Privycs erstellt alle Peers
5. Download ZIP mit allen Configs

### Mehrere Peers löschen

1. Peers → Checkboxen aktivieren bei Peers
2. **"Actions"** → "Delete Selected"
3. Bestätigen

**Achtung:** Alle ausgewählten Peers werden gelöscht!

---

## Mobile Geräte verbinden (iOS/Android)

### iPhone/iPad

**App:** WireGuard (App Store, kostenlos)

**Methode 1: QR Code (einfach)**
1. WireGuard App öffnen
2. "+" → "Create from QR code"
3. QR Code scannen (in Privycs angezeigt)
4. Tunnel-Name: "Company VPN"
5. "Add Tunnel"
6. Toggle auf "On"

**Methode 2: Manuelle Eingabe**
1. WireGuard App → "+" → "Add Empty Tunnel"
2. Name: "Company VPN"
3. Konfiguration aus Privycs kopieren und einfügen
4. "Save"
5. Toggle auf "On"

**VPN testen:**
- Safari öffnen → whatismyip.com
- IP sollte VPN-Server-IP sein
- Wenn eigene IP: VPN nicht aktiv

**Tipp:** "On Demand" aktivieren:
- Settings → VPN → WireGuard
- "Connect On Demand" → On
- VPN verbindet automatisch bei WLAN/Cellular

### Android

**App:** WireGuard (Play Store, kostenlos)

**Gleicher Prozess wie iOS:**
1. App öffnen
2. "+" → "Scan from QR code"
3. QR Code scannen
4. Tunnel-Name eingeben
5. Toggle auf "On"

**Always-On VPN (Android 8+):**
- Settings → Network & Internet → VPN
- WireGuard → Zahnrad-Icon
- "Always-on VPN" aktivieren
- "Block connections without VPN" aktivieren (für max. Sicherheit)

---

## Laptop/Desktop verbinden

### Windows

**Voraussetzung:** Windows 10/11

**Installation:**
1. WireGuard für Windows herunterladen: https://www.wireguard.com/install/
2. Installer ausführen
3. WireGuard öffnen
4. "Add Tunnel" → "Add from file"
5. `.conf` Datei auswählen (aus Privycs heruntergeladen)
6. "Activate" klicken

**Auto-Start:**
- Rechtsklick auf Tunnel
- "Edit Tunnel" → "Block untunneled traffic" aktivieren (empfohlen)
- Rechtsklick → "Toggle on reboot" (VPN startet automatisch)

### macOS

**Voraussetzung:** macOS 10.14+

**Installation:**
1. WireGuard aus App Store installieren
2. App öffnen
3. "Import from File"
4. `.conf` Datei auswählen
5. "Allow" (bei Systemfrage)
6. Toggle auf "On"

**Menü-Bar Icon:**
- WireGuard erscheint in Menü-Leiste
- Klick → Quick On/Off Toggle

### Linux

**Ubuntu/Debian:**
```bash
# WireGuard installieren
sudo apt update
sudo apt install wireguard

# Config-Datei hochladen (z.B. via SCP)
scp laptop-max.conf user@laptop:/tmp/

# Config installieren
sudo cp /tmp/laptop-max.conf /etc/wireguard/wg0.conf
sudo chmod 600 /etc/wireguard/wg0.conf

# VPN starten
sudo wg-quick up wg0

# Auto-Start aktivieren
sudo systemctl enable wg-quick@wg0

# Status prüfen
sudo wg show
```

**Arch Linux:**
```bash
sudo pacman -S wireguard-tools
# Rest wie oben
```

**Fedora/RHEL:**
```bash
sudo dnf install wireguard-tools
# Rest wie oben
```

---

## Troubleshooting

### Problem: Peer verbindet nicht

**Checkliste:**

**1. Interface läuft?**
- Interfaces → [Interface prüfen] → Status muss "● Up" sein

**2. Richtige Endpoint-Adresse?**
- In Peer-Config muss richtige Server-IP/DNS stehen
- `Endpoint = vpn.example.com:51820` (nicht 192.168.x.x)

**3. Firewall blockiert?**
- Server-Firewall: Port 51820 UDP offen?
- Client-Firewall: Ausgehend UDP erlaubt?
- Router: NAT-Traversal funktioniert?

**4. DNS-Problem?**
- Test: `ping vpn.example.com` (auf Client)
- Wenn nicht auflöst: DNS-Problem

**5. Keys korrekt?**
- Public Keys müssen übereinstimmen
- Bei Zweifel: Peer löschen und neu erstellen

### Problem: VPN verbindet, aber kein Internet

**Ursache 1: Allowed IPs falsch**
```
Lösung:
Peers → [Peer] → Edit
Allowed IPs: 0.0.0.0/0, ::/0 (für Full-Tunnel)
```

**Ursache 2: NAT nicht aktiviert (Interface)**
```
Lösung:
Interfaces → [Interface] → Config
Enable MASQUERADE: Aktivieren
```

**Ursache 3: DNS nicht gesetzt**
```
Lösung:
Peers → [Peer] → Edit
DNS: 1.1.1.1, 1.0.0.1 hinzufügen (in Client-Config)
```

### Problem: Peer connected, aber sehr langsam

**Mögliche Ursachen:**

**1. Server überlastet**
- Dashboard → System Health prüfen
- CPU > 80%? → Stärkerer Server oder Load-Balancing

**2. MTU-Problem**
```
Lösung:
Interface → Edit → MTU auf 1380 setzen (statt 1420)
Peers neu verbinden
```

**3. Routing-Loops**
- Prüfen Sie Split-Tunnel Allowed IPs
- Vermeiden Sie überlappende Bereiche

**4. Internet-Verbindung des Servers langsam**
- Test: Speedtest auf Server-CLI
- Wenn < 100 Mbps: Upgrade oder anderen Server

---

## Best Practices

### 1. Naming Convention

**Empfohlenes Schema:**
```
[device]-[firstname]-[lastname]

Beispiele:
laptop-max-mustermann
iphone-sarah-schmidt
macbook-tom-weber
ipad-lisa-mueller
```

**Für Site-to-Site:**
```
site-[location]

Beispiele:
site-berlin
site-munich
site-aws-frankfurt
```

### 2. User Assignment

Immer Benutzer zuweisen für:
- Audit-Trail (Wer hat wann verbunden?)
- Compliance (DSGVO: Wer greift auf Daten zu?)
- Schnelles Finden (Alle Peers von Max zeigen)
- Automatisches Cleanup (User gelöscht → Peers löschen)

### 3. Beschreibungen nutzen

**Gut:**
```
Name: laptop-max-mustermann
Description: Max Mustermann's ThinkPad X1 Carbon (9th Gen), 
             Seriennr: 1234ABCD, purchased 2023-05
```

**Schlecht:**
```
Name: laptop-01
Description: -
```

In 6 Monaten wissen Sie nicht mehr, wem "laptop-01" gehört.

### 4. Expiry für temporäre Peers

**Immer Expiry setzen für:**
- Praktikanten: Datum = Ende Praktikum
- Gäste: Datum = Ende Besuch
- Test-Accounts: Datum = In 7 Tagen
- Fremddienstleister: Datum = Projektende

**Vorteil:**
- Automatisches Cleanup
- Keine "toten" Peers
- Sicherheit (vergessene Accounts werden deaktiviert)

### 5. Regelmäßiges Audit

**Monatlich prüfen:**
```
- Welche Peers sind > 30 Tage offline? → Löschen
- Welche Peers haben > 100 GB Traffic? → Prüfen (gegen Policy?)
- Welche User haben > 5 Peers? → Aufräumen (alte Geräte)
- Gibt es Peers ohne User Assignment? → Zuweisen oder löschen
```

### 6. PSK für alle Peers

**Immer Pre-Shared Key aktivieren:**
- Zusätzliche Sicherheit
- Post-Quantum resistent
- Kein Performance-Impact
- Kein Nachteil

**Tipp:** Bulk-Enable für bestehende Peers:
1. Peers → Select All
2. Actions → "Enable PSK"
3. Alle Peers bekommen PSK

**Achtung:** Benutzer müssen Config neu herunterladen!

---

**Nächster Schritt:** Lesen Sie "05_ROUTING.md" um zu lernen, wie Sie Netzwerk-Routing einrichten.

**Version:** 1.0
**Stand:** Oktober 2025
