# Dune

Use `lab-impl` for implementation and verification. Read the affected [service guide](docs/README.md#services) before editing service code. Use `lab-docs` for Lab conventions and [lab.yml](lab.yml) for test coverage policy. Preserve automated tests and add or run them only when explicitly requested. Keep existing CI checks.

Use the root [Taskfile](Taskfile.yml) for orchestration. Keep scenarios independently configurable. Reuse shared tasks and manifests. Consult the relevant GitHub issue for product decisions.

Document individual HTTP operations in [api/](api/README.md) and scenario workflows in [scenarios/](scenarios/README.md). Keep Dune-specific architecture and service behavior in [docs/](docs/README.md). Write repository documentation in English.

Use `git-workflow` for issues, branches, commits, and pull requests. Follow the local [issue forms](.github/ISSUE_TEMPLATE/) and [PR template](.github/PULL_REQUEST_TEMPLATE.md).
