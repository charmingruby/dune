# Dune Notification

Persists confirmation snapshots in its own PostgreSQL database. No email is sent.
Notification reads customer name/email over HTTP through a consumer-owned port;
billing is not a dependency. Set CUSTOMER_URL (default http://localhost:4002).
Outbound calls have a two-second timeout, no retries, and do not follow redirects.

## Local development

Run from the repository root.

```sh
task notification:compose
task notification:mig:up
task notification:build
./apps/notification/bin/api
```

POST /v1/notifications accepts ticket_id and customer_id UUIDs plus nonempty
code and message. It returns 200 with the saved snapshot on creation and replay, even when submitted fields or customer
data have changed. Replays do not read customer. A database unique constraint
on ticket_id resolves concurrent inserts without replacing the winning snapshot.
GET /v1/notifications returns an unpaginated array, ordered by creation and ID.
Authorization belongs to infrastructure.

## Example requests

Start Customer on `CUSTOMER_URL` and use an existing customer UUID.

```sh
curl --fail http://localhost:4003/readyz
curl -i http://localhost:4003/v1/notifications
curl -i -H 'Content-Type: application/json' http://localhost:4003/v1/notifications \
  -d '{"ticket_id":"11111111-1111-4111-8111-111111111111","customer_id":"22222222-2222-4222-8222-222222222222","code":"ABC123","message":"Purchase confirmed"}'
```

Repeat the POST with changed code/message and compare the complete response.
Change the customer record and repeat again: name/email must remain unchanged.
Unknown JSON fields are accepted and ignored. Invalid JSON and field validation
failures (including malformed or missing UUIDs) return 400 with Erebor's
validation body: `{"message":"..."}` or, when fields fail validation,
`{"message":"...","fields":[{"field":"...","code":"...","message":"..."}]}`.
Whitespace-only code/message (for example spaces) pass the length check and
return the `{"message":"Bad Request"}` body; empty
strings fail validation and use the validation body above. Missing customers
return 404; customer failures return 502 and timeouts return 504. Database
failures return 500. Health probes are /livez and /readyz.

## Code organization

See the [domain wiring](internal/notification/notification.go) and the [Go service conventions](../../docs/internals/go-services.md).
