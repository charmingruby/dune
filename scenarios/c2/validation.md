# C2 validation

Run one scenario at a time. From the repository root, start the cluster.

```sh
task up SCENARIO=c2
cd scenarios/c2
```

Execute each check separately. Inspect the exit status and saved output
before starting the next check. The runner replaces the previous Job.

```sh
evidence="$PWD/evidence-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$evidence"
task validate:ticket > "$evidence/checkout.log" 2>&1
task validate:notification-read > "$evidence/notification-read.log" 2>&1
```

Checkout expects HTTP 201 for reservation and 200 for payment.
`GET /v1/notifications` expects HTTP 200.

C2 authorizes connections by service identity and port. The allowed ticket identity can reach notification. Use Kiali to verify mTLS for the checkout connection.

## Collect evidence

From the scenario directory, run `task pf-grafana` in another terminal.
Open http://localhost:3000 and select the run window. Save screenshots of
the Prometheus request metrics, Jaeger traces, and Loki records matching
the trace IDs. Save the expected and observed statuses with the revision,
time window, and deciding component when confirmed.

```sh
git rev-parse HEAD > "$evidence/revision.txt"
kubectl --context kind-dune-c2 get services -A -o yaml > "$evidence/services.yaml"
kubectl --context kind-dune-c2 get networkpolicy -A -o yaml > "$evidence/networkpolicies.yaml"
```

Separate configured policy from observed enforcement. The negative L4
case, isolated L7 path case, expired and wrong-audience JWT cases,
independent discovery counts, and traffic legibility still need evidence.

After saving the outputs and screenshots, stop the nodes while preserving
cluster data.

```sh
docker ps -q --filter 'label=io.x-k8s.kind.cluster=dune-c2' |
  while IFS= read -r node; do docker stop "$node"; done
```
