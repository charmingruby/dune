# Go services

Each application is an independent Go module under `apps/`. Shared HTTP
types live in `pkg/api/` and telemetry helpers in `pkg/o11y/`. Services use
local module replacements for `pkg/` and pinned Erebor dependencies.

## Request flow

The HTTP endpoint decodes and validates the request, calls a usecase and
writes the response. The usecase owns business rules and coordinates the
repository and outbound clients. Repositories own SQL and persistence.
Keep request validation at the boundary and business invariants in the domain.

The API entry point starts infrastructure and calls the domain package's
`New` function. That function assembles repositories, outbound clients, and
usecases. The `http/endpoint/endpoint.go` file registers routes, and each
operation has its own handler file.

Use Erebor directly for infrastructure and HTTP helpers. Keep application
wiring in the service and avoid wrappers that only re-export Erebor APIs.
Outbound clients implement interfaces owned by the consuming service. Use the
ticket service as a reference for the package layout and the notification
customer client as an example of an outbound integration.

## Data

Each service owns its PostgreSQL database and SQL migration pairs under
`db/migration/`. The Kubernetes migration Job applies these files before
workloads start. Review down migrations before using them because they may
drop data. Services communicate through HTTP, without reading each other's
databases.

When adding PostgreSQL integration tests, call `postgrex.ConnectContainer`
directly with the service's database name and `db/migration`. Erebor applies
the migrations and registers cleanup for the test database.

## Changes

Keep service dependencies independent. Read the service README for its
behavior and failure handling. Use the root Taskfile for orchestration.
Preserve existing tests and only add or run automated tests when explicitly
requested. Build and syntax checks can be used to verify changes.
