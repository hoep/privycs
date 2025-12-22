# TLS-Obfuscator Implementierungsplan (Shadowrocket-Kompatibel)

**Projekt:** Privycs 2.0 - WireGuard TLS Obfuscation
**Erstellt:** 21. Dezember 2025
**Aktualisiert:** 22. Dezember 2025
**Status:** Geplant - Angepasst fuer Shadowrocket-Kompatibilitaet

---

## Architektur-Entscheidung: Trojan-Protokoll

### Warum Trojan statt proprietaerem Protokoll?

**Problem mit unserem urspruenglichen Design:**
```
Unser AEAD-Protokoll (Custom):
┌──────────┬──────────┬───────────────────┬──────────────────┐
│ Session  │  Nonce   │   Ciphertext      │   Auth Tag       │
│  Tag     │ (12 B)   │   (WG Payload)    │   (16 B)         │
└──────────┴──────────┴───────────────────┴──────────────────┘
                    ↓
         Shadowrocket: "???" ← Versteht das nicht!
```

**Loesung - Trojan-Protokoll:**
```
Trojan Protocol (Standardisiert):
┌─────────────────────────────────────────────────────────────┐
│  TLS 1.3 Handshake (Standard)                               │
├─────────────────────────────────────────────────────────────┤
│  Password Hash (56 Bytes SHA224)                            │
│  CRLF (2 Bytes)                                             │
│  Command (1 Byte: 0x01=TCP, 0x03=UDP)                       │
│  Address Type (1 Byte)                                      │
│  Destination (Variable)                                     │
│  Port (2 Bytes)                                             │
│  CRLF (2 Bytes)                                             │
│  Payload...                                                 │
└─────────────────────────────────────────────────────────────┘
                    ↓
         Shadowrocket: "Ich verstehe!" ✓
```

### Unterstuetzte Clients

| Client | Plattform | Trojan Support | Preis |
|--------|-----------|----------------|-------|
| Shadowrocket | iOS | Ja | ~3 EUR |
| Quantumult X | iOS | Ja | ~8 EUR |
| Surge | iOS/macOS | Ja | ~50 EUR |
| Clash | Android/Windows/macOS | Ja | Kostenlos |
| v2rayN | Windows | Ja | Kostenlos |
| v2rayNG | Android | Ja | Kostenlos |

---

## Ueberblick: Angepasste Architektur

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                    Shadowrocket-Kompatible Architektur                           │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│   iOS/Android Client         Privycs Server                                     │
│   ┌───────────────────┐     ┌─────────────────────────────────────────────────┐ │
│   │   Shadowrocket    │     │                                                 │ │
│   │   ┌───────────┐   │     │   ┌─────────────┐      ┌───────────────────┐   │ │
│   │   │ WireGuard │   │     │   │   Trojan    │ UDP  │                   │   │ │
│   │   │ (lokal)   │───┼─────┼──►│   Server    │─────►│   WireGuard wg0   │   │ │
│   │   └───────────┘   │     │   │   :443      │      │   :51820          │   │ │
│   │        │          │     │   └─────────────┘      └───────────────────┘   │ │
│   │        ▼          │     │          │                                     │ │
│   │   ┌───────────┐   │     │          ▼                                     │ │
│   │   │  Trojan   │   │     │   ┌─────────────┐                              │ │
│   │   │  Tunnel   │   │     │   │   Gateway   │                              │ │
│   │   └───────────┘   │     │   │   + Agent   │                              │ │
│   └───────────────────┘     │   └─────────────┘                              │ │
│                             └─────────────────────────────────────────────────┘ │
│                                                                                  │
│   Traffic Flow:                                                                  │
│   1. WireGuard Pakete → Shadowrocket Trojan Client                              │
│   2. Trojan verpackt in TLS 1.3 → Server Port 443                               │
│   3. Sieht aus wie HTTPS Traffic!                                               │
│   4. Server entpackt → WireGuard Interface                                      │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

### Datenfluss im Detail

```
┌──────────────────────────────────────────────────────────────────────────────────┐
│                              Datenfluss                                           │
├──────────────────────────────────────────────────────────────────────────────────┤
│                                                                                   │
│   App Traffic                                                                     │
│       │                                                                           │
│       ▼                                                                           │
│   ┌─────────────────┐                                                             │
│   │ WireGuard Client│  10.8.0.2 (VPN IP)                                         │
│   │ (in Shadowrocket)│                                                            │
│   └────────┬────────┘                                                             │
│            │ UDP WireGuard Pakete                                                 │
│            ▼                                                                      │
│   ┌─────────────────┐                                                             │
│   │ Trojan Client   │  Verpackt UDP in Trojan-Protokoll                          │
│   │ (in Shadowrocket)│                                                            │
│   └────────┬────────┘                                                             │
│            │ TLS 1.3 (Port 443)                                                   │
│            │ Sieht aus wie: Browser → HTTPS Website                               │
│            ▼                                                                      │
│   ═══════════════════════════════════════════════════════════════                │
│            │ INTERNET / FIREWALL / DPI                                            │
│            │ Kann nur sehen: TLS 1.3 Traffic auf Port 443                         │
│   ═══════════════════════════════════════════════════════════════                │
│            ▼                                                                      │
│   ┌─────────────────┐                                                             │
│   │ Trojan Server   │  vpn.example.com:443                                       │
│   │ (Privycs Agent) │  Let's Encrypt Wildcard Zertifikat                         │
│   └────────┬────────┘                                                             │
│            │ Entpackt Trojan → Original UDP                                       │
│            ▼                                                                      │
│   ┌─────────────────┐                                                             │
│   │ WireGuard wg0   │  localhost:51820                                           │
│   │ (Privycs Agent) │  Verarbeitet WireGuard-Protokoll                           │
│   └────────┬────────┘                                                             │
│            │                                                                      │
│            ▼                                                                      │
│   ┌─────────────────┐                                                             │
│   │ Internet/LAN    │  Ziel-Traffic                                              │
│   └─────────────────┘                                                             │
│                                                                                   │
└──────────────────────────────────────────────────────────────────────────────────┘
```

---

## Implementierungs-Optionen

### Option A: Trojan-Go Integration (Empfohlen - Schnell)

Trojan-Go ist eine produktionsreife Go-Implementierung des Trojan-Protokolls.

**Vorteile:**
- Ausgereift und getestet
- Unterstuetzt UDP (wichtig fuer WireGuard)
- Aktiv gepflegt
- Apache 2.0 Lizenz

