# Dune

- Use the root Taskfile for orchestration.
- Read the service's `AGENTS.md` before changing its code.
- Follow existing Erebor conventions and service boundaries.
- See [Go service conventions](docs/internals/go-services.md) for package boundaries.
- Preserve automated tests and only add or run them when explicitly requested.
- Keep scenarios independently configurable.
- Reuse shared tasks and manifests where appropriate.
- Write repository documentation in English.
- Consult the relevant GitHub issue for product decisions.

Scenario documentation and Hurl requests live in `scenarios/`.
Applications live in `apps/`, Kubernetes resources in `k8s/`, and shared
contracts and telemetry in `pkg/`. See [Documentation](docs/README.md).
