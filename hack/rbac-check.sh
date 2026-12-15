#!/usr/bin/env bash
# Valida o RBAC do triagem com "kubectl auth can-i".
# Efeito: SOMENTE LEITURA (SubjectAccessReview não persiste nada).
# Requer que o usuário do contexto possa usar impersonation (o admin do kind pode).
#
# Duas identidades:
#  - a identidade de leitura que a CLI impersona (triagem / triagem:leitura);
#  - a SA do laboratório, que faz o papel do analista: sem leitura própria,
#    só pode impersonar a identidade de leitura e mais ninguém.
set -uo pipefail

CTX="${CTX:-kind-triagem}"
SA="system:serviceaccount:triagem-system:triagem"
NS="${NS:-triagem-lab}"
falhas=0

checar() {
  local esperado="$1" quem="$2"; shift 2
  local obtido
  if [[ "$quem" == leitura ]]; then
    obtido="$(kubectl --context "$CTX" auth can-i "$@" --as=triagem --as-group=triagem:leitura 2>/dev/null || true)"
  else
    obtido="$(kubectl --context "$CTX" auth can-i "$@" --as="$SA" 2>/dev/null || true)"
  fi
  if [[ "$obtido" == "$esperado" ]]; then
    printf 'ok    %-7s %-3s  %s\n' "$quem" "$esperado" "$*"
  else
    printf 'FALHA %-7s esperado=%s obtido=%s  %s\n' "$quem" "$esperado" "$obtido" "$*"
    falhas=$((falhas + 1))
  fi
}

# Identidade de leitura: precisa ter
checar yes leitura get pods -n "$NS"
checar yes leitura list pods --all-namespaces
checar yes leitura get pods/log -n "$NS"
checar yes leitura list events -n "$NS"
checar yes leitura list events.events.k8s.io --all-namespaces
checar yes leitura list nodes
checar yes leitura get replicasets.apps -n "$NS"
checar yes leitura get deployments.apps -n "$NS"

# Identidade de leitura: não pode ter
checar no leitura get secrets -n "$NS"
checar no leitura list secrets --all-namespaces
checar no leitura get configmaps -n "$NS"
checar no leitura create pods/exec -n "$NS"
checar no leitura create pods/portforward -n "$NS"
checar no leitura delete pods -n "$NS"
checar no leitura patch nodes
checar no leitura create pods -n "$NS"
checar no leitura update deployments.apps -n "$NS"
checar no leitura impersonate users/admin

# SA do laboratório (papel de analista): só impersonation restrita
checar yes sa impersonate users/triagem
checar yes sa impersonate groups/triagem:leitura
checar no sa impersonate users/admin
checar no sa impersonate groups/system:masters
checar no sa impersonate serviceaccounts/default
checar no sa list pods --all-namespaces
checar no sa get secrets -n "$NS"

echo
if [[ $falhas -gt 0 ]]; then
  echo "$falhas verificação(ões) falharam"
  exit 1
fi
echo "RBAC conforme o esperado"