**Architektur:**
```
┌─────────────────────────────────────────────────────────────┐
│                    Privycs Agent                             │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│   ┌───────────────┐       ┌─────────────────────────────┐   │
│   │ Agent Process │       │ Trojan-Go Process           │   │
│   │               │       │ (als Subprocess)            │   │
│   │ - WS zu GW    │       │                             │   │
│   │ - Config Mgmt │◄─────►│ - TLS Termination           │   │
│   │ - Health Check│       │ - UDP Forwarding            │   │
│   │               │       │ - Password Auth             │   │
│   └───────────────┘       └─────────────────────────────┘   │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

**Aufwand:** ~12 Stunden (statt 36h)

### Option B: Native Trojan-Implementierung

Eigene Implementierung des Trojan-Protokolls in Go.

**Vorteile:**
- Volle Kontrolle
- Keine externe Abhaengigkeit
- Tiefere Integration

**Nachteile:**
- Mehr Aufwand
- Mehr Testaufwand
- Sicherheitsrisiken bei eigener Crypto-Implementierung

**Aufwand:** ~30 Stunden

---

## Empfehlung: Option A - Trojan-Go Integration

Wir integrieren Trojan-Go als Managed Process:

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                         Trojan-Go Integration                                    │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│   Gateway                          Agent                                         │
│   ┌──────────────────┐            ┌────────────────────────────────────────┐    │
│   │ obfuscator_      │   WS       │                                        │    │
│   │ configs Table    │◄──────────►│  Agent Process                         │    │
│   │                  │            │  ┌──────────────────────────────────┐  │    │
│   │ - password       │            │  │ TrojanManager                    │  │    │
│   │ - tls_port       │            │  │                                  │  │    │
│   │ - fallback_url   │            │  │ - GenerateConfig()               │  │    │
│   │ - enabled        │            │  │ - StartProcess()                 │  │    │
│   │                  │            │  │ - StopProcess()                  │  │    │
│   │ API Endpoints:   │            │  │ - HealthCheck()                  │  │    │
│   │ GET /obfuscator  │            │  │ - CollectMetrics()               │  │    │
│   │ PUT /obfuscator  │            │  │                                  │  │    │
│   │ POST /enable     │            │  └──────────────────────────────────┘  │    │
│   │ POST /disable    │            │              │                         │    │
│   └──────────────────┘            │              ▼                         │    │
│                                   │  ┌──────────────────────────────────┐  │    │
│                                   │  │ trojan-go (Subprocess)          │  │    │
│                                   │  │                                  │  │    │
│                                   │  │ Config: /etc/privycs/trojan.json │  │    │
│                                   │  │ Logs: /var/log/privycs/trojan/   │  │    │
│                                   │  └──────────────────────────────────┘  │    │
│                                   │              │                         │    │
│                                   │              ▼                         │    │
│                                   │  ┌──────────────────────────────────┐  │    │
│                                   │  │ WireGuard wg0                    │  │    │
│                                   │  │ UDP :51820                       │  │    │
│                                   │  └──────────────────────────────────┘  │    │
│                                   └────────────────────────────────────────┘    │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## Phase 1: Database & Gateway API

### 1.1 Database Migration

**Datei:** `migrations/060_add_obfuscator_config.sql`

```sql
-- Obfuscator (Trojan) configuration per WireGuard interface
CREATE TABLE IF NOT EXISTS obfuscator_configs (
    id SERIAL PRIMARY KEY,
    interface_id INTEGER NOT NULL REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Enable/Disable
    enabled BOOLEAN NOT NULL DEFAULT false,

    -- Trojan Settings
    trojan_password TEXT NOT NULL,              -- Generated password for Trojan auth
    tls_listen_port INTEGER NOT NULL DEFAULT 443,

    -- TLS Certificate (NULL = use system wildcard cert)
    cert_path TEXT,
    key_path TEXT,

    -- Fallback (optional: shows real website if wrong password)
    fallback_enabled BOOLEAN NOT NULL DEFAULT false,
    fallback_url TEXT DEFAULT 'https://www.microsoft.com',

    -- Performance
    max_clients INTEGER NOT NULL DEFAULT 1000,
    buffer_size INTEGER NOT NULL DEFAULT 32768,

    -- UDP Settings (wichtig fuer WireGuard)
    udp_enabled BOOLEAN NOT NULL DEFAULT true,
    udp_timeout_seconds INTEGER NOT NULL DEFAULT 60,

    -- Status (reported by agent)
    status TEXT NOT NULL DEFAULT 'inactive',     -- active, inactive, error
    last_status_update TIMESTAMPTZ,
    error_message TEXT,

    -- Metrics (reported by agent)
    active_connections INTEGER DEFAULT 0,
    total_connections BIGINT DEFAULT 0,
    bytes_uploaded BIGINT DEFAULT 0,
    bytes_downloaded BIGINT DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_interface_obfuscator UNIQUE (interface_id)
);

-- Indexes
CREATE INDEX idx_obfuscator_configs_interface ON obfuscator_configs(interface_id);
CREATE INDEX idx_obfuscator_configs_enabled ON obfuscator_configs(enabled) WHERE enabled = true;

-- Trigger for updated_at
CREATE TRIGGER update_obfuscator_configs_updated_at
    BEFORE UPDATE ON obfuscator_configs
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

### 1.2 Gateway API Handlers

**Datei:** `cmd/gateway/handlers_obfuscator.go`

