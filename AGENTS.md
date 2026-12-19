# Dune

Use the root Taskfile for orchestration. Applications live in `apps/` and Kubernetes resources in `k8s/`. Each service is an independent Go
module with its own dependencies and Lab conventions. Read the service's
`AGENTS.md` before working inside it.

Use the appropriate GitHub issue for product context, its decision record,
and acceptance criteria.

The Go module in `pkg/` provides shared HTTP types in `pkg/api/` and Dune telemetry in `pkg/o11y/`.
OpenAPI documents live in `pkg/api/openapi/`.
Services import the shared module using their local module replacements.
The attack evidence schema lives at `pkg/api/openapi/attack-result.schema.json`.
