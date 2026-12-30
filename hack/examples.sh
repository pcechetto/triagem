#!/usr/bin/env bash
# Generates examples/en/ and examples/pt-BR/ with real packages from the kind lab
# (synthetic data), one per output language, for the presentation pages.
#
# Effects:
#   - CHANGES THE LOCAL MACHINE: recreates examples/.
#   - CHANGES THE LAB CLUSTER: deletes the current pod of the oomkill scenario to
#     reproduce "pod already replaced" (the Deployment creates another one), and
#     pauses a worker for about 1 min at the end (hack/node-down.sh).
# The collection itself runs as the read-only ServiceAccount ($KC).
# Prerequisite: make e2e (scenarios applied, with evidence present).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

CTX="${CTX:-kind-triagem}"
KC="${KC:-$HOME/.kube/triagem-sa.config}"
NS=triagem-lab
BIN=bin/triagem
OUT=examples
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

pod_of() { kubectl --context "$CTX" -n "$NS" get pod -l "app=$1" -o jsonpath='{.items[0].metadata.name}'; }

# wait_for <app> <regex> <field>...: waits up to 5 min until the first container
# status fields of the app's pod, joined by spaces, match the regex. This way the
# examples show the state each scenario exists for (CrashLoopBackOff, restarts)
# and do not depend on how long ago the scenarios were applied.
wait_for() {
  local app="$1" want="$2" tmpl="" got="" f; shift 2
  for f in "$@"; do tmpl+="${tmpl:+ }{.items[0].status.containerStatuses[0].$f}"; done
  for _ in $(seq 150); do
    got="$(kubectl --context "$CTX" -n "$NS" get pod -l "app=$app" -o jsonpath="$tmpl" 2>/dev/null || true)"
    [[ "$got" =~ $want ]] && return 0
    sleep 2
  done
  echo "timeout: $app did not reach /$want/ (last: '$got')" >&2
  exit 1
}

# Conditions for collect: jq over the evidence.json of the package and of its pods, as an array.
CRASHING='[.[].pod | values | .containers[0].state.reason] | length > 0 and all(. == "CrashLoopBackOff")'
NOT_RUNNING='[.[].pod | values | .containers[0].state.type] | length > 0 and all(. != "running")'
NODE_LOST='.[0].deployment.unavailable == 2'