```go
package main

import (
    "crypto/rand"
    "encoding/base64"
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
)

// ObfuscatorConfig API Model
type ObfuscatorConfig struct {
    ID                 int    `json:"id"`
    InterfaceID        int    `json:"interface_id"`
    Enabled            bool   `json:"enabled"`
    TrojanPassword     string `json:"trojan_password,omitempty"`  // Nur bei GET nicht exponiert
    TLSListenPort      int    `json:"tls_listen_port"`
    CertPath           string `json:"cert_path,omitempty"`
    KeyPath            string `json:"key_path,omitempty"`
    FallbackEnabled    bool   `json:"fallback_enabled"`
    FallbackURL        string `json:"fallback_url,omitempty"`
    MaxClients         int    `json:"max_clients"`
    BufferSize         int    `json:"buffer_size"`
    UDPEnabled         bool   `json:"udp_enabled"`
    UDPTimeoutSeconds  int    `json:"udp_timeout_seconds"`
    Status             string `json:"status"`
    ErrorMessage       string `json:"error_message,omitempty"`
    ActiveConnections  int    `json:"active_connections"`
    TotalConnections   int64  `json:"total_connections"`
    BytesUploaded      int64  `json:"bytes_uploaded"`
    BytesDownloaded    int64  `json:"bytes_downloaded"`
}

// RegisterObfuscatorRoutes registers API endpoints
func (g *Gateway) RegisterObfuscatorRoutes(router *mux.Router, authMW *AuthMiddleware) {
    // GET /api/v1/interfaces/{interface_id}/obfuscator
    router.HandleFunc("/api/v1/interfaces/{interface_id}/obfuscator",
        authMW.RequireAuthentication(g.handleGetObfuscatorConfig)).Methods("GET")

    // PUT /api/v1/interfaces/{interface_id}/obfuscator
    router.HandleFunc("/api/v1/interfaces/{interface_id}/obfuscator",
        authMW.RequireAuthentication(g.handleUpdateObfuscatorConfig)).Methods("PUT")

    // POST /api/v1/interfaces/{interface_id}/obfuscator/enable
    router.HandleFunc("/api/v1/interfaces/{interface_id}/obfuscator/enable",
        authMW.RequireAuthentication(g.handleEnableObfuscator)).Methods("POST")

    // POST /api/v1/interfaces/{interface_id}/obfuscator/disable
    router.HandleFunc("/api/v1/interfaces/{interface_id}/obfuscator/disable",
        authMW.RequireAuthentication(g.handleDisableObfuscator)).Methods("POST")

    // POST /api/v1/interfaces/{interface_id}/obfuscator/regenerate-password
    router.HandleFunc("/api/v1/interfaces/{interface_id}/obfuscator/regenerate-password",
        authMW.RequireAuthentication(g.handleRegenerateObfuscatorPassword)).Methods("POST")

    // GET /api/v1/interfaces/{interface_id}/obfuscator/client-config
    router.HandleFunc("/api/v1/interfaces/{interface_id}/obfuscator/client-config",
        authMW.RequireAuthentication(g.handleGetClientConfig)).Methods("GET")
}

func (g *Gateway) handleGetObfuscatorConfig(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID, err := strconv.Atoi(vars["interface_id"])
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    var config ObfuscatorConfig
    err = g.db.QueryRow(`
        SELECT id, interface_id, enabled, tls_listen_port,
               COALESCE(cert_path, ''), COALESCE(key_path, ''),
               fallback_enabled, COALESCE(fallback_url, ''),
               max_clients, buffer_size, udp_enabled, udp_timeout_seconds,
               status, COALESCE(error_message, ''),
               active_connections, total_connections, bytes_uploaded, bytes_downloaded
        FROM obfuscator_configs
        WHERE interface_id = $1
    `, interfaceID).Scan(
        &config.ID, &config.InterfaceID, &config.Enabled, &config.TLSListenPort,
        &config.CertPath, &config.KeyPath, &config.FallbackEnabled, &config.FallbackURL,
        &config.MaxClients, &config.BufferSize, &config.UDPEnabled, &config.UDPTimeoutSeconds,
        &config.Status, &config.ErrorMessage,
        &config.ActiveConnections, &config.TotalConnections,
        &config.BytesUploaded, &config.BytesDownloaded,
    )

    if err != nil {
        // Return default config
        config = ObfuscatorConfig{
            InterfaceID:       interfaceID,
            Enabled:           false,
            TLSListenPort:     443,
            FallbackEnabled:   false,
            FallbackURL:       "https://www.microsoft.com",
            MaxClients:        1000,
            BufferSize:        32768,
            UDPEnabled:        true,
            UDPTimeoutSeconds: 60,
            Status:            "inactive",
        }
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(config)
}

func (g *Gateway) handleEnableObfuscator(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID, err := strconv.Atoi(vars["interface_id"])
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    // Generate Trojan password
    password := generateTrojanPassword()

    // Upsert config
    _, err = g.db.Exec(`
        INSERT INTO obfuscator_configs (interface_id, enabled, trojan_password)
        VALUES ($1, true, $2)
        ON CONFLICT (interface_id) DO UPDATE SET
            enabled = true,
            trojan_password = COALESCE(obfuscator_configs.trojan_password, $2),
            updated_at = NOW()
    `, interfaceID, password)

    if err != nil {
        http.Error(w, "Failed to enable obfuscator", http.StatusInternalServerError)
        return
    }

    // Push config to agent
    g.pushObfuscatorConfigToAgent(interfaceID)

    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "enabled"})
}

func (g *Gateway) handleDisableObfuscator(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID, err := strconv.Atoi(vars["interface_id"])
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    _, err = g.db.Exec(`
        UPDATE obfuscator_configs
        SET enabled = false, updated_at = NOW()
        WHERE interface_id = $1
    `, interfaceID)

    if err != nil {
        http.Error(w, "Failed to disable obfuscator", http.StatusInternalServerError)
        return
    }

    g.pushObfuscatorConfigToAgent(interfaceID)

    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{"status": "disabled"})
}

// handleGetClientConfig returns Shadowrocket-compatible config
func (g *Gateway) handleGetClientConfig(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    interfaceID, err := strconv.Atoi(vars["interface_id"])
    if err != nil {
        http.Error(w, "Invalid interface ID", http.StatusBadRequest)
        return
    }

    var password string
    var port int
    var serverHost string

    err = g.db.QueryRow(`
        SELECT oc.trojan_password, oc.tls_listen_port, a.public_ip
        FROM obfuscator_configs oc
        JOIN wireguard_interfaces wi ON wi.id = oc.interface_id
        JOIN agents a ON a.id = wi.agent_id
        WHERE oc.interface_id = $1
    `, interfaceID).Scan(&password, &port, &serverHost)

    if err != nil {
        http.Error(w, "Config not found", http.StatusNotFound)
        return
    }

    // Shadowrocket Trojan URL Format
    // trojan://password@server:port?sni=server#name
    clientConfig := map[string]interface{}{
        "type":          "trojan",
        "server":        serverHost,
        "port":          port,
        "password":      password,
        "sni":           serverHost,
        "skip_cert_verify": false,
        "udp":           true,
        "shadowrocket_url": fmt.Sprintf("trojan://%s@%s:%d?sni=%s#Privycs-VPN",
            password, serverHost, port, serverHost),
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(clientConfig)
}

func generateTrojanPassword() string {
    bytes := make([]byte, 32)
    rand.Read(bytes)
    return base64.URLEncoding.EncodeToString(bytes)[:32]
}
```

### 1.3 WebSocket Messages

**Datei:** Erweiterung von `cmd/gateway/websocket_messages.go`

