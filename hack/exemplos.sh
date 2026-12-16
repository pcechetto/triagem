#!/usr/bin/env bash
# Gera exemplos/en/ e exemplos/pt-BR/ com pacotes reais do lab kind (dados
# sintéticos), um por idioma da saída, para apresentação.
#
# Efeitos:
#   - ALTERA A MÁQUINA LOCAL: recria exemplos/.
#   - ALTERA O CLUSTER DE LABORATÓRIO: apaga o pod atual do cenário oomkill para
#     reproduzir "pod já substituído" (o Deployment cria outro).
# A coleta em si roda como a ServiceAccount somente leitura ($KC).
# Pré-requisito: make e2e (cenários aplicados e com evidência presente).
set -euo pipefail

CTX="${CTX:-kind-triagem}"
KC="${KC:-$HOME/.kube/triagem-sa.config}"
NS=triagem-lab
BIN=bin/triagem
SAIDA=exemplos
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

pod_de() { kubectl --context "$CTX" -n "$NS" get pod -l "app=$1" -o jsonpath='{.items[0].metadata.name}'; }

# coletar <nome do exemplo> <alvo como viria da trigger>: um pacote por idioma.
# A SA do lab só tem impersonation, por isso --impersonate. A única linha do
# stdout é "<rótulo traduzido>: <diretório>"; o sed tira o rótulo.
coletar() {
  local nome="$1" alvo="$2" lang dir
  for lang in en pt-BR; do
    dir="$("$BIN" --lang "$lang" --kubeconfig "$KC" --impersonate --output-dir "$TMP" collect "$alvo" 2>/dev/null | sed -n 's/^[^:]*: //p')"
    [[ -n "$dir" ]] || { echo "falha ao coletar $alvo ($lang)" >&2; exit 1; }
    mv "$dir" "$SAIDA/$lang/$nome"
  done
  printf '%-26s <- triagem collect %s\n' "$nome" "$alvo"
}

rm -rf "$SAIDA" && mkdir -p "$SAIDA/en" "$SAIDA/pt-BR"

coletar 01-oomkill               "$NS/$(pod_de oomkill)"
coletar 02-liveness              "$NS/$(pod_de liveness)"
coletar 03-readiness             "$NS/$(pod_de readiness)"
coletar 04-imagepull             "$NS/$(pod_de imagepull)"
coletar 05-crashloop             "$(pod_de crashloop)"      # só o nome do pod
coletar 06-pending               "$NS/pending"              # ns + deployment
coletar 07-deployment-crashloop  "crashloop"                # só o deployment

antigo="$(pod_de oomkill)"
kubectl --context "$CTX" -n "$NS" delete pod "$antigo" --wait=true >/dev/null
coletar 08-pod-substituido       "$NS/$antigo"

chmod -R u+rwX,go+rX "$SAIDA"   # pacotes nascem 0700/0600; exemplos são sintéticos e versionados

if grep -rlE "valor-que-nao-pode-vazar|senha-falsa-123|tokenfalso1234567890" "$SAIDA"; then
  echo "ERRO: valor de env ou credencial vazou nos exemplos acima" >&2
  exit 1
fi
echo "exemplos gerados em $SAIDA/en e $SAIDA/pt-BR sem vazamento do valor de teste"
