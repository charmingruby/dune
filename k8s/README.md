# Kubernetes

Run `task up` from the repository root to start C1. Select another scenario
with `task up SCENARIO=c2` or `task up SCENARIO=c3`.

Each scenario owns its task sequence and configuration in
`scenarios/<scenario>/Taskfile.yml`. Reusable operations and their defaults
live in `tasks/Taskfile.yml`. See [scenario configuration](scenarios/README.md).

Use `task status` to inspect the selected cluster and `task k8s:token` to
refresh its billing token. The token expires after 24 hours.

`task down` deletes the selected cluster and its data.

Docker, Kind, kubectl, Task and OpenSSL are required. C2 and C3 also require
Istio `istioctl` 1.31.0 and access to upstream addon manifests. Those scenarios
remain gated until their authorization policies are implemented.
