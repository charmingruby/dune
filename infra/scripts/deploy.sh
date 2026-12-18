#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
k() { kubectl --context kind-dune "$@"; }
k apply -k infra/namespaces
sh infra/scripts/issuer.sh
k apply -k infra/workloads
for service in ticket billing customer notification; do
  k -n "$service" rollout status deployment/postgres --timeout=180s
done
sh infra/scripts/migrate.sh
for service in ticket billing customer notification; do
  k -n "$service" rollout status "deployment/$service" --timeout=180s
done
