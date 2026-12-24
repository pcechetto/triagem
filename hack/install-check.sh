#!/usr/bin/env bash
# Tests install.sh the way a user runs it: one command from the URL, package
# already downloaded, reinstall, uninstall and a package that was tampered with.
# Then what must not break the machine of the user: a wrong argument, a download
# that was cut, a binary that does not run and the startup files of the shell.
#
#   hack/install-check.sh <url> <version>
#
# <url> serves the content of dist/ (a release, or "make release" behind a local
# HTTP server) and must be the address written into install.sh.
#
# Each stage has a time limit, INSTALL_CHECK_LIMIT in seconds (default 180). At the limit
# the check fails with the name of the stage and the commands that were still running.
#
# Effect: writes only to a temporary folder, used as HOME and removed at the end.
set -euo pipefail

URL="${1:?usage: install-check.sh <url> <version>}"
VERSION="${2:?usage: install-check.sh <url> <version>}"
URL="${URL%/}"

LIMIT="${INSTALL_CHECK_LIMIT:-180}"
[[ "$LIMIT" =~ ^[1-9][0-9]*$ ]] || { echo "INSTALL_CHECK_LIMIT must be a number of seconds, got '$LIMIT'" >&2; exit 2; }

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' TERM

# stage <what>: starts the time limit again, for the next part of the check.
stage() { printf '%s %s\n' "$((SECONDS + LIMIT))" "$1" > "$tmp/stage"; }

# descendants <pid> <except>: "pid elapsed command" of the processes below <pid>.
descendants() {
  ps -A -ww -o pid=,ppid=,etime=,args= | awk -v root="$1" -v except="$2" '
    { pid[NR] = $1; parent[$1] = $2; line[$1] = $0; sub(/^ *[0-9]+ +[0-9]+ +/, "", line[$1]) }
    END {
      for (i = 1; i <= NR; i++) {
        for (p = pid[i]; p != root && p != except && p in parent; p = parent[p]) if (p == parent[p]) break
        if (p == root && pid[i] != root) print pid[i], line[pid[i]]
      }
    }'
}

# watch: runs beside the check. bash only handles a signal after the command in the foreground
# ends, so the commands are stopped too: with TERM, for install.sh to remove its temporary
# folder, and then with KILL, because an interactive shell ignores TERM.
watch() {
  local self deadline what running signal
  self="$(exec sh -c 'echo $PPID')"
  while sleep 1; do
    kill -0 $$ 2>/dev/null || return 0
    read -r deadline what 2>/dev/null < "$tmp/stage" || continue
    [[ "$SECONDS" -ge "$deadline" ]] || continue
    running="$(descendants $$ "$self")"
    printf '%s\n' "FAIL  time limit: '$what' did not end in $LIMIT s. Still running (pid, time, command):" "${running:-none: a process that was left behind holds the output}" >&2
    kill -TERM $$
    for signal in TERM KILL; do
      awk '{ print $1 }' <<<"$running" | xargs kill -"$signal" 2>/dev/null || true
      sleep 2
    done
    # The check is still here when a process that left the tree holds the output it reads.
    kill -KILL $$ 2>/dev/null && rm -rf "$tmp"
    return 0
  done
}
stage "download of install.sh and SHA256SUMS"
watch &

os="$(uname -s | tr 'A-Z' 'a-z')"
case "$(uname -m)" in x86_64) arch=amd64 ;; *) arch=arm64 ;; esac
# The default login shell of each system: it decides which startup file gets the PATH line.
if [[ "$os" == darwin ]]; then sh=/bin/zsh; rc=.zshrc; else sh=/bin/bash; rc=.bashrc; fi
package="triagem_${VERSION}_${os}_${arch}"

