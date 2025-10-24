# Dashboard verstehen

## Was ist das Dashboard?

Das Dashboard ist Ihre zentrale Kommandozentrale für Privycs. Es zeigt Ihnen auf einen Blick:

- **System Health**: Ist alles ok oder gibt es Probleme?
- **Statistiken**: Wie viele Server, Clients, wie viel Traffic?
- **Echtzeit-Daten**: Live-Updates alle 30 Sekunden
- **Aktuelle Warnungen**: Sicherheitsbedrohungen der letzten Stunden

**Wo finde ich das?** Klicken Sie in der linken Seitenleiste auf "Dashboard" (Haus-Symbol) oder gehen Sie zu `/dashboard`

**Warum ist das wichtig?** Das Dashboard ist wie ein Auto-Armaturenbrett - ein Blick zeigt Ihnen, ob Sie weiterfahren können oder ob Sie anhalten und nachschauen müssen.

---

## Dashboard-Layout

```
┌────────────────────────────────────────────────────────────┐
│ Enterprise VPN Dashboard                    ● Live  [↻]    │
│ Real-time monitoring and management                        │
├────────────────────────────────────────────────────────────┤
│                                                            │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐ │
│  │ Servers  │  │ Bandwidth│  │  System  │  │ Security │ │
│  │    3     │  │  45 MB/s │  │  Health  │  │  2 Bans  │ │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘ │
│                                                            │
│  ┌──────────────────────────────────────────────────────┐ │
│  │        Bandwidth Traffic (Last 24h)                  │ │
│  │  [Live-Diagramm mit Traffic RX/TX]                   │ │
│  └──────────────────────────────────────────────────────┘ │
│                                                            │
│  ┌──────────────────────────────────────────────────────┐ │
│  │        Recent Security Alerts                        │ │
│  │  [Liste der letzten Alerts]                          │ │
│  └──────────────────────────────────────────────────────┘ │
│                                                            │
└────────────────────────────────────────────────────────────┘
```

---

## Die vier Haupt-Statistik-Karten

### 1. Servers (Blau)

```
┌─────────────────────────┐
│ 🖥️ Servers              │
│                         │
│       3                 │
│                         │
│ ↑ +1 this week         │
└─────────────────────────┘
```

**Was zeigt die Karte?**
- **Große Zahl (3)**: Anzahl verbundener Server/Agents
- **Trend (↑ +1)**: Veränderung zur Vorwoche
- **Farbe**: Blauer Gradient

**Was bedeutet das?**
- **3 Server**: Sie haben 3 Linux-Server mit Privycs-Agent verbunden
- **↑ +1**: Diese Woche ein Server dazugekommen
- **↓ -1**: Diese Woche ein Server entfernt oder offline

**Warum ist das wichtig?**
Wenn die Anzahl plötzlich sinkt, ist ein Server offline gegangen. Prüfen Sie dann:
→ Servers (Seitenleiste) → Status der Server checken

**Farbbedeutung:**
- **Blau**: Neutral, normale Information
- **Trend Grün**: Positive Entwicklung (mehr Server)
- **Trend Rot**: Negative Entwicklung (weniger Server)

---

### 2. Bandwidth (Grün)

```
┌─────────────────────────┐
│ 📊 Bandwidth            │
│                         │
│  ↓ RX        ↑ TX      │
│  22.5 MB/s   22.5 MB/s │
│                         │
│ ↑ +12% usage           │
└─────────────────────────┘
```

**Was zeigt die Karte?**
- **RX (Receive/Download)**: Daten, die vom Internet zum VPN kommen
- **TX (Transmit/Upload)**: Daten, die vom VPN ins Internet gehen
- **Trend**: Veränderung der Bandbreiten-Nutzung

**Was bedeuten die Werte?**
- **22.5 MB/s RX**: Pro Sekunde werden 22.5 Megabytes heruntergeladen
- **22.5 MB/s TX**: Pro Sekunde werden 22.5 Megabytes hochgeladen
- **+12% usage**: 12% mehr Traffic als in der Vorwoche

