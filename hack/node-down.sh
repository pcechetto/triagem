#!/usr/bin/env bash
# Takes a worker of the kind lab down and brings it back, for the scenario of a node
# that lost contact.
#
#   hack/node-down.sh down   applies hack/node-down.yaml, pauses the node and waits
#                            until Kubernetes marks it Ready=Unknown (about 50 seconds).
#                            A pod of another node waits for a volume of this one
#   hack/node-down.sh up     resumes the node, waits until it is Ready and deletes
#                            what "down" created; safe to run more than once
#
# Effects: CHANGES THE LAB CLUSTER. The node is a container: "docker pause" freezes
# it, as a machine that hangs. Its pods are marked for deletion if it stays down for
# more than 5 minutes. Stopping only the kubelet would also work, but it may not
# start again: the nodes share the inotify limit of the Docker machine.
set -euo pipefail

CLUSTER="${CLUSTER:-triagem}"
CTX="${CTX:-kind-$CLUSTER}"
NODE="$CLUSTER-worker2" # the nodeSelector of hack/node-down.yaml
k() { kubectl --context "$CTX" "$@"; }

case "${1:-}" in
down)
  k apply -f hack/node-down.yaml
  k -n triagem-lab rollout status deploy/nodelost --timeout=120s
  for _ in $(seq 30); do
    va="$(k get volumeattachment -o jsonpath='{.items[?(@.spec.source.persistentVolumeName=="triagem-held")].metadata.name}')"
    [[ -n "$va" ]] && break
    sleep 1
  done
  [[ -n "$va" ]] || { echo "no VolumeAttachment for the volume of volume-holder" >&2; exit 1; }
  k patch volumeattachment "$va" --subresource=status --type=merge -p '{"status":{"attached":true}}'
  k apply -f hack/node-down-waiting.yaml
  for _ in $(seq 30); do
    ev="$(k -n triagem-lab get events --field-selector involvedObject.name=volume-waiting,reason=FailedAttachVolume -o name)"
    [[ -n "$ev" ]] && break
    sleep 1
  done
  [[ -n "$ev" ]] || { echo "volume-waiting did not wait for the volume of $NODE" >&2; exit 1; }
  docker pause "$NODE"
  k wait --for=condition=Ready=Unknown "node/$NODE" --timeout=120s
  ;;
up)
  if [[ "$(docker inspect -f '{{.State.Paused}}' "$NODE")" == true ]]; then docker unpause "$NODE"; fi
  k wait --for=condition=Ready "node/$NODE" --timeout=120s
  k delete -f hack/node-down-waiting.yaml -f hack/node-down.yaml --ignore-not-found --timeout=60s
  ;;
*)
  echo "usage: $0 down|up" >&2
  exit 2
  ;;
esac
