#!/usr/bin/env bash
# Installs metrics-server in the kind lab and grants the read identity access to
# metrics.k8s.io (deploy/rbac-metrics.yaml), to exercise real CPU and memory usage.
#
# Effects: CHANGES THE LAB CLUSTER. Downloads the manifest of a pinned release
# and checks its SHA256 before applying it. --kubelet-insecure-tls is only for
# the lab: the kubelet certificates in kind are self-signed.
set -euo pipefail

CTX="${CTX:-kind-triagem}"
VERSION=v0.9.1
SHA256=3c7f57cdbee0f57fb0259a150e8f6d6cb4f29d72d1aa5dce8803151dd6d4c2a1
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

curl -fsSL -o "$TMP/components.yaml" "https://github.com/kubernetes-sigs/metrics-server/releases/download/$VERSION/components.yaml"
echo "$SHA256  $TMP/components.yaml" | shasum -a 256 -c - >/dev/null

awk '{print} /- --metric-resolution=/ {sub(/--metric-resolution=.*/, "--kubelet-insecure-tls"); print}' \
  "$TMP/components.yaml" > "$TMP/lab.yaml"
kubectl --context "$CTX" apply -f "$TMP/lab.yaml" -f deploy/rbac-metrics.yaml
kubectl --context "$CTX" -n kube-system rollout status deploy/metrics-server --timeout=180s
kubectl --context "$CTX" wait --for=condition=Available apiservice/v1beta1.metrics.k8s.io --timeout=120s
