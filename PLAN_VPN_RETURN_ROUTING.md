# Implementation Plan: Automatisches VPN Return Routing

## Problem Statement

OpenVPN-Clients (z.B. Alice-iPhone mit IP 10.100.120.1) können Netzwerke hinter dem Server nicht erreichen, weil die Hosts in diesen Netzwerken keine Route zurück zum VPN-Subnetz (10.100.120.0/24) haben.

## Aktuelle Netzwerk-Topologie

```
                    ┌─────────────────────────────────────┐
                    │     Privycs Server (10.100.10.150)  │
                    │                                     │
  Internet ◄────────┤ eth0: 203.0.113.7                   │
                    │                                     │
  Local LAN ◄───────┤ eth1: 10.100.10.150/24              │
  (10.100.10.0/24)  │                                     │
                    │ tun0: 10.100.120.254/24 (OpenVPN)   │────► OpenVPN Clients
                    │                                     │      (Alice-iPhone: 10.100.120.1)
                    │ wgMobile1: 10.100.110.254/24        │────► WireGuard Mobile
                    │                                     │
                    │ wgRouter1: 10.100.111.254/24        │────► Remote Sites
                    │   → 10.10.x.x, 10.20.x.x, etc.      │      (via Site-to-Site WG)
                    └─────────────────────────────────────┘
```

## Szenarien für Return-Routing

### Szenario 1: Direkt verbundene Netzwerke (eth1 - 10.100.10.0/24)

**Problem**: Hosts auf 10.100.10.0/24 nutzen Gateway 10.100.10.254. Dieses Gateway kennt 10.100.120.0/24 nicht.

**Lösungen**:
- A) Statische Route auf Gateway 10.100.10.254: `10.100.120.0/24 via 10.100.10.150`
- B) Statische Route auf jedem Host (unpraktisch)
- C) Proxy ARP auf dem Server (transparent, aber komplex)

**Agent-Implementierung**:
- Wenn Gateway ein Privycs-managed Router ist → Route per Agent-Command setzen
- Sonst → Route-Anforderung in Dashboard anzeigen (manuell konfigurieren)

### Szenario 2: Netzwerke via WireGuard Site-to-Site (wgRouter1)

**Problem**: Remote Sites (10.10.x.x, 10.20.x.x, etc.) sind via WireGuard verbunden. Die Remote-Router kennen 10.100.120.0/24 nicht.

**Lösungen**:
- A) AllowedIPs des Remote-Peers erweitern um 10.100.120.0/24
- B) Statische Route auf Remote-Router

**Agent-Implementierung**:
- WireGuard AllowedIPs automatisch erweitern wenn VPN-Interface erstellt wird
- Bei Site-to-Site WireGuard: Sync der VPN-Subnetze zu allen Peers

### Szenario 3: Internet-Traffic (eth0)

**Status**: Funktioniert bereits (MASQUERADE für 10.100.120.0/24 → eth0 existiert)

## Implementierungsplan

### Phase 1: Datenmodell-Erweiterung

**Neue Felder in `openvpn_interfaces` / `wireguard_interfaces`:**
```sql
ALTER TABLE openvpn_interfaces ADD COLUMN advertise_to_peers BOOLEAN DEFAULT true;
ALTER TABLE openvpn_interfaces ADD COLUMN return_route_method VARCHAR(20) DEFAULT 'auto';
-- return_route_method: 'auto', 'static', 'nat', 'none'
```

**Neue Tabelle `vpn_route_advertisements`:**
```sql
CREATE TABLE vpn_route_advertisements (
    id SERIAL PRIMARY KEY,
    source_interface_type VARCHAR(20) NOT NULL,  -- 'openvpn', 'wireguard'
    source_interface_id INT NOT NULL,
    advertised_network CIDR NOT NULL,
    target_interface_type VARCHAR(20),           -- NULL = all, or specific
    target_interface_id INT,
    status VARCHAR(20) DEFAULT 'pending',        -- 'pending', 'applied', 'failed'
    created_at TIMESTAMP DEFAULT NOW(),
    applied_at TIMESTAMP
);
```

