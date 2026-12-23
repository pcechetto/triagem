#!/usr/bin/env bash
# Creates the kind lab cluster from hack/kind.yaml and waits for the nodes.
#
# Effects: CHANGES THE LAB CLUSTER (creates it). Reads the memory of the Docker
# machine (the Colima VM) to set the eviction threshold of the pressure worker:
# memory minus 64Mi, so its kubelet always reports MemoryPressure=True (the node alone
# uses about 120Mi of working set).
#
# KIND_IMAGE picks the Kubernetes version, e.g. kindest/node:v1.33.12@sha256:... (default:
# the one of the installed kind).
set -euo pipefail

CLUSTER="${CLUSTER:-triagem}"
mem_bytes="$(docker info --format '{{.MemTotal}}')"
threshold="$(( mem_bytes / 1024 - 64 * 1024 ))Ki"

sed "s/EVICTION_THRESHOLD/$threshold/" hack/kind.yaml | kind create cluster --name "$CLUSTER" ${KIND_IMAGE:+--image "$KIND_IMAGE"} --config -
kubectl --context "kind-$CLUSTER" wait --for=condition=Ready nodes --all --timeout=180s
# Scenarios applied before the kubelet evaluates the pressure would be admitted
# and evicted later, instead of rejected on arrival.
kubectl --context "kind-$CLUSTER" wait --for=condition=MemoryPressure node/triagem-worker3 --timeout=180s
