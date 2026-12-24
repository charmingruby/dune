# Scenarios

Each scenario owns its Kind cluster, namespaces and workload composition.
Shared manifests live in `k8s/base` and `k8s/namespaces`. Each service in
`base` includes its PostgreSQL configuration. Scenario workloads can customize
both the service and its database.
Add Kustomize patches in a scenario's directories to customize it.

`task up` starts C1 in `dune-c1`. Use `task up SCENARIO=c2` or
`task up SCENARIO=c3` to start the mesh scenarios.
C2 enforces service identities at ztunnel. C3 adds service-addressed
waypoints for billing, notification and customer. Its billing policy validates
the ticket JWT issuer, audience, subject and scope, and allows only
`POST /v1/charges`. Waypoint access logs record HTTP policy decisions.

C3 requires traffic to billing, notification and customer to arrive from
their waypoint identities. Direct pod-IP requests to these workloads are
denied at L4. C3 installs the pinned Gateway API CRDs before starting the mesh.
The public ticket entry and database policies remain as in C2. See
[Istio waypoint enforcement](https://istio.io/latest/docs/ambient/usage/waypoint/#require-traffic-to-traverse-the-waypoint)
for the L4 identity requirement.

All scenarios share the synthetic seed files in `data/`. Seeding
preserves existing rows. To reset C1 completely, run `task down` followed
by `task up`. This deletes the C1 cluster and all its data. Select another
scenario with `SCENARIO=c2` or `SCENARIO=c3` for both commands.

C1 has no Istio installation or native NetworkPolicy. C2 and C3 install Ambient and their scenario-specific networking.

## Commands

Run `task up` or `task validate` in a scenario directory. From this
directory or the repository root, select a scenario with
`task up SCENARIO=c2` or `task validate SCENARIO=c2`.

Each scenario's Taskfile defines its startup sequence and delegates reusable
Kubernetes operations to `k8s/Taskfile.yml`. HTTP requests live in the scenario's
`requests/` directory. Run `task validate:ticket` in any scenario or
`task validate:customer` in C1.

## HTTP validation

The runner in `k8s/infra/runner/` creates a Kubernetes Job in the ticket namespace using the
ticket service account. This lets the request reach the ticket entry point
in the mesh scenarios. The Job mounts the selected Hurl file from a
ConfigMap and prints its results in the terminal. The next validation
replaces the previous Job and ConfigMap in that namespace.

Ticket validation creates a synthetic reservation and payment. Run
validations sequentially because they reuse the same Job name. Inspect the
last run with

```sh
kubectl --context kind-dune-c1 -n ticket logs job/dune-hurl
```

Replace `c1` with the selected scenario. C2 and C3 validate the public
ticket flow. Direct customer lookup is included in C1, where mesh identity
policies do not apply.

## Scenario guides

- [C1 overview](c1/README.md) and [validation guide](c1/validation.md)
- [C2 overview](c2/README.md) and [validation guide](c2/validation.md)
- [C3 overview](c3/README.md) and [validation guide](c3/validation.md)
