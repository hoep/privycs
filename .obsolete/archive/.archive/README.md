# Archivierte Implementierungspläne

Dieses Verzeichnis enthält archivierte Implementierungspläne, die aus verschiedenen Gründen nicht umgesetzt wurden.

---

## IMPLEMENTATION_PLAN_DNS_WEBRTC_PROTECTION.md

**Archiviert am:** 2025-11-09
**Grund:** Feature-Scope passt nicht zur VPN-Server-Architektur

### DNS Leak Protection - Warum entfernt?

**Problem:** DNS Leak Protection macht auf einem VPN-SERVER keinen Sinn.

**Gründe:**
1. **Full Tunnel Clients:** Bei `AllowedIPs = 0.0.0.0/0` geht automatisch aller Traffic (inkl. DNS) durch den VPN-Tunnel. DNS Leak ist unmöglich.

2. **Split Tunnel Clients:** Bei Split-Tunnel-Konfigurationen (`AllowedIPs = 10.0.0.0/8`) ist es **gewollt und sinnvoll**, dass DNS-Anfragen über den lokalen Router gehen:
   - Schnellere DNS-Auflösung (keine VPN-Latency)
   - Lokale Netzwerk-Discovery funktioniert (mDNS)
   - Kein unnötiger VPN-Traffic für öffentliche Domains

3. **Client-Kontrolle:** DNS Leak Protection ist eine **Client-seitige** Funktion (Desktop/Mobile VPN-Apps), nicht Server-seitig.

4. **Falsche iptables Chain:** Der ursprüngliche Plan nutzte die OUTPUT Chain (Traffic vom Server selbst), was den **Privycs Server selbst** lahmgelegt hätte:
   ```bash
   # FALSCH - würde Server blockieren:
   iptables -A OUTPUT ! -o wg0 -p udp --dport 53 -j REJECT

   # Resultat: Server kann keine DNS-Anfragen mehr machen
   # → apt update schlägt fehl
   # → API Calls schlagen fehl
   # → System komplett isoliert
   ```

5. **FORWARD Chain wäre richtig gewesen:** Aber selbst mit FORWARD Chain (für gerouteten Client-Traffic) macht es keinen Sinn, da der Server nicht kontrollieren kann, welche DNS-Server der Client in seiner WireGuard-Config einträgt.

### WebRTC Leak Protection - Warum entfernt?

**Problem:** WebRTC Leak Protection würde zukünftige NAT Hole Punching Features blockieren.

**Gründe:**
1. **STUN/TURN für NAT Hole Punching:** Wir planen, STUN/TURN für Peer-to-Peer WireGuard Connections zu nutzen:
   ```
   Client A (NAT) ←→ STUN Server (Port 3478) ←→ Client B (NAT)
            ↓                                        ↓
      Discover Public IP                    Discover Public IP
            ↓                                        ↓
      ════════════ Direct P2P Connection ═══════════
   ```

2. **Use Cases:**
   - Site-to-Site VPN ohne öffentliche IP
   - Mobile Mesh Networks
   - Bandwidth Optimization (direkter Tunnel statt über zentralen Server)

3. **Blockierte Ports:** WebRTC Leak Protection würde folgende Ports blockieren:
   ```bash
   iptables -A OUTPUT ! -o wg0 -p udp --dport 3478 -j REJECT  # STUN
   iptables -A OUTPUT ! -o wg0 -p udp --dport 5349 -j REJECT  # STUNS
   iptables -A OUTPUT ! -o wg0 -p udp --dport 3479-3481 -j REJECT  # TURN
   ```
   → **Resultat:** NAT Hole Punching unmöglich!

4. **Client-seitige Funktion:** Wie DNS Leak Protection ist auch WebRTC Leak Protection eine **Client-seitige** Browser-Funktion, nicht Server-seitig.

---

## Konsequenzen

### TODOS_WIREGUARD.md Updates:
- ~~Phase 4: DNS Leak Protection~~ (ENTFERNT)
- ~~Phase 13.1: WebRTC Leak Protection~~ (ENTFERNT)
- Phase 13.2 → Phase 13.1 (Traffic Obfuscation)
- Phase 13.3 → Phase 13.2 (Port Forwarding)
- Phase 13.4 → Phase 13.3 (Custom DNS over HTTPS)

### Timeline-Änderungen:
- **Vorher:** 67-81 Tage
- **Nachher:** 61-75 Tage
- **Ersparnis:** 6 Tage (~10 Tasks entfernt)

### Critical Path:
- **Vorher:** 31 Tage (inkl. DNS + WebRTC)
- **Nachher:** 0 Tage (kein kritischer Path mehr)
- **Status:** Alle verbleibenden Features sind HIGH, MEDIUM oder LOW Priority

---

## Lessons Learned

1. **Feature-Scope muss zur Architektur passen:** Client-seitige Features gehören nicht auf den Server.

2. **Technische Machbarkeit ≠ Sinnhaftigkeit:** Nur weil etwas technisch umsetzbar ist, heißt das nicht, dass es Sinn macht.

3. **Zukünftige Features berücksichtigen:** WebRTC Leak Protection hätte NAT Hole Punching blockiert.

4. **VPN-Server vs. VPN-Client unterscheiden:**
   - **Server:** Routing, FORWARD chain, Network Access Control
   - **Client:** OUTPUT chain, DNS Leak Protection, WebRTC Leak Protection

---

## Alternativen / Was wirklich Sinn macht

### Für Privacy-Features auf dem Server:

1. **Network Access Control (NAC) Policies:**
   - User Group-based Access Control
   - FORWARD chain Firewall Rules (richtige Chain für Server!)
   - Zero-Trust Architecture
   - **Status:** Konzept vorhanden in `NETWORK_ACCESS_CONTROL_CONCEPT.md`

2. **Traffic Obfuscation (wg-amnezia):**
   - DPI Evasion
   - Junk Packets
   - Magic Headers
   - **Status:** Phase 13.1 (geplant)

3. **Split Tunneling Management:**
   - IP-based Rules
   - Domain-based Rules
   - Application-based (cgroup v2)
   - **Status:** Phase 11 (geplant)

### Für Privacy-Features beim Client:

1. **Client-Software (separate Applikation):**
   - Desktop/Mobile VPN Apps
   - DNS Leak Protection (OUTPUT chain auf Client)
   - WebRTC Leak Protection (Browser-Integration)
   - Kill Switch (bei VPN Disconnect)

---

**Fazit:** Der archivierte Plan war technisch korrekt implementiert, aber für den falschen Use Case (VPN-Client statt VPN-Server).