**Typische Werte:**
- **Wenig Traffic**: 1-10 MB/s (normale Büro-Nutzung)
- **Mittlerer Traffic**: 10-50 MB/s (mehrere aktive Benutzer)
- **Hoher Traffic**: 50-500 MB/s (Video-Konferenzen, Downloads)
- **Sehr hoher Traffic**: 500+ MB/s (Daten-Backups, Server-Replikation)

**Warum ist das wichtig?**
- **Plötzlich hoher Traffic**: Eventuell ungewöhnliche Aktivität → prüfen
- **Kein Traffic**: Keine Clients verbunden oder Problem
- **Ungleiche RX/TX**: Normal bei Web-Browsing (mehr Download als Upload)

**Tipp:** Klicken Sie auf die Karte für detaillierte Bandwidth-Statistiken pro Server und Interface.

---

### 3. System Health (Orange/Gelb)

```
┌─────────────────────────┐
│ ⚡ System Health        │
│                         │
│ ✓ CPU: 35%             │
│ ✓ RAM: 8.9%            │
│ ✓ Disk: 45%            │
│ ⚠ Uptime: 2d           │
│ ✓ Services: All OK     │
│                         │
│ 4/5 checks passed      │
└─────────────────────────┘
```

**Was zeigt die Karte?**

System Health ist ein Gesundheitscheck Ihres gesamten VPN-Systems. Es zeigt 5 wichtige Kriterien:

#### 1. CPU Usage (CPU-Auslastung)

**Was ist das?** Wie viel Prozessor-Power wird gerade benutzt.

**Bewertung:**
- ✅ **Grün (0-70%)**: Alles ok, genug Rechenleistung frei
- ⚠️ **Gelb (70-85%)**: Erhöhte Last, System unter Belastung
- ⚠️ **Orange (85-95%)**: Hohe Last, Performance-Einbußen möglich
- ❌ **Rot (95-100%)**: Kritisch, System überlastet

**Beispiel:**
```
✓ CPU: 35%  ← Grün, alles ok
```

**Was tun bei Rot?**
1. Zu viele Clients verbunden? → Peers prüfen
2. Angriff im Gange? → Security/Alerts prüfen
3. Server zu klein? → Mehr RAM/CPU notwendig

#### 2. RAM Usage (Arbeitsspeicher-Auslastung)

**Was ist das?** Wie viel Arbeitsspeicher wird benutzt.

**Bewertung:**
- ✅ **Grün (0-70%)**: Ausreichend RAM verfügbar
- ⚠️ **Gelb (70-85%)**: RAM wird knapp
- ⚠️ **Orange (85-95%)**: Sehr wenig RAM frei
- ❌ **Rot (95-100%)**: Kritisch, System kann abstürzen

**Beispiel:**
```
✓ RAM: 8.9%  ← Grün, nur 8.9% von 16GB benutzt
```

**Was tun bei Rot?**
1. Server neustarten (kurzfristig)
2. Mehr RAM installieren (langfristig)
3. Weniger Dienste auf dem Server laufen lassen

#### 3. Disk Usage (Festplatten-Auslastung)

**Was ist das?** Wie voll ist die Festplatte.

**Bewertung:**
- ✅ **Grün (0-70%)**: Genug Speicherplatz
- ⚠️ **Gelb (70-85%)**: Speicherplatz wird knapp
- ⚠️ **Orange (85-95%)**: Kritisch, bald voll
- ❌ **Rot (95-100%)**: Festplatte fast voll, System kann hängen

**Beispiel:**
```
✓ Disk: 45%  ← Grün, noch 55% frei
```

**Was tun bei Rot?**
1. Alte Log-Dateien löschen
2. Nicht benötigte Dateien entfernen
3. Größere Festplatte installieren

#### 4. Uptime (Betriebszeit)

