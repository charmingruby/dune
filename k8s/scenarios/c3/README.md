# C3

Istio Ambient with mandatory waypoints and L4 and L7 policies.

## Start

From this directory, run

```sh
task up
```

This prepares the cluster and installs the applications and observability stack.
Docker, Kind, kubectl, Task and OpenSSL must be available.
Istio 1.31.0 and istioctl are also required.

## Access

Run the Grafana port forward in a terminal

```sh
task pf-grafana
```

Open http://localhost:3000 and select the Dune dashboards.

For the other services, run each command in a separate terminal

```sh
task pf-prometheus
```

```sh
task pf-jaeger
```

```sh
task pf-loki
```

The addresses are http://localhost:9090, http://localhost:16686/jaeger and
http://localhost:3100 respectively.

To open Kiali, run `task pf-kiali` in another terminal.
Open http://localhost:20001/kiali.

## Validate

With the port forwards running, query the services

```sh
curl -fsS http://localhost:3000/api/health
curl -fsS http://localhost:9090/-/ready
curl -fsS http://localhost:3100/ready
curl -fsS http://localhost:16686/jaeger/api/services
```

To generate application traffic with synthetic data, reserve and pay for a
ticket. This command creates a temporary pod with curl and records a synthetic
purchase in the scenario.

```sh
kubectl --context kind-dune-c3 -n default run dune-check --rm -i \
  --restart=Never --image=curlimages/curl:8.16.0 --command -- sh -c '
    set -eu
    response=$(curl -fsS http://ticket.ticket.svc.cluster.local:4000/v1/tickets/ \
      -H "Content-Type: application/json" \
      -d "{\"event_id\":\"33333333-3333-4333-8333-333333333333\",\"lot_id\":\"22222222-2222-4222-8222-222222222222\",\"customer_id\":\"11111111-1111-4111-8111-111111111111\"}")
    id=$(printf "%s" "$response" | cut -d \" -f 4)
    : "${id:?Resposta sem identificador}"
    curl -fsS -X POST "http://ticket.ticket.svc.cluster.local:4000/v1/tickets/$id/pay"
  '
```

In Grafana, open Dune / Applications to view requests and latency. In Explore,
select Loki and query `{k8s_namespace_name="ticket"} | json`. The `trace_id`
and `span_id` fields identify the trace in Jaeger when it has been retained.
Metric export may take about a minute.

## Stop and reuse

Close port forwards with Ctrl+C. To stop the nodes while preserving data, run

```sh
docker stop dune-c3-worker dune-c3-control-plane
```

The next `task up` in this directory resumes the cluster. `task token` renews
the ticket service JWT when needed. `task down` deletes the cluster and its data.
