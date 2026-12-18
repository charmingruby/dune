# Local infrastructure

From the repository root, run `task up` or `task k8s:up`.
Running `task` or `task k8s` also starts the complete stack.

The sequence creates or reuses the Kind cluster, builds and loads images,
installs Istio Ambient and strict mTLS, starts PostgreSQL, applies migrations,
starts the JWT issuer and applications, and installs observability addons.
Rollouts are checked before proceeding. Repeating `task up` updates the
running workloads while keeping the cluster and database volumes.

## Commands

| Command | Purpose |
| --- | --- |
| `task up` | Start or update the entire stack |
| `task status` | Show pods and migration jobs |
| `task k8s:token` | Refresh the ticket billing token |
| `task down` | Delete the Kind cluster and all its data |

The issuer creates its signing key in a Kubernetes Secret. The ticket token
expires after 24 hours. Refresh it before it expires with `task k8s:token`.

## Prerequisites

Docker, Kind, kubectl, Task, OpenSSL and Istio `istioctl` 1.31.0 are required.
Access to container registries and the upstream Istio addon manifests is
required. Kubernetes commands target `kind-dune` explicitly.

Prometheus, Jaeger and Kiali run in `istio-system`. Open their dashboards
with `istioctl --context kind-dune dashboard kiali`,
`istioctl --context kind-dune dashboard jaeger` or
`istioctl --context kind-dune dashboard prometheus`.

The default stack uses Ambient with strict mTLS. It does not install C2 or C3
authorization policies. All credentials and data are for local research.