**Was ist das?** Wie lange läuft der Server ohne Neustart.

**Bewertung:**
- ⚠️ **Gelb (< 7 Tage)**: Kürzlich neugestartet (nicht unbedingt schlecht)
- ✅ **Grün (7-90 Tage)**: Stabil, läuft gut
- ⚠️ **Orange (> 90 Tage)**: Sehr lange ohne Neustart (Updates installieren!)

**Beispiel:**
```
⚠ Uptime: 2d  ← Gelb, vor 2 Tagen neugestartet
✓ Uptime: 45d ← Grün, läuft seit 45 Tagen stabil
```

**Warum ist das wichtig?**
- **Sehr kurz (Minuten/Stunden)**: Server ist gerade abgestürzt oder wurde neugestartet
- **Sehr lang (> 3 Monate)**: Kernel-Updates wurden nicht eingespielt (Sicherheitsrisiko!)

**Tipp:** Planen Sie alle 1-3 Monate einen Wartungs-Neustart für Updates.

#### 5. Services (Dienste-Status)

**Was ist das?** Laufen alle wichtigen VPN-Dienste?

**Bewertung:**
- ✅ **Grün (All OK)**: WireGuard, CrowdSec, Suricata laufen
- ❌ **Rot (Service Down)**: Mindestens ein Dienst ist offline

**Beispiel:**
```
✓ Services: All OK  ← Alle Dienste laufen
❌ Services: WireGuard Down  ← WireGuard ist offline!
```

**Was tun bei Rot?**
1. Servers → [Server auswählen] → Overview → Service-Status prüfen
2. Server neu starten (Button "Restart Services")
3. Bei anhaltenden Problemen: Server-Logs prüfen

**Gesamtbewertung:**

Am unteren Rand der Karte sehen Sie:
```
4/5 checks passed  ← 4 von 5 Checks sind grün
```

**Bedeutung:**
- **5/5**: Perfekt, alles grün ✅
- **4/5**: Ein Problem, schauen Sie nach welches ⚠️
- **3/5 oder weniger**: Mehrere Probleme, dringend prüfen ❌

---

### 4. Security (Lila/Violett)

```
┌─────────────────────────┐
│ 🛡️ Security            │
│                         │
│ Active Bans: 2         │
│ Alerts (1h): 5         │
│                         │
│ ↑ +2 bans today        │
└─────────────────────────┘
```

**Was zeigt die Karte?**
- **Active Bans**: Anzahl aktuell blockierter IP-Adressen
- **Alerts (1h)**: Sicherheits-Alerts der letzten Stunde
- **Trend**: Veränderung der Sicherheits-Lage

**Was bedeutet das?**
- **2 Active Bans**: 2 IP-Adressen werden gerade blockiert (z.B. nach Login-Versuchen)
- **5 Alerts**: In der letzten Stunde gab es 5 Sicherheitswarnungen
- **↑ +2 bans today**: Heute 2 neue IPs blockiert

**Farbbedeutung:**
- **Lila/Violett**: Sicherheits-relevante Information
- **Trend Grün**: Mehr Bans = mehr Schutz (positiv in diesem Kontext)
- **Trend Rot**: Weniger Bans = weniger Angriffe (ebenfalls positiv)

**Warum ist das wichtig?**

**Normale Situation:**
```
Active Bans: 0-10
Alerts (1h): 0-5
```
→ Normales Internet-Hintergrundrauschen, einzelne Port-Scans

**Erhöhte Aktivität:**
```
Active Bans: 10-50
Alerts (1h): 5-20
```
→ Leichter Angriff oder automatisierte Scans, CrowdSec arbeitet

**Angriff im Gange:**
```
Active Bans: 50+
Alerts (1h): 20+
```
→ Größerer Angriff, prüfen Sie:
1. Security (Seitenleiste) → Top Attackers
2. Alerts (Seitenleiste) → Filter nach letzter Stunde
3. Eventuell Geo-Blocking aktivieren

