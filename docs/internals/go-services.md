# Go services

The repository uses one Go module, `github.com/charmingruby/dune`, with
`go.mod` and `go.sum` at the root. Each deployable binary has its own entry point
in `cmd/`. Its domain code and runtime configuration live in `internal/`.
Shared HTTP types live in `pkg/api/`, and telemetry helpers live in `pkg/o11y/`.

| Binary | Domain code | Runtime and deployment assets |
| --- | --- | --- |
| [ticket](../../cmd/ticket) | [ticket](../../internal/ticket) | [apps/ticket](../../apps/ticket) |
| [billing](../../cmd/billing) | [billing](../../internal/billing) | [apps/billing](../../apps/billing) |
| [customer](../../cmd/customer) | [customer](../../internal/customer) | [apps/customer](../../apps/customer) |
| [notification](../../cmd/notification) | [notification](../../internal/notification) | [apps/notification](../../apps/notification) |
| [jwt-issuer](../../cmd/jwt-issuer) | [jwtissuer](../../internal/jwtissuer) | [apps/jwt-issuer](../../apps/jwt-issuer) |
| [threat](../../cmd/threat) | CLI scaffold | [apps/threat](../../apps/threat) |

Each binary has a separate Dockerfile and image. Build from the repository
root so Docker can read the shared module files. Service Taskfiles keep the
working directory under `apps/<app>` so local `.env` files, Compose files and
built binary paths still resolve there.

## Request flow

The HTTP endpoint decodes and validates the request, calls a use case and
writes the response. The use case owns business rules and coordinates the
repository and outbound clients. Repositories own SQL and persistence.
Keep request validation at the boundary and business invariants in the domain.

Follow the [Lab guides](https://github.com/charmingruby/qwer/blob/main/docs/lab/README.md)
for package boundaries and use [Erebor](https://github.com/charmingruby/qwer/blob/main/docs/erebor/README.md)
directly for infrastructure and HTTP helpers. Keep application
wiring scoped to the service. Outbound clients implement interfaces owned by
the consuming service. Use the ticket service as a reference for the package
layout and the notification customer client as an example of an outbound
integration. Keep imports between services limited to shared contracts in
`pkg/api/`. Service-to-service calls go through HTTP.

## Data

Each business service owns its PostgreSQL database and SQL migration pairs
under `internal/<service>/db/migration/`. The Kubernetes migration Job applies
the files for its service before workloads start. Review down migrations before
using them because they may drop data.

## Changes

Read the service README for its behavior and failure handling. Use the
[root Taskfile](commands.md#applications) for orchestration. Preserve existing
tests and only add or run automated tests when explicitly requested.
[Go module migration validation](go-layout-validation.md) records the checks run
against this layout.
