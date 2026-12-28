# Commands

## Scenarios

Run commands from `scenarios/c1`, `c2` or `c3`.

| Command | Description |
| --- | --- |
| `task up` | Start or update the selected scenario |
| `task validate` | Run the scenario Hurl requests |
| `task observe` | Update its observability stack |
| `task token` | Refresh the ticket billing token |
| `task pf-grafana` | Forward Grafana to port 3000 |
| `task pf-prometheus` | Forward Prometheus to port 9090 |
| `task pf-jaeger` | Forward Jaeger to port 16686 |
| `task pf-loki` | Forward Loki to port 3100 |
| `task down` | Delete the cluster and its data |

C2 and C3 also provide `task pf-kiali`. Port forwards stay open until
interrupted. Run each in its own terminal.

The root Taskfile defaults to C1. From the repository root, use
`task up SCENARIO=c2` or `task up SCENARIO=c3` to select another scenario.
Run one cluster at a time when resources are constrained.

## Requirements

Docker, Kind, kubectl, Task and OpenSSL are required. C2 and C3 also
require istioctl 1.31.0. Nodes need access to Docker Hub.

## Applications

Run Go and service commands from the repository root.

| Command | Description |
| --- | --- |
| `task build` | Build all six binaries |
| `task <app>:build` | Build one binary |
| `task lint` | Lint the four business services |
| `task test` | Run Go checks with the race detector across the module |
| `task <app>:test` | Run Go checks for one binary and its domain |
| `task <service>:compose` | Start the service's local PostgreSQL instance |
| `task <service>:mig:up` | Apply the service's SQL migrations |
| `task <service>:run` | Run the built API |
| `task <service>:default` | Run the service with Air hot reload |

Local builds write the binaries to `bin/`. The API file names match their
services. The issuer is `bin/issuer` and the CLI is `bin/threat`.
Copy `cmd/<service>/.env.example` to `cmd/<service>/.env` to set local
overrides for the run and Air tasks. The Air config lives at
`cmd/<service>/.air.toml`.

Migration commands require the migrate CLI and use `db/<service>/migration/`.
Set `DATABASE_URL` to override the migration target. The scenario tasks load
seed data from `db/seed/`.

Use the repository root as the Docker context for every binary.

```sh
docker build -f deploy/ticket.Dockerfile -t dune-ticket:local .
```