**Tipp:** Klicken Sie auf die Karte, um direkt zur Security-Übersicht zu springen.

---

## Live-Status Indikator

Oben rechts im Dashboard-Header sehen Sie:

```
● Live   [↻]
```

### Live-Punkt (●)

**Grün pulsierend:**
- WebSocket-Verbindung aktiv
- Sie erhalten Echtzeit-Updates
- Daten werden automatisch aktualisiert

**Rot:**
- WebSocket-Verbindung unterbrochen
- Keine Echtzeit-Updates
- Sie sehen möglicherweise veraltete Daten

**Was tun bei Rot?**
1. Warten Sie 10 Sekunden (Reconnect-Versuch läuft automatisch)
2. Wenn weiterhin rot: Seite neu laden (F5)
3. Wenn immer noch rot: Backend-Server prüfen

### Refresh-Button (↻)

**Was macht der Button?**
Lädt alle Dashboard-Daten manuell neu.

**Wann nutzen?**
- Nach großen Änderungen (Server hinzugefügt, Interface gelöscht)
- Wenn Daten veraltet erscheinen
- Nach längerer Inaktivität

**Tipp:** Normalerweise nicht nötig, da Live-Updates automatisch kommen.

**Während Refresh:**
- Button zeigt rotierenden Pfeil (Animation)
- Button ist ausgegraut (disabled)
- Nach 2-5 Sekunden: Neue Daten geladen

---

## Bandwidth Traffic Diagramm

Unterhalb der 4 Statistik-Karten sehen Sie ein großes Live-Diagramm:

```
┌────────────────────────────────────────────────────────────┐
│ Bandwidth Traffic (Last 24h)                              │
├────────────────────────────────────────────────────────────┤
│                                                            │
│ 100 MB/s ┤                        ╱╲                      │
│          │                       ╱  ╲        ╱╲           │
│  50 MB/s ┤         ╱╲          ╱    ╲      ╱  ╲          │
│          │        ╱  ╲        ╱      ╲    ╱    ╲         │
│   0 MB/s ┴────────────────────────────────────────────    │
│          0h      6h      12h     18h     24h              │
│                                                            │
│  ─── RX (Download)   ─── TX (Upload)                     │
└────────────────────────────────────────────────────────────┘
```

### Was zeigt das Diagramm?

**Zeitraum:** Letzte 24 Stunden (von jetzt zurückgerechnet)
**X-Achse (horizontal):** Zeit (0h = jetzt, 24h = vor 24 Stunden)
**Y-Achse (vertikal):** Bandbreite in MB/s (Megabytes pro Sekunde)

**Zwei Linien:**
- **Blaue Linie**: RX (Receive/Download) - Daten zum VPN
- **Grüne Linie**: TX (Transmit/Upload) - Daten vom VPN

### Typische Muster erkennen

#### Muster 1: Büro-Arbeitszeit

```
MB/s
100 ┤
    │              ╱───────╲
 50 ┤            ╱           ╲
    │         ╱                 ╲
  0 ┴────────────────────────────
    8h      12h      18h     22h

    Niedrig → Hoch → Niedrig
```

**Bedeutung:**
- **Morgens (8h)**: Traffic steigt (Mitarbeiter starten Arbeit)
- **Mittags (12h-14h)**: Hoch (volle Auslastung)
- **Abends (18h+)**: Sinkt (Feierabend)
- **Nachts**: Minimal (nur automatische Backups)

**Das ist normal für:** Firmen-VPN mit Standard-Arbeitszeiten

#### Muster 2: Gleichbleibend hoch

```
MB/s
100 ┤ ─────────────────────────
    │
 50 ┤
    │
  0 ┴────────────────────────────
    0h      6h      12h     18h
```

**Bedeutung:**
- Konstant hoher Traffic 24/7
- Server-zu-Server Verbindung
- Backup-Jobs
- Daten-Replikation

