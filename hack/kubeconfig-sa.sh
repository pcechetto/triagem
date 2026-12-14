#!/usr/bin/env bash
# Gera um kubeconfig que autentica como a ServiceAccount triagem-system/triagem,
# com token de curta duração (TokenRequest API).
#
# Efeito: ALTERA A MÁQUINA LOCAL (escreve $SAIDA). No cluster, "kubectl create token"
# apenas emite um token assinado; nenhum objeto é persistido.
set -euo pipefail

CTX="${CTX:-kind-triagem}"
SAIDA="${SAIDA:-$HOME/.kube/triagem-sa.config}"
DURACAO="${DURACAO:-1h}"

TOKEN="$(kubectl --context "$CTX" -n triagem-system create token triagem --duration="$DURACAO")"
CLUSTER="$(kubectl config view -o jsonpath="{.contexts[?(@.name==\"$CTX\")].context.cluster}")"
SERVER="$(kubectl config view -o jsonpath="{.clusters[?(@.name==\"$CLUSTER\")].cluster.server}")"
CA="$(kubectl config view --raw -o jsonpath="{.clusters[?(@.name==\"$CLUSTER\")].cluster.certificate-authority-data}")"

if [[ -z "$CLUSTER" || -z "$SERVER" || -z "$CA" ]]; then
  echo "contexto $CTX não encontrado ou incompleto no kubeconfig" >&2
  exit 1
fi

umask 077
mkdir -p "$(dirname "$SAIDA")"
cat >"$SAIDA" <<EOF
apiVersion: v1
kind: Config
clusters:
  - name: $CLUSTER
    cluster:
      server: $SERVER
      certificate-authority-data: $CA
users:
  - name: triagem-sa
    user:
      token: $TOKEN
contexts:
  - name: triagem-sa@$CLUSTER
    context:
      cluster: $CLUSTER
      user: triagem-sa
current-context: triagem-sa@$CLUSTER
EOF

echo "kubeconfig da SA escrito em $SAIDA (token válido por $DURACAO)"
