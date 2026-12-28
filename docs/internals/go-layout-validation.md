# Go module migration validation

The module consolidation follows the independent build and deployment boundaries
from [bootstrap issue #1](https://github.com/charmingruby/dune/issues/1) and the
service conventions from [scaffold issue #22](https://github.com/charmingruby/dune/issues/22).
The existing C1 requests and seed data provide the positive purchase and customer
lookup cases described in [acceptance issue #9](https://github.com/charmingruby/dune/issues/9).

## Local checks

| Check | Result |
| --- | --- |
| `task build` | Built all six binaries with Go 1.27.0. |
| `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -mod=readonly ./cmd/...` | Cross-compiled all six commands for Linux AMD64 in the initial layout validation. |
| `task lint` | Passed for ticket, billing, customer and notification. |
| `task test` | Passed `go test -race ./...`. Each package reported `[no test files]`. |
| `go mod tidy -diff` and `go mod verify` | Passed with one root module and the pinned dependencies. |
| `go list -deps ./cmd/<app>` | The Dune imports of each binary are limited to its own domain and shared packages. |
| Source comparison against the previous layout | All 59 Go files for the four business services are identical outside imports. All shared HTTP types and 12 SQL migration files are byte-identical. |
| `task <service>:default` | Air watched the new Go paths, built and launched each business service with a supplied configuration in the initial layout validation. |
| `docker build -f apps/<app>/Dockerfile .` | Built all six images independently on Linux ARM64 in the initial layout validation. |
| GitHub Actions YAML | Both workflow files parsed locally. |
| `docker compose -f apps/<service>/docker-compose.yml config --quiet` | Passed for the four local database configurations. |
| `kubectl kustomize k8s/scenarios/<scenario>/workloads` | Rendered C1, C2 and C3. Client-side migration ConfigMap generation passed for all four SQL directories. |

## C1 application flow

Ran the flow on an isolated Docker network. The initial run used all six
repository Dockerfiles end to end. The repeat on the Erebor v0.1.0 baseline
compiled Linux ARM64 binaries from the root module and packaged them using
the same runtime stages. Each business service used a separate disposable
PostgreSQL 16 instance. The Kubernetes checks covered manifest rendering and
client-side migration ConfigMap generation.

- Applied all six up migrations through the four `task <service>:mig:up`
  targets. Loaded `data/ticket.sql` and `data/customer.sql`.
- Checked `/readyz` on the four APIs and the JWT issuer. Issued a token using
  `/issuer token`, checked the expected RS256 key in `/jwks`, and ran the
  threat CLI.
- Used Hurl 7.1.0 to run `scenarios/c1/requests/ticket.hurl` and
  `scenarios/c1/requests/customer.hurl`. Both files passed, covering all three
  requests for reservation, payment and customer lookup.
- Repeated payment and confirmation for a newly reserved ticket and verified
  stable responses. The billing and notification APIs each returned one
  record for that ticket.
