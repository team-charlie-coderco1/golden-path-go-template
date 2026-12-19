# Golden Path Go Service Template

A lightweight Go web service starter for the Team Charlie
Golden Path internal developer platform.

## Features

- Go HTTP server using the standard library
- Configurable application port (default: 8080)
- Liveness and readiness endpoints
- Automated application tests
- Multi-stage Docker build
- Minimal scratch runtime image
- Non-root execution (UID/GID 65532)
- Trusted CA certificates for outbound HTTPS

## Local development

Prerequisites: Go 1.27.4 and Docker.

Run the application:

    go run .

Run tests and static analysis:

    go test -v ./...
    go vet ./...

## Build and run with Docker

    docker build -t service-template-go:local .

    docker run --rm -p 127.0.0.1:8080:8080 \
      service-template-go:local

## Endpoints

| Endpoint | Purpose |
|----------|---------|
| / | Starter application response |
| /healthz | Liveness check |
| /readyz | Readiness check |

Verify the endpoints:

    curl --fail http://localhost:8080/
    curl --fail http://localhost:8080/healthz
    curl --fail http://localhost:8080/readyz

## Configuration

The PORT environment variable overrides the default port
of 8080. Container and deployment port configuration must
match the application port.

## Health checks

The starter application has no external dependencies.
Both health endpoints return HTTP 200 while the server
is responding.

Services with external dependencies should extend their
readiness checks as appropriate.

Liveness checks should not fail solely because an external
dependency is temporarily unavailable.

## Platform integration

The reusable build workflow and shared Helm chart
integration are pending confirmation of their contracts.
