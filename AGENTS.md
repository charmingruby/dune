# Dune

Use the root Taskfile for orchestration. Applications live in `apps/` and Kubernetes resources in `k8s/`. Each service is an independent Go
module with its own dependencies and Lab conventions. Read the service's
`AGENTS.md` before working inside it.

Use the appropriate GitHub issue for product context, its decision record,
and acceptance criteria.

The Go module in `api/` provides shared HTTP request and response types.
OpenAPI documents live in `api/openapi/`.
Services import the root API module using their local module replacements.
The attack evidence schema lives at `api/openapi/attack-result.schema.json`.
