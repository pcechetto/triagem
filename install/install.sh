#!/bin/sh
# triagem installer for WSL, Linux and macOS. No sudo.
#
# Two ways to use it:
#   1. downloaded package: tar -xzf triagem_<version>_<os>_<arch>.tar.gz && sh triagem_*/install.sh
#   2. straight from the URL: curl -fsSL <url>/install.sh | sh
#      (downloads the right package for the system and checks its SHA256 before installing)
#
# Effect: CHANGES THE LOCAL MACHINE. Copies the binary to ~/.local/bin, creates
# the kubectl-triagem link (kubectl plugin) and, if ~/.local/bin is not in the
# PATH, appends a line to the shell startup file.
# Remove: sh install.sh --uninstall
#
# Messages are in English, or in Portuguese with the same rule as the CLI:
# TRIAGEM_LANG, then the first of LC_ALL, LC_MESSAGES and LANG that is set.
set -eu

DEST="${TRIAGEM_DESTINO:-$HOME/.local/bin}"
URL="${TRIAGEM_URL:-@URL_DISTRIBUICAO@}"
case "$URL" in @*@) URL="" ;; esac
MARKER="# triagem: PATH"   # kept as is: existing installs look for this line

detect_lang() {
  v="${TRIAGEM_LANG:-}"
  if [ -z "$v" ]; then
    for v in "${LC_ALL:-}" "${LC_MESSAGES:-}" "${LANG:-}"; do [ -n "$v" ] && break; done
  fi
  case "$(printf '%s' "$v" | tr 'A-Z' 'a-z')" in pt|pt[_.@-]*) echo pt ;; *) echo en ;; esac
}
LANG_UI="$(detect_lang)"

# say <english> [<portuguese>]: with one argument, the text is the same in both.
say() { if [ "$LANG_UI" = pt ]; then printf '%s\n' "${2-$1}"; else printf '%s\n' "$1"; fi; }
# fail <english> <portuguese>
fail() {
  if [ "$LANG_UI" = pt ]; then printf 'erro: %s\n' "$2" >&2; else printf 'error: %s\n' "$1" >&2; fi
  exit 1
}

shell_rc() {
  case "$(basename "${SHELL:-sh}")" in
    zsh) echo "$HOME/.zshrc" ;;
    bash) if [ "$(uname -s)" = Darwin ]; then echo "$HOME/.bash_profile"; else echo "$HOME/.bashrc"; fi ;;
    *) echo "$HOME/.profile" ;;
  esac
}

if [ "${1:-}" = "--uninstall" ]; then
  rm -f "$DEST/triagem" "$DEST/kubectl-triagem"
  say "triagem removed from $DEST." "triagem removida de $DEST."
  rc="$(shell_rc)"
  if [ -f "$rc" ] && grep -q "$MARKER" "$rc"; then
    say "The PATH line in $rc was kept (other tools may use it); delete it if you want." \
        "A linha do PATH em $rc foi mantida (pode servir a outras ferramentas); apague-a se quiser."
  fi
  exit 0
fi

os="$(uname -s)"; arch="$(uname -m)"
case "$os" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *) fail "system $os is not supported by this installer (on Windows use install.cmd)" \
          "sistema $os não suportado por este instalador (no Windows use install.cmd)" ;;
esac
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) fail "architecture $arch is not supported" "arquitetura $arch não suportada" ;;
esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

here="$(cd "$(dirname "$0")" 2>/dev/null && pwd || echo .)"
# With "curl | sh", $0 is the shell name, not a file: then the current folder is never used.
if [ -f "$0" ] && [ -f "$here/triagem" ] && [ "$here" != "$DEST" ]; then
  src="$here/triagem"
  say "installing from the package in $here" "instalando a partir do pacote em $here"
elif [ -n "$URL" ]; then
  download() {
    if command -v curl >/dev/null 2>&1; then curl -fsSL "$1" -o "$2"
    elif command -v wget >/dev/null 2>&1; then wget -q "$1" -O "$2"
    else fail "curl or wget is required" "precisa de curl ou wget"; fi
  }
  say "downloading from $URL" "baixando de $URL"
  download "$URL/SHA256SUMS" "$tmp/SHA256SUMS" ||
    fail "could not download $URL/SHA256SUMS (VPN, proxy or URL?)" \
         "não consegui baixar $URL/SHA256SUMS (VPN, proxy ou URL?)"
  line="$(grep "_${os}_${arch}\.tar\.gz\$" "$tmp/SHA256SUMS" | tail -n 1)" || true
  [ -n "$line" ] || fail "there is no ${os}_${arch} package at $URL" "não há pacote ${os}_${arch} em $URL"
  expected="${line%% *}"; file="${line##* }"
  download "$URL/$file" "$tmp/$file" || fail "could not download $file" "não consegui baixar $file"
  if command -v sha256sum >/dev/null 2>&1; then got="$(sha256sum "$tmp/$file" | cut -d' ' -f1)"
  else got="$(shasum -a 256 "$tmp/$file" | cut -d' ' -f1)"; fi
  [ "$got" = "$expected" ] ||
    fail "SHA256 does not match for $file; nothing was installed" \
         "SHA256 não confere para $file; nada foi instalado"
  say "SHA256 checked: $file" "SHA256 conferido: $file"
  tar -xzf "$tmp/$file" -C "$tmp"
  src="$tmp/${file%.tar.gz}/triagem"
  [ -f "$src" ] || fail "package $file does not have the expected binary" "pacote $file sem o binário esperado"