**Das ist normal für:** Site-to-Site VPN zwischen Rechenzentren

#### Muster 3: Spitzen und Täler

```
MB/s
100 ┤  ╱╲    ╱╲       ╱╲
    │ ╱  ╲  ╱  ╲     ╱  ╲
 50 ┤╱    ╲╱    ╲   ╱    ╲
    │              ╲╱
  0 ┴────────────────────────────
```

**Bedeutung:**
- Unregelmäßige Nutzung
- Mehrere Benutzer mit unterschiedlichen Arbeitszeiten
- Gelegentliche große Downloads/Uploads

**Das ist normal für:** VPN mit internationalen Benutzern oder Home-Office

#### Muster 4: Plötzliche Spitze

```
MB/s
100 ┤           ┃
    │           ┃
 50 ┤           ┃
    │ ──────────┃──────────
  0 ┴────────────────────────────
```

**Bedeutung:**
- Großer Download/Upload
- Backup-Job
- Daten-Synchronisation

**Was tun?**
1. Prüfen: Servers → [Server wählen] → Monitoring → Bandwidth Details
2. Nachsehen: Welcher Peer/Client verursacht Traffic?
3. Wenn unbekannt: Security/Alerts prüfen

**Achtung:** Wenn Spitze sehr hoch und unerwartet:
→ Könnte Daten-Exfiltration sein (Angreifer lädt Daten herunter)
→ Security Center und Alerts prüfen!

### Wie lese ich das Diagramm?

**Beispiel-Szenario:**

Sie sehen aktuell:
```
RX: 45 MB/s (blau)
TX: 15 MB/s (grün)
```

**Was bedeutet das?**
- **RX höher als TX**: Benutzer laden mehr herunter als hoch (normal beim Surfen, Video-Streaming)
- **45 MB/s RX**: Zum Beispiel 3 Benutzer schauen je ein HD-Video (15 MB/s pro Stream)
- **15 MB/s TX**: E-Mails senden, kleine Uploads

**RX und TX etwa gleich:**
```
RX: 50 MB/s
TX: 48 MB/s
```
→ Video-Konferenz, Screen-Sharing, oder Server-zu-Server Sync

**TX höher als RX:**
```
RX: 10 MB/s
TX: 50 MB/s
```
→ Jemand lädt große Dateien hoch (Cloud-Backup, File-Upload)

### Interaktivität

**Hover (Maus drüber):**
- Tooltip erscheint mit exakten Werten für den Zeitpunkt
- Zeigt RX und TX separat an

**Zoom (geplant):**
- Klicken und Ziehen für Zoom in Zeitbereich
- Doppelklick für Zoom reset

**Tipp:** Wenn Sie nur einen bestimmten Server sehen möchten:
→ Servers → [Server wählen] → Monitoring → Dort gibt's Server-spezifisches Bandwidth-Diagramm

---

## Recent Security Alerts (Letzte Sicherheitswarnungen)

Unterhalb des Bandwidth-Diagramms sehen Sie eine Tabelle mit den letzten Security Alerts:

```
┌────────────────────────────────────────────────────────────┐
│ Recent Security Alerts (Last 1 Hour)                      │
├────────────────────────────────────────────────────────────┤
│ Time     | Source IP       | Type          | Severity    │
├──────────┼─────────────────┼───────────────┼─────────────┤
│ 14:32:15 | 185.220.101.23  | SSH Bruteforce| High        │
│ 14:28:42 | 45.142.212.61   | Port Scan     | Medium      │
│ 14:15:09 | 198.98.51.189   | HTTP Attack   | High        │
│ 14:05:33 | 192.241.234.167 | DNS Amplif.   | Critical    │
│ 13:58:21 | 104.244.78.53   | DDoS Attempt  | Critical    │
└────────────────────────────────────────────────────────────┘
```

### Was zeigt die Tabelle?

