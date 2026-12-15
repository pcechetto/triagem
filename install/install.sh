#!/bin/sh
# Instalador da triagem para WSL, Linux e macOS. Sem sudo.
#
# Dois jeitos de usar:
#   1. pacote baixado:  tar -xzf triagem_<versao>_<so>_<arq>.tar.gz && sh triagem_*/install.sh
#   2. direto da URL:   curl -fsSL <url>/install.sh | sh
#      (baixa o pacote certo para o sistema e confere o SHA256 antes de instalar)
#
# Efeito: ALTERA A MÁQUINA LOCAL. Copia o binário para ~/.local/bin, cria o
# atalho kubectl-triagem (plugin do kubectl) e, se ~/.local/bin não estiver no
# PATH, acrescenta uma linha no arquivo de inicialização do shell.
# Remover: sh install.sh --uninstall
set -eu

DESTINO="${TRIAGEM_DESTINO:-$HOME/.local/bin}"
URL="${TRIAGEM_URL:-@URL_DISTRIBUICAO@}"
case "$URL" in @*@) URL="" ;; esac
MARCA="# triagem: PATH"

msg() { printf '%s\n' "$*"; }
erro() { printf 'erro: %s\n' "$*" >&2; exit 1; }

rc_do_shell() {
  case "$(basename "${SHELL:-sh}")" in
    zsh) echo "$HOME/.zshrc" ;;
    bash) if [ "$(uname -s)" = Darwin ]; then echo "$HOME/.bash_profile"; else echo "$HOME/.bashrc"; fi ;;
    *) echo "$HOME/.profile" ;;
  esac
}

if [ "${1:-}" = "--uninstall" ]; then
  rm -f "$DESTINO/triagem" "$DESTINO/kubectl-triagem"
  msg "triagem removida de $DESTINO."
  rc="$(rc_do_shell)"
  if [ -f "$rc" ] && grep -q "$MARCA" "$rc"; then
    msg "A linha do PATH em $rc foi mantida (pode servir a outras ferramentas); apague-a se quiser."
  fi
  exit 0
fi

so="$(uname -s)"; arq="$(uname -m)"
case "$so" in Linux) so=linux ;; Darwin) so=darwin ;; *) erro "sistema $so não suportado por este instalador (no Windows use install.cmd)" ;; esac
case "$arq" in x86_64|amd64) arq=amd64 ;; arm64|aarch64) arq=arm64 ;; *) erro "arquitetura $arq não suportada" ;; esac

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

aqui="$(cd "$(dirname "$0")" 2>/dev/null && pwd || echo .)"
# Com "curl | sh" o $0 é o nome do shell, não um arquivo: aí nunca usa a pasta atual.
if [ -f "$0" ] && [ -f "$aqui/triagem" ] && [ "$aqui" != "$DESTINO" ]; then
  origem="$aqui/triagem"
  msg "instalando a partir do pacote em $aqui"
elif [ -n "$URL" ]; then
  baixar() {
    if command -v curl >/dev/null 2>&1; then curl -fsSL "$1" -o "$2"
    elif command -v wget >/dev/null 2>&1; then wget -q "$1" -O "$2"
    else erro "precisa de curl ou wget"; fi
  }
  msg "baixando de $URL"
  baixar "$URL/SHA256SUMS" "$tmp/SHA256SUMS" || erro "não consegui baixar $URL/SHA256SUMS (VPN, proxy ou URL?)"
  linha="$(grep "_${so}_${arq}\.tar\.gz\$" "$tmp/SHA256SUMS" | tail -n 1)" || true
  [ -n "$linha" ] || erro "não há pacote ${so}_${arq} em $URL"
  esperado="${linha%% *}"; arquivo="${linha##* }"
  baixar "$URL/$arquivo" "$tmp/$arquivo" || erro "não consegui baixar $arquivo"
  if command -v sha256sum >/dev/null 2>&1; then obtido="$(sha256sum "$tmp/$arquivo" | cut -d' ' -f1)"
  else obtido="$(shasum -a 256 "$tmp/$arquivo" | cut -d' ' -f1)"; fi
  [ "$obtido" = "$esperado" ] || erro "SHA256 não confere para $arquivo; nada foi instalado"
  msg "SHA256 conferido: $arquivo"
  tar -xzf "$tmp/$arquivo" -C "$tmp"
  origem="$tmp/${arquivo%.tar.gz}/triagem"
  [ -f "$origem" ] || erro "pacote $arquivo sem o binário esperado"
