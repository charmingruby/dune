# Architecture

Dune runs four Go business services on Kubernetes. Each service has its own
PostgreSQL database and Kubernetes service account. The binaries share a Go
module and are built and deployed through separate images. The commands in
`cmd/` use domain packages in `internal/` and per-service settings in `config/`.

## Repository layout

| Path | Responsibility |
| --- | --- |
| `cmd/<app>/` | Executable entry points and local environment examples |
| `config/` | Typed service configuration |
| `internal/<service>/` | Service composition, domain behavior, and adapters |
| `db/<service>/migration/` | Migrations owned by each service |
| `db/seed/` | Scenario seed data |
| [`api/`](../../api/) | Individual HTTP requests grouped by service |
| [`scenarios/`](../../scenarios/README.md) | Scenario orchestration and end-to-end requests |
| `deploy/`, `k8s/` | Container images and Kubernetes configuration |

## Service dependencies

```mermaid
flowchart LR
    Client[Client] -->|HTTP| Ticket[ticket]
    Ticket -->|Create charge| Billing[billing]
    Ticket -->|Register confirmation| Notification[notification]
    Notification -->|Read customer| Customer[customer]
    Ticket --> TicketDB[(ticket PostgreSQL)]
    Billing --> BillingDB[(billing PostgreSQL)]
    Notification --> NotificationDB[(notification PostgreSQL)]
    Customer --> CustomerDB[(customer PostgreSQL)]
```

The ticket Service is the application entry point inside the cluster.
Notification reads customer data through the customer API. Each service
accesses only its own database during the purchase flow.

## Authorization

The JWT issuer signs a token with the `charge:create` scope for billing.
The scenario setup stores the token in a Kubernetes Secret and supplies it
to ticket. Ticket sends the token with its charge request.

C1 has no Istio policies. C2 uses Istio Ambient to authorize connections by
workload identity at layer 4. C3 also checks HTTP requests at layer 7.
Its policies require access to billing, notification and customer through
their waypoints.

## HTTP contracts

Dune's services share wire types in [`pkg/api/`](../../pkg/api/).
Error bodies contain a `message` string. Body validation may include a
`fields` array with `field`, `code`, and `message` for each issue.
See the [service guides](../README.md#services) for the status codes and
conditions of each operation.
