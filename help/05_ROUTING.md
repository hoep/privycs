# Netzwerk-Routing verstehen und einrichten

## Was ist das Routing-System?

Das Privycs Routing-System ist ein intelligentes 4-Ebenen-System, das automatisch Netzwerk-Routen zwischen Ihren Servern verwaltet.

**Das Problem ohne Routing:**
Sie haben Server in München, Berlin und Hamburg. Ohne Routing können die Netzwerke nicht miteinander kommunizieren. Sie müssen manuell auf jedem Server Routen konfigurieren.

**Die Lösung mit Privycs Routing:**
Sie definieren Netzwerke, erstellen Templates, gruppieren Server und weisen zu - Privycs konfiguriert automatisch alle Routen auf allen Servern.

**Wo finde ich das?** Klicken Sie in der Seitenleiste auf "Connectivity" (Pfeile-Symbol)

---

## Die 4 Ebenen des Routing-Systems

```
Ebene 1: Networks (Netzwerk-Definitionen)
         ↓
Ebene 2: Route Templates (Routing-Vorlagen)
         ↓
Ebene 3: Agent Groups (Server-Gruppen)
         ↓
Ebene 4: Assignments (Template → Gruppe Zuweisung)
```

### Ebene 1: Networks (Netzwerke definieren)

**Was sind Networks?**
Ein logisches Netzwerk mit Namen, CIDR, Typ und Standort.

**Beispiel:**
```
Name: Office Munich
CIDR: 192.168.1.0/24
Type: office
Location: Munich, Germany
```

**Warum ist das wichtig?**
Statt überall "192.168.1.0/24" zu schreiben, sagen Sie einfach "Office Munich". Wenn sich die IP ändert, ändern Sie sie nur an einer Stelle.

### Ebene 2: Route Templates (Routing-Regeln definieren)

**Was sind Templates?**
Eine Vorlage, die definiert: "Netzwerk A soll Netzwerk B erreichen können".

**Beispiel:**
```
Template: "Office-to-Office Connectivity"
Source Networks: Office Munich, Office Berlin
Destination Networks: Office Munich, Office Berlin
Metric: 100
```

**Bedeutung:** München kann Berlin erreichen, Berlin kann München erreichen.

### Ebene 3: Agent Groups (Server gruppieren)

**Was sind Groups?**
Eine Sammlung von Servern (Agents), die gleich konfiguriert werden sollen.

**Beispiel:**
```
Group: "Germany Offices"
Members: vpn-munich-01, vpn-berlin-01, vpn-hamburg-01
```

**Warum Gruppen?**
Statt 3x das gleiche Template zu zuweisen, weisen Sie es einmal der Gruppe zu.

### Ebene 4: Assignments (Alles zusammenführen)

**Was sind Assignments?**
Die Zuweisung eines Templates an eine Gruppe.

**Beispiel:**
```
Assignment:
Template: "Office-to-Office Connectivity"
→ Assigned to Group: "Germany Offices"

Resultat:
Alle Server in "Germany Offices" bekommen automatisch Routen zu allen Office-Netzwerken
```

---

## Praktisches Beispiel: Standort-Vernetzung

**Szenario:**
Sie haben 3 Büros:
- München: 192.168.1.0/24
- Berlin: 192.168.2.0/24
- Hamburg: 192.168.3.0/24

Alle Büros sollen miteinander kommunizieren können.

### Schritt 1: Networks erstellen

1. Klicken Sie: **Connectivity → Networks → Add Network**

**Network 1:**
```
Network Name: Office Munich
CIDR: 192.168.1.0/24
Type: office
Location: Munich, Germany
Status: Active
```

**Network 2:**
```
Network Name: Office Berlin
CIDR: 192.168.2.0/24
Type: office
Location: Berlin, Germany
Status: Active
```

**Network 3:**
```
Network Name: Office Hamburg
CIDR: 192.168.3.0/24
Type: office
Location: Hamburg, Germany
Status: Active
```

**Ergebnis:** 3 Netzwerke definiert

### Schritt 2: Route Template erstellen

