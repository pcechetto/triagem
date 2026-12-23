#!/usr/bin/env bash
# Puts together the Rancher extension: the page (rancher-extension/) and the collector
# (make web), in the layout Rancher downloads.
#
#   hack/rancher-extension.sh <version>        e.g. v0.11.0
#
# Effect: installs the npm packages in rancher-extension/node_modules, if missing (about
# 500 MB, without running their scripts), and recreates bin/rancher-extension/. Needs Node
# 24 or later and jq.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

VERSION="${1:?version}"
VERSION="${VERSION#v}"
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]] || VERSION="0.0.0-$VERSION" # Rancher requires semver
OUT=bin/rancher-extension
MAX_BYTES=30000000 # Rancher does not cache an extension with a larger file

[[ -d rancher-extension/node_modules ]] || npm --prefix rancher-extension ci --no-audit --no-fund
(cd rancher-extension && VERSION="$VERSION" npm run --silent build-pkg triagem)

rm -rf "$OUT"
mkdir -p "$OUT/plugin"
built="rancher-extension/dist-pkg/triagem-$VERSION"
cp "$built/triagem-$VERSION.umd.min.js" "$built/triagem-$VERSION.umd.min.js.map" "$OUT/plugin/"
cp bin/web/triagem.wasm.gz bin/web/wasm_exec.js "$OUT/plugin/"
# Rancher reads the version of the files from here.
jq --arg v "$VERSION" '.version = $v | .main = "triagem-\($v).umd.min.js"' "$built/package.json" > "$OUT/plugin/package.json"
(cd "$OUT" && find plugin -type f | LC_ALL=C sort > files.txt)

while read -r f; do
  size="$(wc -c < "$OUT/$f")"
  printf '%10d  %s\n' "$size" "$f"
  if ((size >= MAX_BYTES)); then echo "$f is larger than Rancher accepts ($MAX_BYTES bytes)" >&2; exit 1; fi
done < "$OUT/files.txt"
