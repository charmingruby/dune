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

The API services expose `task build`, `task lint`, `task test`,
`task compose` and `task mig:up` in their directories. Migration commands
require the migrate CLI. Hot reload requires Air.
