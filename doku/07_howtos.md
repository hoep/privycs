# How-to-Anleitungen

Dieses Dokument enthält Anleitungen für häufige Aufgaben im Zusammenhang mit der Entwicklung, dem Testen und der Bereitstellung von Privycs.

## Entwicklungsumgebung

### Voraussetzungen

- Go 1.21+
- Node.js 20+
- Docker & Docker Compose
- PostgreSQL 16+
- Redis 7+

### Schnellstart

1.  **Klone das Repository:**

    ```bash
    git clone https://github.com/privycs/privycs.git
    cd privycs
    ```

2.  **Starte die Entwicklungsumgebung:**

    ```bash
    make dev
    ```

    Dieser Befehl startet alle erforderlichen Dienste wie PostgreSQL, Redis und NATS mit Docker Compose.

3.  **Starte die Backend-Services:**

    ```bash
    make run-gateway
    make run-agent
    ```

4.  **Starte das Frontend:**

    ```bash
    make frontend-dev
    ```

## Build

- **Alle Services erstellen:**

  ```bash
  make build-all
  ```

- **Einzelne Services erstellen:**

  ```bash
  make agent
  make gateway
  ```

- **Frontend erstellen:**

  ```bash
  make frontend-build
  ```

## Testen

- **Alle Tests ausführen:**

  ```bash
  make test
  ```

- **Unit-Tests ausführen:**

  ```bash
  make test-unit
  ```

- **Integrations-Tests ausführen:**

  ```bash
  make test-integration
  ```

- **Benchmarks ausführen:**

  ```bash
  make benchmark
  ```

## Datenbank-Migrationen

- **Migrationen ausführen:**

  ```bash
  make migrate-up
  ```

- **Migrationen zurücksetzen:**

  ```bash
  make migrate-down
  ```

- **Neue Migration erstellen:**

  ```bash
  make migrate-create NAME=your_migration_name
  ```

## Docker

- **Docker-Images erstellen:**

  ```bash
  make docker-build-all
  ```

- **Alle Services mit Docker Compose starten:**

  ```bash
  make docker-up
  ```

- **Alle Services stoppen:**

  ```bash
  make docker-down
  ```

## Code-Qualität

- **Linter ausführen:**

  ```bash
  make lint
  ```

- **Code formatieren:**

  ```bash
  make format
  ```

- **Sicherheits-Scans ausführen:**

  ```bash
  make security-scan
  ```