2. Klicken Sie: **Connectivity → Route Templates → Add Template**

```
Template Name: Inter-Office Routing
Description: All offices can reach each other

Source Networks:
[✓] Office Munich
[✓] Office Berlin
[✓] Office Hamburg

Destination Networks:
[✓] Office Munich
[✓] Office Berlin
[✓] Office Hamburg

Gateway Type: Direct
Metric: 100
Enabled: Yes
```

**Was bedeutet das?**
- Jedes Office (Source) kann jedes Office (Destination) erreichen
- Direct Gateway = Direkte Verbindung (kein Zwischenhop)
- Metric 100 = Priorität (niedrigere Zahl = bevorzugt)

### Schritt 3: Agent Group erstellen

3. Klicken Sie: **Connectivity → Agent Groups → Add Group**

```
Group Name: German Offices
Description: All office gateway servers in Germany

Members:
[✓] vpn-gateway-munich-01
[✓] vpn-gateway-berlin-01
[✓] vpn-gateway-hamburg-01
```

### Schritt 4: Assignment erstellen

4. Klicken Sie: **Connectivity → Assignments → Add Assignment**

```
Select Template: Inter-Office Routing
Select Agent Group: German Offices

Priority: 100
Auto-Sync: Enabled
```

5. Klicken Sie: **Create & Deploy**

**Was passiert jetzt?**

```
[Privycs] Deploying routing configuration...
[1/3] Syncing to vpn-gateway-munich-01...    ✓
[2/3] Syncing to vpn-gateway-berlin-01...    ✓
[3/3] Syncing to vpn-gateway-hamburg-01...   ✓

✅ Routes deployed successfully!

Added routes:
- Munich → Berlin (192.168.2.0/24)
- Munich → Hamburg (192.168.3.0/24)
- Berlin → Munich (192.168.1.0/24)
- Berlin → Hamburg (192.168.3.0/24)
- Hamburg → Munich (192.168.1.0/24)
- Hamburg → Berlin (192.168.2.0/24)
```

**Testen:**

Von München aus:
```bash
ping 192.168.2.1  # Berlin Gateway - sollte funktionieren
ping 192.168.3.1  # Hamburg Gateway - sollte funktionieren
```

---

## Connectivity Navigation

```
Connectivity
────────────────────────────────────────
Networks | Route Templates | Agent Groups | Assignments
```

### Tab: Networks

**Liste aller definierten Netzwerke:**

```
┌──────────────────────────────────────────────────────────────┐
│ Networks                                      [Add Network]  │
├──────────────────────────────────────────────────────────────┤
│ Name           CIDR            Type      Location    Status  │
├──────────────────────────────────────────────────────────────┤
│ Office Munich  192.168.1.0/24  office    Munich      ● Active│
│ Office Berlin  192.168.2.0/24  office    Berlin      ● Active│
│ VPN Clients    10.8.0.0/24     vpn       Virtual     ● Active│
│ DMZ Network    172.16.0.0/24   dmz       Datacenter  ○ Disabled│
└──────────────────────────────────────────────────────────────┘
```

**Netzwerk-Typen:**
- **office**: Büro-Netzwerk
- **vpn**: VPN-Client-Netz
- **datacenter**: Rechenzentrum
- **dmz**: DMZ (demilitarized zone)
- **cloud**: Cloud-Netzwerk (AWS, Azure)
- **custom**: Benutzerdefiniert

**Aktionen:**
- **Add**: Neues Netzwerk hinzufügen
- **Edit**: Netzwerk bearbeiten (Name, CIDR, etc.)
- **Disable/Enable**: Netzwerk deaktivieren (Routen werden entfernt)
- **Delete**: Netzwerk löschen (nur wenn nicht in Templates verwendet)

### Tab: Route Templates

**Liste aller Routing-Vorlagen:**

