#!/usr/bin/env bash
# Builds the distribution in dist/:
#   triagem_<version>_<os>_<arch>.tar.gz|.zip   folder with binary, installer, docs and RBAC
#   install.sh, install.ps1                     standalone installers (URL mode)
#   SHA256SUMS
# Static binaries (CGO_ENABLED=0), without local paths (-trimpath) and without
# the symbol table (-s -w).
#
# DIST_URL (optional): address where dist/ will be published. It is written into
# the installers, so "curl -fsSL <url>/install.sh | sh" works without any
# environment variable.
#
# Effect: CHANGES THE LOCAL MACHINE (recreates dist/). Any CI only needs to run
# "make release" and publish dist/.
set -euo pipefail

VERSION="${VERSION:-dev}"
PLATFORMS="${PLATFORMS:-windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64}"
DIST_URL="${DIST_URL:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"

# macOS tar (bsdtar) writes Apple xattrs, which Linux tar complains about when extracting.
TAR_OPTS=()
if [[ "$(tar --version 2>/dev/null)" == *bsdtar* ]]; then
  TAR_OPTS=(--no-xattrs --no-mac-metadata)
fi
export COPYFILE_DISABLE=1

rm -rf "$DIST"
mkdir -p "$DIST"
for f in install.sh install.ps1 install.cmd; do
  if [[ -n "$DIST_URL" ]]; then
    sed "s#@DIST_URL@#${DIST_URL%/}#g" "$ROOT/install/$f" > "$DIST/$f"
  else
    cp "$ROOT/install/$f" "$DIST/$f"
  fi
done
chmod +x "$DIST/install.sh"

# Fails if a guide of the package has a link to a file that is not in it.
check_links() {
  local doc link broken=0
  for doc in "$1"/*.md "$1"/docs/*.md; do
    while IFS= read -r link; do
      if [[ ! -e "$(dirname "$doc")/$link" ]]; then
        echo "${doc#"$1"/}: the package does not have $link" >&2
        broken=1
      fi
    done < <(grep -oE '\]\([^)#: ]+[)#]' "$doc" | sed 's/^](//; s/.$//' | sort -u)
  done
  return "$broken"
}

for plat in $PLATFORMS; do
  os="${plat%/*}"; arch="${plat#*/}"
  name="triagem_${VERSION}_${os}_${arch}"
  dir="$DIST/$name"
  mkdir -p "$dir"
  bin="triagem"; [[ "$os" == windows ]] && bin="triagem.exe"
  ( cd "$ROOT" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
      go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o "$dir/$bin" ./cmd/triagem )
  # Same folders as the repository, so the README links to the guides work.
  mkdir -p "$dir/docs" "$dir/deploy"
  cp "$ROOT/LICENSE" "$ROOT/README.md" "$ROOT/README.pt-BR.md" "$ROOT/CHANGELOG.md" "$ROOT/SECURITY.md" "$dir/"
  cp "$ROOT"/docs/{install.md,install.pt-BR.md,webhook.md,evidence.md} "$dir/docs/"
  cp -R "$ROOT/examples" "$dir/"
  "$ROOT/hack/notices.sh" "$plat" > "$dir/THIRD_PARTY_NOTICES"
  cp "$ROOT"/deploy/rbac-{read,impersonate,metrics}.yaml "$dir/deploy/"
  check_links "$dir"
  if [[ "$os" == windows ]]; then
    cp "$DIST/install.ps1" "$DIST/install.cmd" "$dir/"
    ( cd "$DIST" && zip -q -r "$name.zip" "$name" )
  else
    cp "$DIST/install.sh" "$dir/"
    tar "${TAR_OPTS[@]}" -C "$DIST" -czf "$DIST/$name.tar.gz" "$name"
  fi
  rm -rf "$dir"
done
rm -f "$DIST/install.cmd"   # only makes sense inside the .zip
( cd "$DIST" && shasum -a 256 triagem_* install.sh install.ps1 > SHA256SUMS )
ls -lh "$DIST"
