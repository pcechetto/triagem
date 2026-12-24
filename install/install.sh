#!/bin/sh
{ # One group up to the last line: with "curl | sh", a download that was cut is a syntax error, and nothing runs.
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
# Remove: sh install.sh --uninstall. Help: sh install.sh --help
#
# Messages are in English, or in Portuguese with the same rule as the CLI:
# TRIAGEM_LANG, then the first of LC_ALL, LC_MESSAGES and LANG that is set.
set -eu

DEST="${TRIAGEM_INSTALL_DIR:-$HOME/.local/bin}"
URL="${TRIAGEM_URL:-@DIST_URL@}"
case "$URL" in @*@) URL="" ;; esac
SELF="$0"   # zsh changes $0 inside a function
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

usage() {
  say "triagem installer for WSL, Linux and macOS. No sudo.

  sh install.sh               installs or updates triagem in $DEST
  sh install.sh --uninstall   removes it
  sh install.sh --help        shows this help

From the URL:

  curl -fsSL ${URL:-<url>}/install.sh | sh
  curl -fsSL ${URL:-<url>}/install.sh | sh -s -- --uninstall" \
      "Instalador da triagem para WSL, Linux e macOS. Sem sudo.

  sh install.sh               instala ou atualiza a triagem em $DEST
  sh install.sh --uninstall   remove a triagem
  sh install.sh --help        mostra esta ajuda

Pela URL:

  curl -fsSL ${URL:-<url>}/install.sh | sh
  curl -fsSL ${URL:-<url>}/install.sh | sh -s -- --uninstall"
}

