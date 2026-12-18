#!/usr/bin/env bash
# Publishes the container image (amd64 and arm64) and the Helm chart of a version.
#
#   hack/publish.sh <registry> <version>      e.g. ghcr.io/pcechetto v0.6.0
#
# The image is made from the Linux packages already in dist/. A version that is
# already in the registry is never replaced: running again after a failure only does
# what is missing. CI rehearses it on every pull request with a throwaway registry
# on localhost.
#
# Effect: PUBLISHES to the registry, which must already be logged in. Meant for CI.
# With GITHUB_OUTPUT, writes image-digest and chart-digest there.
set -euo pipefail

REGISTRY="${1:?registry}"
VERSION="${2:?version}"
IMAGE="$REGISTRY/triagem"
CHART="$REGISTRY/charts/triagem"
CHART_VERSION="${VERSION#v}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

HELM_OPTS=()
[[ "$REGISTRY" == localhost:* ]] && HELM_OPTS=(--plain-http)

# The default builder cannot build for two architectures. Host network, to reach
# the registry on localhost.
docker buildx create --name triagem-publish --driver docker-container --driver-opt network=host --use >/dev/null
digest() { docker buildx imagetools inspect "$IMAGE:$VERSION" --format '{{.Manifest.Digest}}' 2>/dev/null; }
if digest >/dev/null; then
  echo "$IMAGE:$VERSION already published, kept as is"
else
  # The provenance is attested by the workflow (attest-build-provenance), as for the packages.
  docker buildx build --platform linux/amd64,linux/arm64 --provenance=false --sbom=false \
    --label "org.opencontainers.image.version=$VERSION" --tag "$IMAGE:$VERSION" --push .
fi
image_digest="$(digest)"

pull() { helm pull "oci://$CHART" --version "$CHART_VERSION" --destination "$TMP" ${HELM_OPTS[@]+"${HELM_OPTS[@]}"} 2>&1; }
if pull >/dev/null; then
  echo "$CHART:$CHART_VERSION already published, kept as is"
else
  helm package charts/triagem --version "$CHART_VERSION" --app-version "$VERSION" --destination "$TMP"
  helm push "$TMP/triagem-$CHART_VERSION.tgz" "oci://$REGISTRY/charts" ${HELM_OPTS[@]+"${HELM_OPTS[@]}"}
fi
chart_digest="$(pull | awk '$1 == "Digest:" {print $2}')"

for d in "$image_digest" "$chart_digest"; do
  [[ "$d" == sha256:* ]] || { echo "published, but the digest was not found: image=$image_digest chart=$chart_digest" >&2; exit 1; }
done
echo "image  $IMAGE:$VERSION@$image_digest"
echo "chart  oci://$CHART:$CHART_VERSION@$chart_digest"
if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  printf 'image-digest=%s\nchart-digest=%s\n' "$image_digest" "$chart_digest" >> "$GITHUB_OUTPUT"
fi
