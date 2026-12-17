# Dune

Dune is a lab for studying service-to-service isolation. Each service is an
independent Lab-derived Go module with its own development database. The
[roadmap issues](https://github.com/charmingruby/dune/issues) describe the broader experiment.

| Service | API port | PostgreSQL port |
| --- | --- | --- |
| [Ticket](services/ticket/) | 4000 | 5432 |
| [Billing](services/billing/) | 4001 | 5433 |
| [Customer](services/customer/) | 4002 | 5434 |
| [Notification](services/notification/) | 4003 | 5435 |

From the repository root, run `task up` to start the databases, `task migrate`
to apply the ticket schema, and `task build` to build all five Go modules.
Start an API from its service directory with `./bin/api`. Use `task down` to stop
the databases. Local setup requires Go 1.27, Task, Docker Compose and
`golang-migrate` with PostgreSQL support.

Automated tests are optional. Use `task test` to run them on request. Ticket's
integration suite uses Docker via Testcontainers. The other services expose `/livez` and `/readyz`
and reserve their migration directories for the first domain change.

See [infra](infra/) for image builds and [atk](atk/) for the CLI scaffold.
