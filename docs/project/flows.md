# End to end flows and validation

## Purchase

The normal purchase starts with an existing lot and a synthetic customer.
The following sequence describes the successful path.

```mermaid
sequenceDiagram
    participant Client
    participant T as ticket
    participant B as billing
    participant N as notification
    participant C as customer
    Client->>T: POST /v1/tickets/
    T->>T: Reserve and freeze lot price
    T-->>Client: 201 reserved, ticket ID
    Client->>T: POST /v1/tickets/{id}/pay
    T->>B: POST /v1/charges with billing token
    B-->>T: 200 charge
    T->>T: Record paid state and confirmation code
    T->>N: POST /v1/notifications
    N->>C: GET /v1/customers/{id}
    C-->>N: 200 customer
    N->>N: Store confirmation snapshot
    N-->>T: 200 notification
    T-->>Client: 200 paid, confirmation registered
```

The reservation records the lot's price and currency at reservation time.
Billing owns the charge and uses the ticket ID for idempotency. Notification
owns its confirmation record and reads customer data through its API.

## Other state transitions

- `GET /v1/tickets/{id}` returns the stored ticket state and the payment
  snapshot recorded when payment completed.
- `POST /v1/tickets/{id}/cancel` changes a reserved ticket to cancelled.
  A competing payment or cancellation can win the local state transition.
- `POST /v1/tickets/{id}/confirmation` retries a pending confirmation for a
  paid ticket. Notification deduplicates by ticket ID.
- A billing timeout can leave a charge whose response ticket did not receive.
  Repeating payment can reconcile using the same ticket ID. A concurrent
  cancellation can still leave an orphan charge. Billing owns refunds and
  ticket has no refund permission.
- A notification failure after payment can leave the ticket paid with
  confirmation pending. A successful payment response alone does not prove
  that confirmation was registered.

## Validation coverage

The ticket Hurl flow reserves a ticket, captures its ID and submits payment.
C1 also checks the seeded customer's ID through the customer API. C2 and C3
currently validate the ticket flow through the mesh.

The runner uses the ticket service account for these requests. The business
calls then follow the service identities and policies configured in the
selected scenario. Each validation creates a new synthetic reservation and
payment.

## What the checks establish

The ticket Hurl file checks the reservation and payment HTTP statuses and
captures the ticket ID. It does not assert that the confirmation is registered.
The stored ticket state and correlated notification and customer traces can
show whether the complete path succeeded.

Application traces, logs and metrics provide context for the observed calls.
Mesh telemetry is available in C2 and C3. A request blocked before reaching
an application may only be visible in infrastructure telemetry.
