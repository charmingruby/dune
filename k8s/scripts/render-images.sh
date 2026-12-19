#!/bin/sh
set -eu

tag=${IMAGE_TAG:-latest}
source=${IMAGE_SOURCE:-published}

case "$tag" in
  *[!a-zA-Z0-9_.-]*|'') echo "Invalid image tag" >&2; exit 1 ;;
esac
case "$source" in
  published) policy=Always ;;
  local) policy=IfNotPresent ;;
  *) echo "IMAGE_SOURCE must be published or local" >&2; exit 1 ;;
esac

manifest=$(mktemp)
trap 'rm -f "$manifest"' EXIT
kubectl kustomize "$1" > "$manifest"
sed -E \
  -e "s|image: dune/([a-z-]+):dev|image: charmingruby/dune-\\1:${tag}|g" \
  -e "s|imagePullPolicy: IfNotPresent|imagePullPolicy: ${policy}|g" \
  "$manifest"
