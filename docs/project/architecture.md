# Architecture

Dune runs a ticket sales application as independent Go services on Kubernetes.
Each business service owns its PostgreSQL database and runs with its own
Kubernetes service account.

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

The client represents the application entry point. The ticket Service is
exposed inside the cluster; the diagram does not imply a public internet
endpoint. A ticket request does not directly query the customer database.

## Infrastructure

The JWT issuer provides the ticket service with a signed token for
`charge:create` at billing. The token is stored in a Kubernetes Secret and
provided to the ticket process. The issuer is test infrastructure for the
experiment.

The application relies on infrastructure for service authorization. C1 has
no mesh enforcement. C2 adds identity based L4 authorization through Istio
Ambient. C3 adds L7 authorization at waypoints and restricts access to the
protected workloads to their waypoint identities.

Shared HTTP types live in `pkg/api/` and telemetry configuration in
`pkg/o11y/`. Kubernetes resources and policies live in `k8s/`. The
observability stack collects application and cluster signals for Grafana.

## Further reading

- [Service criticality](services.md)
- [End to end flows and validation](flows.md)
- [Scenarios](../../scenarios/README.md)