else
  fail "found neither the binary next to the installer nor TRIAGEM_URL. Extract the package and run sh install.sh inside the extracted folder." \
       "não achei o binário ao lado do instalador nem TRIAGEM_URL. Extraia o pacote e rode sh install.sh dentro da pasta extraída."
fi

mkdir -p "$DEST"
cp "$src" "$DEST/triagem.new"
chmod 0755 "$DEST/triagem.new"
mv -f "$DEST/triagem.new" "$DEST/triagem"
ln -sf triagem "$DEST/kubectl-triagem"
if [ "$os" = darwin ]; then
  # Unsigned binary: without this, Gatekeeper blocks the first run.
  # The SHA256 (URL mode) was already checked; the removal applies to this file only.
  if xattr -d com.apple.quarantine "$DEST/triagem" 2>/dev/null; then
    say "macOS: removed the quarantine from $DEST/triagem only (unsigned binary; Gatekeeper would block it otherwise)" \
        "macOS: removi a quarentena só de $DEST/triagem (binário não assinado; sem isso o Gatekeeper bloqueia)"
  fi
fi

# --lang en: an invalid TRIAGEM_LANG must not look like a binary that does not run.
version="$("$DEST/triagem" --lang en version 2>&1)" ||
  fail "the installed binary does not run on this system ($os/$arch): $version" \
       "o binário instalado não executa neste sistema ($os/$arch): $version"
say "triagem $version installed in $DEST/triagem (also as: kubectl triagem)" \
    "triagem $version instalada em $DEST/triagem (também como: kubectl triagem)"

reload=""
case ":$PATH:" in
  *":$DEST:"*) ;;
  *)
    rc="$(shell_rc)"
    if ! { [ -f "$rc" ] && grep -q "$MARKER" "$rc"; }; then
      printf '\n%s\nexport PATH="%s:$PATH"\n' "$MARKER" "$DEST" >> "$rc"
      say "PATH: added $DEST to $rc" "PATH: acrescentei $DEST em $rc"
    fi
    reload="$rc"
    ;;
esac

if [ "$os" = linux ] && grep -qi microsoft /proc/version 2>/dev/null; then
  if [ -z "${KUBECONFIG:-}" ] && [ ! -f "$HOME/.kube/config" ]; then
    say ""
    say "WSL: there is no kubeconfig in ~/.kube/config. WSL does not see the Windows one by itself." \
        "WSL: não há kubeconfig em ~/.kube/config. O WSL não enxerga o do Windows sozinho."
    # Only the current Windows user's profile, not every user's.
    profile="$(cd /mnt/c 2>/dev/null && cmd.exe /c 'echo %USERPROFILE%' 2>/dev/null | tr -d '\r')" || profile=""
    c=""
    if [ -n "$profile" ] && command -v wslpath >/dev/null 2>&1; then
      c="$(wslpath -u "$profile" 2>/dev/null)/.kube/config"
    fi
    if [ -n "$c" ] && [ -f "$c" ]; then
      say "  found on Windows: $c" "  encontrado no Windows: $c"
      say "  copy it (the copy is a credential; keep it to your user only):" \
          "  copie (a cópia é uma credencial; fica só com o seu usuário):"
      say "    mkdir -p ~/.kube && cp '$c' ~/.kube/config && chmod 600 ~/.kube/config"
    else
      say "  if the kubeconfig is on Windows, copy it to ~/.kube/config and run: chmod 600 ~/.kube/config" \
          "  se o kubeconfig estiver no Windows, copie para ~/.kube/config e rode: chmod 600 ~/.kube/config"
    fi
    say "  An EKS kubeconfig calls the aws command: install the AWS CLI inside WSL." \
        "  Kubeconfig do EKS chama o comando aws: instale a AWS CLI dentro do WSL."
  fi
fi

say ""
if [ -n "$reload" ]; then
  say "Open a new terminal (or run: . $reload) and then:" "Abra um terminal novo (ou rode: . $reload) e depois:"
else
  say "Next step:" "Próximo passo:"
fi
say "  triagem doctor --context <cluster>     # checks access; changes nothing" \
    "  triagem doctor --context <cluster>     # confere acesso, não altera nada"
