#!/usr/bin/env bash
# Gera os binários de distribuição em dist/ (um .zip para Windows, .tar.gz para
# os demais) e o SHA256SUMS. Estáticos (CGO_ENABLED=0), sem caminhos locais
# (-trimpath) e sem tabela de símbolos (-s -w).
#
# Efeito: ALTERA A MÁQUINA LOCAL (recria dist/). Qualquer CI só precisa
# rodar "make release" e publicar dist/.
set -euo pipefail

VERSAO="${VERSAO:-dev}"
PLATAFORMAS="${PLATAFORMAS:-windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64}"
RAIZ="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$RAIZ/dist"

rm -rf "$DIST"
mkdir -p "$DIST"
for plat in $PLATAFORMAS; do
  os="${plat%/*}"; arch="${plat#*/}"
  nome="triagem_${VERSAO}_${os}_${arch}"
  tmp="$DIST/$nome"
  mkdir -p "$tmp"
  bin="triagem"; [[ "$os" == windows ]] && bin="triagem.exe"
  ( cd "$RAIZ" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" \
      go build -trimpath -ldflags "-s -w -X main.versao=$VERSAO" -o "$tmp/$bin" ./cmd/triagem )
  cp "$RAIZ/README.md" "$RAIZ/docs/instalacao.md" "$tmp/"
  if [[ "$os" == windows ]]; then
    ( cd "$tmp" && zip -q -r "../$nome.zip" . )
  else
    tar -C "$tmp" -czf "$DIST/$nome.tar.gz" .
  fi
  rm -rf "$tmp"
done
( cd "$DIST" && shasum -a 256 triagem_* > SHA256SUMS )
ls -lh "$DIST"
