# service-template-go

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
central Golden Path reusable build workflow. The version it
uses is set in that file.

The reusable workflow provides:

- Container builds and application tests
- Persistent Docker BuildKit caching
- AWS authentication using GitHub Actions OIDC
- Commit SHA image tagging
- Idempotent ECR publishing
- Published image digest and immutable image reference outputs

### Workflow triggers

| Event | Behaviour |
|---|---|
| Pull request | Build and test only |
| Push to main | Build, test and publish, or reuse an existing image |

### Image repository and publishing role

This repository needs no repository variables.
The build takes its names from the repository's own name:

- ECR repository: `linkly-svc-<repository name>`
- Publishing IAM role: `linkly-svc-<repository name>-publish`

The front door opens a Terraform pull request for both. Until it is
merged and applied, a push to main fails at the AWS login.

AWS authentication uses GitHub Actions OIDC. Long-lived AWS
access keys are not used. The role trusts only this repository
and its main branch, and can publish only to its own ECR repository.

### Workflow version management

Change the workflow version in `.github/workflows/build.yml`
through a reviewed pull request when adopting a new approved
platform workflow version.

### Shared Helm chart

The root-level `values.yaml` provides deployment defaults
for the shared service chart maintained in:

https://github.com/team-charlie-coderco1/golden-path-gitops

Chart location: `charts/service`.

This repository does not maintain a separate Helm chart.
Deployment templates are managed centrally by the platform.

### Service naming

The shared chart derives the service name from the Helm
release name rather than a separate `name` value.

The front door adds `services/<name>/dev` and
`services/<name>/prod` in the GitOps repository. Argo CD
creates one application per environment, named `<name>-dev`
and `<name>-prod`.

### Deployment defaults

| Configuration | Default |
|---------------|---------|
| Application port | 8080 |
| Liveness path | /healthz |
| Readiness path | /readyz |
| CPU request | 50m |
| Memory request | 64Mi |
| CPU limit | 200m |
| Memory limit | 128Mi |

These resource settings are initial defaults, not
production capacity recommendations.

### Required service configuration

The following values must be populated before deployment:

| Value | Purpose |
|-------|---------|
| `team` | Owning team |
| `owner` | Service ownership metadata |
| `image.repository` | Published container image repository |
| `image.tag` | Image version for traceability |
| `image.digest` | Immutable published image digest |

The shared chart deploys images using the repository and
digest. The image tag provides version traceability.

Required service-specific values are intentionally left
empty in the starter.