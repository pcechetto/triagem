# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:58:26
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-6gpbp`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-6gpbp)
  - Pod triagem-lab/oomkill-7df4bd888d-6gpbp não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-6gpbp não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## O que foi observado

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Condições do Deployment: Progressing=True, Available=False
- Pods do Deployment: 1; coletados: 1
- Pod `oomkill-7df4bd888d-gqgkl`: Running, 0/1 prontos, 1 restart(s); último término: `app` OOMKilled, exit 137, fim 2026-12-24 19:58:24
- Eventos Warning: BackOff 7x em Pod/oomkill-7df4bd888d-6gpbp, último em 2026-12-24 19:57:22; BackOff 1x em Pod/oomkill-7df4bd888d-gqgkl, último em 2026-12-24 19:58:26
- Log de `app` (Pod/oomkill-7df4bd888d-gqgkl): vazio
- Log da execução anterior de `app` (Pod/oomkill-7df4bd888d-gqgkl): não foi possível ler

### Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-24 19:58:26: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-24 19:53:08: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-24 19:57:22: Pod/oomkill-7df4bd888d-6gpbp: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-6gpbp_triagem-lab(ca22573d-4fdb-438f-9f46-bee3ae86e70c)
- 2026-12-24 19:58:24: pod oomkill-7df4bd888d-gqgkl: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-24 19:58:25: pod oomkill-7df4bd888d-gqgkl: container app terminado: OOMKilled, exit 137

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-gqgkl, container app

Pod oomkill-7df4bd888d-gqgkl: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T22:58:24Z`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-gqgkl/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-gqgkl --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-gqgkl -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-24 19:53:08

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-24 19:53:08 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-24 19:58:26 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-24 19:53:08 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-gqgkl/summary.md](pods/oomkill-7df4bd888d-gqgkl/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-24 19:53:08 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-24 19:53:08 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6gpbp |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-6gpbp to triagem-worker |
| 2026-12-24 19:53:08 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 19:53:13 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.598s (4.598s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Created: Container created (6x, primeiro em 2026-12-24 19:53:13) |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Started: Container started (6x, primeiro em 2026-12-24 19:53:13) |
| 2026-12-24 19:56:04 | Pod/oomkill-7df4bd888d-6gpbp | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 19:53:14) |
| 2026-12-24 19:57:22 | Pod/oomkill-7df4bd888d-6gpbp | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-6gpbp_triagem-lab(ca22573d-4fdb-438f-9f46-bee3ae86e70c) (7x, primeiro em 2026-12-24 19:53:15) |
| 2026-12-24 19:58:19 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gqgkl |
| 2026-12-24 19:58:26 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-6gpbp não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-6gpbp se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