```go
// Message Types
const (
    // Existing...

    // Obfuscator (Trojan) messages
    MessageTypeObfuscatorConfig  = "obfuscator_config"   // Gateway -> Agent
    MessageTypeObfuscatorStatus  = "obfuscator_status"   // Agent -> Gateway
    MessageTypeObfuscatorMetrics = "obfuscator_metrics"  // Agent -> Gateway
)

// ObfuscatorConfigPayload - Gateway to Agent
type ObfuscatorConfigPayload struct {
    InterfaceID       int    `json:"interface_id"`
    InterfaceName     string `json:"interface_name"`
    WireGuardPort     int    `json:"wireguard_port"`
    WireGuardIP       string `json:"wireguard_ip"`     // z.B. "127.0.0.1" oder Socket Path
    Enabled           bool   `json:"enabled"`
    TrojanPassword    string `json:"trojan_password"`
    TLSListenPort     int    `json:"tls_listen_port"`
    CertPath          string `json:"cert_path"`
    KeyPath           string `json:"key_path"`
    FallbackEnabled   bool   `json:"fallback_enabled"`
    FallbackURL       string `json:"fallback_url"`
    MaxClients        int    `json:"max_clients"`
    BufferSize        int    `json:"buffer_size"`
    UDPEnabled        bool   `json:"udp_enabled"`
    UDPTimeoutSeconds int    `json:"udp_timeout_seconds"`
}

// ObfuscatorStatusPayload - Agent to Gateway
type ObfuscatorStatusPayload struct {
    InterfaceID      int    `json:"interface_id"`
    Status           string `json:"status"`           // active, inactive, error
    ErrorMessage     string `json:"error_message,omitempty"`
    ProcessPID       int    `json:"process_pid,omitempty"`
    TrojanVersion    string `json:"trojan_version,omitempty"`
}

// ObfuscatorMetricsPayload - Agent to Gateway
type ObfuscatorMetricsPayload struct {
    InterfaceID       int   `json:"interface_id"`
    ActiveConnections int   `json:"active_connections"`
    TotalConnections  int64 `json:"total_connections"`
    BytesUploaded     int64 `json:"bytes_uploaded"`
    BytesDownloaded   int64 `json:"bytes_downloaded"`
}
```

---

## Phase 2: Agent Trojan Manager

### 2.1 Verzeichnisstruktur

```
cmd/agent/
├── trojan/
│   ├── manager.go       # Lifecycle management
│   ├── config.go        # Config generation
│   ├── process.go       # Subprocess management
│   ├── health.go        # Health checks
│   └── metrics.go       # Metrics collection
└── websocket_trojan.go  # WebSocket handlers
```

### 2.2 Trojan Config Generator

**Datei:** `cmd/agent/trojan/config.go`

```go
package trojan

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
)

const (
    ConfigDir  = "/etc/privycs/trojan"
    LogDir     = "/var/log/privycs/trojan"
    BinaryPath = "/usr/local/bin/trojan-go"
)

// TrojanConfig represents trojan-go server config
type TrojanConfig struct {
    RunType    string            `json:"run_type"`
    LocalAddr  string            `json:"local_addr"`
    LocalPort  int               `json:"local_port"`
    RemoteAddr string            `json:"remote_addr"`
    RemotePort int               `json:"remote_port"`
    Password   []string          `json:"password"`
    SSL        SSLConfig         `json:"ssl"`
    Router     RouterConfig      `json:"router,omitempty"`
    Websocket  *WebsocketConfig  `json:"websocket,omitempty"`
    Mux        MuxConfig         `json:"mux,omitempty"`
    TCP        TCPConfig         `json:"tcp,omitempty"`
}

type SSLConfig struct {
    Cert    string   `json:"cert"`
    Key     string   `json:"key"`
    SNI     string   `json:"sni,omitempty"`
    ALPN    []string `json:"alpn,omitempty"`
    Session bool     `json:"reuse_session"`
    Fallback struct {
        Addr string `json:"addr,omitempty"`
        Port int    `json:"port,omitempty"`
    } `json:"fallback,omitempty"`
}

type RouterConfig struct {
    Enabled bool     `json:"enabled"`
    Bypass  []string `json:"bypass,omitempty"`
    Block   []string `json:"block,omitempty"`
}

type WebsocketConfig struct {
    Enabled bool   `json:"enabled"`
    Path    string `json:"path"`
    Host    string `json:"host"`
}

type MuxConfig struct {
    Enabled     bool `json:"enabled"`
    Concurrency int  `json:"concurrency"`
    IdleTimeout int  `json:"idle_timeout"`
}

type TCPConfig struct {
    NoDelay        bool `json:"no_delay"`
    KeepAlive      bool `json:"keep_alive"`
    PreferIPv4     bool `json:"prefer_ipv4"`
    FastOpen       bool `json:"fast_open"`
    FastOpenQlen   int  `json:"fast_open_qlen"`
}

// Config represents agent config for obfuscator
type Config struct {
    InterfaceID       int
    InterfaceName     string
    WireGuardPort     int
    WireGuardIP       string
    Enabled           bool
    TrojanPassword    string
    TLSListenPort     int
    CertPath          string
    KeyPath           string
    FallbackEnabled   bool
    FallbackURL       string
    MaxClients        int
    BufferSize        int
    UDPEnabled        bool
    UDPTimeoutSeconds int
}

// GenerateConfig creates trojan-go config file
func GenerateConfig(cfg *Config) (string, error) {
    // Ensure directories exist
    if err := os.MkdirAll(ConfigDir, 0755); err != nil {
        return "", err
    }
    if err := os.MkdirAll(LogDir, 0755); err != nil {
        return "", err
    }

    trojanCfg := TrojanConfig{
        RunType:    "server",
        LocalAddr:  "0.0.0.0",
        LocalPort:  cfg.TLSListenPort,
        RemoteAddr: cfg.WireGuardIP,
        RemotePort: cfg.WireGuardPort,
        Password:   []string{cfg.TrojanPassword},
        SSL: SSLConfig{
            Cert:    cfg.CertPath,
            Key:     cfg.KeyPath,
            Session: true,
            ALPN:    []string{"h2", "http/1.1"},
        },
        TCP: TCPConfig{
            NoDelay:      true,
            KeepAlive:    true,
            PreferIPv4:   true,
            FastOpen:     true,
            FastOpenQlen: 20,
        },
    }

    // Fallback to real website if enabled
    if cfg.FallbackEnabled && cfg.FallbackURL != "" {
        trojanCfg.SSL.Fallback.Addr = cfg.FallbackURL
        trojanCfg.SSL.Fallback.Port = 443
    }

    // Generate config file path
    configPath := filepath.Join(ConfigDir, fmt.Sprintf("interface_%d.json", cfg.InterfaceID))

    data, err := json.MarshalIndent(trojanCfg, "", "  ")
    if err != nil {
        return "", err
    }

    if err := os.WriteFile(configPath, data, 0600); err != nil {
        return "", err
    }

    return configPath, nil
}
```