### Phase 2: Agent-Commands für Routing

**Neuer Command: `configure_return_routes`**
```go
type ConfigureReturnRoutesCommand struct {
    VPNSubnet       string   `json:"vpn_subnet"`        // z.B. "10.100.120.0/24"
    TargetNetworks  []string `json:"target_networks"`   // Wohin der Traffic gehen soll
    Method          string   `json:"method"`            // "wireguard_allowedips", "static_route", "iptables"
    InterfaceName   string   `json:"interface_name"`    // z.B. "wgRouter1"
}
```

**Agent-Implementierung:**
```go
func (w *WebSocketAgent) configureReturnRoutesCommand(args map[string]interface{}) *CommandResult {
    method := args["method"].(string)

    switch method {
    case "wireguard_allowedips":
        // WICHTIG: Bestehende AllowedIPs NICHT überschreiben!
        // 1. Aktuelle AllowedIPs auslesen: wg show <interface> allowed-ips
        // 2. Neue Route hinzufügen (falls nicht schon vorhanden)
        // 3. Kombinierte Liste setzen: wg set <interface> peer <pubkey> allowed-ips <combined>
        return w.addWireGuardAllowedIPs(args)

    case "static_route":
        // ip route add <vpn_subnet> via <gateway>
        // Prüft vorher ob Route existiert, fügt nur hinzu wenn nicht vorhanden
        return w.addStaticRoute(args)

    case "iptables_forward":
        // iptables -A FORWARD -s <vpn_subnet> -o <interface> -j ACCEPT
        // Prüft vorher ob Rule existiert
        return w.addForwardRule(args)
    }
}

// KRITISCH: WireGuard AllowedIPs ADDIEREN, nicht ersetzen!
func (w *WebSocketAgent) addWireGuardAllowedIPs(args map[string]interface{}) *CommandResult {
    interfaceName := args["interface_name"].(string)
    peerPubkey := args["peer_pubkey"].(string)
    newNetwork := args["network"].(string)

    // 1. Aktuelle AllowedIPs auslesen
    output, _ := exec.Command("wg", "show", interfaceName, "allowed-ips").Output()
    currentIPs := parseAllowedIPs(output, peerPubkey)

    // 2. Prüfen ob Netzwerk bereits enthalten
    if contains(currentIPs, newNetwork) {
        return &CommandResult{Success: true, Message: "Network already in AllowedIPs"}
    }

    // 3. Neues Netzwerk hinzufügen
    combinedIPs := append(currentIPs, newNetwork)

    // 4. Kombinierte Liste setzen
    cmd := exec.Command("wg", "set", interfaceName, "peer", peerPubkey,
        "allowed-ips", strings.Join(combinedIPs, ","))
    return execAndReturn(cmd)
}
```

### Phase 3: Automatische Route-Propagation

**Bei OpenVPN Interface Start:**
1. Gateway erkennt alle aktiven WireGuard Site-to-Site Verbindungen
2. Für jeden WireGuard-Peer: Sende Command um AllowedIPs zu erweitern
3. Für direkt verbundene Netze: Prüfe ob Agent auf Gateway läuft → Route setzen

**Bei OpenVPN Interface Stop:**
1. Routes wieder entfernen (Clean-up)

### Phase 4: Dashboard-Integration

**Neue UI-Komponente "Return Route Status":**
- Zeigt alle Netzwerke die der VPN-Client erreichen können sollte
- Status pro Netzwerk: ✓ Routing OK, ⚠ Route fehlt, ✗ Nicht erreichbar
- Button "Auto-Configure" für automatische Konfiguration
- Button "Show Commands" für manuelle Konfiguration

## Implementierungs-Reihenfolge

