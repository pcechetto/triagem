#!/usr/bin/env bash
# Prints the licenses and notices of the third-party code inside the binary of one
# platform: Go itself and every module it is built with. Apache-2.0, MIT and BSD ask
# for them in redistributions, and the binary carries that code.
#
#   hack/notices.sh linux/arm64 > THIRD_PARTY_NOTICES
#   hack/notices.sh js/wasm ./cmd/triagem-web > THIRD_PARTY_NOTICES
#
# For each package in the build, it takes the license files from the folder of the
# package up to the root of its module, because some modules keep copied code with a
# license of its own in a subfolder. It fails if a module has no license at all.
#
# Effect: READS only (go may download modules to its cache).
set -euo pipefail

PLATFORM="${1:?platform, e.g. linux/amd64}"
CMD="${2:-./cmd/triagem}"
cd "$(dirname "$0")/.."
export GOOS="${PLATFORM%/*}" GOARCH="${PLATFORM#*/}" CGO_ENABLED=0

# module@version, folder of the module, folder of the package
list="$(go list -deps -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}@{{.Module.Version}}{{"\t"}}{{.Module.Dir}}{{"\t"}}{{.Dir}}{{end}}{{end}}' "$CMD")"
[[ -n "$list" ]] || { echo "no modules found for $PLATFORM" >&2; exit 1; }

licenses() { find "$1" -maxdepth 1 -type f | grep -iE '/(licen[cs]e|copying|notice|patents)[^/]*$' | grep -viE '\.go$' || true; }

# module <tab> file, without repetition, in a stable order
files="$(
  while IFS=$'\t' read -r module root dir; do
    while :; do
      licenses "$dir" | while IFS= read -r f; do printf '%s\t%s\t%s\n' "$module" "$root" "$f"; done
      [[ "$dir" == "$root" ]] && break
      dir="$(dirname "$dir")"
    done
  done <<<"$list" | LC_ALL=C sort -u
)"

missing="$(LC_ALL=C comm -23 <(cut -f1 <<<"$list" | LC_ALL=C sort -u) \
  <(grep -iE '/(licen[cs]e|copying)[^/]*$' <<<"$files" | cut -f1 | LC_ALL=C sort -u))"
[[ -z "$missing" ]] || { printf 'no license file in:\n%s\n' "$missing" >&2; exit 1; }

section() {
  printf '\n%s\n%s\n%s\n\n' "$(printf '=%.0s' {1..80})" "$1" "$(printf '=%.0s' {1..80})"
  tr -d '\r' < "$2"
}

echo "triagem includes the following third-party software. The license of triagem"
echo "itself is in the LICENSE file."
golicense="$(go env GOROOT)/LICENSE"
[[ -f "$golicense" ]] || golicense="$(dirname "$(go env GOROOT)")/LICENSE"   # Homebrew moves it up
grep -q "The Go Authors" "$golicense" || { echo "no license of Go in $golicense" >&2; exit 1; }
section "The Go standard library and runtime ($(go env GOVERSION))" "$golicense"
while IFS=$'\t' read -r module root file; do
  section "$module: ${file#"$root"/}" "$file"
done <<<"$files"
