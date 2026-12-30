# Dune Ticket

Ticket owns lot prices and the checkout lifecycle. Shared HTTP types live in
`pkg/api/`. Routes are registered in [endpoint.go](../../internal/ticket/http/endpoint/endpoint.go).

Unknown JSON properties on reservation requests are accepted and ignored.
Invalid JSON and request-field validation failures return 400 with Erebor's
`{"message":"..."}` or `{"message":"...","fields":[{"field":"...","code":"...","message":"..."}]}`
body. Path and business errors use `{"message":"..."}`.

## Local development

Run from the repository root.

```sh
task ticket:compose
task ticket:mig:up
task ticket:build
task ticket:run
```

Configuration comes from environment variables (see [.env.example](../../cmd/ticket/.env.example)):
`DATABASE_URL`, `PORT`, `BILLING_URL`, `NOTIFICATION_URL`, and `BILLING_TOKEN`.
Billing and notification URLs must return HTTP 200 for creation and idempotent
replay. The token is
sent only to `POST /v1/charges`; redirects are disabled. Both clients have a
2-second timeout and perform no retries.

## Example requests

Start Billing and Notification at their configured URLs before exercising the
payment and confirmation flow.

Provision lots directly in the ticket database before reserving; there is no
lot administration API or inventory control. For example:

```sql
INSERT INTO lots (id, event_id, price_cents, currency) VALUES (
  '22222222-2222-4222-8222-222222222222',
  '11111111-1111-4111-8111-111111111111', 5000, 'BRL'
);
```

The API listens on port `4000` by default. Use
[reserve-checkout-v1.hurl](../../api/ticket/reserve-checkout-v1.hurl) with the
provisioned lot, matching event, and a customer UUID. Use an existing checkout ID
for [read](../../api/ticket/read-checkout-v1.hurl),
[pay](../../api/ticket/pay-checkout-v1.hurl),
[cancel](../../api/ticket/cancel-checkout-v1.hurl), or
[confirmation](../../api/ticket/confirm-checkout-v1.hurl). Pay and cancel
start from a reserved checkout. A paid checkout can replay payment. An explicit
confirmation retry requires a paid checkout.
Confirmation registration also requires a customer in the Customer service.
See [all ticket calls](../../api/ticket/).

Reservation copies price and currency atomically from the lot into `checkouts`.
Later lot edits do not change the charge amount. Payment and cancellation each
use a conditional `UPDATE ... WHERE status='reserved' RETURNING ...`; the losing
transition receives 409. Each statement is atomic, and no database transaction
spans an external HTTP call.

A billing timeout returns 504 and leaves the local reservation unchanged unless
a concurrent cancellation won. Repeat the pay POST to reconcile through billing's
idempotent charge creation. A charge may exist without a local paid ticket when
the response is lost or cancellation wins during the charge; no refund or billing
read is attempted. Billing audit owns discovery of these accepted orphan charges.
The stored payment state is the billing response snapshot (`paid` or `refunded`),
never a live settlement read. A paid replay preserves its code and snapshot.

Notification failure leaves a paid ticket with pending confirmation. Repeat
`POST /confirmation` to register it; a failed explicit retry returns 502 (504 on upstream timeout) while
retaining paid/pending. Notification owns deduplication by ticket ID.
After registration, confirmation replay returns the existing local result.
No customer details, email delivery, queues, or user login are added here.

The public service deliberately holds a charge capability for the experiment.
Its decision record and validation evidence live in GitHub issue #4.

## Code organization

See the [domain wiring](../../internal/ticket/ticket.go).
