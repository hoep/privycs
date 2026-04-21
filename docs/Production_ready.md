# Privycs Production-Readiness Review

**Datum:** 2026-04-20
**Scope:** Gesamte Go-Codebase (`cmd/gateway`, `cmd/agent`, `pkg`, `internal`)
**Reviewer:** go-code-reviewer subagent
**Baseline:** v0.8.1.137
**Standards:** CLAUDE.md (A+ Security, Zero Trust, 80%+ Coverage, GDPR/SOC2/ISO27001)

---

## Executive Summary

Die Codebase zeigt fundierte Ingenieursarbeit: `execCommand()` nutzt `exec.Command` mit Argument-Slices (nicht `sh -c`), wodurch die komplette Klasse klassischer Shell-Injection-Angriffe eliminiert ist. `crypto/rand` wird durchgängig in allen sicherheitsrelevanten Pfaden verwendet. Der `validateShellIdentifier`-Helper existiert und wird an einigen Stellen korrekt angewendet. Die Mehrheit der DB-Queries nutzt parametrisierte Placeholders.

**Production-Readiness-Verdict: Bedingt produktionsreif.**

Drei P0-Findings müssen vor einem Roll-out in exponierte Produktionsumgebungen behoben werden — sie sind jedoch alle eng abgegrenzt (< 20 Zeilen Diff jeweils). Die P1-Findings sollten innerhalb eines Quartals abgearbeitet werden, betreffen aber nicht direkt die Angriffsoberfläche. Die P2-Findings adressieren Test-Coverage, Maintainability und kleinere Code-Hygiene.

**Gesamtbewertung:** A- Security-Grade erreichbar nach P0-Fixes. Der Zero-Trust-Anspruch aus CLAUDE.md ist nach P0-1 und P0-2 konsistent.

---

## P0 — Critical (fix before production)

### P0-1: Unauthentifizierte Agent-Topology-Disclosure

**Datei:** `cmd/gateway/connect_enrollment_v2_api.go:431-481`
**Funktion:** `HandleConnectGetGateways`
**OWASP:** A01:2021 — Broken Access Control
**Compliance:** Verletzt Zero-Trust-Prinzip aus CLAUDE.md (§2.1)

**Problem:**

Der Handler prüft die Authentifizierung nur dann, wenn der `Authorization`-Header mit `"Bearer "` beginnt. Ein Request ohne jeglichen `Authorization`-Header umgeht den gesamten `if`-Block und wird direkt an die Datenbank-Abfrage weitergeleitet. Diese liefert:

- Alle aktiven Agent-Hostnamen
- Public IPv4/IPv6-Adressen
- FQDNs
- Connection-Status

Die Infrastruktur kann damit ohne Credentials vollständig enumeriert werden.

**Warum das kritisch ist:**

- Infrastructure-Disclosure ist die Aufklärungsphase jeder gezielten Attacke
- Verstößt direkt gegen den expliziten Zero-Trust-Anspruch der Plattform
- SOC-2-Audit-Blocker: Broken Access Control ist ein dokumentierter Auto-Fail

**Fix-Vorschlag:**

```go
// CURRENT (falsch):
if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
    // auth check — only runs when header present
}
// falls through unauthenticated

// FIXED:
authHeader := r.Header.Get("Authorization")
if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
    respondWithError(w, http.StatusUnauthorized, "missing or invalid authorization", nil)
    return
}
// proceed with Bearer-token validation
```

**Estimated effort:** 15 min; 5 LOC.

**Regression-Risiko:** Minimal — kein legitimer Client nutzt diesen Endpoint ohne Token. Optional einen Feature-Flag-Fallback für eine Release-Cycle einbauen, falls Monitoring nachträglich Clients findet.

---

### P0-2: Legacy-Agent-Authentifizierungs-Bypass aktiv

**Dateien:**
- `cmd/gateway/websocket_auth_handler.go:531-535`
- `cmd/agent/agent_factory.go:47-49` (Token-Generierung)
- `cmd/agent/agent_factory.go:59` (TLS-Skip)

**OWASP:** A07:2021 — Identification and Authentication Failures
**Compliance:** Verletzt mTLS-Requirement aus CLAUDE.md (§2.2 — "JWT + mTLS + API keys für alle Services")

**Problem:**

Jeder WebSocket-Client, der ein Token mit dem Prefix `"agent-token-"` präsentiert, wird ohne weitere Prüfung als valider Agent angenommen. Die Prüfung akzeptiert *jeden* String nach dem Prefix als gültig. `agent_factory.go:48` bestätigt, dass Agents diese Tokens aktiv generieren, wenn keine JWT-Enrollment vorliegt.