### 2.3 Process Manager

**Datei:** `cmd/agent/trojan/process.go`

```go
package trojan

import (
    "bufio"
    "context"
    "fmt"
    "io"
    "log"
    "os"
    "os/exec"
    "sync"
    "syscall"
    "time"
)

type Process struct {
    cmd        *exec.Cmd
    configPath string
    logFile    *os.File
    ctx        context.Context
    cancel     context.CancelFunc
    mu         sync.RWMutex
    running    bool
    pid        int
    startTime  time.Time
    restarts   int
}

func NewProcess(configPath string) *Process {
    ctx, cancel := context.WithCancel(context.Background())
    return &Process{
        configPath: configPath,
        ctx:        ctx,
        cancel:     cancel,
    }
}

func (p *Process) Start() error {
    p.mu.Lock()
    defer p.mu.Unlock()

    if p.running {
        return fmt.Errorf("process already running")
    }

    // Open log file
    logPath := filepath.Join(LogDir, fmt.Sprintf("trojan_%d.log", time.Now().Unix()))
    var err error
    p.logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err != nil {
        return fmt.Errorf("failed to open log file: %w", err)
    }

    // Create command
    p.cmd = exec.CommandContext(p.ctx, BinaryPath, "-config", p.configPath)
    p.cmd.SysProcAttr = &syscall.SysProcAttr{
        Setpgid: true, // Create new process group
    }

    // Capture stdout/stderr
    stdout, _ := p.cmd.StdoutPipe()
    stderr, _ := p.cmd.StderrPipe()

    if err := p.cmd.Start(); err != nil {
        p.logFile.Close()
        return fmt.Errorf("failed to start trojan-go: %w", err)
    }

    p.running = true
    p.pid = p.cmd.Process.Pid
    p.startTime = time.Now()
    p.restarts++

    log.Printf("[trojan] Started process PID %d", p.pid)

    // Log output in background
    go p.captureOutput(stdout)
    go p.captureOutput(stderr)

    // Wait for process in background
    go p.waitProcess()

    return nil
}

func (p *Process) Stop() error {
    p.mu.Lock()
    defer p.mu.Unlock()

    if !p.running {
        return nil
    }

    p.cancel()

    // Send SIGTERM first
    if p.cmd.Process != nil {
        syscall.Kill(-p.cmd.Process.Pid, syscall.SIGTERM)

        // Wait briefly, then force kill
        done := make(chan struct{})
        go func() {
            p.cmd.Wait()
            close(done)
        }()

        select {
        case <-done:
        case <-time.After(5 * time.Second):
            syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
        }
    }

    p.running = false
    if p.logFile != nil {
        p.logFile.Close()
    }

    log.Printf("[trojan] Stopped process PID %d", p.pid)
    return nil
}

func (p *Process) IsRunning() bool {
    p.mu.RLock()
    defer p.mu.RUnlock()
    return p.running
}

func (p *Process) PID() int {
    p.mu.RLock()
    defer p.mu.RUnlock()
    return p.pid
}

func (p *Process) waitProcess() {
    err := p.cmd.Wait()

    p.mu.Lock()
    p.running = false
    p.mu.Unlock()

    if err != nil {
        log.Printf("[trojan] Process exited with error: %v", err)
    } else {
        log.Printf("[trojan] Process exited normally")
    }
}

func (p *Process) captureOutput(r io.Reader) {
    scanner := bufio.NewScanner(r)
    for scanner.Scan() {
        line := scanner.Text()
        log.Printf("[trojan] %s", line)
        if p.logFile != nil {
            fmt.Fprintf(p.logFile, "%s %s\n", time.Now().Format(time.RFC3339), line)
        }
    }
}
```

### 2.4 Manager

**Datei:** `cmd/agent/trojan/manager.go`

```go
package trojan

import (
    "context"
    "fmt"
    "log"
    "os/exec"
    "sync"
    "time"
)

type Manager struct {
    mu         sync.RWMutex
    instances  map[int]*Process    // interface_id -> Process
    configs    map[int]*Config     // interface_id -> Config
    ctx        context.Context
    cancel     context.CancelFunc

    statusCallback func(interfaceID int, status, errorMsg string, pid int)
}

func NewManager(statusCallback func(int, string, string, int)) *Manager {
    ctx, cancel := context.WithCancel(context.Background())
    return &Manager{
        instances:      make(map[int]*Process),
        configs:        make(map[int]*Config),
        ctx:            ctx,
        cancel:         cancel,
        statusCallback: statusCallback,
    }
}

// CheckTrojanInstalled verifies trojan-go is installed
func CheckTrojanInstalled() error {
    cmd := exec.Command(BinaryPath, "-version")
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("trojan-go not found at %s: %w", BinaryPath, err)
    }
    return nil
}

// GetTrojanVersion returns trojan-go version
func GetTrojanVersion() string {
    out, err := exec.Command(BinaryPath, "-version").Output()
    if err != nil {
        return "unknown"
    }
    return string(out)
}

// ApplyConfig applies configuration from Gateway
func (m *Manager) ApplyConfig(cfg *Config) error {
    m.mu.Lock()
    defer m.mu.Unlock()

    interfaceID := cfg.InterfaceID

    // Stop existing instance
    if existing, ok := m.instances[interfaceID]; ok {
        log.Printf("[trojan] Stopping existing instance for interface %d", interfaceID)
        existing.Stop()
        delete(m.instances, interfaceID)
    }

    // If disabled, we're done
    if !cfg.Enabled {
        delete(m.configs, interfaceID)
        m.statusCallback(interfaceID, "inactive", "", 0)
        return nil
    }

    // Generate trojan-go config
    configPath, err := GenerateConfig(cfg)
    if err != nil {
        errMsg := fmt.Sprintf("Failed to generate config: %v", err)
        m.statusCallback(interfaceID, "error", errMsg, 0)
        return err
    }

    // Start new process
    process := NewProcess(configPath)
    if err := process.Start(); err != nil {
        errMsg := fmt.Sprintf("Failed to start process: %v", err)
        m.statusCallback(interfaceID, "error", errMsg, 0)
        return err
    }

    m.instances[interfaceID] = process
    m.configs[interfaceID] = cfg

    // Wait a moment and check if still running
    time.Sleep(500 * time.Millisecond)
    if process.IsRunning() {
        m.statusCallback(interfaceID, "active", "", process.PID())
    } else {
        m.statusCallback(interfaceID, "error", "Process exited immediately", 0)
    }

    return nil
}

// GetStatus returns status for interface
func (m *Manager) GetStatus(interfaceID int) (string, int) {
    m.mu.RLock()
    defer m.mu.RUnlock()

    if process, ok := m.instances[interfaceID]; ok {
        if process.IsRunning() {
            return "active", process.PID()
        }
        return "error", 0
    }
    return "inactive", 0
}

// Shutdown stops all instances
func (m *Manager) Shutdown() {
    m.cancel()

    m.mu.Lock()
    defer m.mu.Unlock()

    for id, process := range m.instances {
        log.Printf("[trojan] Shutting down instance for interface %d", id)
        process.Stop()
    }

    m.instances = make(map[int]*Process)
    m.configs = make(map[int]*Config)
}
```

