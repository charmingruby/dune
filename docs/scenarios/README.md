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

## Task configuration

Each scenario chooses its steps in its own `up` task. Override shared task
defaults in the `shared.vars` mapping of that scenario's Taskfile. For example

```yaml
vars:
  SCENARIO: c1
  CLUSTER: dune-c1
  DATABASE_SERVICES: [ticket, billing, customer, notification]
  SEED_SERVICES: [customer, ticket]
```

The shared Taskfile also exposes `WORKLOADS`, `NAMESPACES`, `NETWORKING`,
`MESH_CONFIG`, `DATA_DIR`,
`APPLICATION_SERVICES`, `MESH_NAMESPACES`, `ISSUER_MANIFESTS` and
`OBSERVABILITY` for scenario overrides. Paths are relative to `k8s/`.

## Scenario guides

- [C1](c1/README.md)
- [C2](c2/README.md)
- [C3](c3/README.md)
