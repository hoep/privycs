# Privycs 2.0 Service Management

## Quick Start

### Start All Services
```bash
./start-privycs.sh
```

### Stop All Services
```bash
./stop-privycs.sh
```

### Stop All Services and Clean Logs
```bash
./stop-privycs.sh --clean-logs
# or
./stop-privycs.sh -c
```

## Service Architecture

### Core Services
- **Frontend** (Port 3000) - Vue.js Development Server
- **Data Service** (Port 8080) - Core API Backend
- **Config Server** (Port 8082) - Configuration Management & Proxy
- **WireGuard Deploy** (Port 8081) - VPN Management Service

### Service Dependencies
1. **Data Service** - Must start first (provides core APIs)
2. **Config Server** - Proxies requests to Data Service
3. **WireGuard Deploy** - Independent VPN management
4. **Frontend** - Connects to Config Server for API access

## Configuration

All ports are configured in `frontend/public/config.json`:
```json
{
  "ports": {
    "frontend": 3000,
    "api": 8080,
    "config": 8082,
    "wireguard": 8081
  }
}
```

## Health Checks

### Backend Services
```bash
curl http://localhost:8080/health  # Data Service
curl http://localhost:8082/health  # Config Server  
curl http://localhost:8081/health  # WireGuard Deploy
```

### Frontend
```bash
curl http://localhost:3000/        # Frontend (HTML response)
```

## Development Workflow

1. **Start Development Environment:**
   ```bash
   ./start-privycs.sh
   ```

2. **Access Applications:**
   - Frontend: http://localhost:3000
   - API Documentation: http://localhost:8080/health
   - Configuration: http://localhost:8082/api/v1/config

3. **View Service Logs:**
   ```bash
   tail -f /tmp/privycs-data-service.log
   tail -f /tmp/privycs-config-server.log
   tail -f /tmp/privycs-wireguard-deploy.log
   tail -f /tmp/privycs-frontend.log
   ```

4. **Stop Development Environment:**
   ```bash
   ./stop-privycs.sh
   ```

## Troubleshooting

### Port Conflicts
If services fail to start due to port conflicts:
```bash
# Check what's using the ports
ss -tlnp | grep -E ':(3000|8080|8082|8081)'

# Kill specific processes
sudo lsof -ti:3000 | xargs kill -9
```

### Service Startup Failures
1. Check logs in `/tmp/privycs-*.log`
2. Verify dependencies (Go, Node.js, npm)
3. Ensure config.json is valid JSON
4. Check file permissions

### Database Connection Issues
- Ensure PostgreSQL is running and accessible
- Check database connection strings in service configurations
- Verify database schema is properly migrated

## Advanced Usage

### Manual Service Management
```bash
# Start individual services
cd services/data-service && go run cmd/data-service/main.go cmd/data-service/metrics_repository.go &
cd cmd/config-server && go run main.go &
cd cmd/wireguard-deploy && go run main.go &
cd frontend && npm run dev &
```

### Custom Ports
Modify `frontend/public/config.json` and restart services:
```bash
./stop-privycs.sh
# Edit config.json
./start-privycs.sh
```

### Production Deployment
For production, build optimized versions:
```bash
# Build Frontend
cd frontend && npm run build

# Build Go Services
cd services/data-service && go build -o data-service cmd/data-service/main.go cmd/data-service/metrics_repository.go
cd cmd/config-server && go build -o config-server main.go
cd cmd/wireguard-deploy && go build -o wireguard-deploy main.go
```

## Service Integration

### API Flow
```
Frontend (3000) → Config Server (8082) → Data Service (8080)
                                      → WireGuard Deploy (8081)
```

### CORS Configuration
All services are configured with proper CORS headers for development:
- `Access-Control-Allow-Origin: *`
- `Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS`
- `Access-Control-Allow-Headers: Content-Type, Authorization`

### Authentication
- JWT tokens for API authentication
- mTLS certificates for agent communication
- Role-based access control (RBAC)

## ULTRATHINK Compliance

These scripts follow ULTRATHINK principles:
- ✅ No hardcoded values - all configuration from config.json
- ✅ Professional logging with timestamps and colors
- ✅ Comprehensive error handling and validation
- ✅ Health checks for all services
- ✅ Graceful shutdown with proper cleanup
- ✅ PID-based process management
- ✅ Enterprise-grade service orchestration