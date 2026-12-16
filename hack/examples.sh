#!/usr/bin/env bash
# Generates examples/en/ and examples/pt-BR/ with real packages from the kind lab
# (synthetic data), one per output language, for the presentation pages.
#
# Effects:
#   - CHANGES THE LOCAL MACHINE: recreates examples/.
#   - CHANGES THE LAB CLUSTER: deletes the current pod of the oomkill scenario to
#     reproduce "pod already replaced" (the Deployment creates another one).
# The collection itself runs as the read-only ServiceAccount ($KC).
# Prerequisite: make e2e (scenarios applied, with evidence present).
set -euo pipefail

CTX="${CTX:-kind-triagem}"
KC="${KC:-$HOME/.kube/triagem-sa.config}"
NS=triagem-lab
BIN=bin/triagem
OUT=examples
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

pod_of() { kubectl --context "$CTX" -n "$NS" get pod -l "app=$1" -o jsonpath='{.items[0].metadata.name}'; }

# collect <example name> <target as it would come from the alert>: one package per language.
# The lab SA only has impersonation, hence --impersonate. --timezone is fixed so the
# versioned examples do not change with the machine that regenerates them. The only
# stdout line is "<translated label>: <directory>"; sed strips the label.
collect() {
  local name="$1" target="$2" lang dir
  for lang in en pt-BR; do
    dir="$("$BIN" --lang "$lang" --kubeconfig "$KC" --impersonate --timezone America/Sao_Paulo --output-dir "$TMP" collect "$target" 2>/dev/null | sed -n 's/^[^:]*: //p')"
    [[ -n "$dir" ]] || { echo "failed to collect $target ($lang)" >&2; exit 1; }
    mv "$dir" "$OUT/$lang/$name"
  done
  printf '%-26s <- triagem collect %s\n' "$name" "$target"
}

rm -rf "$OUT" && mkdir -p "$OUT/en" "$OUT/pt-BR"

collect 01-oomkill               "$NS/$(pod_of oomkill)"
collect 02-liveness              "$NS/$(pod_of liveness)"
collect 03-readiness             "$NS/$(pod_of readiness)"
collect 04-imagepull             "$NS/$(pod_of imagepull)"
collect 05-crashloop             "$(pod_of crashloop)"      # pod name only
collect 06-pending               "$NS/pending"              # ns + deployment
collect 07-deployment-crashloop  "crashloop"                # deployment only

old="$(pod_of oomkill)"
kubectl --context "$CTX" -n "$NS" delete pod "$old" --wait=true >/dev/null
collect 08-pod-replaced          "$NS/$old"

chmod -R u+rwX,go+rX "$OUT"   # packages are created 0700/0600; examples are synthetic and versioned

if grep -rlE "valor-que-nao-pode-vazar|senha-falsa-123|tokenfalso1234567890" "$OUT"; then
  echo "ERROR: an env value or credential leaked into the examples above" >&2
  exit 1
fi
echo "examples written to $OUT/en and $OUT/pt-BR without leaking the test values"