### Schritt 1: WireGuard AllowedIPs Automation (Höchste Priorität)
- Erweiterung von `websocket_agent_wireguard.go`
- Neuer Command: `wireguard_add_allowed_ips`
- Gateway-Logic: Bei VPN-Start alle WG-Peers updaten

### Schritt 2: Statische Routen für lokale Netze
- Erweiterung von `websocket_agent_commands.go`
- Neuer Command: `add_static_route`
- Gateway: Route-Requirements in DB speichern

### Schritt 3: iptables FORWARD Rules
- Sicherstellen dass FORWARD zwischen tun0 und anderen Interfaces erlaubt ist
- Automatische Rule-Generierung bei Interface-Start

### Schritt 4: Multi-Agent Routing
- Wenn Agent auf Remote-Router läuft: Route-Befehle dorthin senden
- Route-Sync zwischen Agents

## Sofort-Fix (ohne Code-Änderungen)

Für das aktuelle Problem (Alice-iPhone → 10.100.10.0/24):

**Option A: NAT (schnell, aber nicht "sauber")**
```bash
sudo iptables -t nat -A POSTROUTING -s 10.100.120.0/24 -o eth1 -j MASQUERADE
```

**Option B: Statische Route auf Gateway 10.100.10.254**
```bash
# Auf dem Gateway 10.100.10.254 ausführen:
ip route add 10.100.120.0/24 via 10.100.10.150
```

**Option C: WireGuard AllowedIPs erweitern (für WG-verbundene Netze)**
```bash
# Auf Remote-Router: AllowedIPs für den Peer erweitern
wg set wgRouter1 peer <server_pubkey> allowed-ips <existing>,10.100.120.0/24
```

## Sicherheitsmaßnahmen (KRITISCH)

### Bestehende Routen NIEMALS überschreiben

**WireGuard AllowedIPs:**
```bash
# FALSCH - überschreibt alles!
wg set wgRouter1 peer <pubkey> allowed-ips 10.100.120.0/24

# RICHTIG - erst lesen, dann kombinieren
CURRENT=$(wg show wgRouter1 allowed-ips | grep <pubkey> | awk '{print $2}')
wg set wgRouter1 peer <pubkey> allowed-ips ${CURRENT},10.100.120.0/24
```

**Statische Routen:**
```bash
# RICHTIG - prüft vorher
ip route show 10.100.120.0/24 || ip route add 10.100.120.0/24 via 10.100.10.150
```

**iptables Rules:**
```bash
# RICHTIG - prüft vorher ob Rule existiert
iptables -C FORWARD -s 10.100.120.0/24 -o eth1 -j ACCEPT 2>/dev/null || \
iptables -A FORWARD -s 10.100.120.0/24 -o eth1 -j ACCEPT
```

### Rollback-Fähigkeit

- Alle Route-Änderungen in DB protokollieren
- Bei Interface-Stop: Hinzugefügte Routen wieder entfernen
- Keine persistenten Änderungen an `/etc/wireguard/*.conf` ohne explizite Bestätigung

### Validierung vor Änderungen

1. Prüfen ob Ziel-Netzwerk erreichbar ist
2. Prüfen ob Route-Konflikt existiert
3. Dry-run Mode für Tests

## Geschätzter Aufwand

| Phase | Beschreibung | Aufwand |
|-------|--------------|---------|
| 1 | Datenmodell | 2-3h |
| 2 | Agent Commands | 4-6h |
| 3 | Auto-Propagation | 4-6h |
| 4 | Dashboard UI | 4-6h |
| **Total** | | **14-21h** |

## Empfehlung

**Kurzfristig (heute):**
- WireGuard AllowedIPs manuell erweitern für die wichtigsten Site-to-Site Verbindungen
- Statische Route auf LAN-Gateway setzen

**Mittelfristig:**
- Phase 1-2 implementieren (Agent Commands)
- Automatisierung der WireGuard AllowedIPs

**Langfristig:**
- Vollständige Auto-Propagation
- Dashboard-Integration
