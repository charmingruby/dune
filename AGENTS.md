# Dune

- Use the root Taskfile for orchestration.
- Read the relevant [service guide](docs/README.md#services) before changing its code.
- Follow [Lab guides in qwer](https://github.com/charmingruby/qwer/blob/main/docs/lab/README.md) for package boundaries and [the Erebor guides](https://github.com/charmingruby/qwer/blob/main/docs/erebor/README.md) for reusable APIs.
- Preserve automated tests and only add or run them when explicitly requested.
- Keep scenarios independently configurable.
- Reuse shared tasks and manifests where appropriate.
- Write repository documentation in English.
- Consult the relevant GitHub issue for product decisions.

Scenario documentation and Hurl requests live in `scenarios/`.
Go entry points and local development files live in `cmd/`, service domains
in `internal/`, and typed configuration in `config/`. Each service owns its
migrations under `db/<service>/migration/`. Shared seed files live in `db/seed/`. Dockerfiles
live in `deploy/`, Kubernetes resources in `k8s/`, and shared contracts and
telemetry in `pkg/`. See [Documentation](docs/README.md).

## Skills

Follow the [qwer installation instructions](README.md#skills).

| Skill | How to use |
| --- | --- |
| [`lab-docs`](https://github.com/charmingruby/qwer/blob/main/skills/lab-docs/SKILL.md) | Find Lab conventions and compare them with the Dune service guides. |
| [`lab-impl`](https://github.com/charmingruby/qwer/blob/main/skills/lab-impl/SKILL.md) | Implement features or fixes using Dune's service boundaries and test rules. |
