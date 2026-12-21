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

### Continuous integration

The workflow at `.github/workflows/build.yml` calls the
central Golden Path reusable build workflow using a pinned
commit SHA rather than a mutable branch reference.

The reusable workflow provides:

- Container builds and application tests
- Persistent Docker BuildKit caching
- AWS authentication using GitHub Actions OIDC
- Commit SHA image tagging
- Idempotent ECR publishing
- Published image digest and immutable image reference outputs

### Workflow triggers

| Event | Behaviour |
|-------|-----------|
| Pull request | Build and test without publishing to ECR |
| Push to main | Build, test and publish or reuse an existing image |

### Repository variables

Configure the following GitHub Actions repository variables
for each generated service.

| Variable | Description |
|----------|-------------|
| `ECR_REPOSITORY` | Name of the service's existing ECR repository |
| `AWS_ROLE_ARN` | ARN of the service-specific publishing IAM role |
| `AWS_ACCOUNT_ID` | Expected 12-digit AWS account ID |

These variables are configuration values, not AWS credentials.

The ECR repository and IAM role must be provisioned before
publishing. The role must trust the authorised service
repository and restrict publishing to its own ECR repository.

Long-lived AWS access keys are not required.

### Workflow version management

Update the pinned workflow commit through a reviewed change
when adopting a new approved platform workflow version.

### Integration status

The caller has been implemented and validated locally using
actionlint.

The approved consumer workflow version, repository variable
provisioning and cross-repository workflow access remain
subject to platform team confirmation.

Live AWS publishing has not yet been verified.

Vulnerability scanning and SBOM generation are tracked
separately under TEAMCHARLI-42.

Shared Helm chart integration is pending confirmation of
the chart's configuration contract.