Zusätzlich: `SkipTLSVerify: true` ist in `agent_factory.go:59` hardcoded — nicht aus der Config gelesen. Ein Angreifer im selben Netzwerk-Segment kann den WS-Kanal via MITM kapern und sich als Agent ausgeben.

**Warum das kritisch ist:**

Ein rogue Agent erhält:
- Alle overlay-routing-Commands (inklusive Peer-IPs, Credentials)
- PKI-Material (server certs, CA certs, swanctl keys via `ipsec_load_cert` + `ipsec_load_key` Commands)
- Konfigurationspushes (DNS-Server, Firewall-Rules)

Ein Angreifer könnte Client-Traffic umleiten, TLS-Zertifikate abgreifen oder VPN-Tunnel konfigurieren um Man-in-the-Middle zu werden.

**Fix-Vorschlag:**

Zwei-Schritt-Fix mit Migrationspfad für bereits enrollierte Agents:

1. **Sofort (Gateway-Seite):** Prefix-Check entfernen, nur JWT-Validierung erlauben:

```go
// cmd/gateway/websocket_auth_handler.go — DELETE:
if strings.HasPrefix(token, "agent-token-") {
    return &AgentIdentity{AgentID: extractedID, Authenticated: true}, nil
}

// Ersetzen durch strikte JWT-Validierung (bereits vorhanden für enrolled agents)
```

2. **Agent-Seite:** `SkipTLSVerify` aus Config lesen, default `false`:

```go
// cmd/agent/agent_factory.go:
SkipTLSVerify: cfg.Agent.SkipTLSVerify, // bisher hardcoded true
```

3. **Migration:** Alle Legacy-Agents müssen neu enrollen. Agent-Log soll bei Legacy-Token warnen:

```go
logger.Warning("Legacy agent-token authentication detected. Please re-enroll via: privycs-agent enroll --gateway=<url>")
```

**Estimated effort:** 2-4h inkl. Migration-Docs + Agent-Re-Enrollment-Anleitung.

**Regression-Risiko:** Moderat — existierende Legacy-Agents verlieren Verbindung bis re-enrolled. Empfehlung: Staging-Rollout, dann Produktion mit Maintenance-Window.

---

### P0-3: Nil-Pointer-Dereference auf Startup-Failure

**Datei:** `cmd/gateway/main.go:41-46` und `main.go:65-70`

**Problem:**

```go
config, err := LoadConfig()
if err != nil {
    logger.Error("Failed to load config: %v", err)
    // execution continues!
}
logger.SetLevel(config.LogLevel)  // ← nil deref wenn LoadConfig() failed
```

Identisches Pattern bei `createGateway` (Line 65-70): Error wird geloggt, ein `nil *Gateway` wird zurückgegeben, und `startGatewayAndWorkers` panikt auf dem ersten Method-Call.

Zusätzlich: Line 67-68 enthält eine duplizierte `logger.Error(...)` Zeile — ein Copy-Paste-Artefakt, das bestätigt dass der Startup-Code nicht durch ein ernsthaftes Review gegangen ist.

**Warum das kritisch ist:**

- Eine misconfigured Deployment (z.B. fehlende Env-Var, falsche DB-URL) führt zu silentem Panic statt klarem Fatal-Error
- Stack-Trace verweist auf Line 46 (`config.LogLevel`), nicht auf die eigentliche Ursache (LoadConfig-Fehler)
- Debug-Zeit für Ops: 10-30 min vermeidbarer Aufwand pro Incident

**Fix-Vorschlag:**

```go
// main.go:41-46
config, err := LoadConfig()
if err != nil {
    fmt.Fprintf(os.Stderr, "fatal: failed to load configuration: %v\n", err)
    os.Exit(1)
}
logger.SetLevel(config.LogLevel)

// main.go:65-70 — duplizierte Log-Zeile entfernen, os.Exit(1) hinzufügen
gateway, err := createGateway(ctx, config)
if err != nil {
    fmt.Fprintf(os.Stderr, "fatal: failed to create gateway: %v\n", err)
    os.Exit(1)
}
```

**Estimated effort:** 5 min; 8 LOC.

**Regression-Risiko:** Keine. Dies repariert stillschweigendes Panicen zu einem klaren Exit — jeder legitime Startup-Pfad ist unaffected.

---

## P1 — High Priority (fix this quarter)

### P1-1: Data Race auf `g.agents` Map ohne Lock

**Datei:** `cmd/gateway/connect_enrollment_v2_api.go:471`

