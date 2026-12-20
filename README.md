# Dune

A reproducible Kubernetes research environment for evaluating Zero Trust
controls against lateral movement in microservices.

## Overview

Dune provides a controlled environment for studying how service identity
and HTTP authorization affect access between microservices.

## Architecture

Dune combines Go microservices, PostgreSQL, Kubernetes, Istio Ambient
and an observability stack.

## Scenarios

| Scenario | Configuration |
| --- | --- |
| C1 | Kubernetes baseline |
| C2 | Istio Ambient with L4 authorization |
| C3 | Istio Ambient with L4 and L7 authorization through waypoints |

## Documentation

- [Architecture](docs/project/architecture.md)
- [Research](docs/project/research.md)
- [Scenarios](docs/scenarios/README.md)
- [Commands](docs/internals/commands.md)
- [Kubernetes](docs/internals/kubernetes.md)
- [Observability](docs/internals/observability.md)