# collect <example name> <target as it would come from the alert> [condition]: one package per language.
# The cluster can change between wait_for and the collection (a container restarts, only
# one of the pods of a lost node is marked), so the condition is checked in the package:
# without it, the package is dropped and collected again, for about 5 min.
# A node/<name> target uses "triagem node <name>".
# The lab SA only has impersonation, hence --impersonate. --timezone is fixed so the
# versioned examples do not change with the machine that regenerates them. The only
# stdout line is "<translated label>: <directory>"; sed strips the label.
collect() {
  local name="$1" target="$2" expect="${3:-true}" lang dir ok try cmd=(collect "$2")
  [[ "$target" == node/* ]] && cmd=(node "${target#node/}")
  for lang in en pt-BR; do
    ok=""
    for try in $(seq 60); do
      dir="$("$BIN" --lang "$lang" --kubeconfig "$KC" --impersonate --timezone America/Sao_Paulo --output-dir "$TMP" "${cmd[@]}" 2>/dev/null | sed -n 's/^[^:]*: //p')"
      [[ -n "$dir" ]] || { echo "failed to collect $target ($lang)" >&2; exit 1; }
      if find "$dir" -name evidence.json | sort | xargs jq -es "$expect" >/dev/null; then ok=1; break; fi
      [[ "$try" != 1 ]] || echo "$name ($lang): not in the expected state yet, collecting again until it is" >&2
      rm -rf "$dir"
      sleep 5
    done
    [[ -n "$ok" ]] || { echo "timeout: $name ($lang) did not reach the expected state" >&2; exit 1; }
    mv "$dir" "$OUT/$lang/$name"
  done
  printf '%-26s <- triagem %s\n' "$name" "${cmd[*]}"
}

rm -rf "$OUT" && mkdir -p "$OUT/en" "$OUT/pt-BR"

wait_for oomkill   '^([3-9]|[1-9][0-9]+) CrashLoopBackOff$' restartCount state.waiting.reason
collect 01-oomkill               "$NS/$(pod_of oomkill)" "$CRASHING"
wait_for liveness  '^[1-9]' restartCount
collect 02-liveness              "$NS/$(pod_of liveness)"
collect 03-readiness             "$NS/$(pod_of readiness)"
wait_for imagepull '^ImagePullBackOff$' state.waiting.reason
collect 04-imagepull             "$NS/$(pod_of imagepull)"
wait_for crashloop '^([3-9]|[1-9][0-9]+) CrashLoopBackOff$' restartCount state.waiting.reason
collect 05-crashloop             "$(pod_of crashloop)" "$CRASHING"   # pod name only
collect 06-pending               "$NS/pending"              # ns + deployment
wait_for crashloop '^([3-9]|[1-9][0-9]+) CrashLoopBackOff$' restartCount state.waiting.reason
collect 07-deployment-crashloop  "crashloop" "$CRASHING"    # deployment only

old="$(pod_of oomkill)"
kubectl --context "$CTX" -n "$NS" delete pod "$old" --wait=true >/dev/null
wait_for oomkill '^[1-9][0-9]* OOMKilled$' restartCount lastState.terminated.reason
collect 08-pod-replaced          "$NS/$old" "$NOT_RUNNING"

collect 09-pvc-pending           "$NS/$(pod_of pvc)"
reason=""
for _ in $(seq 60); do   # the kubelet of the pressure worker rejects the pod on arrival
  reason="$(kubectl --context "$CTX" -n "$NS" get pod pressure -o jsonpath='{.status.reason}')"
  [[ "$reason" == Evicted ]] && break
  sleep 2
done
[[ "$reason" == Evicted ]] || { echo "timeout: the pod pressure was not evicted (reason: '$reason')" >&2; exit 1; }
collect 10-pod-evicted           "$NS/pressure"
collect 11-node-pressure         "node/triagem-worker3"
wait_for configmap '^CreateContainerConfigError$' state.waiting.reason
collect 12-configmap-missing     "$NS/$(pod_of configmap)"
# make examples runs the e2e first, which waits until the init container has run for over a minute.
wait_for initwait '^PodInitializing$' state.waiting.reason
collect 13-init-waits            "$NS/$(pod_of initwait)"
wait_for startup  '^[1-9]' restartCount
collect 14-startup-probe         "$NS/$(pod_of startup)"
wait_for exitszero '^([2-9]|[1-9][0-9]+) CrashLoopBackOff$' restartCount state.waiting.reason
collect 15-exits-zero            "$NS/$(pod_of exitszero)"
collect 17-volume-not-mounting   "$NS/$(pod_of volume)"
collect 19-sandbox-network       "$NS/$(pod_of sandbox)"
collect 20-pod-creation          "$NS/noaccount"            # ns + deployment, which has no pod
wait_for noprogram '^([2-9]|[1-9][0-9]+) CrashLoopBackOff StartError$' restartCount state.waiting.reason lastState.terminated.reason
collect 21-program-missing       "$NS/$(pod_of noprogram)"
wait_for migration '^3$' state.terminated.exitCode
collect 22-job-failed            "$NS/$(pod_of migration)"

crashing=0
for _ in $(seq 150); do   # the 14 pods of the new revision, past the first restarts
  crashing="$(kubectl --context "$CTX" -n "$NS" get pod -l app=rollout -o jsonpath='{range .items[*]}{.status.containerStatuses[0].restartCount} {.status.containerStatuses[0].state.waiting.reason}{"\n"}{end}' |
    grep -cE '^([3-9]|[1-9][0-9]+) CrashLoopBackOff$' || true)"
  [[ "$crashing" == 14 ]] && break
  sleep 2
done
[[ "$crashing" == 14 ]] || { echo "timeout: rollout has $crashing pods in CrashLoopBackOff, not 14" >&2; exit 1; }
collect 23-rollout-many-replicas "$NS/rollout" "$CRASHING"  # ns + deployment

# Last: the pods of the other scenarios on this node would lose contact too.
export CTX
trap 'rm -rf "$TMP"; hack/node-down.sh up >/dev/null' EXIT
hack/node-down.sh down >/dev/null
collect 16-node-lost             "$NS/nodelost" "$NODE_LOST"   # ns + deployment
collect 18-volume-held           "$NS/volume-waiting"

chmod -R u+rwX,go+rX "$OUT"   # packages are created 0700/0600; examples are synthetic and versioned

if grep -rlE "value-that-must-not-leak|fake-password-123|faketoken1234567890" "$OUT"; then
  echo "ERROR: an env value or credential leaked into the examples above" >&2
  exit 1
fi
echo "examples written to $OUT/en and $OUT/pt-BR without leaking the test values"
