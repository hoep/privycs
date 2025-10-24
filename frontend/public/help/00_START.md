# Willkommen bei Privycs 2.0

## Was ist Privycs?

Privycs ist eine professionelle Enterprise VPN Management Plattform, die Ihnen ermöglicht, sichere VPN-Verbindungen zentral zu verwalten und zu überwachen. Mit Privycs können Sie:

- **Mehrere VPN-Server** zentral verwalten (WireGuard, OpenVPN und Multi-Protokoll)
- **VPN-Clients** (Peers) für Ihre Benutzer und Geräte erstellen
- **Netzwerk-Routing** zwischen verschiedenen Standorten einrichten
- **Sicherheitsbedrohungen** in Echtzeit erkennen und abwehren
- **System-Performance** überwachen und optimieren

## Warum ist das wichtig?

In der heutigen vernetzten Welt ist sichere Kommunikation entscheidend. Privycs bietet Ihnen:

- **Zentrale Verwaltung**: Alle VPN-Server und Clients an einem Ort
- **Echtzeit-Überwachung**: Sehen Sie sofort, was in Ihrem Netzwerk passiert
- **Automatisierte Sicherheit**: CrowdSec und Suricata schützen Sie automatisch
- **Professionelle Features**: Enterprise-Grade VPN Management ohne Komplexität

---

## Hauptfunktionen im Überblick

### 1. Dashboard
Ihre zentrale Übersicht über das gesamte System:
- System-Health in Echtzeit
- Anzahl aktiver Server, Interfaces und Peers
- Datenverkehr-Statistiken
- Aktuelle Warnungen und Bedrohungen

**Wo finde ich das?** Klicken Sie in der linken Seitenleiste auf "Dashboard" (Haus-Symbol)

### 2. Server-Verwaltung
Verwalten Sie Ihre VPN-Server (auch "Agents" genannt):
- Server hinzufügen und konfigurieren
- Server-Status in Echtzeit überwachen
- System-Metriken anzeigen (CPU, RAM, Netzwerk)
- Server-Konfiguration anpassen

**Wo finde ich das?** Klicken Sie auf "Servers" (Server-Symbol)

### 3. VPN-Interfaces
WireGuard-Interfaces sind Ihre virtuellen Netzwerk-Adapter:
- Neue VPN-Interfaces erstellen
- Full-Tunnel oder Site-to-Site Verbindungen
- IP-Adressen und DNS konfigurieren
- Interfaces starten/stoppen

**Wo finde ich das?** Klicken Sie auf "Interfaces" (Globus-Symbol)

### 4. VPN-Clients (Peers)
Peers sind die Endgeräte, die sich mit Ihrem VPN verbinden:
- Neue Clients für Benutzer erstellen
- QR-Codes für mobile Geräte generieren
- Client-Verbindungen überwachen
- Traffic-Statistiken pro Client

**Wo finde ich das?** Klicken Sie auf "Peers" (Benutzer-Symbol)

### 5. Connectivity (Routing)
Das intelligente Routing-System mit 4 Ebenen:
- **Networks**: Netzwerk-Definitionen (z.B. "Büro München 192.168.1.0/24")
- **Route Templates**: Routing-Vorlagen (welche Netzwerke miteinander kommunizieren)
- **Agent Groups**: Server gruppieren für einfachere Verwaltung
- **Assignments**: Routing-Vorlagen an Server-Gruppen zuweisen

**Wo finde ich das?** Klicken Sie auf "Connectivity" (Pfeile-Symbol)

### 6. Sicherheit
Überwachen und steuern Sie die Sicherheit Ihres Netzwerks:
- **CrowdSec**: Community-basierte Bedrohungserkennung
- **Suricata IDS**: Intrusion Detection System
- **Active Bans**: Aktuell geblockte IP-Adressen
- **Geo-Blocking**: Länder-basiertes Blockieren

**Wo finde ich das?** Klicken Sie auf "Security" (Schild-Symbol)

### 7. Alerts
Sicherheitswarnungen zentral verwalten:
- CrowdSec Alerts durchsuchen
- Suricata IDS Alarme filtern
- Alert-Details analysieren
- Alert-Historie einsehen

