# Agent Encryption Setup Guide

## Korrekte Architektur: Agent → Gateway → Database

```
┌─────────────────┐    HTTP POST (JSON)    ┌─────────────────┐    PostgreSQL    ┌─────────────────┐
│                 │    /api/v1/agent/      │                 │                   │                 │
│     AGENT       │    wireguard/sync      │     GATEWAY     │ ──────────────► │   DATABASE      │
│                 │ ────────────────────► │                 │                   │                 │
│ • Read .conf    │                        │ • Receive       │                   │ • Store         │
│ • Encrypt keys  │                        │   encrypted     │                   │   encrypted     │
│ • Send to GW    │                        │   payload       │                   │   keys          │
└─────────────────┘                        │ • Store in DB   │                   └─────────────────┘
                                           └─────────────────┘
```

## Agent Environment Variables

```bash
# Required for agent encryption
export PRIVYCS_AGENT_ENCRYPTION_KEY="base64-encoded-32-byte-key"
export PRIVYCS_GATEWAY_URL="https://gateway.privycs.com"
export PRIVYCS_AGENT_TOKEN="agent_unique_token"
export PRIVYCS_AGENT_ID="agent-001"
```

## Key Generation

```bash
# Generate 32-byte encryption key
openssl rand -base64 32

# Example output:
# ***REMOVED***
```

## Agent Configuration

```go
// cmd/agent/main.go
func main() {
    // Verify encryption key is set
    encKey := os.Getenv("PRIVYCS_AGENT_ENCRYPTION_KEY")
    if encKey == "" {
        log.Fatal("PRIVYCS_AGENT_ENCRYPTION_KEY environment variable required")
    }
    
    // Initialize WireGuard monitor with encryption
    monitor, err := wireguard.NewWireGuardMonitor(
        dbConnString, 
        os.Getenv("PRIVYCS_AGENT_ID"), 
        5*time.Minute,
    )
    if err != nil {
        log.Fatal("Failed to initialize WireGuard monitor:", err)
    }
    
    // Start monitoring
    monitor.Start()
}
```

## Gateway Configuration

```go
// cmd/gateway/main.go
func main() {
    router := mux.NewRouter()
    
    // Add WireGuard sync endpoints
    addWireGuardSyncRoutes(router)
    
    // Start server
    log.Println("Gateway listening on :8080")
    http.ListenAndServe(":8080", router)
}
```

## Database Schema Updates

```sql
-- Already applied:
ALTER TABLE wireguard_interfaces ADD COLUMN private_key_encrypted TEXT;
ALTER TABLE wireguard_peers ADD COLUMN preshared_key_encrypted TEXT;

-- Verify columns exist:
\d wireguard_interfaces
\d wireguard_peers
```

## Workflow

### 1. Agent Reads Config Files
```bash
# Agent scans /etc/wireguard/*.conf
sudo find /etc/wireguard -name "*.conf" -type f
```

### 2. Agent Encrypts Sensitive Data
```go
// Extract from .conf file
privateKey := "cFGk7wNHA5zZCHKEJhIHQ7yTUOPMsKaZY88F8rGCF10="
presharedKey := "1rVQK+uuAwIGamoxOeHFURlGRZoR3lsiANI0/SHJLXU="

// Encrypt with AES-256-GCM
encryptedPrivateKey := encryption.EncryptKey(privateKey)
encryptedPresharedKey := encryption.EncryptKey(presharedKey)

// Clear from memory
encryption.ClearKey(&privateKey)
encryption.ClearKey(&presharedKey)
```

### 3. Agent Sends to Gateway
```json
POST /api/v1/agent/wireguard/sync
{
  "agent_id": "agent-001",
  "interface_name": "wg0",
  "private_key_encrypted": "base64-encrypted-data",
  "public_key": "unencrypted-public-key",
  "peers": [
    {
      "public_key": "peer-public-key",
      "preshared_key_encrypted": "base64-encrypted-preshared"
    }
  ]
}
```

### 4. Gateway Stores in Database
```sql
INSERT INTO wireguard_interfaces (
  agent_id, interface_name, private_key_encrypted, public_key
) VALUES (
  'agent-001', 'wg0', 'encrypted-private-key', 'public-key'
);

INSERT INTO wireguard_peers (
  interface_id, public_key, preshared_key_encrypted
) VALUES (
  1, 'peer-public-key', 'encrypted-preshared-key'
);
```

## Security Benefits

✅ **Private Keys never stored in plaintext**  
✅ **Agent encrypts before sending**  
✅ **Gateway receives already encrypted**  
✅ **Database only stores encrypted data**  
✅ **Keys cleared from memory after encryption**  
✅ **Separate encryption per agent**  

## Testing

```bash
# Test agent encryption
PRIVYCS_AGENT_ENCRYPTION_KEY="***REMOVED***" \
PRIVYCS_GATEWAY_URL="http://localhost:8080" \
PRIVYCS_AGENT_TOKEN="test_token" \
PRIVYCS_AGENT_ID="test-agent" \
./agent

# Test gateway endpoint
curl -X POST http://localhost:8080/api/v1/agent/wireguard/sync \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer test_token" \
  -H "X-Agent-ID: test-agent" \
  -d '{"agent_id":"test-agent","interface_name":"wg0",...}'
```

## Troubleshooting

**Error: "PRIVYCS_AGENT_ENCRYPTION_KEY not set"**
```bash
# Generate and set encryption key
export PRIVYCS_AGENT_ENCRYPTION_KEY=$(openssl rand -base64 32)
```

**Error: "Gateway returned status 401"**
```bash
# Check agent token
export PRIVYCS_AGENT_TOKEN="valid_agent_token"
```

**Error: "Failed to encrypt key"**
```bash
# Verify key is 32 bytes (44 base64 chars)
echo $PRIVYCS_AGENT_ENCRYPTION_KEY | base64 -d | wc -c
# Should output: 32
```