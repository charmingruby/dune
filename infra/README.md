# Local infrastructure

`infra/cluster.yaml` defines Kind. The `namespaces/`, `workloads/` and
`networking/` directories under `infra/` are applied with Kustomize. The default cluster is the C1 baseline: four independent service namespaces,
service accounts and PostgreSQL volumes, with no mesh or network policies.
The issuer runs in the identity namespace. All credentials and data are for
this local experiment only.

## Start

Prerequisites: Docker, Kind, kubectl, Task, OpenSSL and access to image
registries. Use Istio **1.31.0** `istioctl` for mesh installation. Kubernetes
operations explicitly target `kind-dune`.

```sh
task infra:bootstrap
kubectl --context kind-dune get pods -A
```

For an existing cluster after code changes, run `task infra:images`,
`task infra:images:load`, then `task infra:deploy`. Restart deployments when
replacing an image with the same tag:
`kubectl --context kind-dune -n ticket rollout restart deployment/ticket`
(and likewise for changed services). Migrations run from the service-owned SQL
files. The databases use persistent volumes; deleting the cluster removes them.

The issuer creates an RSA key in a Secret on first deployment, exposes its
public JWKS at `http://jwt-issuer.identity.svc.cluster.local:8080/jwks`, and
issues only `sub=ticket`, `aud=billing`, `scope=charge:create` tokens. Tokens
expire after 24 hours. Run `task infra:issuer:refresh` to replace the ticket
Secret and restart ticket. The signing key stays in the cluster.

## Optional mesh and observability

```sh
task infra:mesh:install
task infra:addons:install
```

Mesh installation enrolls the application namespaces and enables strict mTLS.
It does not apply C2 or C3 authorization policies. The addons use upstream
Istio 1.31.0 sample manifests in `istio-system`; they require network access.
Open the dashboards with `istioctl --context kind-dune dashboard kiali`,
`istioctl --context kind-dune dashboard jaeger` or
`istioctl --context kind-dune dashboard prometheus`.

To return to a clean baseline, delete the cluster with
`task infra:cluster:down` and bootstrap again. This deletes its data.
