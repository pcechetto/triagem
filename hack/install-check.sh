#!/usr/bin/env bash
# Tests install.sh the way a user runs it: one command from the URL, package
# already downloaded, reinstall, uninstall and a package that was tampered with.
#
#   hack/install-check.sh <url> <version>
#
# <url> serves the content of dist/ (a release, or "make release" behind a local
# HTTP server) and must be the address written into install.sh.
#
# Effect: writes only to a temporary folder, used as HOME and removed at the end.
set -euo pipefail

URL="${1:?usage: install-check.sh <url> <version>}"
VERSION="${2:?usage: install-check.sh <url> <version>}"
URL="${URL%/}"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

os="$(uname -s | tr 'A-Z' 'a-z')"
case "$(uname -m)" in x86_64) arch=amd64 ;; *) arch=arm64 ;; esac
# The default login shell of each system: it decides which startup file gets the PATH line.
if [[ "$os" == darwin ]]; then sh=/bin/zsh; rc=.zshrc; else sh=/bin/bash; rc=.bashrc; fi
package="triagem_${VERSION}_${os}_${arch}"

ok()   { echo "ok    $1"; }
fail() { echo "FAIL  $1" >&2; shift; [[ $# -eq 0 ]] || printf '%s\n' "$@" >&2; exit 1; }

# clean <home> <command...>: runs with nothing inherited from this environment.
clean() {
  local home="$1"; shift
  env -i HOME="$home" SHELL="$sh" PATH=/usr/bin:/bin:/usr/sbin:/sbin TRIAGEM_LANG="${UI:-en}" ${FROM:+TRIAGEM_URL="$FROM"} "$@"
}
# expect_version <home> <what>: runs both commands by name, in a new terminal.
expect_version() {
  local got cmd
  for cmd in triagem kubectl-triagem; do
    got="$(clean "$1" "$sh" -ic "$cmd version" 2>"$tmp/err")" || fail "$2: $cmd does not run in a new terminal" "$(cat "$tmp/err")"
    [[ "$got" == "$VERSION" ]] || fail "$2: $cmd version is '$got', expected '$VERSION'"
  done
  ok "$2"
}

echo "== $os/$arch, $VERSION from $URL"
curl -fsSL "$URL/install.sh" -o "$tmp/install.sh"
curl -fsSL "$URL/SHA256SUMS" -o "$tmp/SHA256SUMS"

# 1. One command, with the URL that is written into the installer.
home="$tmp/url"; mkdir "$home"
out="$(clean "$home" sh < "$tmp/install.sh" 2>&1)" || fail "one command" "$out"
[[ "$out" == *"SHA256 checked: $package.tar.gz"* ]] || fail "one command: the SHA256 was not checked" "$out"
expect_version "$home" "one command"

# 2. Again, as an update: the PATH line must not be repeated.
out="$(clean "$home" sh < "$tmp/install.sh" 2>&1)" || fail "update" "$out"
n="$(grep -c '^export PATH=' "$home/$rc")"
[[ "$n" == 1 ]] || fail "update: $n PATH lines in $rc, expected 1"
expect_version "$home" "update"

# 3. Uninstall.
clean "$home" sh "$tmp/install.sh" --uninstall >/dev/null
[[ ! -e "$home/.local/bin/triagem" && ! -L "$home/.local/bin/kubectl-triagem" ]] || fail "uninstall left files behind"
ok "uninstall"

# 4. Package already downloaded, in Portuguese. The invalid URL proves nothing is downloaded.
home="$tmp/package"; mkdir "$home"
curl -fsSL "$URL/$package.tar.gz" -o "$tmp/$package.tar.gz"
tar -xzf "$tmp/$package.tar.gz" -C "$tmp"
out="$(UI=pt-BR FROM=http://127.0.0.1:1 clean "$home" sh "$tmp/$package/install.sh" 2>&1)" || fail "package" "$out"
[[ "$out" == *"instalando a partir do pacote"* ]] || fail "package: did not install from the folder, or not in Portuguese" "$out"
expect_version "$home" "package"

# 5. A package that does not match SHA256SUMS must be refused.
home="$tmp/tampered"; mkdir "$home" "$tmp/bad"
cp "$tmp/SHA256SUMS" "$tmp/bad/"
{ cat "$tmp/$package.tar.gz"; echo tampered; } > "$tmp/bad/$package.tar.gz"
if out="$(FROM="file://$tmp/bad" clean "$home" sh "$tmp/install.sh" 2>&1)"; then fail "tampered package was installed" "$out"; fi
[[ "$out" == *"SHA256 does not match"* ]] || fail "tampered package: refused for another reason" "$out"
[[ ! -e "$home/.local" && ! -e "$home/$rc" ]] || fail "tampered package: something was written"
ok "tampered package refused"
