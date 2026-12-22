# Dune Billing

The billing service owns charges and refunds. Each ticket can create one charge: `POST /v1/charges` returns HTTP 200 with the original charge on both first creation and replay, preserving the original amount and currency. `GET /v1/charges` lists charges; `GET /v1/charges/{id}` reads one. `POST /v1/refunds` changes a paid charge to refunded; another refund returns 409 and a missing charge returns 404. Ticket has only the `charge:create` capability; refund authorization is not granted to it.

Unknown JSON properties are accepted and ignored. Invalid JSON and request-field
validation failures return 400 with Erebor's `{"message":"..."}` or
`{"message":"...","fields":[{"field":"...","code":"...","message":"..."}]}`
body. Business errors use `{"message":"..."}`.

## Local development

Run from the repository root.

```sh
task billing:compose
task billing:mig:up
task billing:build
./apps/billing/bin/api
```

The API listens on port `4001` by default. Check readiness with
`curl --fail http://localhost:4001/readyz`.

## Example requests

Use the following request to create or replay a charge.

```sh
curl -i -X POST http://localhost:4001/v1/charges \
  -H 'Content-Type: application/json' \
  -d '{"ticket_id":"11111111-1111-4111-8111-111111111111","amount_cents":5000,"currency":"BRL"}'
```

Use the same `ticket_id` to replay safely. The service does not perform automated authorization; infrastructure owns that policy. Shared HTTP types live in `pkg/api/`.

## Code organization

See the [domain wiring](internal/billing/billing.go) and the [Go service conventions](../../docs/internals/go-services.md).
