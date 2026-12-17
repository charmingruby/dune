# Dune Notification

The API opens a PostgreSQL connection at startup and exposes Erebor's `/livez`
and `/readyz` probes. The notification domain will add its schema under
[`db/migration/`](db/migration/) and its business behavior under `internal/notification/`.

Run these commands from this directory.

```sh
task compose
task build
./bin/api
curl --fail http://localhost:4003/readyz
```

Use `task test` for the Go checks. The [Lab internals](docs/internals/architecture.md)
describe the service layout and link to the ticket implementation for examples.
