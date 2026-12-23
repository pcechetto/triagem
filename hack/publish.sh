#!/usr/bin/env bash
# Publishes a version: the container image and the Helm chart of the webhook mode, and the
# catalog image of the Rancher extension. The images are for amd64 and arm64.
#
#   hack/publish.sh <registry> <version>      e.g. ghcr.io/pcechetto v0.6.0
#
# The first image is made from the Linux packages already in dist/, and the catalog from
# bin/rancher-catalog/ (hack/rancher-catalog.sh). A version that is already in the
# registry is never replaced: running again after a failure only does what is missing, and
# if the registry does not say whether the version exists, it stops. CI rehearses it on
# every pull request with a throwaway registry on localhost.
#
# Effect: PUBLISHES to the registry, which must already be logged in. Meant for CI.
# With GITHUB_OUTPUT, writes image-digest, chart-digest and catalog-digest there.
set -euo pipefail

REGISTRY="${1:?registry}"
VERSION="${2:?version}"
IMAGE="$REGISTRY/triagem"
CHART="$REGISTRY/charts/triagem"
CHART_VERSION="${VERSION#v}"
# Without the "v": the import page of Rancher does not understand another kind of tag.
CATALOG="$REGISTRY/triagem-rancher:${VERSION#v}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

HELM_OPTS=()
[[ "$REGISTRY" == localhost:* ]] && HELM_OPTS=(--plain-http)

# The default builder cannot build for two architectures. Host network, to reach
# the registry on localhost.
docker buildx create --name triagem-publish --driver docker-container --driver-opt network=host --use >/dev/null

# unused <ghcr.io/owner/name:version>: 0 if GitHub says that no package has this name. For
# those, ghcr.io may answer "denied" instead of "not found".
unused() {
  local name="${1#ghcr.io/}" out
  [[ "$1" == ghcr.io/* ]] || return 1
  name="${name%:*}"
  out="$(gh api "users/${name%%/*}/packages/container/$(jq -rn --arg n "${name#*/}" '$n | @uri')" 2>&1)" && return 1
  grep -qF '(HTTP 404)' <<<"$out"
}

# published <what> <command that reads it>: 0 if it is there, 1 if the registry said
# that it is not. Any other error (network, login, rate limit) ends the script: taking
# it for "not there" would replace a published version.
published() {
  local what="$1" out
  shift
  if out="$("$@" 2>&1)"; then return 0; fi
  if grep -qE ': not found$' <<<"$out"; then return 1; fi
  if grep -qiE 'denied' <<<"$out" && unused "$what"; then return 1; fi
  echo "cannot tell whether $what is already published, so it was not sent: $out" >&2
  exit 1
}

digest() { docker buildx imagetools inspect "$1" --format '{{.Manifest.Digest}}'; }
if published "$IMAGE:$VERSION" digest "$IMAGE:$VERSION"; then
  echo "$IMAGE:$VERSION already published, kept as is"
else
  # The provenance is attested by the workflow (attest-build-provenance), as for the packages.
  docker buildx build --platform linux/amd64,linux/arm64 --provenance=false --sbom=false \
    --label "org.opencontainers.image.version=$VERSION" --tag "$IMAGE:$VERSION" --push .
fi
image_digest="$(digest "$IMAGE:$VERSION")"

pull() { helm pull "oci://$CHART" --version "$CHART_VERSION" --destination "$TMP" ${HELM_OPTS[@]+"${HELM_OPTS[@]}"} 2>&1; }
if published "$CHART:$CHART_VERSION" pull; then
  echo "$CHART:$CHART_VERSION already published, kept as is"
else
  helm package charts/triagem --version "$CHART_VERSION" --app-version "$VERSION" --destination "$TMP"
  # GHCR may take a while to find what it has just received, and then refuses the tag
  # ("Tag" on destination: not found). The same file again has the same digest, so the
  # next attempt only adds the tag. Any other error ends the script.
  for attempt in 1 2 3 4 5; do
    if out="$(helm push "$TMP/triagem-$CHART_VERSION.tgz" "oci://$REGISTRY/charts" ${HELM_OPTS[@]+"${HELM_OPTS[@]}"} 2>&1)"; then
      echo "$out"
      break
    fi
    echo "$out" >&2
    [[ "$attempt" -lt 5 ]] && grep -qE 'perform "Tag" on destination: .*: not found$' <<<"$out" || exit 1
    echo "the registry does not see the chart yet, trying again in ${PUBLISH_WAIT:-10}s" >&2
    sleep "${PUBLISH_WAIT:-10}"
  done
fi
chart_digest="$(pull | awk '$1 == "Digest:" {print $2}')"

if published "$CATALOG" digest "$CATALOG"; then
  echo "$CATALOG already published, kept as is"
else
  [[ -f "bin/rancher-catalog/www/triagem-$CHART_VERSION.tgz" ]] || { echo "bin/rancher-catalog/ does not have the version $CHART_VERSION" >&2; exit 1; }
  docker buildx build --platform linux/amd64,linux/arm64 --provenance=false --sbom=false \
    --label "org.opencontainers.image.version=$VERSION" --tag "$CATALOG" --push -f rancher-extension/Dockerfile bin/rancher-catalog
fi
catalog_digest="$(digest "$CATALOG")"

for d in "$image_digest" "$chart_digest" "$catalog_digest"; do
  [[ "$d" == sha256:* ]] || { echo "published, but the digest was not found: image=$image_digest chart=$chart_digest catalog=$catalog_digest" >&2; exit 1; }
done
echo "image  $IMAGE:$VERSION@$image_digest"
echo "chart  oci://$CHART:$CHART_VERSION@$chart_digest"
echo "catalog of the Rancher extension  $CATALOG@$catalog_digest"
if [[ -n "${GITHUB_OUTPUT:-}" ]]; then
  printf 'image-digest=%s\nchart-digest=%s\ncatalog-digest=%s\n' "$image_digest" "$chart_digest" "$catalog_digest" >> "$GITHUB_OUTPUT"
fi
