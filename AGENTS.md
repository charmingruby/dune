# Dune

- Use the root Taskfile for orchestration.
- Read the service's `AGENTS.md` before changing its code.
- Follow existing Erebor conventions and service boundaries.
- Keep scenarios independently configurable.
- Reuse shared tasks and manifests where appropriate.
- Write repository documentation in English.
- Consult the relevant GitHub issue for product decisions.

Applications live in `apps/`, Kubernetes resources in `k8s/`, and shared
contracts and telemetry in `pkg/`. See [Documentation](docs/README.md).