**Spalten:**
1. **Time**: Wann wurde der Angriff erkannt (HH:MM:SS)
2. **Source IP**: Von welcher IP-Adresse kam der Angriff
3. **Type**: Art des Angriffs
4. **Severity**: Schweregrad (Critical, High, Medium, Low)

### Severity-Stufen verstehen

**Critical (Kritisch) - Rot:**
```
❌ Critical
```
- **DDoS-Angriff**: Versuch, Server lahmzulegen
- **Exploit-Versuch**: Bekannte Sicherheitslücke wird ausgenutzt
- **SQL Injection**: Datenbank-Angriff
- **Remote Code Execution**: Versuch, Code auszuführen

**Was tun?** Sofort prüfen:
1. Alerts → Details ansehen
2. Security → Ist IP geblockt?
3. Server-Logs prüfen

**High (Hoch) - Orange:**
```
⚠️ High
```
- **SSH Bruteforce**: Viele Login-Versuche
- **HTTP Attack**: Web-Server Angriff
- **Directory Traversal**: Versuch, Dateien zu lesen

**Was tun?** Zeitnah prüfen (innerhalb 1 Stunde)

**Medium (Mittel) - Gelb:**
```
⚠ Medium
```
- **Port Scan**: Jemand sucht offene Ports
- **Suspicious Traffic**: Ungewöhnlicher Netzwerk-Traffic
- **Failed Login**: Einzelne fehlgeschlagene Logins

**Was tun?** Bei Gelegenheit prüfen (Ende des Tages)

**Low (Niedrig) - Blau:**
```
ℹ️ Low
```
- **Informational Alerts**: Normale Netzwerk-Aktivität
- **Harmless Scans**: Standard Internet-Background-Noise

**Was tun?** Kann ignoriert werden (wird trotzdem geloggt)

### Alert-Typen verstehen

**SSH Bruteforce:**
```
Jemand versucht sich per SSH anzumelden mit vielen Passwörtern
```
**Warum passiert das?** Automatisierte Bots scannen das Internet nach SSH-Zugängen
**Ist das gefährlich?** Nein, solange:
- Sie starke Passwörter haben
- CrowdSec blockt nach 3-5 Versuchen
- Idealerweise: SSH Key statt Passwort

**Port Scan:**
```
Jemand prüft, welche Ports offen sind
```
**Warum passiert das?** Reconnaissance = Vorbereitung für Angriff
**Ist das gefährlich?** Nein, aber:
- Zeigt Interesse an Ihrem Server
- Eventuell folgt tatsächlicher Angriff
- CrowdSec blockt aggressive Scans automatisch

**HTTP Attack:**
```
Angriff auf Web-Server (Apache, Nginx)
```
**Häufige Typen:**
- SQL Injection: `admin' OR '1'='1`
- XSS: `<script>alert('XSS')</script>`
- Path Traversal: `../../etc/passwd`

**Ist das gefährlich?** Kommt drauf an:
- Wenn Sie einen Web-Server betreiben: Ja, prüfen
- Wenn nicht: Harmlos, Angreifer findet nichts

**DDoS Attempt:**
```
Distributed Denial of Service - Versuch Server lahmzulegen
```
**Wie funktioniert das?** Viele Anfragen gleichzeitig → Server überlastet
**Ist das gefährlich?** Ja, kann sein:
- Kleiner DDoS: CrowdSec blockt automatisch
- Großer DDoS: Eventuell externe DDoS-Protection nötig

**DNS Amplification:**
```
Missbrauch Ihres DNS-Servers für DDoS-Angriff gegen andere
```
**Wie funktioniert das?** Angreifer fälscht Source-IP, nutzt Ihren DNS zur Verstärkung
**Ist das gefährlich?** Ja:
- Sie werden Mittäter in DDoS-Angriff
- Ihre IP kann auf Blacklists landen
- DNS-Server sollte nur für autorisierte Clients antworten

### Wie reagiere ich auf Alerts?

**Schritt-für-Schritt:**