else
  erro "não achei o binário ao lado do instalador nem TRIAGEM_URL. Extraia o pacote e rode sh install.sh dentro da pasta extraída."
fi

mkdir -p "$DESTINO"
cp "$origem" "$DESTINO/triagem.novo"
chmod 0755 "$DESTINO/triagem.novo"
mv -f "$DESTINO/triagem.novo" "$DESTINO/triagem"
ln -sf triagem "$DESTINO/kubectl-triagem"
if [ "$so" = darwin ]; then
  # binário não assinado: sem isso o Gatekeeper bloqueia a primeira execução.
  # O SHA256 (modo URL) já foi conferido; a remoção vale só para este arquivo.
  if xattr -d com.apple.quarantine "$DESTINO/triagem" 2>/dev/null; then
    msg "macOS: removi a quarentena só de $DESTINO/triagem (binário não assinado; sem isso o Gatekeeper bloqueia)"
  fi
fi

versao="$("$DESTINO/triagem" version 2>&1)" || erro "o binário instalado não executa neste sistema ($so/$arq): $versao"
msg "triagem $versao instalada em $DESTINO/triagem (também como: kubectl triagem)"

recarregar=""
case ":$PATH:" in
  *":$DESTINO:"*) ;;
  *)
    rc="$(rc_do_shell)"
    if ! { [ -f "$rc" ] && grep -q "$MARCA" "$rc"; }; then
      printf '\n%s\nexport PATH="%s:$PATH"\n' "$MARCA" "$DESTINO" >> "$rc"
      msg "PATH: acrescentei $DESTINO em $rc"
    fi
    recarregar="$rc"
    ;;
esac

if [ "$so" = linux ] && grep -qi microsoft /proc/version 2>/dev/null; then
  if [ -z "${KUBECONFIG:-}" ] && [ ! -f "$HOME/.kube/config" ]; then
    msg ""
    msg "WSL: não há kubeconfig em ~/.kube/config. O WSL não enxerga o do Windows sozinho."
    # Só o perfil do usuário atual do Windows, não os de todos os usuários.
    perfil="$(cd /mnt/c 2>/dev/null && cmd.exe /c 'echo %USERPROFILE%' 2>/dev/null | tr -d '\r')" || perfil=""
    c=""
    if [ -n "$perfil" ] && command -v wslpath >/dev/null 2>&1; then
      c="$(wslpath -u "$perfil" 2>/dev/null)/.kube/config"
    fi
    if [ -n "$c" ] && [ -f "$c" ]; then
      msg "  encontrado no Windows: $c"
      msg "  copie (a cópia é uma credencial; fica só com o seu usuário):"
      msg "    mkdir -p ~/.kube && cp '$c' ~/.kube/config && chmod 600 ~/.kube/config"
    else
      msg "  se o kubeconfig estiver no Windows, copie para ~/.kube/config e rode: chmod 600 ~/.kube/config"
    fi
    msg "  Kubeconfig do EKS chama o comando aws: instale a AWS CLI dentro do WSL."
  fi
fi

msg ""
if [ -n "$recarregar" ]; then
  msg "Abra um terminal novo (ou rode: . $recarregar) e depois:"
else
  msg "Próximo passo:"
fi
msg "  triagem doctor --context <cluster>     # confere acesso, não altera nada"