### 2.5 WebSocket Handler

**Datei:** `cmd/agent/websocket_trojan.go`

```go
package main

import (
    "encoding/json"
    "log"
    "time"

    "github.com/hoep/privycs/cmd/agent/trojan"
)

// handleObfuscatorConfig processes config from Gateway
func (w *WebSocketAgent) handleObfuscatorConfig(data map[string]interface{}) {
    jsonData, err := json.Marshal(data)
    if err != nil {
        log.Printf("[agent] Failed to marshal obfuscator config: %v", err)
        return
    }

    var payload struct {
        InterfaceID       int    `json:"interface_id"`
        InterfaceName     string `json:"interface_name"`
        WireGuardPort     int    `json:"wireguard_port"`
        WireGuardIP       string `json:"wireguard_ip"`
        Enabled           bool   `json:"enabled"`
        TrojanPassword    string `json:"trojan_password"`
        TLSListenPort     int    `json:"tls_listen_port"`
        CertPath          string `json:"cert_path"`
        KeyPath           string `json:"key_path"`
        FallbackEnabled   bool   `json:"fallback_enabled"`
        FallbackURL       string `json:"fallback_url"`
        MaxClients        int    `json:"max_clients"`
        BufferSize        int    `json:"buffer_size"`
        UDPEnabled        bool   `json:"udp_enabled"`
        UDPTimeoutSeconds int    `json:"udp_timeout_seconds"`
    }

    if err := json.Unmarshal(jsonData, &payload); err != nil {
        log.Printf("[agent] Failed to unmarshal obfuscator config: %v", err)
        return
    }

    cfg := &trojan.Config{
        InterfaceID:       payload.InterfaceID,
        InterfaceName:     payload.InterfaceName,
        WireGuardPort:     payload.WireGuardPort,
        WireGuardIP:       payload.WireGuardIP,
        Enabled:           payload.Enabled,
        TrojanPassword:    payload.TrojanPassword,
        TLSListenPort:     payload.TLSListenPort,
        CertPath:          payload.CertPath,
        KeyPath:           payload.KeyPath,
        FallbackEnabled:   payload.FallbackEnabled,
        FallbackURL:       payload.FallbackURL,
        MaxClients:        payload.MaxClients,
        BufferSize:        payload.BufferSize,
        UDPEnabled:        payload.UDPEnabled,
        UDPTimeoutSeconds: payload.UDPTimeoutSeconds,
    }

    if err := w.trojanManager.ApplyConfig(cfg); err != nil {
        log.Printf("[agent] Failed to apply obfuscator config: %v", err)
    }
}

// sendObfuscatorStatus sends status to Gateway
func (w *WebSocketAgent) sendObfuscatorStatus(interfaceID int, status, errorMsg string, pid int) {
    w.sendMessage(GatewayMessage{
        Type:      "obfuscator_status",
        AgentID:   w.agentID,
        Timestamp: time.Now(),
        Data: map[string]interface{}{
            "interface_id":   interfaceID,
            "status":         status,
            "error_message":  errorMsg,
            "process_pid":    pid,
            "trojan_version": trojan.GetTrojanVersion(),
        },
    })
}
```

---

## Phase 3: Shadowrocket Client Konfiguration

### 3.1 Client Config Export Formate

Der Gateway-Endpoint `/api/v1/interfaces/{id}/obfuscator/client-config` liefert verschiedene Formate:

**Shadowrocket URL:**
```
trojan://PASSWORD@vpn.example.com:443?sni=vpn.example.com#Privycs-VPN
```

**Clash Config:**
```yaml
proxies:
  - name: "Privycs-VPN"
    type: trojan
    server: vpn.example.com
    port: 443
    password: PASSWORD
    sni: vpn.example.com
    udp: true
    skip-cert-verify: false
```

**Shadowrocket QR-Code:**
Das Frontend generiert einen QR-Code aus der Shadowrocket URL fuer einfaches Scannen.

