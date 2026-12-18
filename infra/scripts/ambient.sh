#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
istioctl --context kind-dune install -f infra/istio/ambient.yaml -y
kubectl --context kind-dune apply -k infra/networking
for namespace in ticket billing customer notification atk; do
  kubectl --context kind-dune label namespace "$namespace" istio.io/dataplane-mode=ambient --overwrite
done
