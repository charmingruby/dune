# Dune Customer

The API opens a PostgreSQL connection at startup and exposes Erebor's `/livez`
and `/readyz` probes. The customer domain will add its schema under
[`db/migration/`](db/migration/) and its business behavior under `internal/customer/`.

Run these commands from this directory.

```sh
task compose
task build
./bin/api
curl --fail http://localhost:4002/readyz
```

Use `task test` for the Go checks. The [Lab internals](docs/internals/architecture.md)
describe the service layout and link to the ticket implementation for examples.