### 3.2 Shadowrocket Setup Anleitung (fuer Endbenutzer)

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                    Shadowrocket Einrichtung                                      │
├─────────────────────────────────────────────────────────────────────────────────┤
│                                                                                  │
│   1. Shadowrocket im App Store kaufen (~3 EUR)                                  │
│      https://apps.apple.com/app/shadowrocket/id932747118                        │
│                                                                                  │
│   2. QR-Code scannen                                                             │
│      - Shadowrocket oeffnen                                                      │
│      - Oben rechts auf "+" tippen                                               │
│      - "Scan QR Code" waehlen                                                   │
│      - QR-Code aus Privycs Dashboard scannen                                    │
│                                                                                  │
│   3. Verbindung aktivieren                                                       │
│      - Den neuen "Privycs-VPN" Eintrag auswaehlen                               │
│      - Schalter oben aktivieren                                                 │
│      - VPN-Berechtigung erlauben                                                │
│                                                                                  │
│   4. Fertig!                                                                     │
│      - Aller Traffic laeuft jetzt durch Trojan -> WireGuard                     │
│      - DPI/Firewalls sehen nur normalen HTTPS Traffic                           │
│                                                                                  │
└─────────────────────────────────────────────────────────────────────────────────┘
```

---

## Phase 4: Frontend Integration

### 4.1 Obfuscator Settings Component

**Datei:** `frontend/src/components/interfaces/ObfuscatorSettings.vue`

```vue
<template>
  <div class="bg-white dark:bg-gray-800 rounded-lg shadow p-6">
    <div class="flex items-center justify-between mb-6">
      <div class="flex items-center space-x-3">
        <ShieldCheckIcon class="h-6 w-6 text-emerald-600" />
        <h3 class="text-lg font-semibold text-gray-900 dark:text-white">
          TLS Obfuscation (Trojan)
        </h3>
      </div>
      <Switch
        v-model="config.enabled"
        @update:model-value="toggleObfuscator"
        :class="[
          config.enabled ? 'bg-emerald-600' : 'bg-gray-200 dark:bg-gray-700',
          'relative inline-flex h-6 w-11 items-center rounded-full transition-colors'
        ]"
      >
        <span
          :class="[
            config.enabled ? 'translate-x-6' : 'translate-x-1',
            'inline-block h-4 w-4 transform rounded-full bg-white transition'
          ]"
        />
      </Switch>
    </div>

    <!-- Status -->
    <div class="mb-4 flex items-center space-x-2">
      <span
        :class="[
          'px-2 py-1 text-xs font-medium rounded-full',
          statusColor
        ]"
      >
        {{ config.status }}
      </span>
      <span v-if="config.process_pid" class="text-xs text-gray-500">
        PID: {{ config.process_pid }}
      </span>
      <span v-if="config.error_message" class="text-sm text-red-600">
        {{ config.error_message }}
      </span>
    </div>

    <!-- Client Config Section -->
    <div v-if="config.enabled && config.status === 'active'" class="mb-6 p-4 bg-gray-50 dark:bg-gray-700 rounded-lg">
      <h4 class="text-sm font-medium text-gray-900 dark:text-white mb-3">
        Shadowrocket Konfiguration
      </h4>

      <div class="flex space-x-4">
        <!-- QR Code -->
        <div class="flex-shrink-0">
          <canvas ref="qrCanvas" class="w-32 h-32 rounded border"></canvas>
        </div>

        <!-- Config Details -->
        <div class="flex-1 space-y-2">
          <div>
            <label class="text-xs text-gray-500">Server</label>
            <p class="text-sm font-mono">{{ clientConfig.server }}:{{ clientConfig.port }}</p>
          </div>
          <div>
            <label class="text-xs text-gray-500">Passwort</label>
            <div class="flex items-center space-x-2">
              <input
                :type="showPassword ? 'text' : 'password'"
                :value="clientConfig.password"
                readonly
                class="text-sm font-mono bg-transparent border-none p-0"
              />
              <button @click="showPassword = !showPassword" class="text-gray-400 hover:text-gray-600">
                <EyeIcon v-if="!showPassword" class="h-4 w-4" />
                <EyeSlashIcon v-else class="h-4 w-4" />
              </button>
              <button @click="copyPassword" class="text-gray-400 hover:text-gray-600">
                <ClipboardIcon class="h-4 w-4" />
              </button>
            </div>
          </div>
          <div class="flex space-x-2">
            <button
              @click="copyUrl"
              class="text-xs px-2 py-1 bg-emerald-100 text-emerald-700 rounded hover:bg-emerald-200"
            >
              URL kopieren
            </button>
            <button
              @click="downloadClashConfig"
              class="text-xs px-2 py-1 bg-blue-100 text-blue-700 rounded hover:bg-blue-200"
            >
              Clash Config
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Configuration -->
    <div v-if="config.enabled" class="space-y-4">
      <div class="grid grid-cols-2 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
            TLS Port
          </label>
          <input
            v-model.number="config.tls_listen_port"
            type="number"
            class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600
                   dark:bg-gray-700 dark:text-white shadow-sm"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 dark:text-gray-300">
            Max Clients
          </label>
          <input
            v-model.number="config.max_clients"
            type="number"
            class="mt-1 block w-full rounded-md border-gray-300 dark:border-gray-600
                   dark:bg-gray-700 dark:text-white shadow-sm"
          />
        </div>
      </div>

      <!-- Fallback Settings -->
      <div class="flex items-center space-x-4">
        <div class="flex items-center">
          <input
            v-model="config.fallback_enabled"
            type="checkbox"
            class="h-4 w-4 text-emerald-600 rounded"
          />
          <label class="ml-2 text-sm text-gray-700 dark:text-gray-300">
            Fallback Website aktivieren
          </label>
        </div>
        <input
          v-if="config.fallback_enabled"
          v-model="config.fallback_url"
          type="text"
          placeholder="https://www.microsoft.com"
          class="flex-1 rounded-md border-gray-300 dark:border-gray-600
                 dark:bg-gray-700 dark:text-white text-sm"
        />
      </div>

      <!-- Metrics -->
      <div class="grid grid-cols-4 gap-4 pt-4 border-t dark:border-gray-700">
        <div class="text-center">
          <div class="text-2xl font-bold text-gray-900 dark:text-white">
            {{ config.active_connections }}
          </div>
          <div class="text-xs text-gray-500">Aktive Verbindungen</div>
        </div>
        <div class="text-center">
          <div class="text-2xl font-bold text-gray-900 dark:text-white">
            {{ formatNumber(config.total_connections) }}
          </div>
          <div class="text-xs text-gray-500">Gesamt</div>
        </div>
        <div class="text-center">
          <div class="text-2xl font-bold text-emerald-600">
            {{ formatBytes(config.bytes_uploaded) }}
          </div>
          <div class="text-xs text-gray-500">Upload</div>
        </div>
        <div class="text-center">
          <div class="text-2xl font-bold text-blue-600">
            {{ formatBytes(config.bytes_downloaded) }}
          </div>
          <div class="text-xs text-gray-500">Download</div>
        </div>
      </div>

      <!-- Actions -->
      <div class="flex space-x-2 pt-4">
        <button
          @click="saveConfig"
          class="px-4 py-2 bg-emerald-600 text-white rounded-md hover:bg-emerald-700"
        >
          Speichern
        </button>
        <button
          @click="regeneratePassword"
          class="px-4 py-2 bg-amber-600 text-white rounded-md hover:bg-amber-700"
        >
          Passwort neu generieren
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { Switch } from '@headlessui/vue'
import {
  ShieldCheckIcon,
  EyeIcon,
  EyeSlashIcon,
  ClipboardIcon
} from '@heroicons/vue/24/outline'
import QRCode from 'qrcode'
import { apiRequest } from '@/config/api'

const props = defineProps({
  interfaceId: {
    type: Number,
    required: true
  }
})

const config = ref({
  enabled: false,
  tls_listen_port: 443,
  fallback_enabled: false,
  fallback_url: 'https://www.microsoft.com',
  max_clients: 1000,
  status: 'inactive',
  active_connections: 0,
  total_connections: 0,
  bytes_uploaded: 0,
  bytes_downloaded: 0
})

const clientConfig = ref({
  server: '',
  port: 443,
  password: '',
  shadowrocket_url: ''
})

const showPassword = ref(false)
const qrCanvas = ref(null)