**1. Alert-Details ansehen**
- Klicken Sie auf den Alert in der Tabelle
- Oder: Alerts (Seitenleiste) → Alert suchen → Details

**2. Ist die IP bereits geblockt?**
- Security → Blocklists → IP suchen
- Wenn JA: Gut, CrowdSec hat reagiert
- Wenn NEIN: Manuell blockieren

**3. Ist es ein einzelner Vorfall oder Serie?**
- Alerts → Nach Source IP filtern
- Wenn Serie: Eventuell gezielte Angriffe
- Wenn einzeln: Wahrscheinlich automatisierter Scan

**4. Kommt der Angriff aus einem Land?**
- Security → Countries Tab
- Wenn viele Angriffe aus einem Land: Geo-Blocking erwägen

**5. Sind mehrere Server betroffen?**
- Alerts → Nach Agent/Server filtern
- Wenn nur einer: Lokales Problem
- Wenn alle: Größerer Angriff

**Tipp:** Die meisten Alerts sind "Internet-Hintergrundrauschen" - automatisierte Scans, die ständig laufen. CrowdSec blockt diese automatisch. Sie müssen nur bei Critical/High Alerts aktiv werden.

---

## Dashboard-Aktualisierung

### Automatische Aktualisierung

**Wie oft?**
- **Live-Daten (WebSocket)**: Sofort bei Änderung
- **Statistiken**: Alle 30 Sekunden
- **Diagramme**: Alle 60 Sekunden
- **Alerts**: Alle 30 Sekunden

**Was wird aktualisiert?**
- Server-Anzahl und Status
- Bandwidth RX/TX in Echtzeit
- System Health Checks
- Security Metrics
- Recent Alerts Liste

### Manuelle Aktualisierung

**Refresh-Button (oben rechts):**
```
[↻] Refresh
```

**Tastatur-Shortcut:**
```
F5  = Komplettes Dashboard neu laden
```

**Wann manuell aktualisieren?**
- Nach großen Änderungen (Server hinzugefügt/entfernt)
- Wenn Live-Indikator rot ist
- Wenn Daten inkonsistent erscheinen
- Nach längerem Tab-Wechsel im Browser

---

## Dashboard-Responsiveness (Mobile/Tablet)

Das Dashboard ist responsive und passt sich verschiedenen Bildschirmgrößen an:

### Desktop (> 1280px)
```
4 Karten nebeneinander
Breites Diagramm
Tabelle mit allen Spalten
```

### Tablet (768px - 1280px)
```
2 Karten pro Reihe
Diagramm etwas schmaler
Tabelle scrollbar horizontal
```

### Mobile (< 768px)
```
1 Karte pro Reihe (vertikal gestapelt)
Diagramm optimiert für Touch
Tabelle vereinfacht (weniger Spalten)
```

**Tipp:** Für optimale Übersicht nutzen Sie einen Desktop-Browser mit mindestens 1920x1080 Auflösung.

---

## Häufige Fragen zum Dashboard

### Warum sehe ich keine Daten?

**Mögliche Ursachen:**

**1. Noch kein Server verbunden**
```
Servers: 0
Bandwidth: 0 MB/s
System Health: No data
```
→ Lösung: Servers → Add Server → Ersten Server hinzufügen

**2. WebSocket-Verbindung unterbrochen**
```
● Live = Rot
```
→ Lösung: Seite neu laden (F5)

**3. Server offline**
```
Servers: 3 → 0 (plötzlich)
```
→ Lösung: Servers → Server-Status prüfen → Server neu starten

**4. Browser-Cache veraltet**
```
Daten scheinen veraltet/eingefroren
```
→ Lösung: Hard Refresh (Ctrl+F5 oder Cmd+Shift+R)

### Warum ist meine Bandwidth so hoch?

**Normale Gründe:**
- Viele Benutzer gleichzeitig verbunden
- Video-Konferenzen (Zoom, Teams, etc.)
- Cloud-Backups laufen
- Große Downloads/Uploads