**Wo finde ich das?** Klicken Sie auf "Alerts" (Glocken-Symbol)

### 8. Benutzerverwaltung
Verwalten Sie Administratoren und Benutzer:
- Neue Benutzer anlegen
- Rollen und Berechtigungen zuweisen
- Passwörter zurücksetzen
- OAuth-Login konfigurieren (Google, GitHub, etc.)

**Wo finde ich das?** Klicken Sie auf "Users" (Benutzergruppen-Symbol)

### 9. Access Control
Feinabgestimmte Zugriffskontrolle:
- Welcher Benutzer darf was sehen
- Welcher Benutzer darf was bearbeiten
- Rollenbasierte Zugriffsrechte

**Wo finde ich das?** Klicken Sie auf "Access Control" (Schlüssel-Symbol)

### 10. Einstellungen
System-weite Konfiguration:
- **SSL/TLS**: Zertifikate verwalten
- **System**: Gateway-URL, Ports, etc.
- **OAuth**: Login-Provider einrichten
- **E-Mail**: SMTP für Benachrichtigungen
- **Tools**: Utilities wie IP-Lookup

**Wo finde ich das?** Klicken Sie unten in der Seitenleiste auf "Settings" (Zahnrad-Symbol)

---

## Wie navigiere ich im System?

### Die linke Seitenleiste

Die Seitenleiste ist Ihre Hauptnavigation:

```
┌─────────────────────────┐
│ Privycs                 │  ← Logo und Titel
│ Secure.Private.Simple.  │
├─────────────────────────┤
│ Dashboard         ●     │  ← Startseite (Zahlen zeigen Anzahl)
│ Servers          [3]    │  ← 3 Server verbunden
│ Interfaces       [5]    │  ← 5 Interfaces aktiv
│ Peers            [12]   │  ← 12 Clients verbunden
│ Users            [4]    │  ← 4 Benutzer im System
│ Access Control          │
│ Connectivity            │
│ Security         [2]    │  ← 2 aktive Bans
│ Alerts           [5]    │  ← 5 neue Alerts
│ Analytics               │
│ Documentation           │  ← Diese Hilfe-Dokumente
├─────────────────────────┤
│ Settings                │  ← System-Einstellungen
│ [Avatar] Admin          │  ← Ihr Benutzer-Profil
│ admin@example.com       │
└─────────────────────────┘
```

**Tipp:** Klicken Sie auf das Pfeil-Symbol oben links, um die Seitenleiste zu minimieren und mehr Platz zu haben.

### Tabs und Untertabs

Viele Seiten haben mehrere Tabs:

**Beispiel: Server-Detail-Seite**
```
Server "vpn-gateway-01"
─────────────────────────────────────────
Overview | Config | Routing | Monitoring | Logs

Wenn Sie auf "Config" klicken, sehen Sie weitere Untertabs:
Endpoints | System | Monitoring | VPN | Firewall | Security | Routing | Drift | History
```

### Breadcrumbs (Brotkrümel-Navigation)

Oben auf vielen Seiten sehen Sie den aktuellen Pfad:
```
Servers > vpn-gateway-01 > Config > VPN
```
Klicken Sie auf einen Teil, um zurückzugehen.

---

## Erste Schritte für neue Administratoren

### Schritt 1: Anmelden (Login)

