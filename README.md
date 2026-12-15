# triagem

CLI somente leitura que, dado um pod ou nó do Kubernetes, gera um pacote de evidências para incidentes: `resumo.md`, `evidencias.json` e os arquivos brutos. Fase 1: só coleta, sem diagnóstico.

```
triagem coletar <alvo>            # o que veio na trigger, em qualquer formato abaixo
triagem pod <namespace>/<pod>
triagem deploy <namespace>/<deployment> [--max-pods 5]
triagem node <nó>
# flags globais: --context, --kubeconfig, --saida ./triagem-out, --tail 500, --fuso America/Sao_Paulo
```

## Uso a partir de uma trigger do Zabbix

Copie o nome que a trigger trouxe e escolha o cluster pelo host do alerta:

| A trigger trouxe | Comando |
|---|---|
| namespace e pod | `triagem --context <cluster> coletar mp-sc/api-7c9f8d6b5-x2k4q` |
| só o pod | `triagem --context <cluster> coletar api-7c9f8d6b5-x2k4q` |
| namespace e deployment | `triagem --context <cluster> coletar mp-sc/api` |
| só o deployment | `triagem --context <cluster> coletar api` |

Resolução: pod existente; senão deployment existente; senão, se o nome tiver o formato `<deployment>-<hash>-<sufixo>` de um pod que já foi substituído, o deployment derivado (os eventos do pod antigo ainda são buscados pelo nome; os logs dele se perderam). Sem namespace, o nome é procurado em todos; se existir em mais de um, a CLI lista os candidatos e pede `--namespace`.

Para deployment, o pacote traz rollout (réplicas, condições, ReplicaSets com revisão e imagem) e um subpacote em `pods/<pod>/` para cada pod problemático (não pronto, com restarts ou Pending), até `--max-pods`.

Exemplos reais gerados no lab, com dados sintéticos: [`exemplos/`](exemplos/) (`make exemplos`).

O que cada arquivo e campo do pacote significa, e como uma IA deve interpretar ausências: [`docs/evidencias.md`](docs/evidencias.md).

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
- Credenciais reconhecidas (Bearer, JWT, senha em URL, `password=`, chaves AWS e privadas) são mascaradas em logs, `command`, `args` e anotações. É mascaramento por padrão: formatos desconhecidos podem passar.
