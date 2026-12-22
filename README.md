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

## Skills

Follow the [installation instructions in the qwer README](https://github.com/charmingruby/qwer#install).

## Documentation

- [Architecture](docs/project/architecture.md)
- [Research](docs/project/research.md)
- [Scenarios](scenarios/README.md)
- [Go services](docs/internals/go-services.md)
- [Commands](docs/internals/commands.md)
- [Kubernetes](docs/internals/kubernetes.md)
- [Observability](docs/internals/observability.md)
