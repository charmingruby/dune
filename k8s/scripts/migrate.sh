#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
k() { kubectl --context "${K8S_CONTEXT:-kind-dune}" "$@"; }
for service in ${MIGRATION_SERVICES:-ticket billing customer notification}; do
  k -n "$service" create configmap migrations --from-file="apps/$service/db/migration" --dry-run=client -o yaml | k apply -f -
  k -n "$service" delete job migrate --ignore-not-found --wait=true
  k apply -f - <<MANIFEST
apiVersion: batch/v1
kind: Job
metadata:
  name: migrate
  namespace: $service
spec:
  backoffLimit: 3
  template:
    spec:
      serviceAccountName: migrate
      restartPolicy: Never
      containers:
        - name: migrate
          image: migrate/migrate:v4.18.3
          args: ["-path", "/migrations", "-database", "postgres://postgres:postgres@postgres:5432/$service?sslmode=disable", "up"]
          volumeMounts:
            - name: migrations
              mountPath: /migrations
              readOnly: true
      volumes:
        - name: migrations
          configMap:
            name: migrations
MANIFEST
  if ! k -n "$service" wait --for=condition=complete job/migrate --timeout=180s; then
    k -n "$service" logs job/migrate >&2
    exit 1
  fi
done
