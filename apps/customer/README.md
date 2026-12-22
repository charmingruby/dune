# Dune Customer

Customer owns buyer name, email and document in its PostgreSQL database.
`GET /v1/customers/{id}` returns those fields and the UUID as JSON. Missing path parameters return 400, missing customers return 404, and database
failures return 500. Errors use Erebor's `{"message":"..."}` response. UUID parsing
is left to PostgreSQL; malformed IDs follow the storage-error response. Authorization is owned by
infrastructure. The experimental export endpoint is not implemented.

## Local development

Run from the repository root.

```sh
task customer:compose
task customer:mig:up
task customer:build
./apps/customer/bin/api
```

The default database is `localhost:5434/customer`, and HTTP listens on port
4002. `DATABASE_URL` and `PORT` override these defaults. Apply migrations before
startup because repository statements are prepared while wiring the service.
Records are provisioned directly in customer Postgres; no write API is exposed.
For example, in a local development database:

```sql
INSERT INTO customers (id, name, email, document)
VALUES ('11111111-1111-4111-8111-111111111111', 'Example Buyer',
        'buyer@example.com', 'example-document');
```

```sh
curl -i http://localhost:4002/v1/customers/11111111-1111-4111-8111-111111111111
curl -i http://localhost:4002/v1/customers/22222222-2222-4222-8222-222222222222
curl -i http://localhost:4002/v1/customers/invalid
```

Erebor also exposes `/livez` and `/readyz`.

## Code organization

See the [domain wiring](internal/customer/customer.go) and the [Go service conventions](../../docs/internals/go-services.md).
