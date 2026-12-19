# Dune

Dune is a controlled, reproducible research environment for studying how
Zero Trust controls can limit lateral movement between microservices on
Kubernetes. Lateral movement happens when an attacker compromises one service
and uses its access to reach other services or data.

The experiment starts with a compromised service of low criticality. It
examines how much access the attacker retains as controls are added through
Istio. Zero Trust means that a service's presence inside the network does
not automatically grant it access to other services. Each interaction is
subject to explicit access rules.

The research compares a Kubernetes baseline with controls based on service
identity at the connection level (L4), then adds rules for individual HTTP
requests, such as their method and path (L7). A further scenario examines
whether direct access to a service can bypass those request-level rules.

Dune supports repeatable attacks to compare which attempts are blocked, how
far an attacker can reach, what activity can be observed, and which gaps
remain. The goal is to measure the contribution and limits of each control
under the same experimental conditions.

## HTTP contracts

The Go module in [pkg/](pkg/go.mod) contains the shared request and response
types in [pkg/api/](pkg/api/). The OpenAPI documents are in
[pkg/api/openapi/](pkg/api/openapi/). Each service imports
`github.com/chairmanruby/dune/pkg/api` through a local module replacement.

## Observability

The services reuse Erebor's structured JSON logger with a service name. Request logs include trace and span IDs when a trace context is present.
HTTP traces and metrics are exported via OTLP HTTP when
`OTEL_EXPORTER_OTLP_ENDPOINT` is set to a collector base URL, such as
`http://otel-collector.observability:4318`. Without it, HTTP telemetry export
is disabled. The application sends signals to `/v1/traces` and `/v1/metrics`.
The shared Kubernetes observability stack and Grafana dashboards are provisioned by `task up` in every scenario. See [Kubernetes observability](k8s/README.md#observability) for access and limitations.


## Local clusters

Run each scenario from its directory. Instructions for startup, access and
validation are available in [C1](k8s/scenarios/c1/README.md),
[C2](k8s/scenarios/c2/README.md) and [C3](k8s/scenarios/c3/README.md).

See [Container images](k8s/README.md#container-images) for Docker Hub setup and image selection.
