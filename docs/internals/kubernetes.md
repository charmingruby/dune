# Kubernetes

Kubernetes resources live in `k8s/`. Each service has a base deployment,
service and service account. Database services also own a PostgreSQL
configuration and persistent volume claim in their namespace.

## Composition

`k8s/infra/postgres` provides the common PostgreSQL manifests. Each service
sets its namespace, database name and readiness probe in its own
`postgres/` directory. Scenario workload kustomizations can apply further
patches. Namespaces remain independent across scenarios.

## Migrations

`k8s/infra/migration/job.yaml` defines the migration Job. The Taskfile creates
a ConfigMap from each service's SQL files, replaces the previous Job and
waits for completion. A failed Job prints its logs.

## Container images

The [release workflow](../../.github/workflows/release-image.yml) publishes images
to Docker Hub on every push. It builds all six services for
`linux/amd64` and `linux/arm64`, using a separate cache for each image.
A manual run is also available from the GitHub Actions tab.

Create these public repositories under `charmingruby`

- `dune-ticket`
- `dune-billing`
- `dune-customer`
- `dune-notification`
- `dune-threat`
- `dune-jwt-issuer`

Create a Docker Hub access token with write access to these repositories.
In the GitHub repository settings, add the Actions secret
`DOCKERHUB_PASSWORD` containing the token.

Scenario startup pulls `charmingruby/dune-*:latest` images directly from
Docker Hub. The workflow publishes a `sha-<full-commit-sha>` tag for each image
on every push. The `latest` tag follows the default branch.

To pin a commit, update the image tags in the deployments under `k8s/base/`.
Run `task up` inside the selected scenario directory. The Kind nodes need access
to Docker Hub.
