# Observability

## Stack

All scenarios deploy the shared stack in the `observability` namespace:
Prometheus scrapes Kubernetes/cAdvisor, kube-state-metrics, annotated pods and
the OpenTelemetry gateway. The gateway receives application metrics and traces
over OTLP HTTP and forwards traces to Jaeger. A collector on each node reads
application and Istio pod logs into Loki. C2 and C3 additionally deploy Kiali
connected to the shared Prometheus and Jaeger. C1 has no mesh telemetry.

`task observe SCENARIO=c1` updates observability on an already running
scenario. Use `task up SCENARIO=c1` to provision everything, including the
application environment variables. Change the scenario as needed and run only
one cluster at a time when resources are constrained.

Dune services use [`pkg/o11y/`](../../pkg/o11y/) for application telemetry.
Application traces and request metrics
appear after requests. Kubernetes metrics can show resource usage even when
a request never reaches the application. HTTP 403 mesh metrics do not cover
every L4 denial; inspect available dataplane logs as well. The security panels
are not a substitute for recording each experimental attempt and outcome.

This local research stack uses ephemeral storage. Restarting storage pods can
lose historical data. Grafana allows anonymous viewing and Loki has authentication
disabled, so keep these services internal and use local port forwarding.

## Access

Inside a scenario directory, run one of the following commands in a terminal

```sh
task pf-grafana
task pf-jaeger
task pf-prometheus
task pf-loki
```

Each command keeps its port forward open. C2 and C3 also provide
`task pf-kiali`. Grafana is available at http://localhost:3000 and Jaeger at
http://localhost:16686/jaeger. In Grafana, use Explore to
query Loki, for example `{k8s_namespace_name="ticket"} | json`. Request logs
include `trace_id` and `span_id` when a trace context is present. The TraceID
link opens the corresponding trace in Jaeger when it has been retained.
