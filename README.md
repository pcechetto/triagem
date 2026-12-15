# triagem

CLI somente leitura que, dado um pod ou nó do Kubernetes, gera um pacote de evidências para incidentes: `resumo.md`, `evidencias.json` e os arquivos brutos. Fase 1: só coleta, sem diagnóstico.

```
triagem collect <alvo>            # o que veio na trigger, em qualquer formato abaixo
triagem pod <namespace>/<pod>
triagem deploy <namespace>/<deployment> [--max-pods 5]
triagem node <nó>
triagem doctor                    # confere se esta estação consegue coletar no cluster
# flags globais: --context, --kubeconfig, --output-dir ./triagem-out, --tail 500, --timezone America/Sao_Paulo, --timeout 60s, --impersonate
```

## Instalação

Binário único para Windows, macOS e Linux, sem Go nem clone do repositório e sem mudança nos clusters. Usa o kubeconfig que o analista já tem (Rancher ou EKS); o analista baixa o binário e roda `triagem doctor`. Passo a passo: [`docs/instalacao.md`](docs/instalacao.md).

## Uso a partir de uma trigger do Zabbix

Copie o nome que a trigger trouxe e escolha o cluster pelo host do alerta:

| A trigger trouxe | Comando |
|---|---|
| namespace e pod | `triagem --context <cluster> collect mp-sc/api-7c9f8d6b5-x2k4q` |
| só o pod | `triagem --context <cluster> collect api-7c9f8d6b5-x2k4q` |
| namespace e deployment | `triagem --context <cluster> collect mp-sc/api` |
| só o deployment | `triagem --context <cluster> collect api` |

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
make e2e                                                   # [C] cenários + coleta pela SA do lab, impersonando
make build && bin/triagem --kubeconfig ~/.kube/triagem-sa.config --impersonate pod triagem-lab/<pod>   # [M] grava o pacote local
bin/triagem doctor --context kind-triagem                    # [L]
bin/triagem --kubeconfig ~/.kube/triagem-sa.config --impersonate doctor   # [L] caminho com RBAC
```

## Garantias

- Trava de somente leitura no cliente (`internal/kube/somenteleitura.go`): todo pedido ao kube-apiserver passa por ela antes de sair da máquina. Só GET (e o POST de SelfSubjectAccessReview do `doctor`, que não grava nada); secrets, configmaps, exec, attach, portforward e proxy bloqueados mesmo que a credencial permita. Vale em todos os modos e tem teste próprio.
- Credencial: por padrão, a do próprio analista. O audit log do cluster registra quem coletou.
- Opcional, `--impersonate`: a CLI impersona `triagem` (grupo `triagem:leitura`) e o RBAC do cluster também passa a garantir a leitura (`deploy/rbac-leitura.yaml` e `deploy/rbac-impersonar.yaml`, só get, list e watch, sem secrets nem configmaps). É o RBAC que a fase 3 (execução automática, sem pessoa) vai exigir. Métricas só com `deploy/rbac-metricas.yaml`, também opcional.
- `deploy/lab-sa.yaml` é só do laboratório: a SA não tem leitura própria, e o e2e prova que, sem impersonation, ela não lê nada.
- `pod.yaml` salvo com `env[].value` redigido e sem a anotação `last-applied-configuration`.
- Credenciais reconhecidas (Bearer, JWT, senha em URL, `password=`, chaves AWS e privadas) são mascaradas em logs, `command`, `args` e anotações. É mascaramento por padrão: formatos desconhecidos podem passar.