```
┌──────────────────────────────────────────────────────────────┐
│ Route Templates                           [Add Template]     │
├──────────────────────────────────────────────────────────────┤
│ Name                  Sources  Dest  Groups  Status          │
├──────────────────────────────────────────────────────────────┤
│ Inter-Office Routing  3        3     1       ● Active (3/3)  │
│ VPN-to-Office         1        3     1       ● Active (1/1)  │
│ Default Internet      1        1     2       ○ Disabled      │
└──────────────────────────────────────────────────────────────┘
```

**Spalten-Erklärung:**
- **Sources**: Anzahl Source-Netzwerke
- **Dest**: Anzahl Destination-Netzwerke
- **Groups**: An wie viele Gruppen zugewiesen
- **Status**: Active (X/Y) = X von Y Servern erfolgreich synced

**Template-Details:**

Klicken Sie auf Template-Name:

```
┌────────────────────────────────────────┐
│ Template: Inter-Office Routing         │
├────────────────────────────────────────┤
│ Source Networks:                       │
│ • Office Munich (192.168.1.0/24)       │
│ • Office Berlin (192.168.2.0/24)       │
│ • Office Hamburg (192.168.3.0/24)      │
│                                        │
│ Destination Networks:                  │
│ • Office Munich (192.168.1.0/24)       │
│ • Office Berlin (192.168.2.0/24)       │
│ • Office Hamburg (192.168.3.0/24)      │
│                                        │
│ Gateway: Direct                        │
│ Metric: 100                            │
│                                        │
│ Assigned to Groups:                    │
│ • German Offices (3 agents)            │
│                                        │
│ Sync Status:                           │
│ ✓ vpn-gateway-munich-01: Synced       │
│ ✓ vpn-gateway-berlin-01: Synced       │
│ ✓ vpn-gateway-hamburg-01: Synced      │
└────────────────────────────────────────┘
```

### Tab: Agent Groups

**Liste aller Server-Gruppen:**

```
┌──────────────────────────────────────────────────────────────┐
│ Agent Groups                              [Add Group]        │
├──────────────────────────────────────────────────────────────┤
│ Name              Members  Templates  Status                │
├──────────────────────────────────────────────────────────────┤
│ German Offices    3        1          ● All Online          │
│ Cloud Gateways    2        2          ⚠️ 1 Offline          │
│ DMZ Firewalls     1        3          ● All Online          │
└──────────────────────────────────────────────────────────────┘
```

**Group-Details:**

```
┌────────────────────────────────────────┐
│ Group: German Offices                  │
├────────────────────────────────────────┤
│ Members:                               │
│ ● vpn-gateway-munich-01 (Online)       │
│ ● vpn-gateway-berlin-01 (Online)       │
│ ● vpn-gateway-hamburg-01 (Online)      │
│                                        │
│ Assigned Templates:                    │
│ • Inter-Office Routing                 │
│                                        │
│ [Add Member] [Remove Member]           │
└────────────────────────────────────────┘
```

**Member hinzufügen:**
1. Gruppe öffnen → **Add Member**
2. Server auswählen → **Add**
3. Auto-Sync deployed Template automatisch auf neuen Server

### Tab: Assignments

**Zuweisungen von Templates zu Gruppen:**

```
┌──────────────────────────────────────────────────────────────┐
│ Route Assignments                         [Add Assignment]   │
├──────────────────────────────────────────────────────────────┤
│ Template              Group          Priority  Status        │
├──────────────────────────────────────────────────────────────┤
│ Inter-Office Routing  German Offices  100      ● Synced (3/3)│
│ VPN-to-Office         VPN Gateways    200      ● Synced (1/1)│
│ Default Internet      All Servers     300      ⚠️ Partial(2/3)│
└──────────────────────────────────────────────────────────────┘
```

**Priority:**
- Niedrigere Zahl = Höhere Priorität
- Bei Konflikten gewinnt niedrigere Zahl
- Standard: 100

**Status:**
- **● Synced (X/X)**: Alle Server erfolgreich konfiguriert
- **⚠️ Partial (X/Y)**: Nur X von Y Servern synced
- **❌ Failed**: Sync fehlgeschlagen
- **○ Disabled**: Assignment deaktiviert

---

## Routing-Status überprüfen

### Global Routing Status

