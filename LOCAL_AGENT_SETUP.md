# Privycs Agent - Lokale Installation und Verbindung

**ULTRATHINK: Schritt-für-Schritt Agent Deployment für lokales Testing**

## Quick Start - Lokaler Agent Test

### 1. Agent Binary bauen

```bash
cd /home/privycs/projects/privycs/cmd/privycs-agent
./build.sh native
```

**Resultat**: `build/privycs-agent` (5MB binary)

### 2. Test Control Plane starten

```bash
# Terminal 1: Control Plane WebSocket Server
cd /home/privycs/projects/privycs/cmd/privycs-agent
go run test-websocket.go server
```

**Output**:
```
Test Control Plane starting on :9090
WebSocket endpoint: ws://localhost:9090/agent/ws
```

### 3. Agent lokal verbinden

```bash
# Terminal 2: Agent Client (Development Mode)
cd /home/privycs/projects/privycs/cmd/privycs-agent
sudo ./build/privycs-agent ws://localhost:9090/agent/ws local-test-agent
```

**Expected Output**:
```
Starting Privycs Agent 1.0.0
Agent ID: local-test-agent
Control Plane: ws://localhost:9090/agent/ws
Warning: Running without mTLS authentication (development mode)
Connected to Control Plane: ws://localhost:9090/agent/ws
Sending health status: {"agentId":"local-test-agent","version":"1.0.0",...}
```

### 4. Agent Commands testen

```bash
# Terminal 3: Test Interface Creation
curl -X POST http://localhost:9090/agent/command \
  -H "Content-Type: application/json" \
  -d '{
    "agentId": "local-test-agent",
    "type": "CREATE_INTERFACE",
    "params": {
      "name": "wg-test",
      "port": 51820,
      "address": "10.8.0.1/24",
      "dns": "1.1.1.1"
    }
  }'
```

## Production-Ready Deployment

### 1. Agent mit mTLS installieren

```bash
# Als root auf Zielserver
sudo /home/privycs/projects/privycs/cmd/privycs-agent/agent-deploy.sh
```

**Was passiert**:
```
✓ System requirements check
✓ Agent binary installation (/opt/privycs/privycs-agent)
✓ mTLS certificate generation (/etc/privycs/)
✓ systemd service configuration
✓ Agent service start
```

### 2. Agent Status prüfen

```bash
# Service Status
sudo systemctl status privycs-agent

# Live Logs
sudo journalctl -u privycs-agent -f

# Configuration
cat /etc/privycs/agent.conf
```

### 3. Control Plane URL konfigurieren

```bash
# Lokale Entwicklung
export CONTROL_PLANE_URL="ws://localhost:9090/agent/ws"

# Production 
export CONTROL_PLANE_URL="wss://control.privycs.com:8443/api/v1/agent/ws"

# Agent mit neuer URL starten
sudo systemctl restart privycs-agent
```

## Frontend Integration Testen

### 1. Frontend starten (läuft bereits)

```bash
cd /home/privycs/projects/privycs/frontend
npm run dev
# Frontend: http://localhost:3000/
```

### 2. Server Registry aufrufen

```
URL: http://localhost:3000/servers
```

**Features testen:**
- Server Registration (4-step wizard)
- Agent Status monitoring  
- Interface Management
- Agent Command execution
- Real-time health updates

### 3. Mock Agent Communication

```javascript
// Browser Console (F12)
// Test WebSocket connection zu Agent Hub
const ws = new WebSocket('ws://localhost:9090/agent/ws')
ws.onmessage = (event) => console.log('Agent message:', JSON.parse(event.data))
```

## Development Workflow

### Scenario 1: Agent Development Testing
```bash
# Terminal 1: Test Control Plane 
go run test-websocket.go server

# Terminal 2: Agent
sudo ./build/privycs-agent ws://localhost:9090/agent/ws dev-agent

# Terminal 3: Frontend
npm run dev

# Browser: http://localhost:3000/servers
```

### Scenario 2: Production-Like Testing
```bash
# Terminal 1: Real API Gateway (Port 8080)
cd /home/privycs/projects/privycs/services/api-gateway
go run cmd/main.go

# Terminal 2: Agent mit Production URL
sudo ./build/privycs-agent ws://localhost:8080/api/v1/agent/ws production-agent

# Terminal 3: Frontend
npm run dev

# Browser: http://localhost:3000/servers
```

### Scenario 3: Multi-Agent Testing
```bash
# Start 3 agents on different ports (different servers simuliert)
sudo ./build/privycs-agent ws://localhost:9090/agent/ws server-001-agent
sudo ./build/privycs-agent ws://localhost:9090/agent/ws server-002-agent  
sudo ./build/privycs-agent ws://localhost:9090/agent/ws server-003-agent
```

## Command Testing

### Interface Commands via Agent

```bash
# CREATE_INTERFACE
curl -X POST http://localhost:9090/agent/command \
  -d '{"agentId":"local-agent","type":"CREATE_INTERFACE","params":{"name":"wg0","port":51820,"address":"10.8.0.1/24"}}'

# GET_STATUS 
curl -X POST http://localhost:9090/agent/command \
  -d '{"agentId":"local-agent","type":"GET_STATUS","params":{}}'

# ADD_PEER
curl -X POST http://localhost:9090/agent/command \
  -d '{"agentId":"local-agent","type":"ADD_PEER","params":{"interface":"wg0","publicKey":"peer-key","allowedIPs":"10.8.0.2/32"}}'

# DELETE_INTERFACE
curl -X POST http://localhost:9090/agent/command \
  -d '{"agentId":"local-agent","type":"DELETE_INTERFACE","params":{"name":"wg0"}}'
```

## Troubleshooting

### Agent startet nicht
```bash
# Check permissions
ls -la /opt/privycs/privycs-agent

# Check service logs
sudo journalctl -u privycs-agent --no-pager -l

# Check WireGuard tools
which wg wg-quick

# Check network connectivity
curl -v ws://localhost:9090/agent/ws
```

### WebSocket Connection fails
```bash
# Check Control Plane
netstat -tlnp | grep 9090

# Test mit wscat
npm install -g wscat
wscat -c ws://localhost:9090/agent/ws
```

### WireGuard Commands fail
```bash
# Check root privileges
id
sudo -l

# Check kernel module
lsmod | grep wireguard
modinfo wireguard

# Test WireGuard manually
sudo wg genkey | sudo wg pubkey
```

---

**AGENT READY FOR DEPLOYMENT**
**Frontend: http://localhost:3000/servers**  
**Test Commands: Ready for Agent communication testing**