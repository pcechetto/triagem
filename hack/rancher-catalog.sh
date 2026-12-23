#!/usr/bin/env bash
# Puts together the catalog of the Rancher extension, the context of
# rancher-extension/Dockerfile, from what make rancher-extension left in bin/.
#
#   hack/rancher-catalog.sh
#
#   www/index.yaml, www/triagem-<version>.tgz   Helm repository with the chart
#   www/plugin/triagem-<version>/               the extension, where the chart says it is
#   server-amd64, server-arm64                  cmd/rancher-catalog
#
# Effect: recreates bin/rancher-catalog/. Needs go, helm and jq.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

IN=bin/rancher-extension OUT=bin/rancher-catalog
VERSION="$(jq -er .version "$IN/plugin/package.json")"
# Rancher names the Service after the image, <name>-svc, in this namespace.
ENDPOINT="http://triagem-rancher-svc.cattle-ui-plugin-system.svc:8080/plugin/triagem-$VERSION"

rm -rf "$OUT"
mkdir -p "$OUT/www/plugin/triagem-$VERSION" "$OUT/chart"
cp -R "$IN/plugin" "$IN/files.txt" "$OUT/www/plugin/triagem-$VERSION/"
cp LICENSE "$IN/THIRD_PARTY_NOTICES" "$OUT/"

# The versions of Rancher it works with are only in the package.json. JSON is valid YAML.
cp -R rancher-extension/chart/. "$OUT/chart/"
jq --arg v "$VERSION" '{apiVersion: "v2", name: .name, description: .description, type: "application",
  version: $v, appVersion: $v, home: "https://github.com/pcechetto/triagem",
  sources: ["https://github.com/pcechetto/triagem"],
  annotations: (.rancher.annotations + {
    "catalog.cattle.io/ui-component": "plugins",
    "catalog.cattle.io/namespace": "cattle-ui-plugin-system",
    "catalog.cattle.io/scope": "management",
    "catalog.cattle.io/os": "linux",
    "catalog.cattle.io/permits-os": "linux, windows"})}' rancher-extension/pkg/triagem/package.json > "$OUT/chart/Chart.yaml"
jq -n --arg e "$ENDPOINT" '{plugin: {endpoint: $e, noAuth: false}}' > "$OUT/chart/values.yaml"
helm lint --quiet "$OUT/chart"
helm package "$OUT/chart" --destination "$OUT/www" > /dev/null
helm repo index "$OUT/www"
rm -r "$OUT/chart"

for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "$OUT/server-$arch" ./cmd/rancher-catalog
done
du -sh "$OUT/www" | awk '{print "catalog of version '"$VERSION"': " $1}'