**Connectivity → Dashboard (geplantes Feature):**

```
┌────────────────────────────────────────┐
│ Routing Overview                       │
├────────────────────────────────────────┤
│ Networks:        12 active             │
│ Templates:       5 active              │
│ Groups:          3 groups              │
│ Assignments:     6 active              │
│                                        │
│ Sync Status:                           │
│ ✓ All synced:    8 agents              │
│ ⚠️ Partial:      1 agent               │
│ ❌ Failed:       0 agents               │
└────────────────────────────────────────┘
```

### Pro-Server Routing Status

**Servers → [Server] → Routing Tab:**

```
┌────────────────────────────────────────┐
│ Routing Configuration (vpn-munich-01)  │
├────────────────────────────────────────┤
│ Active Routes: 12                      │
│ Last Sync: 2 minutes ago               │
│ Sync Status: ✓ Success                 │
│                                        │
│ Route Table:                           │
│ Destination        Gateway    Metric   │
│ 192.168.2.0/24     10.100.0.2  100     │
│ 192.168.3.0/24     10.100.0.3  100     │
│ 10.8.0.0/24        wg0         10      │
│ ...                                    │
│                                        │
│ [Force Resync] [View Full Table]      │
└────────────────────────────────────────┘
```

**Force Resync:**
- Bei: Routing funktioniert nicht
- Löscht alle Routen und deployed neu
- Dauert 10-30 Sekunden

---

## Erweiterte Routing-Szenarien

### Szenario 1: Hub-and-Spoke

**Aufbau:**
- Zentrale (Hub): Hauptsitz München
- Spokes: Filialen Berlin, Hamburg, Frankfurt

**Anforderung:**
- Alle Filialen können Hauptsitz erreichen
- Filialen können NICHT untereinander kommunizieren

**Konfiguration:**

**Networks:**
```
Hub: Office Munich (192.168.1.0/24)
Spoke 1: Office Berlin (192.168.2.0/24)
Spoke 2: Office Hamburg (192.168.3.0/24)
Spoke 3: Office Frankfurt (192.168.4.0/24)
```

**Template 1: Spokes to Hub**
```
Name: Spoke-to-Hub
Source Networks: Berlin, Hamburg, Frankfurt
Destination Networks: Munich
```

**Template 2: Hub to Spokes**
```
Name: Hub-to-Spoke
Source Networks: Munich
Destination Networks: Berlin, Hamburg, Frankfurt
```

**Resultat:**
- Berlin → München: ✓
- München → Berlin: ✓
- Berlin → Hamburg: ✗ (kein direkter Weg)

### Szenario 2: Full Mesh

**Aufbau:**
Alle Standorte können alle anderen erreichen.

**Template:**
```
Name: Full-Mesh Connectivity
Source Networks: ALL (Munich, Berlin, Hamburg, Frankfurt)
Destination Networks: ALL (Munich, Berlin, Hamburg, Frankfurt)
```

**Resultat:**
Jeder kann jeden erreichen (12 Routen bei 4 Standorten).

### Szenario 3: Segmentierung (Security)

**Anforderung:**
- Produktions-Netzwerke getrennt von Entwicklung
- Management-Netzwerk kann alles erreichen

**Networks:**
```
Production: 10.10.0.0/16
Development: 10.20.0.0/16
Management: 10.99.0.0/24
```

**Template 1: Management Access**
```
Source: Management
Destination: Production, Development
→ Admins können alles erreichen
```

**Template 2: Production Isolation**
```
Source: Production
Destination: NUR Production
→ Prod kann nur Prod erreichen
```

**Template 3: Dev Isolation**
```
Source: Development
Destination: NUR Development
→ Dev kann nur Dev erreichen
```

---

## Häufige Probleme

### Problem: Routing funktioniert nicht

**Symptome:**
- Ping zu anderem Netzwerk geht nicht
- `ping 192.168.2.1` → "Destination Host Unreachable"

**Debugging:**

**Schritt 1: Route auf Server vorhanden?**
```bash
# Auf Server via SSH
ip route show

# Sollte zeigen:
192.168.2.0/24 via 10.100.0.2 dev wg1
```

