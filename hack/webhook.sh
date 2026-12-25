#!/usr/bin/env bash
# Installs the webhook mode in the kind lab: the local image, the Helm chart and an
# Alertmanager that sends its alerts to it.
#
# Effects: CHANGES THE LAB CLUSTER (namespace triagem, which enforces the "restricted"
# Pod Security level, and the ClusterRoles of the chart). The tokens are random and
# exist only in the cluster.
set -euo pipefail

CLUSTER="${CLUSTER:-triagem}"
CTX="${CTX:-kind-$CLUSTER}"
IMAGE="${IMAGE:?image built by make image}"
k() { kubectl --context "$CTX" "$@"; }

kind load docker-image --name "$CLUSTER" "$IMAGE"
k apply -f - <<'YAML'
apiVersion: v1
kind: Namespace
metadata:
  name: triagem
  labels:
    pod-security.kubernetes.io/enforce: restricted
YAML
if ! k -n triagem get secret triagem-tokens >/dev/null 2>&1; then
  TMP="$(mktemp -d)"
  trap 'rm -rf "$TMP"' EXIT
  (umask 077; openssl rand -hex 32 > "$TMP/alert-token"; openssl rand -hex 32 > "$TMP/read-token")
  k -n triagem create secret generic triagem-tokens --from-file="$TMP/alert-token" --from-file="$TMP/read-token"
fi
helm --kube-context "$CTX" upgrade --install triagem charts/triagem --namespace triagem \
  --set existingSecret=triagem-tokens,clusterName="$CTX",image.repository="${IMAGE%:*}" --set-string image.tag="${IMAGE##*:}" \
  --wait --timeout 3m
k apply -f hack/alertmanager.yaml
k -n triagem rollout status deploy/alertmanager --timeout=180s
