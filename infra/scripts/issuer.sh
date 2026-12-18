#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
k() { kubectl --context kind-dune "$@"; }
umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
if ! k -n identity get secret jwt-signing-key >/dev/null 2>&1; then
  openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$tmp/private.pem" 2>/dev/null
  k -n identity create secret generic jwt-signing-key --from-file="private.pem=$tmp/private.pem"
fi
k apply -f infra/jwt-issuer/k8s/issuer.yaml
k -n identity rollout status deployment/jwt-issuer --timeout=180s
k -n identity exec deployment/jwt-issuer -- /issuer token > "$tmp/token"
k -n ticket create secret generic billing-token --from-file="token=$tmp/token" --dry-run=client -o yaml | k apply -f -
if k -n ticket get deployment ticket >/dev/null 2>&1; then
  k -n ticket rollout restart deployment/ticket
  k -n ticket rollout status deployment/ticket --timeout=180s
fi