**Wenn Route fehlt:**
- Connectivity → Assignments → Force Resync

**Schritt 2: Gateway erreichbar?**
```bash
ping 10.100.0.2  # Gateway-IP

# Wenn nicht erreichbar:
# Problem ist VPN-Verbindung, nicht Routing
```

**Schritt 3: Firewall blockiert?**
```bash
# Firewall-Status prüfen
sudo iptables -L FORWARD -v -n

# Sollte ACCEPT haben für:
# Source: 192.168.1.0/24
# Destination: 192.168.2.0/24
```

**Wenn blockiert:**
- Servers → [Server] → Config → Firewall
- Regel hinzufügen: FORWARD von 192.168.1.0/24 zu 192.168.2.0/24 ACCEPT

### Problem: Teilweise funktioniert Routing

**Symptom:**
- München → Berlin: ✓ funktioniert
- Berlin → München: ✗ funktioniert nicht

**Ursache:**
Routing ist nicht symmetrisch konfiguriert.

**Lösung:**
Template muss BEIDE Richtungen haben:
```
Source: Munich, Berlin
Destination: Munich, Berlin
```

NICHT nur:
```
Source: Munich
Destination: Berlin
```

### Problem: Route-Konflikte

**Symptom:**
Logs zeigen "Route already exists" oder "Conflict detected"

**Ursache:**
Zwei Templates versuchen, gleiche Route zu setzen.

**Beispiel:**
```
Template 1: Munich → Berlin via Gateway A
Template 2: Munich → Berlin via Gateway B
```

**Lösung:**
- Nutzen Sie Priority (Metric)
- Template 1: Metric 100 (bevorzugt)
- Template 2: Metric 200 (Backup)

---

## Best Practices

### 1. Aussagekräftige Namen

**Gut:**
```
Network: Office-Munich-LAN
Template: Inter-Office-Full-Mesh
Group: Germany-Office-Gateways
```

**Schlecht:**
```
Network: Net1
Template: Template-A
Group: Group1
```

### 2. Netzwerke logisch gruppieren

**Nach Funktion:**
- Alle Office-Netzwerke: `office-*`
- Alle VPN-Netze: `vpn-*`
- Alle Cloud-Netze: `cloud-*`

**Nach Standort:**
- `munich-*`
- `berlin-*`
- `aws-eu-central-*`

### 3. Templates klein halten

**Besser:**
```
Template 1: Office-to-Office (nur Büros)
Template 2: VPN-to-Office (nur VPN-Clients)
Template 3: DMZ-Rules (nur DMZ)
```

**Schlechter:**
```
Template 1: Everything-to-Everything (100 Netzwerke)
```

**Warum?**
- Einfacher zu debuggen
- Flexibler bei Änderungen
- Übersichtlicher

### 4. Gruppen nach Rolle

**Empfohlen:**
```
Group: Office-Gateways (alle Office-Standorte)
Group: VPN-Servers (alle VPN-Server)
Group: Security-Appliances (Firewalls, IDS)
```

**Vorteil:**
Neue Server zu Gruppe hinzufügen → Routing automatisch konfiguriert

### 5. Metric sinnvoll nutzen

**Beispiel: Redundanz**
```
Template: Primary-Route
Metric: 100

Template: Backup-Route
Metric: 200
```

**Resultat:**
- Normalerweise: Primary Route
- Bei Ausfall: Automatisch Backup Route

### 6. Dokumentation

**Pro Template dokumentieren:**
```
Template: Inter-Office Routing
Zweck: Verbindet alle deutschen Büros miteinander
Erstellt: 2025-10-01
Netzwerke: Munich (192.168.1.0/24), Berlin (192.168.2.0/24)
Notizen: Full-Mesh, alle können alle erreichen
         Bei Problemen: Max Mustermann (max@example.com)
```

---

**Nächster Schritt:** Lesen Sie "06_SECURITY.md" um zu lernen, wie Sie Sicherheit überwachen.

**Version:** 1.0
**Stand:** Oktober 2025