ok()   { echo "ok    $1"; }
fail() { echo "FAIL  $1" >&2; shift; [[ $# -eq 0 ]] || printf '%s\n' "$@" >&2; exit 1; }

# clean <home> [VAR=value...] <command...>: runs with nothing inherited from this environment.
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
stage "one command"
home="$tmp/url"; mkdir "$home"
out="$(clean "$home" sh < "$tmp/install.sh" 2>&1)" || fail "one command" "$out"
[[ "$out" == *"SHA256 checked: $package.tar.gz"* ]] || fail "one command: the SHA256 was not checked" "$out"
expect_version "$home" "one command"

# 2. Again, as an update: the PATH line must not be repeated.
stage "update"
out="$(clean "$home" sh < "$tmp/install.sh" 2>&1)" || fail "update" "$out"
n="$(grep -c '^export PATH=' "$home/$rc")"
[[ "$n" == 1 ]] || fail "update: $n PATH lines in $rc, expected 1"
expect_version "$home" "update"

# 3. Uninstall.
stage "uninstall"
out="$(clean "$home" sh "$tmp/install.sh" --uninstall)" || fail "uninstall" "$out"
[[ "$(grep -cF "$home/$rc was kept" <<<"$out")" == 1 ]] || fail "uninstall: it does not name, once, the file with the PATH line" "$out"
[[ ! -e "$home/.local/bin/triagem" && ! -L "$home/.local/bin/kubectl-triagem" ]] || fail "uninstall left files behind"
ok "uninstall"

# 4. Package already downloaded, in Portuguese. The invalid URL proves nothing is downloaded.
stage "package"
home="$tmp/package"; mkdir "$home"
curl -fsSL "$URL/$package.tar.gz" -o "$tmp/$package.tar.gz"
tar -xzf "$tmp/$package.tar.gz" -C "$tmp"
out="$(UI=pt-BR FROM=http://127.0.0.1:1 clean "$home" sh "$tmp/$package/install.sh" 2>&1)" || fail "package" "$out"
[[ "$out" == *"instalando a partir do pacote"* ]] || fail "package: did not install from the folder, or not in Portuguese" "$out"
expect_version "$home" "package"
# In zsh, $0 inside a function is the name of the function.
if command -v zsh >/dev/null; then
  out="$(FROM=http://127.0.0.1:1 clean "$home" "$(command -v zsh)" "$tmp/$package/install.sh" 2>&1)" || fail "package with zsh install.sh" "$out"
  [[ "$out" == *"installing from the package"* ]] || fail "package with zsh install.sh: did not install from the folder" "$out"
fi

# 5. A package that does not match SHA256SUMS must be refused.
stage "tampered package"
home="$tmp/tampered"; mkdir "$home" "$tmp/bad"
cp "$tmp/SHA256SUMS" "$tmp/bad/"
{ cat "$tmp/$package.tar.gz"; echo tampered; } > "$tmp/bad/$package.tar.gz"
if out="$(FROM="file://$tmp/bad" clean "$home" sh "$tmp/install.sh" 2>&1)"; then fail "tampered package was installed" "$out"; fi
[[ "$out" == *"SHA256 does not match"* ]] || fail "tampered package: refused for another reason" "$out"
[[ ! -e "$home/.local" && ! -e "$home/$rc" ]] || fail "tampered package: something was written"
ok "tampered package refused"

# 6. Help, and arguments that are not known: nothing may change.
stage "help and unknown arguments"
home="$tmp/arguments"; mkdir "$home"
for arg in --help -h; do
  out="$(clean "$home" sh "$tmp/install.sh" "$arg" 2>&1)" || fail "$arg" "$out"
  [[ "$out" == *"install.sh --uninstall"* ]] || fail "$arg: no help" "$out"
  out="$(UI=pt-BR clean "$home" sh -s -- "$arg" < "$tmp/install.sh" 2>&1)" || fail "$arg in Portuguese" "$out"
  [[ "$out" == *"mostra esta ajuda"* ]] || fail "$arg: no help in Portuguese" "$out"
done
refused() {
  if out="$(clean "$home" sh "$tmp/install.sh" "$@" 2>&1)"; then fail "arguments '$*' were accepted" "$out"; fi
  [[ "$out" == "error: "*"--help"* ]] || fail "arguments '$*': refused without a clear error" "$out"
}
for arg in -Uninstall --unistall uninstall -x ""; do refused "$arg"; done
refused --uninstall now
refused --help now
[[ -z "$(ls -A "$home")" ]] || fail "arguments: something was written" "$(ls -A "$home")"
ok "help, and unknown arguments refused"

stage "uninstall from the URL"
home="$tmp/package"
clean "$home" sh -s -- --uninstall < "$tmp/install.sh" >/dev/null
[[ ! -e "$home/.local/bin/triagem" && ! -L "$home/.local/bin/kubectl-triagem" ]] || fail "uninstall from the URL left files behind"
ok "uninstall from the URL"

# 7. The download of install.sh is cut: at the end of each line, and every 101 bytes.
# Nothing may run, and the error must show. A cut inside the first line leaves only a
# comment, or nothing: no shell can tell that from an empty script.
stage "installer cut during the download"
home="$tmp/cut"; mkdir "$home"
size="$(wc -c < "$tmp/install.sh")"
cuts="$(LC_ALL=C awk 'NR > 2 { print n } { n += length($0) + 1 }' "$tmp/install.sh") $(seq 101 101 $((size - 2)))"
for shell in sh bash dash; do
  command -v "$shell" >/dev/null || continue
  for n in $cuts; do
    if out="$(head -c "$n" "$tmp/install.sh" | clean "$home" "$shell" 2>&1)"; then fail "cut after $n of $size bytes: $shell ended with 0" "$out"; fi
    [[ -z "$(ls -A "$home")" ]] || fail "cut after $n of $size bytes: $shell wrote something" "$out"
  done
done
ok "installer cut during the download"

# 8. With "curl | sh", a file called sh in the current folder must not make the installer
# take the triagem of that folder.
stage "current folder"
home="$tmp/folder"; mkdir "$home" "$tmp/project"
printf '#!/bin/sh\necho planted\n' > "$tmp/project/triagem"
chmod +x "$tmp/project/triagem"
for shell in sh bash; do
  touch "$tmp/project/$shell"
  out="$(cd "$tmp/project" && clean "$home" "$shell" < "$tmp/install.sh" 2>&1)" || fail "current folder" "$out"
  [[ "$out" == *"SHA256 checked"* && "$out" != *planted* ]] || fail "current folder: used the binary of that folder" "$out"
done
expect_version "$home" "current folder not used"

# 9. A new binary that does not run must not replace the one that does.
stage "binary that does not run"
mkdir "$tmp/other"; cp "$tmp/install.sh" "$tmp/other/"
printf '#!/bin/sh\necho made for another system\nexit 1\n' > "$tmp/other/triagem"
bin="$home/.local/bin"; cp "$bin/triagem" "$tmp/before"
if out="$(clean "$home" sh "$tmp/other/install.sh" 2>&1)"; then fail "binary that does not run: ended with 0" "$out"; fi
[[ "$out" == *"made for another system"* ]] || fail "binary that does not run: the error does not show" "$out"
cmp -s "$bin/triagem" "$tmp/before" || fail "binary that does not run: it replaced the installed one" "$out"
[[ ! -e "$bin/triagem.new" ]] || fail "binary that does not run: triagem.new was left behind"
expect_version "$home" "binary that does not run refused"

# macOS: the quarantine leaves the new file before the test, and stays in the package.
# 0041 is a quarantine that the user already approved: macOS shows no dialog.
if [[ "$os" == darwin ]]; then
  stage "quarantine"
  home="$tmp/quarantine"; mkdir "$home"
  cat > "$tmp/other/triagem" <<'EOS'
#!/bin/sh
if xattr -p com.apple.quarantine "$0" 2>/dev/null; then echo "still in quarantine"; exit 1; fi
echo free
EOS
  xattr -w com.apple.quarantine '0041;00000000;test;' "$tmp/other/triagem"
  out="$(clean "$home" sh "$tmp/other/install.sh" 2>&1)" || fail "quarantine" "$out"
  [[ "$out" == *"removed the quarantine from $home/.local/bin/triagem only"* ]] || fail "quarantine: the installer does not say it" "$out"
  xattr -p com.apple.quarantine "$tmp/other/triagem" >/dev/null || fail "quarantine: it was removed from the package too"
  ok "quarantine removed before the test"
fi

# 10. bash on macOS: a login shell reads only the first of three files. The installer must
# use that one, and create ~/.bash_profile only when there is none.
if [[ "$os" == darwin ]]; then
  stage "bash startup files"
  # login_bash <what> <startup file>: installs, then opens a login shell.
  login_bash() {
    out="$(clean "$home" SHELL=/bin/bash sh "$tmp/install.sh" 2>&1)" || fail "$1" "$out"
    got="$(clean "$home" /bin/bash -lc 'echo "${READ:-nothing}"; triagem version' 2>&1)" || fail "$1: triagem does not run in a new terminal" "$got"
    [[ "$out" == *"PATH: added $home/.local/bin to $home/$2"* ]] || fail "$1: the PATH line did not go to $2" "$out"
  }
  home="$tmp/bash-none"; mkdir "$home"
  login_bash "bash without a startup file" .bash_profile
  home="$tmp/bash-profile"; mkdir "$home"
  echo 'READ=.profile' > "$home/.profile"
  login_bash "bash with .profile" .profile
  [[ "$got" == ".profile"* && ! -e "$home/.bash_profile" ]] || fail "bash with .profile: it is not read any more" "$got"
  home="$tmp/bash-login"; mkdir "$home"
  echo 'READ=.profile' > "$home/.profile"; echo 'READ=.bash_login' > "$home/.bash_login"
  login_bash "bash with .bash_login" .bash_login
  [[ "$got" == ".bash_login"* && ! -e "$home/.bash_profile" ]] || fail "bash with .bash_login: it is not read any more" "$got"

  # Up to v0.12.0 the installer created ~/.bash_profile and hid the others: an update says
  # so, and the command it shows repairs it.
  home="$tmp/bash-hidden"; mkdir "$home"
  echo 'READ=.profile' > "$home/.profile"
  printf '\n# triagem: PATH\nexport PATH="%s:$PATH"\n' "$home/.local/bin" > "$home/.bash_profile"
  cp "$home/.profile" "$tmp/profile"; cp "$home/.bash_profile" "$tmp/bash_profile"
  out="$(clean "$home" SHELL=/bin/bash sh "$tmp/install.sh" 2>&1)" || fail "bash with a hidden .profile" "$out"
  { cmp "$home/.profile" "$tmp/profile" && cmp "$home/.bash_profile" "$tmp/bash_profile"; } || fail "bash with a hidden .profile: a file changed"
  repair="$(grep '&& rm ' <<<"$out")" || fail "bash with a hidden .profile: the installer does not say it" "$out"
  clean "$home" sh -c "$repair"
  got="$(clean "$home" /bin/bash -lc 'echo "${READ:-nothing}"; triagem version' 2>&1)" || fail "bash with a hidden .profile: triagem does not run after the repair" "$got"
  [[ "$got" == ".profile"* ]] || fail "bash with a hidden .profile: the command did not repair it" "$got"
  out="$(clean "$home" SHELL=/bin/bash sh "$tmp/install.sh" 2>&1)" || fail "bash after the repair" "$out"
  [[ "$out" != *"&& rm "* && "$(cat "$home/.profile")" == *READ*"# triagem: PATH"* && ! -e "$home/.bash_profile" ]] || fail "bash after the repair: it is not stable" "$out"

  # A link to the hidden file hides nothing, and the command would copy the file into itself.
  home="$tmp/bash-link"; mkdir "$home"
  printf '# triagem: PATH\nexport PATH="%s:$PATH"\n' "$home/.local/bin" > "$home/.profile"
  ln -s .profile "$home/.bash_profile"
  out="$(clean "$home" SHELL=/bin/bash sh "$tmp/install.sh" 2>&1)" || fail "bash with a link to .profile" "$out"
  [[ "$out" != *"&& rm "* ]] || fail "bash with a link to .profile: the command shown copies the file into itself" "$out"
  ok "bash startup files"
fi

# 11. zsh with ZDOTDIR, exported or only set in ~/.zshenv, which only zsh itself reads.
for how in exported zshenv; do
  zsh="$(command -v zsh)" || zsh=/bin/zsh
  if [[ "$how" == zshenv && ! -x "$zsh" ]]; then echo "skip  ZDOTDIR in ~/.zshenv: no zsh here"; continue; fi
  stage "ZDOTDIR $how"
  home="$tmp/zdotdir-$how"; mkdir -p "$home/my zsh"
  if [[ "$how" == exported ]]; then setting="ZDOTDIR=$home/my zsh"; else setting="UNUSED="; echo 'ZDOTDIR=~/"my zsh"' > "$home/.zshenv"; fi
  out="$(clean "$home" "$setting" SHELL="$zsh" sh "$tmp/install.sh" 2>&1)" || fail "ZDOTDIR $how" "$out"
  [[ "$out" == *"to $home/my zsh/.zshrc"* && ! -e "$home/.zshrc" ]] || fail "ZDOTDIR $how: the PATH line went to another file" "$out"
  if [[ -x "$zsh" ]]; then
    got="$(clean "$home" "$setting" "$zsh" -ic 'triagem version' 2>&1)" || fail "ZDOTDIR $how: triagem does not run in a new terminal" "$got"
  fi
  # A version that did not know ZDOTDIR left its line in ~/.zshrc: uninstall names both files.
  echo '# triagem: PATH' > "$home/.zshrc"
  out="$(clean "$home" "$setting" SHELL="$zsh" sh "$tmp/install.sh" --uninstall 2>&1)" || fail "ZDOTDIR $how: uninstall" "$out"
  [[ "$out" == *"$home/my zsh/.zshrc"* && "$out" == *"$home/.zshrc"* ]] || fail "ZDOTDIR $how: uninstall does not name the files with the PATH line" "$out"
  ok "ZDOTDIR $how"
done

# What else ~/.zshenv may do: print, start a process that keeps the output open, and unset
# ZDOTDIR. The installer must find the file that zsh reads, and not wait for the process.
if [[ -x "$zsh" ]]; then
  stage "a .zshenv that does more"
  # rc_of <what> <expected file> [ZDOTDIR in the environment]. An empty one is not the same as
  # none: zsh would then not read ~/.zshenv.
  rc_of() {
    out="$(clean "$home" ${3:+"ZDOTDIR=$3"} SHELL="$zsh" sh "$tmp/install.sh" 2>&1)" || fail "$1" "$out"
    [[ "$out" == *"PATH: added $home/.local/bin to $2"$'\n'* ]] || fail "$1: the PATH line did not go to $2" "$out"
    [[ "$out" == *"run: . \"$2\""* ]] || fail "$1: the command shown does not have the file in quotes" "$out"
  }
  home="$tmp/zshenv-prints"; mkdir "$home"
  printf '%s\n' "TRAPEXIT() { print -n bye }" "printf '\\033]0;title\\007'" > "$home/.zshenv"
  rc_of ".zshenv that prints" "$home/.zshrc"
  home="$tmp/zshenv-process"; mkdir "$home"
  echo 'sleep 20 &' > "$home/.zshenv"
  before=$SECONDS
  rc_of ".zshenv that starts a process" "$home/.zshrc"
  [[ $((SECONDS - before)) -lt 15 ]] || fail ".zshenv that starts a process: the installer waited for it"
  home="$tmp/zshenv-unset"; mkdir -p "$home/other"
  echo 'unset ZDOTDIR' > "$home/.zshenv"; cp "$home/.zshenv" "$home/other/"
  rc_of ".zshenv that unsets ZDOTDIR" "$home/.zshrc" "$home/other"
  home="$tmp/zdotdir-relative"; mkdir -p "$home/my zsh"
  rc_of "ZDOTDIR relative to the home" "$home/my zsh/.zshrc" "my zsh"
  home="$tmp/zdotdir-slash"; mkdir "$home"
  rc_of "ZDOTDIR with a slash at the end" "$home/.zshrc" "$home/"
  ok "a .zshenv that does more"
fi

# 12. A startup file that cannot be written: triagem is installed, and the line to add is shown.
# The link to a folder that does not exist fails for root too; the mode of a file does not.
for how in link mode; do
  stage "startup file read-only ($how)"
  home="$tmp/readonly-$how"; mkdir "$home"
  if [[ "$how" == link ]]; then
    ln -s "$tmp/does-not-exist/rc" "$home/$rc"
  else
    echo '# mine' > "$home/$rc"; chmod 0444 "$home/$rc"
    if [[ -w "$home/$rc" ]]; then echo "skip  startup file with mode 0444: this user can write to it"; continue; fi
  fi
  out="$(clean "$home" sh "$tmp/install.sh" 2>&1)" || fail "startup file read-only ($how): ended with an error" "$out"
  [[ "$out" == *"could not write to $home/$rc"* && "$out" == *"triagem doctor"* ]] || fail "startup file read-only ($how): the installer does not say what to do" "$out"
  [[ "$out" != *"ermission denied"* && "$out" != *"o such file"* && "$out" != *"line "[0-9]* ]] || fail "startup file read-only ($how): raw error of the shell" "$out"
  line="$(grep '^ *export PATH=' <<<"$out")" || fail "startup file read-only ($how): the PATH line is not shown" "$out"
  got="$(clean "$home" sh -c "$line; triagem version" 2>&1)" || fail "startup file read-only ($how): the line shown does not work" "$got"
  [[ "$got" == "$VERSION" ]] || fail "startup file read-only ($how): version is '$got', expected '$VERSION'"
  ok "startup file read-only ($how)"
done
