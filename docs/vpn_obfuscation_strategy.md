# VPN-Obfuscation-Strategie

**Stand:** 23. Juni 2026
**Status:** verbindliche Richtungsentscheidung (kein formaler ADR)

## Bedrohungsmodell

Zwei getrennte Hürden, die NICHT verwechselt werden dürfen:

1. **Port-Blocking** — Firewall lässt nur 80/443 (oder kein UDP) durch. Gegenmittel: VPN auf **TCP/443**.
2. **DPI** (Deep Packet Inspection — China-GFW, Iran, Enterprise-NGFW) — erkennt das **Protokoll am Fingerabdruck, unabhängig vom Port**. Gegenmittel: der Traffic muss **uncharakteristisch** werden (Rauschen) oder wie ein **echter Webdienst** aussehen. TCP/443 allein reicht hier nicht.

## Pro Protokoll

| Protokoll | Anti-Zensur-Ansatz | Reichweite |
|-----------|--------------------|------------|
| **AmneziaWG** | **Primär.** Purpose-built WG-Obfuscation (H1-H4, Junk-Pakete) — Traffic wird uncharakteristisch. End-to-end integriert (Server + alle Client-Apps). | Port-Blocking **und** harte DPI (China/Iran). |
| **OpenVPN** | TCP/443 + **tls-crypt** (v1) bzw. **tls-crypt-v2** (per-Client-Key) — versteckt den OpenVPN-Handshake vor **passiver** DPI. | Port-Blocking + Enterprise-/passive DPI. **Nicht** garantiert gegen Active Probing (China). |
| **IPSec/IKEv2** | UDP 500/4500 + IKE-Fragmentation. **Keine** Obfuscation. | Standard-NAT-Traversal + Enterprise-Interop. **Nicht** für restriktive Länder. |

## Entscheidung: auf Cloak (vorerst) verzichten

**Cloak** (cbeuw/Cloak) würde OpenVPN wie einen echten HTTPS-Webserver aussehen lassen (Active-Probing-resistent) — die stärkste OpenVPN-Tarnung.

**Warum wir trotzdem verzichten:**

1. **AmneziaWG deckt den Zensur-Use-Case bereits end-to-end ab.** Cloud-für-OpenVPN wäre ein **überlappender Fallback** für ein Problem, das wir schon gelöst haben.
2. **Server-seitig** wäre Cloak moderat (Go, cross-compiliert nach arm64 problemlos; `ck-server` auf 443 vor OpenVPN, echtes TLS-Cert via Let's Encrypt).
3. **Client-seitig ist es teuer** — jede Plattform müsste `ck-client` lokal laufen lassen und OpenVPN durchtunneln. Desktop/Android machbar, **iOS ist der harte Brocken** (ck-client + OpenVPN im Network-Extension-Sandkasten verketten = signifikanter Aufwand + Risiko).
4. **tls-crypt-v2 ist der billige, hochwertige Gewinn** für OpenVPN: der per-Client-Key steckt in der `.ovpn` — **kein Client-App-Umbau nötig**. Damit ist OpenVPN gegen Port-Blocking + passive DPI gut aufgestellt, ohne Cloak-Investment.

**Revisit-Trigger:** Cloak erst wieder evaluieren, wenn eine **konkrete** Anforderung „OpenVPN muss durch China/Iran-Grade-DPI" auftaucht, die AmneziaWG nachweislich nicht abdeckt.

## Konsequenz / Umsetzung

- **AmneziaWG** bleibt der empfohlene Pfad für restriktive Umgebungen.
- **OpenVPN** bekommt **tls-crypt-v2** als wählbaren TLS-Protection-Mode (None / TLS-Auth / TLS-Crypt / TLS-Crypt-v2) im Create/Edit-Modal; Default tls-crypt-v2 (Fallback v1 für OpenVPN-2.4-Clients).
- **IPSec** bleibt für Standard/Enterprise; wird NICHT als Anti-Zensur-Pfad positioniert.
