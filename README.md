# triagem

CLI somente leitura que, dado um pod ou nó do Kubernetes, gera um pacote de evidências para incidentes: `resumo.md`, `evidencias.json` e os arquivos brutos. Fase 1: só coleta, sem diagnóstico.

```
triagem pod <namespace>/<pod> [--tail 500] [--saida ./triagem-out] [--fuso America/Sao_Paulo]
triagem node <nó>
```

Saída: `./triagem-out/<UTC>_pod_<ns>_<pod>/{resumo.md,evidencias.json,bruto/}`, com permissões 0700/0600 (logs podem conter dados sensíveis).

## Laboratório local

Legenda: [L] somente leitura, [M] altera a máquina local, [C] altera o cluster de laboratório.

```sh
brew install go colima docker kind kubectl                 # [M]
colima start --cpu 4 --memory 6 --disk 40 --vm-type vz     # [M]
go mod tidy                                                # [M] baixa dependências e preenche go.mod/go.sum
go test ./internal/report -update                          # [M] gera o golden do resumo.md (revise o arquivo!)
make test                                                  # [L]
make cluster                                               # [C]
make rbac && make rbac-check                               # [C] e depois [L]
make e2e                                                   # [C] cenários + coleta como a SA restrita
make build && bin/triagem --kubeconfig ~/.kube/triagem-sa.config pod triagem-lab/<pod>   # [M] grava o pacote local
```

## Garantias

- RBAC (`deploy/rbac.yaml`): apenas get, list e watch em pods, pods/log, events (core e events.k8s.io), nodes, replicasets e deployments. Sem secrets, configmaps ou pods/exec. Métricas só com `deploy/rbac-metricas.yaml`, que é opcional.
- `pod.yaml` salvo com `env[].value` redigido e sem a anotação `last-applied-configuration`.
- O conteúdo dos logs **não** é redigido: se a aplicação imprime credenciais, elas aparecem no pacote.
