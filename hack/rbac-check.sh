#!/usr/bin/env bash
# Checks the triagem RBAC with "kubectl auth can-i".
# Effect: READ-ONLY (SubjectAccessReview persists nothing).
# Requires the context user to be able to impersonate (the kind admin can).
#
# Two identities:
#  - the read identity the CLI impersonates (triagem / triagem:read);
#  - the lab SA, which plays the analyst: no read access of its own, it can
#    only impersonate the read identity and nobody else.
set -uo pipefail

CTX="${CTX:-kind-triagem}"
SA="system:serviceaccount:triagem-system:triagem"
NS="${NS:-triagem-lab}"
failures=0

check() {
  local expected="$1" who="$2"; shift 2
  local got
  if [[ "$who" == read ]]; then
    got="$(kubectl --context "$CTX" auth can-i "$@" --as=triagem --as-group=triagem:read 2>/dev/null || true)"
  else
    got="$(kubectl --context "$CTX" auth can-i "$@" --as="$SA" 2>/dev/null || true)"
  fi
  if [[ "$got" == "$expected" ]]; then
    printf 'ok    %-4s %-3s  %s\n' "$who" "$expected" "$*"
  else
    printf 'FAIL  %-4s expected=%s got=%s  %s\n' "$who" "$expected" "$got" "$*"
    failures=$((failures + 1))
  fi
}

# Read identity: must have
check yes read get pods -n "$NS"
check yes read list pods --all-namespaces
check yes read get pods/log -n "$NS"
check yes read list events -n "$NS"
check yes read list events.events.k8s.io --all-namespaces
check yes read list nodes
check yes read get persistentvolumeclaims -n "$NS"
check yes read get replicasets.apps -n "$NS"
check yes read get deployments.apps -n "$NS"

# Read identity: must not have
check no read get secrets -n "$NS"
check no read list secrets --all-namespaces
check no read get configmaps -n "$NS"
check no read create pods/exec -n "$NS"
check no read create pods/portforward -n "$NS"
check no read delete pods -n "$NS"
check no read patch nodes
check no read create pods -n "$NS"
check no read update deployments.apps -n "$NS"
check no read impersonate users/admin

# Lab SA (analyst role): restricted impersonation only
check yes sa impersonate users/triagem
check yes sa impersonate groups/triagem:read
check no sa impersonate users/admin
check no sa impersonate groups/system:masters
check no sa impersonate serviceaccounts/default
check no sa list pods --all-namespaces
check no sa get secrets -n "$NS"

echo
if [[ $failures -gt 0 ]]; then
  echo "$failures check(s) failed"
  exit 1
fi
echo "RBAC as expected"