**Problem:**

`g.agents[gw.AgentID]` wird in einem HTTP-Handler-Goroutine gelesen **ohne** `g.agentsMutex` zu halten. Alle anderen Zugriffe (`system_agent_manager.go`, `agent_manager.go` etc.) nutzen korrekt die RWMutex. Go's Race-Detector würde diesen Zugriff sofort flaggen.

**Warum das wichtig ist:**

- `map` in Go ist explizit **nicht** goroutine-safe
- Concurrent-Read+Write kann zu Runtime-Panic führen: `fatal error: concurrent map read and map write`
- Kein Recovery möglich — Prozess stirbt

**Fix-Vorschlag:**

```go
g.agentsMutex.RLock()
agent, ok := g.agents[gw.AgentID]
g.agentsMutex.RUnlock()
```

Bei Iteration: Snapshot unter Lock, dann außerhalb verarbeiten:

```go
g.agentsMutex.RLock()
snapshot := make(map[string]*Agent, len(g.agents))
for k, v := range g.agents {
    snapshot[k] = v
}
g.agentsMutex.RUnlock()
// use snapshot freely
```

**Estimated effort:** 30 min (inkl. aller ähnlichen Fundstellen per grep verifizieren).

---

### P1-2: Argument-Injection-Risiko in WG/IP-Netns-Commands

**Datei:** `cmd/agent/websocket_agent_overlay_client_routing.go:66-68`, verwendet in Lines 97, 128, 163, 189, 995, 1004

**Problem:**

`clientInterface` und `exitNamespace` kommen aus WebSocket-Command-Args und werden direkt in `execCommand("wg", "show", clientInterface, ...)` und `execCommand("ip", "netns", "exec", exitNamespace, ...)` eingesetzt. Kein Call von `validateShellIdentifier` vor der Verwendung.

**Wichtige Klarstellung:**

Das ist **nicht** klassische Shell-Injection (verhindert durch `exec.Command` mit arg-slices). Es ist **Argument-Injection** — ein bösartiger Wert wie `--some-flag` könnte als Option interpretiert werden statt als Interface-Name. Beispielsweise akzeptiert `wg` gewisse Option-Flags an positionalen Stellen, und `ip netns exec` führt den ersten Nicht-Option-Parameter als Command aus.

**Warum das relevant ist:**

- Gateway ist die einzige Quelle für diese Werte in legitimen Pfaden
- ABER: Bei einem kompromittierten Gateway-Admin-Account oder einer gelungenen SQL-Injection könnten hier crafted Werte landen
- Defense-in-Depth: Mehrere Schichten verhindern Eskalation

**Fix-Vorschlag:**

Unmittelbar nach Extraktion validieren:

```go
clientInterface, _ := args["client_interface"].(string)
if !validateShellIdentifier(clientInterface) {
    return &CommandResult{Success: false, Error: "invalid client_interface"}
}

exitNamespace, _ := args["exit_namespace"].(string)
// Namespace allows "ns-" prefix + A-Za-z0-9-_
if !validateNamespaceName(exitNamespace) {
    return &CommandResult{Success: false, Error: "invalid exit_namespace"}
}
```

Gegebenenfalls einen `validateNamespaceName` Helper hinzufügen der `ns-`-Prefix plus Alphanumeric+Hyphen erlaubt.

**Estimated effort:** 1-2h inklusive Suche nach ähnlichen Fundstellen in anderen Handlern.

---

### P1-3: DB-Connection-Pool weit unter CLAUDE.md-Target

**Dateien:**
- `cmd/gateway/connection_pool_manager.go:392-393`
- `cmd/gateway/gateway_core_utils.go:142-143`

**Problem:**

Default `MaxOpenConns: 25` in allen Code-Pfaden. CLAUDE.md-Anforderung: 500 (§2.4 "Connection Pooling mit PgBouncer") und Target 10.000 concurrent users.

**Warum das wichtig ist:**

- Unter Load von 1000+ gleichzeitigen Usern (bereits CLAUDE.md-Target) ist der Pool sofort ausgeschöpft
- Neue DB-Operations queuen, Queuing-Latency eskaliert in Minuten
- P95 > 300ms Budget ist unter Load unerreichbar

**Fix-Vorschlag:**

```go
// Default realistischer machen + via Env überschreibbar
maxOpen := 100
if v := os.Getenv("PRIVYCS_DB_MAX_OPEN_CONNS"); v != "" {
    if n, err := strconv.Atoi(v); err == nil && n > 0 {
        maxOpen = n
    }
}
db.SetMaxOpenConns(maxOpen)

maxIdle := maxOpen / 4
db.SetMaxIdleConns(maxIdle)
db.SetConnMaxLifetime(30 * time.Minute)
```

