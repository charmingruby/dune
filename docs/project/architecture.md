# Architecture

Dune runs four Go business services on Kubernetes. Each service has its own
PostgreSQL database and Kubernetes service account. The binaries share a Go
module and are built and deployed through separate images. The commands in
`cmd/` use domain packages in `internal/` and per-service settings in `config/`.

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

## Contracts and telemetry

The Go types in `pkg/api/` define shared HTTP request and response fields.
The services use `pkg/o11y/` for telemetry. Kubernetes manifests in
`k8s/` configure the workloads, policies and observability stack.

See [Service criticality](services.md), [End to end flows](flows.md) and
[Scenarios](../../scenarios/README.md) for the service roles and policy
differences.
