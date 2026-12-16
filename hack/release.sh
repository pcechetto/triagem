#!/usr/bin/env bash
# Gera a distribuição em dist/:
#   triagem_<versao>_<so>_<arq>.tar.gz|.zip   pasta com binário, instalador e docs
#   install.sh, install.ps1                    instaladores avulsos (modo por URL)
#   SHA256SUMS
# Binários estáticos (CGO_ENABLED=0), sem caminhos locais (-trimpath) e sem
# tabela de símbolos (-s -w).
#
# URL_DISTRIBUICAO (opcional): endereço onde dist/ será publicado. Fica gravado
# nos instaladores, e aí "curl -fsSL <url>/install.sh | sh" funciona sem
# nenhuma variável de ambiente.
#
# Efeito: ALTERA A MÁQUINA LOCAL (recria dist/). Qualquer CI só precisa
# rodar "make release" e publicar dist/.
set -euo pipefail

VERSAO="${VERSAO:-dev}"
PLATAFORMAS="${PLATAFORMAS:-windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64}"
URL_DISTRIBUICAO="${URL_DISTRIBUICAO:-}"
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$RAIZ/dist"

# O tar do macOS (bsdtar) grava xattrs da Apple, que o tar do Linux reclama ao extrair.
TAR_OPCOES=()
if tar --version 2>/dev/null | grep -q bsdtar; then
  TAR_OPCOES=(--no-xattrs --no-mac-metadata)
fi
export COPYFILE_DISABLE=1

rm -rf "$DIST"
mkdir -p "$DIST"
for f in install.sh install.ps1 install.cmd; do
  if [[ -n "$URL_DISTRIBUICAO" ]]; then
    sed "s#@URL_DISTRIBUICAO@#${URL_DISTRIBUICAO%/}#g" "$RAIZ/install/$f" > "$DIST/$f"
  else
    cp "$RAIZ/install/$f" "$DIST/$f"
  fi
done
chmod +x "$DIST/install.sh"

for plat in $PLATAFORMAS; do
  os="${plat%/*}"; arch="${plat#*/}"
  nome="triagem_${VERSAO}_${os}_${arch}"
  pasta="$DIST/$nome"
  mkdir -p "$pasta"
  bin="triagem"; [[ "$os" == windows ]] && bin="triagem.exe"
  ( cd "$RAIZ" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
      go build -trimpath -ldflags "-s -w -X main.version=$VERSAO" -o "$pasta/$bin" ./cmd/triagem )
  cp "$RAIZ/README.md" "$RAIZ/README.pt-BR.md" "$RAIZ/docs/install.md" "$RAIZ/docs/install.pt-BR.md" "$pasta/"
  if [[ "$os" == windows ]]; then
    cp "$DIST/install.ps1" "$DIST/install.cmd" "$pasta/"
    ( cd "$DIST" && zip -q -r "$nome.zip" "$nome" )
  else
    cp "$DIST/install.sh" "$pasta/"
    tar "${TAR_OPCOES[@]}" -C "$DIST" -czf "$DIST/$nome.tar.gz" "$nome"
  fi
  rm -rf "$pasta"
done
rm -f "$DIST/install.cmd"   # só faz sentido dentro do .zip
( cd "$DIST" && shasum -a 256 triagem_* install.sh install.ps1 > SHA256SUMS )
ls -lh "$DIST"