Plus Dokumentation in `docs/DEPLOYMENT.md`: PgBouncer ist Voraussetzung für 500+ concurrent connections — der Gateway-Prozess-Pool ist nur die Middle-Tier.

**Estimated effort:** 1h (Config + Doku).

---

### P1-4: Multiple `defer rows.Close()` im gleichen Scope

**Datei:** `cmd/gateway/subnet_validation.go:52, 83, 113`

**Problem:**

Drei separate `defer rows.Close()` innerhalb `if qErr == nil { ... }` Blocks in derselben Funktion. Alle drei `*sql.Rows` bleiben offen bis `checkSubnetOverlap` returnt — drei DB-Connections werden für die gesamte Funktionslaufzeit gehalten.

**Warum das wichtig ist:**

- Erhöht Connection-Pool-Druck (siehe P1-3)
- Lange Transaktionen blockieren Postgres-Locks
- Bei DB-Pool-Erschöpfung greift dieser Bug als Multiplier

**Fix-Vorschlag:**

Jeden Block in eigene Funktion extrahieren:

```go
func checkSubnetOverlap(ctx context.Context, ...) error {
    if err := checkAgainstWireguardInterfaces(ctx, ...); err != nil {
        return err
    }
    if err := checkAgainstOpenvpnInterfaces(ctx, ...); err != nil {
        return err
    }
    if err := checkAgainstIpsecConnections(ctx, ...); err != nil {
        return err
    }
    return nil
}

// Jede Sub-Funktion schließt rows per defer am Funktions-Return-Point,
// d.h. sofort nach dem Loop — keine sich überlappenden Handles mehr.
```

**Estimated effort:** 45 min.

---

### P1-5: `rows.Err()` nach `rows.Next()`-Loops ungecheckt

**Dateien:** `cmd/gateway/connect_enrollment_v2_api.go:462-473`, `connect_enrollment_api.go` (mehrere), weitere Handler.

**Problem:**

Nach `for rows.Next() { ... }` wird `rows.Err()` nicht geprüft. Ein partieller Netzwerk-Fehler während Row-Streaming führt zu silent incomplete data — der Handler liefert leere oder unvollständige Ergebnisse ohne Fehler-Indicator.

**Fix-Vorschlag:**

Immer nach dem Loop:

```go
for rows.Next() {
    // ... scan ...
}
if err := rows.Err(); err != nil {
    logger.Error("row iteration failed: %v", err)
    respondWithError(w, http.StatusInternalServerError, "database error", nil)
    return
}
```

**Estimated effort:** 2-3h für alle Handler.

---

## P2 — Medium Priority (Tech-Debt)

### P2-1: Keine Tests für kritische Auth-/Enrollment-/Routing-Pfade

**Dateien ohne Test-Files:**
- `cmd/gateway/websocket_auth_handler.go` (enthält den P0-2-Bypass!)
- `cmd/gateway/connect_enrollment_api.go`
- `cmd/gateway/connect_enrollment_v2_api.go` (enthält P0-1!)
- `cmd/agent/websocket_agent_overlay_client_routing.go` (Routing Hot-Path)

**Warum das wichtig ist:**

- CLAUDE.md (§2.3) fordert 80%+ Coverage, 90%+ für Domain-Logic
- Compliance-Audit-Blocker für SOC 2
- Die P0-Bugs oben wären durch ein simpler Auth-Negative-Test entdeckt worden (Request ohne Header → 200 OK statt 401)

**Fix-Empfehlung:**

Minimum-Testbatterie pro File:

1. **Positive Cases:** Valid request → expected response
2. **Auth Negatives:** No header / invalid token / expired JWT → 401
3. **Input Validation:** Malformed payloads → 400
4. **Error Paths:** DB-Ausfall, Agent-Unreachable → sinnvolle Fehler

Per CLAUDE.md: Echte DB (kein Mock) — nutze testcontainers-go oder Postgres in Docker für Integration-Tests.

**Estimated effort:** 3-5 Personentage pro File.

---

### P2-2: `assertValidIdentifier` panics in Request-Path

**Datei:** `cmd/gateway/maintenance_helpers.go:18-21`

**Problem:**

Die Funktion `panic()` bei Validation-Fehler. Aktuelle Caller nutzen nur hardcoded String-Literals — also kein Live-Risiko. Aber das Pattern ist fragil: Ein zukünftiger Caller der einen DB-abgeleiteten Table-Namen übergibt crashed den gesamten Prozess.

