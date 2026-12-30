# Dune Customer

Customer owns buyer name, email and document in its PostgreSQL database.
`GET /v1/customers/{id}` returns those fields and the UUID as JSON. A missing
path parameter returns 400, a missing customer returns 404, and database
failures return 500. PostgreSQL parses the UUID, so malformed IDs also return
500. See the [shared error format](../project/architecture.md#http-contracts).
The experimental export endpoint is not implemented.

## Local development

Run from the repository root.

```sh
task customer:compose
task customer:mig:up
task customer:build
task customer:run
```

The default database is `localhost:5434/customer`, and HTTP listens on port
4002. `DATABASE_URL` and `PORT` override these defaults. Apply migrations before
startup because repository statements are prepared while wiring the service.
Records are provisioned directly in customer Postgres; no write API is exposed.
For example, in a local development database:

```sql
INSERT INTO customers (id, name, email, document)
VALUES ('33333333-3333-4333-8333-333333333333', 'Example Buyer',
        'buyer@example.com', 'example-document');
```

Run [get-customer-v1.hurl](../../api/customer/get-customer-v1.hurl) with the
customer UUID from your local database. See [all customer calls](../../api/customer/).

Erebor also exposes `/livez` and `/readyz`.

## Code organization

See the [domain wiring](../../internal/customer/customer.go).
