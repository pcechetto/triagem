#!/usr/bin/env bash
# Writes a kubeconfig that authenticates as the ServiceAccount triagem-system/triagem,
# with a short-lived token (TokenRequest API).
#
# Effect: CHANGES THE LOCAL MACHINE (writes $OUT). In the cluster, "kubectl create token"
# only issues a signed token; no object is persisted.
set -euo pipefail

CTX="${CTX:-kind-triagem}"
OUT="${OUT:-$HOME/.kube/triagem-sa.config}"
DURATION="${DURATION:-1h}"

TOKEN="$(kubectl --context "$CTX" -n triagem-system create token triagem --duration="$DURATION")"
CLUSTER="$(kubectl config view -o jsonpath="{.contexts[?(@.name==\"$CTX\")].context.cluster}")"
SERVER="$(kubectl config view -o jsonpath="{.clusters[?(@.name==\"$CLUSTER\")].cluster.server}")"
CA="$(kubectl config view --raw -o jsonpath="{.clusters[?(@.name==\"$CLUSTER\")].cluster.certificate-authority-data}")"

if [[ -z "$CLUSTER" || -z "$SERVER" || -z "$CA" ]]; then
  echo "context $CTX not found or incomplete in the kubeconfig" >&2
  exit 1
fi

umask 077
mkdir -p "$(dirname "$OUT")"
if [[ -e "$OUT" ]]; then chmod 600 "$OUT"; fi # the umask is only for a new file
cat >"$OUT" <<KUBECONFIG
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
KUBECONFIG

echo "SA kubeconfig written to $OUT (token valid for $DURATION)"
