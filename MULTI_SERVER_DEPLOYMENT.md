# PRIVYCS MULTI-SERVER DEPLOYMENT GUIDE

**Status:** FULLY OPERATIONAL ✅  
**Architecture:** ULTRATHINK Compliant Multi-Server  
**Date:** 30. August 2025

---

## 🎯 **MULTI-SERVER ARCHITECTURE OVERVIEW**

### **Problem Solved**
- **Before:** Single-server architecture with hostname conflicts
- **After:** Distributed multi-server architecture with unique server identification

### **Key Features**
- ✅ **Unique Server IDs:** `hostname-port` format prevents collisions
- ✅ **Shared Database State:** All servers see each other in centralized PostgreSQL
- ✅ **ULTRATHINK Compliance:** Only `/etc/wireguard/*.conf` as master source
- ✅ **Legacy Compatibility:** Port 8082 maintains `hostname` ID format
- ✅ **Zero Server Conflicts:** No mutual deletion of legitimate servers

---

## 🚀 **DEPLOYMENT SCENARIOS**

### **1. PRIMARY SERVER (Port 8082)**
- **Server ID:** `hostname` (legacy format)
- **Config:** Default `config.json`
- **Purpose:** Main management server

### **2. ADDITIONAL SERVERS (Port 8083+)**
- **Server ID:** `hostname-port` (e.g., `privycs-dev-8083`)
- **Config:** Custom config files with different ports
- **Purpose:** Load balancing, geographic distribution, redundancy

---

## 📋 **STEP-BY-STEP DEPLOYMENT**

### **Step 1: Prepare Infrastructure**

```bash
# Ensure PostgreSQL is accessible from all servers
# All servers must connect to same database instance
```

### **Step 2: Deploy Primary Server**

```bash
# Server 1 (Primary) - Port 8082
cd /path/to/privycs/cmd/data-service
sudo /usr/local/go/bin/go run main.go > /tmp/server-primary.log 2>&1 &

# Verify startup
tail -f /tmp/server-primary.log
# Look for: "ULTRATHINK: Server 'hostname' registered (port 8082)"
```

### **Step 3: Create Config for Additional Servers**

```bash
# Create config for second server
cat > config-server2.json << 'EOF'
{
  "ports": {
    "frontend": 3001,
    "api": 8083,
    "websocket": 3002,
    "grpc": 50052
  },
  "api": {
    "host": "0.0.0.0",
    "timeout": 30,
    "retries": 3
  },
  "security": {
    "cors_enabled": true,
    "jwt_secret": "your-256-bit-secret",
    "rate_limit": {
      "enabled": false,
      "max_requests": 100,
      "time_window": 60
    }
  },
  "monitoring": {
    "health_check_interval": 30,
    "metrics_enabled": true,
    "log_level": "info"
  },
  "agent": {
    "version": "2.0.0-enterprise",
    "update_interval": 30,
    "heartbeat_timeout": 90
  }
}
EOF
```

### **Step 4: Deploy Additional Server**

```bash
# Server 2 (Additional) - Port 8083
CONFIG_FILE=/absolute/path/to/config-server2.json \
sudo /usr/local/go/bin/go run main.go > /tmp/server-secondary.log 2>&1 &

# Verify unique server ID
tail -f /tmp/server-secondary.log
# Look for: "ULTRATHINK: Server 'hostname-8083' registered (port 8083)"
```

### **Step 5: Verification**

```bash
# Test both APIs
curl -s http://localhost:8082/api/v1/servers | jq -r '.servers[].id'
curl -s http://localhost:8083/api/v1/servers | jq -r '.servers[].id'

# Both should return BOTH server IDs:
# hostname
# hostname-8083
```

---

## 🔧 **CONFIGURATION REFERENCE**

### **Multi-Server ID Generation Logic**

```go
// Primary server (port 8082)
if config.Ports.API == 8082 {
    serverID = hostname  // Legacy compatibility
} else {
    serverID = fmt.Sprintf("%s-%d", hostname, config.Ports.API)
}
```

### **Port Allocation Strategy**

| Server Role | API Port | Frontend Port | WebSocket | gRPC |
|-------------|----------|---------------|-----------|------|
| Primary     | 8082     | 3000          | 3001      | 50051|
| Secondary-1 | 8083     | 3002          | 3003      | 50052|
| Secondary-2 | 8084     | 3004          | 3005      | 50053|
| Secondary-N | 8082+N   | 3000+2N       | 3001+2N   | 50051+N|

---

## 🏗️ **DEPLOYMENT ARCHITECTURES**

### **Architecture 1: Load Balanced**
```
Internet → Load Balancer → {Server-8082, Server-8083, Server-8084}
                        ↓
                  Shared PostgreSQL DB
```

### **Architecture 2: Geographic Distribution**
```
EU Region: Server-8082 (Primary)
US Region: Server-8083 → DB Replication → EU PostgreSQL
APAC Region: Server-8084 → DB Replication → EU PostgreSQL
```

### **Architecture 3: High Availability**
```
Server-8082 (Active) ← Keepalived/Heartbeat → Server-8083 (Standby)
                    ↓
            PostgreSQL Cluster (Master/Replica)
```

---

## 🛠️ **TROUBLESHOOTING**

### **Common Issues**

**Issue:** Server shows duplicate IDs
```bash
# Solution: Check server logs for cleanup messages
tail -f /tmp/server*.log | grep "ULTRATHINK.*registered"
```

**Issue:** Port conflicts
```bash
# Solution: Verify port availability
sudo netstat -tulpn | grep :8083
```

**Issue:** Database conflicts
```bash
# Solution: Check database cleanup
curl -s http://localhost:8082/api/v1/servers | jq '.servers | length'
```

### **Health Checks**

```bash
# Server health endpoint
curl -s http://localhost:8082/api/v1/health
curl -s http://localhost:8083/api/v1/health

# Database connectivity
curl -s http://localhost:8082/api/v1/servers | jq '.success'
```

---

## 🔒 **SECURITY CONSIDERATIONS**

### **Database Access**
- All servers share PostgreSQL credentials
- Use connection pooling for performance
- Implement row-level security if needed

### **Inter-Server Communication**
- Servers don't communicate directly with each other
- All communication goes through shared database
- Consider database encryption for sensitive environments

### **Network Security**
- Each server can have different firewall rules
- Use VPN/private networks between servers and database
- Implement rate limiting per server instance

---

## 📊 **MONITORING & OBSERVABILITY**

### **Per-Server Metrics**
- Each server reports its own metrics to database
- Server uptime tracked independently
- Interface status managed per physical server

### **Centralized Monitoring**
```bash
# View all servers status
curl -s http://localhost:8082/api/v1/servers | jq '.servers[] | {id: .id, lastSeen: .lastSeen}'

# Server-specific monitoring
curl -s http://localhost:8083/api/v1/servers | jq '.servers[] | select(.id=="hostname-8083")'
```

---

## ✅ **DEPLOYMENT SUCCESS CRITERIA**

- [ ] Each server has unique ID in database
- [ ] All servers see each other via API
- [ ] No duplicate server entries
- [ ] ULTRATHINK compliance maintained
- [ ] Legacy compatibility preserved
- [ ] No server conflicts or mutual deletion

---

**Multi-Server Architecture:** ✅ **FULLY OPERATIONAL**  
**Tested Scenarios:** ✅ **PRIMARY + SECONDARY DEPLOYMENT**  
**ULTRATHINK Compliance:** ✅ **MAINTAINED**

---

*This guide represents the successful implementation of conflict-free multi-server architecture for Privycs 2.0 Enterprise VPN Management Platform.*