# Konfiguration

Privycs wird über eine Kombination aus Konfigurationsdateien und Umgebungsvariablen konfiguriert. Die Hauptkonfigurationsdateien befinden sich im `config`-Verzeichnis.

## Hauptkonfigurationsdatei

Die zentrale Konfigurationsdatei ist `config/privycs.json`. Sie enthält die Konfiguration für die verschiedenen Komponenten der Plattform, einschließlich Agent, Gateway, Datenbank, Frontend und Sicherheit.

### Beispielkonfiguration (`config/privycs.json`)

```json
{
  "agent": {
    "api_port": 8080,
    "gateway_url": "wss://gateway.privycs.com/ws/agent",
    "location": "privycs-dev",
    "metrics_collection_interval": "2s",
    "metrics_port": 8081,
    "monitoring_enabled": true,
    "server_id": "agent-privycs-dev",
    "wireguard_monitor_interval": "2s",
    "crowdsec_report_interval": "5m",
    "firewall_drift_check_interval": "30s"
  },
  "database": {
    "connection_timeout": "30s",
    "host": "localhost",
    "max_connections": 25,
    "name": "privycs",
    "password": "21*YOcJ%cEsbRAAA",
    "port": 5432,
    "ssl_mode": "disable",
    "username": "privycs"
  },
  "environment": "production",
  "frontend": {
    "api_base_url": "https://app.privycs.com",
    "host": "0.0.0.0",
    "latency_api_url": "https://gateway.privycs.com/api/v1/latency",
    "port": 3000,
    "websocket_url": "wss://gateway.privycs.com/ws"
  },
  "gateway": {
    "cert_file": "./scripts/ssl/certbot/config/live/privycs.com/fullchain.pem",
    "cors_origins": [
      "http://localhost:3000",
      "http://10.100.10.150:3000",
      "https://localhost:3000",
      "https://app.privycs.com",
      "https://gateway.privycs.com"
    ],
    "host": "0.0.0.0",
    "key_file": "./scripts/ssl/certbot/config/live/privycs.com/privkey.pem",
    "port": 8090,
    "tls_enabled": false,
    "websocket_enabled": true
  },
  "logging": {
    "enable_debug": false,
    "format": "json",
    "level": "info"
  },
  "security": {
    "csrf_enabled": true,
    "jwt_secret": "***REMOVED***",
    "rate_limiting": {
      "enabled": true,
      "requests_per_minute": 100
    }
  }
}
```

## Datenbankkonfiguration

Die Datenbankverbindung wird in der Datei `config/database.yml` konfiguriert. Diese Datei enthält separate Konfigurationen für die Entwicklungs-, Staging-, Produktions- und Testumgebungen.

### Beispielkonfiguration (`config/database.yml`)

```yaml
development:
  adapter: postgresql
  host: localhost
  port: 5432
  database: privycs_development
  username: privycs
  password: # Set via PRIVYCS_DB_PASSWORD environment variable
  sslmode: disable
  pool_size: 10
```

## Docker Compose

Die `docker-compose.yml`-Datei wird verwendet, um die Entwicklungsumgebung zu definieren und die verschiedenen Dienste zu starten. Sie enthält die Konfiguration für die Datenbank, den Cache, die Message Queue und die Privycs-Microservices.

### Beispielkonfiguration (`docker-compose.yml`)

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:16
    environment:
      POSTGRES_DB: privycs_dev
      POSTGRES_USER: privycs
      POSTGRES_PASSWORD: dev_password_change_in_prod
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts/init-db.sql:/docker-entrypoint-initdb.d/init-db.sql
    ports:
      - "5432:5432"

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  api-gateway:
    build:
      context: .
      dockerfile: ./services/api-gateway/Dockerfile
    ports:
      - "8080:8080"
    environment:
      - CONFIG_PATH=/etc/privycs/api-gateway.yaml
      - DB_HOST=postgres
      - REDIS_HOST=redis
```

## Umgebungsvariablen

Zusätzlich zu den Konfigurationsdateien können viele Aspekte von Privycs über Umgebungsvariablen konfiguriert werden. Dies ist besonders nützlich für die Konfiguration in Produktionsumgebungen und für die Übergabe von sensiblen Daten wie Passwörtern und API-Schlüsseln.
