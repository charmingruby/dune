# Dune

Use the root Taskfile for orchestration. Each service is an independent Go
module with its own dependencies and Lab conventions. Read the service's
`AGENTS.md` before working inside it.

Use the appropriate GitHub issue for product context, its decision record,
and acceptance criteria.

Store all contract artifacts under `services/<service>/api/` and `atk/api/`.
Service OpenAPI sources are `services/<service>/api/openapi.json`; frozen copies
are `atk/api/<service>.openapi.json` and must remain byte-identical. The attack
evidence schema lives at `atk/api/attack-result.schema.json`. Keep contract
artifacts out of module roots and `atk/testdata/`.