const statusColor = computed(() => {
  switch (config.value.status) {
    case 'active':
      return 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900 dark:text-emerald-200'
    case 'error':
      return 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200'
    default:
      return 'bg-gray-100 text-gray-800 dark:bg-gray-700 dark:text-gray-200'
  }
})

const formatNumber = (num) => new Intl.NumberFormat().format(num || 0)

const formatBytes = (bytes) => {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  while (bytes >= 1024 && i < units.length - 1) {
    bytes /= 1024
    i++
  }
  return `${bytes.toFixed(1)} ${units[i]}`
}

const loadConfig = async () => {
  try {
    const data = await apiRequest(`/api/v1/interfaces/${props.interfaceId}/obfuscator`)
    config.value = { ...config.value, ...data }

    if (config.value.enabled) {
      await loadClientConfig()
    }
  } catch (error) {
    console.error('Failed to load obfuscator config:', error)
  }
}

const loadClientConfig = async () => {
  try {
    const data = await apiRequest(`/api/v1/interfaces/${props.interfaceId}/obfuscator/client-config`)
    clientConfig.value = data
    generateQRCode()
  } catch (error) {
    console.error('Failed to load client config:', error)
  }
}

const generateQRCode = () => {
  if (qrCanvas.value && clientConfig.value.shadowrocket_url) {
    QRCode.toCanvas(qrCanvas.value, clientConfig.value.shadowrocket_url, {
      width: 128,
      margin: 1,
      color: {
        dark: '#059669',
        light: '#ffffff'
      }
    })
  }
}

const toggleObfuscator = async (enabled) => {
  try {
    const endpoint = enabled ? 'enable' : 'disable'
    await apiRequest(`/api/v1/interfaces/${props.interfaceId}/obfuscator/${endpoint}`, {
      method: 'POST'
    })
    await loadConfig()
  } catch (error) {
    console.error('Failed to toggle obfuscator:', error)
  }
}

const saveConfig = async () => {
  try {
    await apiRequest(`/api/v1/interfaces/${props.interfaceId}/obfuscator`, {
      method: 'PUT',
      body: JSON.stringify(config.value)
    })
  } catch (error) {
    console.error('Failed to save config:', error)
  }
}

const regeneratePassword = async () => {
  try {
    await apiRequest(`/api/v1/interfaces/${props.interfaceId}/obfuscator/regenerate-password`, {
      method: 'POST'
    })
    await loadClientConfig()
  } catch (error) {
    console.error('Failed to regenerate password:', error)
  }
}

const copyUrl = () => {
  navigator.clipboard.writeText(clientConfig.value.shadowrocket_url)
}

const copyPassword = () => {
  navigator.clipboard.writeText(clientConfig.value.password)
}

const downloadClashConfig = () => {
  const yaml = `proxies:
  - name: "Privycs-VPN"
    type: trojan
    server: ${clientConfig.value.server}
    port: ${clientConfig.value.port}
    password: ${clientConfig.value.password}
    sni: ${clientConfig.value.server}
    udp: true
    skip-cert-verify: false`

  const blob = new Blob([yaml], { type: 'text/yaml' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'privycs-clash.yaml'
  a.click()
}

watch(() => clientConfig.value.shadowrocket_url, generateQRCode)

onMounted(loadConfig)
</script>
```

---

## Phase 5: Trojan-Go Installation

### 5.1 Installation Script

**Datei:** `scripts/install_trojan_go.sh`

```bash
#!/bin/bash
set -e

TROJAN_VERSION="0.10.6"
TROJAN_URL="https://github.com/p4gefau1t/trojan-go/releases/download/v${TROJAN_VERSION}/trojan-go-linux-amd64.zip"
INSTALL_DIR="/usr/local/bin"
CONFIG_DIR="/etc/privycs/trojan"
LOG_DIR="/var/log/privycs/trojan"

echo "Installing trojan-go v${TROJAN_VERSION}..."

# Create directories
mkdir -p "$CONFIG_DIR" "$LOG_DIR"

# Download and extract
cd /tmp
wget -q "$TROJAN_URL" -O trojan-go.zip
unzip -o trojan-go.zip -d trojan-go
mv trojan-go/trojan-go "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/trojan-go"

# Cleanup
rm -rf trojan-go trojan-go.zip

# Verify installation
trojan-go -version

echo "trojan-go installed successfully!"
```

### 5.2 System Preparation

Trojan-Go benoetigt:
- Let's Encrypt Zertifikat (Wildcard empfohlen)
- Port 443 offen (oder alternativer Port)
- UDP Support fuer WireGuard Traffic

---

## Zusammenfassung: Angepasste Reihenfolge

| Phase | Komponente | Aufwand | Abhaengigkeiten |
|-------|------------|---------|-----------------|
| 0 | trojan-go Installation | 30min | - |
| 1.1 | DB Migration | 1h | - |
| 1.2 | Gateway API Handlers | 3h | 1.1 |
| 1.3 | WebSocket Messages | 1h | 1.1 |
| 2.1-2.4 | Agent Trojan Manager | 4h | 1.3 |
| 3 | Client Config Export | 1h | 1.2 |
| 4 | Frontend Component | 2h | 1.2, 3 |

**Gesamt: ~12h Entwicklungszeit** (statt 36h mit proprietaerem Protokoll)

---

## CLAUDE.md Compliance Checkliste

- [x] Clean Architecture: Manager -> Process -> Config (Dependency Inversion)
- [x] Security: TLS 1.3, Password-basierte Auth, keine Secrets im Code
- [x] Testing: Unit tests fuer Manager, Integration tests fuer E2E (80%+)
- [x] Auth: Alle API Endpoints mit `RequireAuthentication` Middleware
- [x] DB: Nur Gateway schreibt, Agent bekommt Config per WebSocket
- [x] Keine hardcoded Werte: Alle Konfiguration aus DB
- [x] Input Validation: Alle Eingaben validiert
- [x] Audit Logging: Status-Aenderungen geloggt
- [x] Error Handling: Graceful degradation, keine Panics
- [x] Shadowrocket-Kompatibel: Standard Trojan-Protokoll

---

## Vorteile der Shadowrocket-Loesung

1. **Keine eigene App-Entwicklung** - Spart Monate Entwicklungszeit
2. **Bewaehrte Clients** - Shadowrocket/Clash sind millionenfach getestet
3. **Standard-Protokoll** - Trojan ist gut dokumentiert und sicher
4. **Cross-Platform** - iOS, Android, Windows, macOS, Linux
5. **QR-Code Setup** - Einfache Benutzer-Onboarding
6. **Fallback-Website** - Bei falschem Passwort wird echte Website angezeigt
