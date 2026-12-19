# Kubernetes

Enter `k8s/scenarios/c1` and run `task up` to start C1. Use the corresponding
C2 or C3 directory to start another scenario.

Each scenario owns its task sequence and configuration in
`scenarios/<scenario>/Taskfile.yml`. Reusable operations and their defaults
live in `tasks/Taskfile.yml`. See [scenario configuration](scenarios/README.md).

Use `task token` inside the scenario to refresh its billing token. The token
expires after 24 hours.

`task down` deletes the selected cluster and its data.

Docker, Kind, kubectl, Task and OpenSSL are required. C2 and C3 also require
Istio `istioctl` 1.31.0 and access to upstream addon manifests. The scenarios install their own
authorization policies and mesh components.

## Observability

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

To open the provisioned dashboards:

```sh
kubectl --context kind-dune-c1 -n observability port-forward svc/grafana 3000:3000
```

Open http://localhost:3000 and select the Dune dashboards. Grafana also has
Prometheus, Loki and Jaeger data sources. To inspect traces directly:

```sh
kubectl --context kind-dune-c1 -n observability port-forward svc/tracing 16686:80
```

Open http://localhost:16686/jaeger. Application traces and request metrics
appear after requests. Kubernetes metrics can show resource usage even when
a request never reaches the application. HTTP 403 mesh metrics do not cover
every L4 denial; inspect available dataplane logs as well. The security panels
are not a substitute for recording each experimental attempt and outcome.

This local research stack uses ephemeral storage. Restarting storage pods can
lose historical data. Grafana allows anonymous viewing and Loki has authentication
disabled, so keep these services internal and use local port forwarding.

## Observability access

Inside a scenario directory, run one of the following commands in a terminal

```sh
task pf-grafana
task pf-jaeger
task pf-prometheus
task pf-loki
```

Each command keeps its port forward open. C2 and C3 also provide
`task pf-kiali`. Open Grafana at http://localhost:3000 and use Explore to
query Loki, for example `{k8s_namespace_name="ticket"} | json`. Request logs
include `trace_id` and `span_id` when a trace context is present. The TraceID
link opens the corresponding trace in Jaeger when it has been retained.

## Container images

The [release workflow](../.github/workflows/release-image.yml) publishes images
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

Scenario startup pulls published images from `charmingruby` by default.
The workflow publishes a `sha-<full-commit-sha>` tag for each image on every
push. The `latest` tag follows the default branch. Use `IMAGE_TAG` to select
a commit.

```sh
task up IMAGE_TAG=sha-0123456789abcdef0123456789abcdef01234567
```

Pass the same tag to `task token` when refreshing the issuer if you use a
custom image selection.

For local development, build and load images into Kind explicitly

```sh
task up IMAGE_SOURCE=local IMAGE_TAG=dev
```

Run these commands inside the selected scenario directory. The default
published mode requires the images to have been released and the Kind nodes
to have access to Docker Hub.
