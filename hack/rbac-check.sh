#!/usr/bin/env bash
# Valida o RBAC da ServiceAccount do triagem com "kubectl auth can-i".
# Efeito: SOMENTE LEITURA (SubjectAccessReview não persiste nada).
# Requer que o usuário do contexto possa usar impersonation (o admin do kind pode).
set -uo pipefail

CTX="${CTX:-kind-triagem}"
SA="system:serviceaccount:triagem-system:triagem"
NS="${NS:-triagem-lab}"
falhas=0

checar() {
  local esperado="$1"; shift
  local obtido
  obtido="$(kubectl --context "$CTX" auth can-i "$@" --as="$SA" 2>/dev/null || true)"
  if [[ "$obtido" == "$esperado" ]]; then
    printf 'ok    %-3s  %s\n' "$esperado" "$*"
  else
    printf 'FALHA esperado=%s obtido=%s  %s\n' "$esperado" "$obtido" "$*"
    falhas=$((falhas + 1))
  fi
}

# Precisa ter
checar yes get pods -n "$NS"
checar yes list pods --all-namespaces
checar yes get pods/log -n "$NS"
checar yes list events -n "$NS"
checar yes list events.events.k8s.io --all-namespaces
checar yes list nodes
checar yes get replicasets.apps -n "$NS"
checar yes get deployments.apps -n "$NS"

# Não pode ter
checar no get secrets -n "$NS"
checar no list secrets --all-namespaces
checar no get configmaps -n "$NS"
checar no create pods/exec -n "$NS"
checar no create pods/portforward -n "$NS"
checar no delete pods -n "$NS"
checar no patch nodes
checar no create pods -n "$NS"
checar no update deployments.apps -n "$NS"

echo
if [[ $falhas -gt 0 ]]; then
  echo "$falhas verificação(ões) falharam"
  exit 1
fi
echo "RBAC conforme o esperado"