# shell_rc: the file that the shell of the user reads when it opens a terminal.
shell_rc() {
  case "$(basename "${SHELL:-sh}")" in
    zsh)
      # Only zsh knows a ZDOTDIR that ~/.zshenv sets without export. That file may also print
      # something, hence the mark, or start a process that keeps the output open, hence the file.
      answer="$(mktemp)"
      "$SHELL" -c 'printf "\nTRIAGEM_ZDOTDIR=%s\n" "${ZDOTDIR:-}"' >"$answer" 2>/dev/null </dev/null || true
      if grep -q '^TRIAGEM_ZDOTDIR=' "$answer"; then
        zdotdir="$(sed -n 's/^TRIAGEM_ZDOTDIR=//p' "$answer" | tail -n 1)"
      else
        zdotdir="${ZDOTDIR:-}"
      fi
      rm -f "$answer"
      case "$zdotdir" in
        "") zdotdir="$HOME" ;;
        /*) ;;
        *) zdotdir="$HOME/$zdotdir" ;;   # a new terminal starts in the home folder
      esac
      echo "${zdotdir%/}/.zshrc" ;;
    bash)
      if [ "$(uname -s)" != Darwin ]; then echo "$HOME/.bashrc"; return; fi
      # The terminal of macOS opens a login shell, and bash then reads only the first that exists.
      for f in .bash_profile .bash_login .profile; do
        if [ -e "$HOME/$f" ]; then echo "$HOME/$f"; return; fi
      done
      echo "$HOME/.bash_profile" ;;
    *) echo "$HOME/.profile" ;;
  esac
}

has_path_line() { grep -q "$MARKER" "$1" 2>/dev/null; }

# hidden_profile: up to v0.12.0 this installer created ~/.bash_profile, on macOS, even with one of
# the other two there, and bash stopped reading it. Says so while only the PATH line is in the file.
hidden_profile() {
  profile="$HOME/.bash_profile"
  has_path_line "$profile" || return 0
  if grep -v -e '^$' -e "^$MARKER" -e '^export PATH="[^"]*:[$]PATH"$' "$profile" >/dev/null; then return 0; fi
  for f in .bash_login .profile; do
    [ -e "$HOME/$f" ] || continue
    # A link to the same file: bash reads it, and the command would copy the file into itself.
    if [ "$HOME/$f" -ef "$profile" ]; then return 0; fi
    say ""
    say "bash does not read ~/$f, because ~/.bash_profile exists and has only the PATH line of triagem. To join the two:" \
        "O bash não lê o ~/$f, porque o ~/.bash_profile existe e só tem a linha do PATH da triagem. Para juntar os dois:"
    say "  cat ~/.bash_profile >> ~/$f && rm ~/.bash_profile"
    return 0
  done
}

path_line_kept() {
  has_path_line "$1" || return 0
  say "The PATH line in $1 was kept (other tools may use it); delete it if you want." \
      "A linha do PATH em $1 foi mantida (pode servir a outras ferramentas); apague-a se quiser."
}

uninstall() {
  rm -f "$DEST/triagem" "$DEST/kubectl-triagem"
  say "triagem removed from $DEST." "triagem removida de $DEST."
  current="$(shell_rc)"
  path_line_kept "$current"
  # It may also be in the file of another shell, or where a previous version put it.
  for rc in .zshrc .bashrc .bash_profile .bash_login .profile; do
    [ "$HOME/$rc" = "$current" ] || path_line_kept "$HOME/$rc"
  done
}

main() {
  if [ $# -gt 1 ]; then
    fail "one argument at most, got $#: $*. Nothing was changed; see --help" \
         "no máximo um argumento, recebi $#: $*. Nada foi alterado; veja --help"
  elif [ $# -eq 1 ]; then
    case "$1" in
      -h|--help) usage; return ;;
      --uninstall) uninstall; return ;;
      *) fail "unknown argument: '$1'. Nothing was changed; see --help" \
              "argumento desconhecido: '$1'. Nada foi alterado; veja --help" ;;
    esac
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
  trap 'rm -rf "$tmp" "$DEST/triagem.new"' EXIT

  here="$(cd "$(dirname "$SELF")" 2>/dev/null && pwd || echo .)"
  # With "curl | sh", SELF is the name of the shell, and a file with that name may exist in the
  # current folder. Only the name of a script (*.sh) means that the package is next to it.
  script=""; case "$SELF" in *.sh) [ ! -f "$SELF" ] || script=yes ;; esac
  if [ -n "$script" ] && [ -f "$here/triagem" ] && [ "$here" != "$DEST" ]; then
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

  # The new binary is tested before it replaces the one that works.
  mkdir -p "$DEST"
  rm -f "$DEST/triagem.new"
  cp "$src" "$DEST/triagem.new"
  chmod 0755 "$DEST/triagem.new"
  # Unsigned binary: without this, Gatekeeper blocks the first run.
  # The SHA256 (URL mode) was already checked; the removal applies to this file only.
  quarantine=""
  if [ "$os" = darwin ] && xattr -d com.apple.quarantine "$DEST/triagem.new" 2>/dev/null; then quarantine=removed; fi
  # --lang en: an invalid TRIAGEM_LANG must not look like a binary that does not run.
  version="$("$DEST/triagem.new" --lang en version 2>&1)" ||
    fail "this triagem does not run on this system ($os/$arch); nothing was installed or replaced: $version" \
         "esta triagem não executa neste sistema ($os/$arch); nada foi instalado nem substituído: $version"
  mv -f "$DEST/triagem.new" "$DEST/triagem"
  ln -sf triagem "$DEST/kubectl-triagem"
  if [ -n "$quarantine" ]; then
    say "macOS: removed the quarantine from $DEST/triagem only (unsigned binary; Gatekeeper would block it otherwise)" \
        "macOS: removi a quarentena só de $DEST/triagem (binário não assinado; sem isso o Gatekeeper bloqueia)"
  fi
  say "triagem $version installed in $DEST/triagem (also as: kubectl triagem)" \
      "triagem $version instalada em $DEST/triagem (também como: kubectl triagem)"

  reload=""; path_line=""
  case ":$PATH:" in
    *":$DEST:"*) ;;
    *)
      rc="$(shell_rc)"
      if has_path_line "$rc"; then
        reload="$rc"
      elif { printf '\n%s\nexport PATH="%s:$PATH"\n' "$MARKER" "$DEST" >> "$rc"; } 2>/dev/null; then
        say "PATH: added $DEST to $rc" "PATH: acrescentei $DEST em $rc"
        reload="$rc"
      else
        path_line="export PATH=\"$DEST:\$PATH\""
        say "PATH: could not write to $rc. triagem is installed; add this line to that file, or to the one that generates it:" \
            "PATH: não consegui escrever em $rc. A triagem está instalada; acrescente esta linha nesse arquivo, ou no que o gera:"
        say "  $path_line"
      fi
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

  if [ "$os" = darwin ]; then hidden_profile; fi

  say ""
  if [ -n "$path_line" ]; then
    say "Then open a new terminal (or run that line in this one) and:" \
        "Depois abra um terminal novo (ou rode essa linha neste) e:"
  elif [ -n "$reload" ]; then
    say "Open a new terminal (or run: . \"$reload\") and then:" "Abra um terminal novo (ou rode: . \"$reload\") e depois:"
  else
    say "Next step:" "Próximo passo:"
  fi
  say "  triagem doctor --context <cluster>     # checks access; changes nothing" \
      "  triagem doctor --context <cluster>     # confere acesso, não altera nada"
}

main "$@"
}
