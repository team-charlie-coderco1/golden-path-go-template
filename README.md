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

| Repository | Event | Behaviour |
|---|---|---|
| Template | Pull request | Build and test only |
| Template | Push to main | Build and test only |
| Generated service | Pull request | Build and test only |
| Generated service | Push to main | Build, test and publish or reuse an existing image |

The central workflow excludes template repositories from
publishing input validation, image artifact creation and
ECR publishing.

### Image repository and publish role

A generated service needs no repository variables. The build takes
the names from the repository's own name:

| What | Name |
|------|------|
| ECR repository | `linkly-svc-<repository name>` |
| Publishing IAM role | `linkly-svc-<repository name>-publish` |
| AWS account | the platform account, set in `build.yml` |

The front door opens a Terraform pull request for the repository and
the role (the `shared` folder). Until that pull request is merged and
applied, a push to main fails at the AWS login. A pull request build
only checks the inputs and builds the image.

The role trusts only the main branch of the generated service
repository, and can push only to its own ECR repository.

The template repository itself does not publish.

AWS OIDC role trust must authorise only the intended
generated service repository and publishing branch.
Workflow conditions control publishing behaviour;
AWS role trust and IAM permissions enforce authorisation.

Long-lived AWS access keys are not required.

### Workflow version management

Update the pinned workflow commit through a reviewed change
when adopting a new approved platform workflow version.

Current approved workflow commit:

`78744965e1569528c1e5c2a711d91f83dea0db16`

Source: golden-path develop, PR #69.

https://github.com/team-charlie-coderco1/golden-path/pull/69

### Integration status

The caller has been implemented and validated locally using
actionlint.

The template publishing guard has been independently
reviewed and merged into golden-path develop in PR #69.

The caller pins the approved squash commit.

Outstanding integration verification:

- Template main build succeeds with publishing skipped.
- Generated service main build and ECR publishing succeed.
- Service-specific AWS OIDC trust (the publish role from the shared Terraform pull request).
- Cross-repository workflow execution.

Live AWS publishing has not yet been verified.

Vulnerability scanning and SBOM generation are tracked
separately under TEAMCHARLI-42.

### Shared Helm chart

The root-level `values.yaml` provides deployment defaults
for the shared service chart maintained in:

https://github.com/team-charlie-coderco1/golden-path-gitops

Chart location: `charts/service`.

The template does not maintain a separate Helm chart.
Deployment templates are managed centrally by the platform.

### Service naming

The shared chart derives the service name from the Helm
release name rather than a separate `name` value.

The ApplicationSet implementation in the GitOps repository
(`appsets/services.yaml`, branch `feat/first-service-whoami`)
uses the basename of `services/<name>/` as the Application
name, Helm release name and Kubernetes namespace.

This naming contract has been agreed with the platform lead
and verified against the ApplicationSet implementation.
Merge into GitOps main and live deployment verification
remain platform integration dependencies.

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
empty in the starter template.

### Local Helm validation

Validation was performed against:

- Chart: service
- Chart version: 0.1.0
- Helm version: v4.3.3
- GitOps revision: `e91d56c7fb1b9da6662b82a4b1c0d3c183a155bd`

Validation results:

- Strict Helm lint passed.
- ServiceAccount, Service, Deployment and Ingress rendered.
- Service selectors, ports and probe paths were reviewed.
- Seven missing required value tests were rejected.
- One malformed image digest test was rejected.

Synthetic ownership and image metadata were used only
for local rendering tests and must not be deployed.

### Container security compatibility

The application was tested locally with:

- Non-root execution using UID/GID 65532
- Read-only root filesystem
- All Linux capabilities dropped
- No new privileges
- CPU limit of 200m
- Memory limit of 128Mi

All three application endpoints returned HTTP 200.

A fresh-container smoke test using bounded readiness
polling also passed.

### Deployment verification status

Local Helm rendering and hardened container compatibility
have been verified.

Live Kubernetes deployment, Argo CD reconciliation,
AWS publishing, Pod Identity, ingress, DNS and production
load capacity have not been verified by these tests.