**Ungewöhnliche Gründe:**
- Peer nutzt VPN für Torrents (gegen Policy?)
- Kompromittiertes Gerät lädt Daten hoch
- DDoS-Angriff verursacht Traffic

**Was tun?**
1. Servers → [Server wählen] → Monitoring → Bandwidth Details
2. Schauen: Welcher Peer verursacht Traffic?
3. Peers → [Peer wählen] → Traffic Statistics
4. Bei Verdacht: Peer temporär deaktivieren

### Warum ist System Health rot?

**Häufigste Ursachen:**

**1. CPU bei 100%**
→ Zu viele Clients oder Angriff
→ Lösung: Server-Ressourcen erhöhen oder Clients verteilen

**2. RAM bei 95%+**
→ Server zu klein dimensioniert
→ Lösung: Mehr RAM installieren

**3. Disk bei 98%+**
→ Festplatte voll
→ Lösung: Logs rotieren, alte Dateien löschen

**4. Service Down**
→ WireGuard oder CrowdSec crashed
→ Lösung: Service neu starten

**5. Uptime sehr kurz**
→ Server gerade abgestürzt
→ Lösung: Logs prüfen, Grund finden

### Wie viele Security Alerts sind normal?

**Normal (keine Sorge):**
```
Active Bans: 0-20
Alerts (1h): 0-10
Severity: Meist Low/Medium
```

**Erhöht (beobachten):**
```
Active Bans: 20-100
Alerts (1h): 10-50
Severity: Mix aus allen
```

**Angriff (handeln):**
```
Active Bans: 100+
Alerts (1h): 50+
Severity: Viele High/Critical
```

**Tipp:** Ein Server, der im Internet steht, wird IMMER gescannt und angegriffen. Das ist normal. CrowdSec schützt Sie automatisch. Sie müssen nur bei ungewöhnlich vielen Critical Alerts aktiv werden.

---

## Dashboard Best Practices

### 1. Dashboard als Monitoring-Screen

**Setup:**
- Großer Monitor (2. Bildschirm)
- Browser im Fullscreen-Modus (F11)
- Dashboard im Auto-Refresh (Live-Updates)

**Nutzen:**
- Ständiger Überblick über VPN-Status
- Sofortige Erkennung von Problemen
- Perfekt für NOC (Network Operations Center)

### 2. Regelmäßige Checks

**Morgens (Arbeitsbeginn):**
- System Health: Alles grün?
- Server-Count: Alle online?
- Alerts: Neue Critical Alerts über Nacht?

**Mittags (Mittagspause):**
- Bandwidth: Traffic-Spitzen erkennbar?
- Security: Ungewöhnliche Aktivität?

**Abends (Feierabend):**
- Alerts durchsehen
- Auffällige Patterns dokumentieren

### 3. Alert-Triage

**Priorität 1 (sofort):**
- Critical Alerts
- System Health rot
- Server offline

**Priorität 2 (innerhalb 1h):**
- High Alerts
- System Health orange
- Ungewöhnlich hohe Bandwidth

**Priorität 3 (bei Gelegenheit):**
- Medium Alerts
- Neue Bans durchsehen

**Priorität 4 (optional):**
- Low Alerts
- Statistik-Trends analysieren

### 4. Dokumentation

**Führen Sie ein Log-Buch:**
```
Datum | Zeit  | Event | Aktion | Resultat
------|-------|-------|--------|----------
24.10 | 14:30 | CPU   | Server| Resolved
      |       | 95%   | neu-  |
      |       |       | start |
```

**Warum?**
- Muster erkennen
- Wiederkehrende Probleme identifizieren
- Kapazitätsplanung
- Compliance/Audit

---

**Nächster Schritt:** Lesen Sie "02_SERVERS.md" um zu lernen, wie Sie Server hinzufügen und verwalten.

**Version:** 1.0
**Stand:** Oktober 2025
