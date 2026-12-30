# Dune Billing

The billing service owns charges and refunds. Each ticket can create one charge: `POST /v1/charges` returns HTTP 200 with the original charge on both first creation and replay, preserving the original amount and currency. `GET /v1/charges` lists charges; `GET /v1/charges/{id}` reads one. `POST /v1/refunds` changes a paid charge to refunded; another refund returns 409 and a missing charge returns 404. Ticket has only the `charge:create` capability; refund authorization is not granted to it.

Unknown JSON properties are ignored. Invalid JSON or invalid request fields
return 400. See the [shared error format](../project/architecture.md#http-contracts).

## Local development

Run from the repository root.

```sh
task billing:compose
task billing:mig:up
task billing:build
task billing:run
```

The API listens on port `4001` by default. Check readiness with
`curl --fail http://localhost:4001/readyz`.

## Example requests

Run [create-charge-v1.hurl](../../api/billing/create-charge-v1.hurl) to create
or replay a charge. Use the same `ticket_id` for a replay. For a read or refund,
fill in the `charge_id` from an existing charge. A refund requires a paid
charge. See [all billing calls](../../api/billing/).

## Code organization

See the [domain wiring](../../internal/billing/billing.go).
