# Technische Architektur

Privycs basiert auf einer Microservices-Architektur, die eine hohe Skalierbarkeit, Flexibilität und Wartbarkeit gewährleistet. Die Plattform ist in zwei Hauptkomponenten unterteilt: das Control Plane und den Agenten.

## Control Plane

Das Control Plane ist das zentrale Nervensystem von Privycs. Es besteht aus einer Reihe von Go-Microservices, die für verschiedene Aspekte der Plattform verantwortlich sind.

### Control Plane Services

- **api-gateway:** Der API-Gateway dient als einziger Einstiegspunkt für alle Anfragen an die Plattform. Er ist auch für die Lastverteilung zuständig.
- **user-service:** Dieser Dienst ist für die Authentifizierung, Multi-Faktor-Authentifizierung (MFA) und die Benutzerverwaltung verantwortlich.
- **orchestrator-service:** Der Orchestrator-Service ist für die Orchestrierung von VPN-Servern über mehrere Standorte hinweg zuständig.
- **agent-registry:** Dieser Dienst verwaltet die Registrierung und den Zustand der Agenten.
- **security-service:** Der Security-Service implementiert Zero-Trust-Sicherheitsmodelle, Firewalls und Access Control Lists (ACLs).
- **monitoring-service:** Dieser Dienst ist für die Echtzeitüberwachung und Analyse der VPN-Infrastruktur verantwortlich.
- **analytics-service:** Der Analytics-Service analysiert den Datenverkehr und erstellt Berichte.
- **notification-service:** Dieser Dienst ist für die Benachrichtigung bei Alarmen und anderen Ereignissen zuständig.
- **worker-service:** Der Worker-Service führt Hintergrundaufgaben aus.

## Agent

Der Privycs-Agent ist ein leichtgewichtiger Go-Binary, der auf jedem physischen Server bereitgestellt wird. Er ist für die lokale Systemverwaltung und die Kommunikation mit dem Control Plane verantwortlich.

### Agenten-Architektur

- **privycs-agent:** Der Agent wird als einzelne Binärdatei auf jedem Server installiert.
- **WebSocket/gRPC-Verbindung:** Der Agent kommuniziert über eine sichere WebSocket- oder gRPC-Verbindung mit dem Control Plane.
- **Lokale Systembefehle:** Der Agent führt lokale Systembefehle aus, um WireGuard, iptables und nftables zu verwalten.
- **Systemmetriken:** Der Agent sammelt Systemmetriken und meldet den Zustand an den Monitoring-Service.

## Technologie-Stack

### Backend

- **Sprache:** Go 1.21+ mit Generics
- **Framework:** Fiber v3 (High-Performance)
- **API:** OpenAPI 3.1 mit automatischer Codegenerierung
- **Inter-Service-Kommunikation:** gRPC mit Protocol Buffers
- **Datenbank:** PostgreSQL 16+ mit nativer JSON-Unterstützung
- **Cache:** Redis Cluster
- **Message Queue:** NATS JetStream

### Frontend

- **Framework:** Vue 3.4+ mit Composition API
- **Sprache:** TypeScript (strict mode)
- **Styling:** Tailwind CSS
- **State Management:** Pinia
- **Build-Tool:** Vite

### Infrastruktur

- **Containerisierung:** Docker mit Multi-Stage-Builds
- **Orchestrierung:** Kubernetes mit Helm-Charts
- **Service Mesh:** Istio/Linkerd für mTLS
- **Monitoring:** Prometheus + Grafana + Jaeger
- **Secrets:** HashiCorp Vault