**Fix-Vorschlag:**

```go
// Statt panic:
func assertValidIdentifier(name string) error {
    if !validIdentifierPattern.MatchString(name) {
        return fmt.Errorf("invalid identifier: %q", name)
    }
    return nil
}

// Caller:
if err := assertValidIdentifier(tableName); err != nil {
    return err
}
```

`panic` bleibt reserviert für init-time Invariants — nicht für runtime Validation.

**Estimated effort:** 30 min.

---

### P2-3: Duplizierte Error-Log-Zeilen

**Datei:** `cmd/gateway/main.go:67-68`

`logger.Error("Failed to create gateway: %v", err)` wird zweimal identisch geloggt. Copy-Paste-Artefakt. Zeigt symptomatisch, dass Startup-Code nicht Code-Review-getestet ist.

**Fix:** Zweite Zeile löschen. Kombiniert mit P0-3-Fix.

---

### P2-4 (Empfehlung): Mini-Hardening ergänzen

Im Rahmen der P0/P1-Fixes diese konsistenten kleineren Verbesserungen mitnehmen:

- **Context-Timeouts** auf allen HTTP-Handler-DB-Queries (`ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)`)
- **Request-ID-Middleware** hinzufügen (UUID pro Request, in Logs propagiert) — verbessert Incident-Debugging
- **Structured Logging** review: alle `logger.Info(fmt.Sprintf(...))` zu strukturierten Feldern umstellen
- **Rate-Limiting** auf Enrollment-Endpoints verifizieren (CLAUDE.md fordert auf allen APIs)

---

## Was die Codebase gut macht (Positives)

- `execCommand()` nutzt konsequent `exec.Command` mit Argument-Slices (nicht `sh -c`). Das eliminiert die gesamte Klasse klassischer Shell-Injection über Sonderzeichen und ist eine bewusste, dokumentierte Entwurfsentscheidung.
- `crypto/rand` wird konsequent verwendet für JWT-Signing-Keys, API-Keys und alle kryptographischen Operationen. Kein `math/rand` im Security-Pfad.
- Der zentrale Sudo-Wrapper mit dokumentierter Double-Sudo-Prevention (`execCommand` prependiert sudo selbst, "nie sudo als erstes Arg passen") ist solide und reduziert Bug-Oberfläche.
- Die Mehrheit der DB-Queries nutzt korrekte Placeholder-Parameter, nicht String-Concatenation — kein SQL-Injection-Smell in den untersuchten Hot-Paths.
- `validateShellIdentifier` existiert als Helper — er wird nur nicht konsequent angewendet (siehe P1-2).
- Die neu hinzugefügten Bypass-Network-Fixes (v0.8.1.136, v0.8.1.137) sind defensiv kodiert: Idempotent, Non-Breaking, mit klarem Revert-Pfad.

---

## Empfohlene Abarbeitungs-Reihenfolge

| Sprint | Findings | Effort |
|---|---|---|
| **Sprint 1 (P0)** | P0-3 (5 min), P0-1 (15 min), P0-2 (2-4h inkl. Migration) | ~5h |
| **Sprint 1 Follow-up** | P1-1 Data Race (30 min), P1-2 Argument Validation (1-2h) | ~2h |
| **Sprint 2 (P1 Performance)** | P1-3 DB Pool (1h), P1-4 defer rows.Close (45 min), P1-5 rows.Err (2-3h) | ~5h |
| **Sprint 3 (P2 Tests)** | P2-1 Test-Coverage für Auth+Enrollment+Routing | 3-5 PT |
| **Sprint 4 (P2 Cleanup)** | P2-2, P2-3, P2-4 Mini-Hardening | 1-2 PT |

**Gesamter Effort für Production-Readiness:** ca. 2-3 Wochen fokussierter Arbeit durch einen Engineer.

---

## Referenzen

- CLAUDE.md §2.1 (Sicherheit), §2.2 (Architektur), §2.3 (Testing), §2.4 (Datenbank)
- OWASP Top 10 2021 — A01 Broken Access Control, A07 Auth Failures
- SOC 2 CC6.1 (Logical Access), CC7.1 (System Operations)
- Go Race Detector: `go test -race ./...`
- Go Security Checker: `gosec ./...`

---

**Erstellt von:** go-code-reviewer subagent, reviewed und strukturiert durch Claude Code
**Format:** Production-Readiness Audit v1.0
**Next Review:** Nach P0-Fixes, oder alle 6 Monate
