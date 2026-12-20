# Architecture

Dune runs independent Go services on Kubernetes. Ticket calls billing and
notification, and notification reads customer data. Each API service has
its own PostgreSQL database and migration files.

Shared HTTP contracts and OpenAPI documents live in `pkg/api/`. Telemetry
configuration lives in `pkg/o11y/`. Services consume the shared Go module
through local module replacements and use Erebor for infrastructure.

The Kubernetes bases define the workloads. Each scenario composes its
resources and access policies in `k8s/scenarios/`. The shared observability
stack collects application and Kubernetes signals for Grafana.

See [Scenarios](../../scenarios/README.md) for the policy differences.
