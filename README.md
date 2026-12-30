# Dune

A reproducible Kubernetes research environment for studying how service identity
and HTTP authorization affect access between Go services.

## What is this?

Dune runs Ticket, Billing, Customer, and Notification with PostgreSQL. Its
[scenarios](scenarios/README.md) compare plain Kubernetes, Istio Ambient with
workload identity, and Istio Ambient with HTTP authorization.

## Getting Started

Run Customer locally with Docker, Go, Task, and the migrate CLI.

```sh
task customer:compose
task customer:mig:up
task customer:build
task customer:run
```

See [Customer setup and seed data](docs/services/customer.md), then run
`hurl api/customer/get-customer-v1.hurl` with your customer ID in the file.
See [all API requests](api/) and the [Kubernetes scenarios](scenarios/README.md).

## Skills

Install the QWR skills before working on Dune. Follow the
[QWR setup instructions](https://github.com/charmingruby/qwer#install).

## Guidelines

Use `lab-docs` for architecture and development conventions. See the
[Dune documentation](docs/README.md) for service behavior, deployment, and
research details.