1. Öffnen Sie Privycs in Ihrem Browser (z.B. https://privycs.ihr-unternehmen.de)
2. Geben Sie Ihre E-Mail und Ihr Passwort ein
3. Klicken Sie auf "Sign In"

**Tipp:** Aktivieren Sie "Remember me", damit Sie nicht bei jedem Besuch neu anmelden müssen.

**Achtung:** Nach 5 fehlgeschlagenen Login-Versuchen wird Ihr Account temporär gesperrt.

### Schritt 2: Dashboard verstehen

Nach dem Login landen Sie auf dem Dashboard. Hier sehen Sie:

1. **System Health**: Grüne Häkchen = alles ok, gelbe/rote Ausrufezeichen = Problem
2. **Statistik-Karten**: Zeigen Anzahl Server, Clients, Datenverkehr
3. **Traffic-Diagramm**: Echtzeit-Datenverkehr aller Server
4. **Aktuelle Warnungen**: Sicherheits-Alerts der letzten Stunden

**Warum ist das wichtig?** Das Dashboard ist Ihr "Kontrollturm" - ein Blick zeigt Ihnen, ob alles läuft oder ob Sie aktiv werden müssen.

### Schritt 3: Ersten Server hinzufügen

**Voraussetzung:** Sie benötigen einen Linux-Server (Ubuntu 20.04+, Debian 11+, etc.)

1. Klicken Sie in der Seitenleiste auf "Servers"
2. Klicken Sie auf den blauen Button "Add Server"
3. Geben Sie einen Namen ein (z.B. "vpn-gateway-01")
4. Kopieren Sie das Installation-Script
5. Führen Sie das Script auf Ihrem Linux-Server aus
6. Warten Sie, bis der Server als "Connected" angezeigt wird

**Detaillierte Anleitung:** Siehe Dokument "02_SERVERS.md"

### Schritt 4: Erstes VPN-Interface erstellen

**Voraussetzung:** Mindestens ein Server muss verbunden sein

1. Klicken Sie auf "Interfaces"
2. Klicken Sie auf "Add Interface"
3. Wählen Sie Ihren Server aus
4. Wählen Sie "WireGuard" als Protokoll
5. Geben Sie einen Namen ein (z.B. "client-vpn")
6. Wählen Sie "Full-Tunnel" als Interface-Typ
7. Konfigurieren Sie:
   - **Interface Name**: wg0 (Standard)
   - **Listen Port**: 51820 (Standard)
   - **IP Address**: 10.8.0.1/24 (Standard)
   - **DNS**: 1.1.1.1, 1.0.0.1 (Cloudflare)
8. Klicken Sie auf "Create & Deploy"

**Warum ist das wichtig?** Das Interface ist die "Eingangstür" zu Ihrem VPN. Ohne Interface können keine Clients verbinden.

**Detaillierte Anleitung:** Siehe Dokument "03_VPN_INTERFACES.md"

### Schritt 5: Ersten Client (Peer) erstellen

**Voraussetzung:** Mindestens ein Interface muss existieren

1. Klicken Sie auf "Peers"
2. Klicken Sie auf "Add Peer"
3. Wählen Sie das Interface aus (z.B. "client-vpn")
4. Geben Sie einen Namen ein (z.B. "Laptop-Max-Mustermann")
5. Konfigurieren Sie:
   - **IP Address**: 10.8.0.2/32 (nächste freie IP)
   - **Allowed IPs**: 0.0.0.0/0, ::/0 (alles über VPN routen)
6. Klicken Sie auf "Create"
7. Laden Sie die Konfigurationsdatei herunter oder scannen Sie den QR-Code mit Ihrer WireGuard-App

**Warum ist das wichtig?** Ohne Peer kann sich kein Gerät mit Ihrem VPN verbinden.

**Detaillierte Anleitung:** Siehe Dokument "04_VPN_PEERS.md"

### Schritt 6: Sicherheit überwachen

1. Klicken Sie auf "Security"
2. Sehen Sie sich die verschiedenen Tabs an:
   - **Metrics**: Übersicht über Bans, Agents, Alerts
   - **Blocklists**: Welche IPs sind blockiert
   - **Top Attackers**: Wer versucht am häufigsten anzugreifen
   - **Countries**: Aus welchen Ländern kommen Angriffe
3. Klicken Sie auf "Alerts" für detaillierte Sicherheitswarnungen

**Warum ist das wichtig?** Privycs schützt Sie automatisch, aber Sie sollten wissen, was passiert.

**Detaillierte Anleitung:** Siehe Dokumente "06_SECURITY.md" und "07_ALERTS.md"

---

## Wo finde ich was? - Schnell-Navigation

### "Ich will einen neuen VPN-Server hinzufügen"
→ Servers (Seitenleiste) → Add Server

### "Ich will ein neues VPN-Interface erstellen"
→ Interfaces (Seitenleiste) → Add Interface

### "Ich will einen neuen VPN-Client erstellen"
→ Peers (Seitenleiste) → Add Peer

### "Ich will sehen, ob alle Server online sind"
→ Dashboard (Seitenleiste) → System Health Karte

### "Ich will sehen, wie viel Traffic läuft"
→ Dashboard → Bandwidth Diagramm unten

### "Ich will sehen, welche Angriffe blockiert wurden"
→ Security (Seitenleiste) → Tab "Top Attackers"

### "Ich will alle Sicherheits-Alerts sehen"
→ Alerts (Seitenleiste)

### "Ich will einen neuen Administrator anlegen"
→ Users (Seitenleiste) → Add User

### "Ich will Routing zwischen Standorten einrichten"
→ Connectivity (Seitenleiste) → Networks → Templates → Groups → Assignments

### "Ich will SSL-Zertifikate hochladen"
→ Settings (unten in Seitenleiste) → SSL Configuration

### "Ich will E-Mail-Benachrichtigungen einrichten"
→ Settings → Email & SMTP Configuration

### "Ich will eine IP-Adresse nachschlagen"
→ Settings → Tools → IP Lookup Tool

### "Ich will Server-Logs ansehen"
→ Servers → [Server auswählen] → Logs Tab

### "Ich will sehen, welche Firewall-Regeln aktiv sind"
→ Servers → [Server auswählen] → Config → Firewall

### "Ich will mein eigenes Passwort ändern"
→ Klick auf Ihr Avatar unten in der Seitenleiste → User Settings

---

## Live-Status und Echtzeit-Updates

### Was bedeutet "Live"?

Privycs verwendet WebSocket-Verbindungen für Echtzeit-Updates. Das bedeutet:

- **Server-Status**: Wird automatisch aktualisiert (alle 30 Sekunden)
- **Traffic-Statistiken**: Werden live im Dashboard angezeigt
- **Alerts**: Erscheinen sofort, wenn eine Bedrohung erkannt wird
- **Peer-Verbindungen**: Zeigen sofort, wenn ein Client online/offline geht

### Live-Indikator

Oben rechts auf dem Dashboard sehen Sie:
```
● Live
```

- **Grüner Punkt**: WebSocket-Verbindung aktiv, Sie sehen Echtzeit-Daten
- **Roter Punkt**: Verbindung unterbrochen, Daten werden nicht live aktualisiert

**Tipp:** Wenn der Punkt rot ist, laden Sie die Seite neu (F5).

---

## Häufige Fragen (FAQ)

### Was ist der Unterschied zwischen Server und Agent?

**Antwort:** Das ist das Gleiche. Wir nennen es mal "Server", mal "Agent":
- **Server** = Der physische oder virtuelle Linux-Server
- **Agent** = Die Privycs-Software, die auf dem Server läuft

### Was ist der Unterschied zwischen Interface und Peer?

**Antwort:**
- **Interface** = Der VPN-Server (z.B. wg0), die "Tür" zu Ihrem VPN
- **Peer** = Ein VPN-Client (Laptop, Handy, etc.), der durch die "Tür" kommt

Analogie: Interface = Hotel-Eingang, Peers = Hotelgäste

### Warum sehe ich keine Daten im Dashboard?

**Mögliche Ursachen:**
1. Noch kein Server verbunden → Servers → Add Server
2. WebSocket-Verbindung unterbrochen → Seite neu laden (F5)
3. Server offline → Servers → Server-Status prüfen
4. Noch kein Traffic → Warten Sie, bis Clients verbinden

### Wie viele Server kann ich verbinden?

**Antwort:** Unbegrenzt. Privycs ist für Enterprise-Umgebungen mit hunderten Servern ausgelegt.

### Kann ich mehrere WireGuard-Interfaces auf einem Server haben?

**Antwort:** Ja! Sie können z.B. haben:
- wg0 für Mitarbeiter-VPN (Full-Tunnel)
- wg1 für Site-to-Site VPN (Standort München)
- wg2 für Site-to-Site VPN (Standort Berlin)

### Wie sicher ist Privycs?

**Antwort:** Sehr sicher:
- **WireGuard**: Modernste VPN-Verschlüsselung
- **CrowdSec**: Community-basierte Bedrohungserkennung
- **Suricata IDS**: Intrusion Detection System
- **Auto-Ban**: Automatisches Blockieren von Angreifern
- **TLS**: Alle Verbindungen verschlüsselt
- **RBAC**: Rollenbasierte Zugriffskontrolle

---

## Tastatur-Shortcuts (Empfohlen)

| Shortcut | Funktion |
|----------|----------|
| `F5` | Seite neu laden |
| `Ctrl + K` | Suche öffnen (geplant) |
| `Esc` | Dialog schließen |
| `Ctrl + ,` | Settings öffnen |

**Tipp:** In Tabellen können Sie mit Pfeiltasten navigieren.

---

## Benötigen Sie mehr Hilfe?

### Dokumentations-Struktur

Diese Hilfe-Dokumente sind wie folgt organisiert:

1. **00_START.md** ← Sie sind hier - Übersicht und Einstieg
2. **01_DASHBOARD.md** - Dashboard verstehen und nutzen
3. **02_SERVERS.md** - Server hinzufügen und verwalten
4. **03_VPN_INTERFACES.md** - VPN-Interfaces erstellen
5. **04_VPN_PEERS.md** - VPN-Clients (Peers) verwalten
6. **05_ROUTING.md** - Routing-System (4 Ebenen)
7. **06_SECURITY.md** - Sicherheitsüberwachung
8. **07_ALERTS.md** - Alert-Management
9. **08_USERS.md** - Benutzerverwaltung
10. **09_SETTINGS.md** - System-Einstellungen
11. **10_TROUBLESHOOTING.md** - Problemlösung
12. **11_BEST_PRACTICES.md** - Best Practices

### Support-Kanäle

**Technischer Support:** support@privycs.com
**Community Forum:** https://community.privycs.com (geplant)
**GitHub Issues:** https://github.com/privycs/privycs/issues

---

## Nächste Schritte

**Empfohlene Reihenfolge für neue Administratoren:**

1. ✅ **START.md lesen** - Diese Datei (fertig!)
2. 📊 **DASHBOARD.md lesen** - Dashboard verstehen
3. 🖥️ **SERVERS.md lesen** - Ersten Server hinzufügen
4. 🌐 **VPN_INTERFACES.md lesen** - Erstes Interface erstellen
5. 👥 **VPN_PEERS.md lesen** - Ersten Client erstellen
6. 🔒 **SECURITY.md lesen** - Sicherheit überwachen
7. 🛡️ **BEST_PRACTICES.md lesen** - Empfehlungen befolgen

**Tipp:** Nehmen Sie sich pro Dokument 10-15 Minuten Zeit. Nach ca. 2 Stunden kennen Sie alle wichtigen Funktionen.

---

## Begriffserklärung (Glossar)

| Begriff | Bedeutung |
|---------|-----------|
| **Agent** | Privycs-Software auf einem Server (= Server) |
| **Interface** | WireGuard-Netzwerk-Adapter (z.B. wg0) |
| **Peer** | VPN-Client (Laptop, Handy, etc.) |
| **Full-Tunnel** | Gesamter Internet-Traffic über VPN |
| **Site-to-Site** | VPN zwischen zwei Standorten |
| **CIDR** | IP-Adress-Bereich (z.B. 10.8.0.0/24) |
| **Allowed IPs** | Welche IPs ein Peer erreichen darf |
| **Listen Port** | Port, auf dem VPN lauscht (z.B. 51820) |
| **Public Key** | Öffentlicher WireGuard-Schlüssel |
| **Endpoint** | Server-Adresse + Port (z.B. vpn.firma.de:51820) |
| **Keepalive** | Intervall für Verbindungs-Checks (Sekunden) |
| **CrowdSec** | Community-basierte Bedrohungserkennung |
| **Suricata** | Intrusion Detection System (IDS) |
| **IDS** | Intrusion Detection System = Eindringlingserkennungssystem |
| **IPS** | Intrusion Prevention System = Eindringlingsverhindungssystem |
| **RBAC** | Role-Based Access Control = Rollenbasierte Zugriffskontrolle |
| **SMTP** | E-Mail-Versand-Protokoll |
| **OAuth** | Login mit Google, GitHub, etc. |
| **TLS/SSL** | Verschlüsselungs-Protokoll |

---

**Version:** 1.0
**Stand:** Oktober 2025
**Für:** Privycs 2.0 Enterprise VPN Management Platform

**Copyright © 2025 Privycs. Alle Rechte vorbehalten.**
