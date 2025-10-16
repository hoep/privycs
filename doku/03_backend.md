# Backend-Dokumentation

Das Backend von Privycs ist in Go geschrieben und basiert auf einer Microservices-Architektur. Jeder Dienst ist für einen bestimmten Aspekt der Plattform verantwortlich und kommuniziert mit anderen Diensten über gRPC.

## Verzeichnisstruktur

Die Backend-Services befinden sich im `cmd`-Verzeichnis. Jeder Dienst hat sein eigenes Unterverzeichnis, das den Code und die zugehörigen Dateien enthält.

```
privycs/
├── cmd/               # Microservices
│   ├── api-gateway/     # API-Gateway & Load Balancer
│   ├── user-service/    # Authentifizierung, MFA, Benutzerverwaltung
│   ├── orchestrator-service/ # Multi-Server VPN Orchestration
│   ├── agent-registry/  # Agenten-Registrierung & Zustand
│   ├── security-service/ # Zero-Trust, Firewall, ACL
│   ├── monitoring-service/ # Echtzeit-Monitoring & Analytics
│   ├── analytics-service/ # Traffic-Analyse & Reporting
│   ├── notification-service/ # Benachrichtigungen & Kommunikation
│   └── worker-service/    # Hintergrund-Job-Verarbeitung
└── internal/            # Geteilter Code
```

## Go-Module

Privycs verwendet eine Reihe von Go-Modulen, um die Funktionalität zu implementieren. Die wichtigsten Module sind in der `go.mod`-Datei aufgeführt:

- **github.com/gofiber/fiber/v3:** Ein auf `fasthttp` basierendes, performantes Web-Framework.
- **github.com/golang-jwt/jwt/v4:** Zur Erstellung und Überprüfung von JSON Web Tokens (JWTs).
- **github.com/google/uuid:** Zur Erzeugung von UUIDs.
- **github.com/gorilla/websocket:** Eine Implementierung des WebSocket-Protokolls.
- **github.com/lib/pq:** Der offizielle PostgreSQL-Treiber für Go.
- **github.com/oschwald/geoip2-golang:** Zur Geolokalisierung von IP-Adressen.
- **github.com/pquerna/otp:** Zur Implementierung von Einmal-Passwörtern (TOTP/HOTP).
- **github.com/shirou/gopsutil/v3:** Zum Sammeln von Systemmetriken.
- **github.com/skip2/go-qrcode:** Zur Erzeugung von QR-Codes.
- **golang.org/x/crypto:** Kryptographische Funktionen.
- **google.golang.org/grpc:** Ein High-Performance-RPC-Framework.
- **google.golang.org/protobuf:** Protocol Buffers für die Datenserialisierung.

## Datenbank

Privycs verwendet PostgreSQL als Hauptdatenbank. Die Datenbankmigrationen befinden sich im `database/migrations`-Verzeichnis und werden mit `migrate` verwaltet. Die Datenbankverbindung wird über die `database.yml`-Datei konfiguriert.
