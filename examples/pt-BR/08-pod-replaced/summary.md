# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 23:09:05
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-gwbqz`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-gwbqz)
  - Pod triagem-lab/oomkill-7df4bd888d-gwbqz não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-gwbqz não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-grlkk, container app

Pod oomkill-7df4bd888d-grlkk: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-23T02:09:03Z`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-grlkk/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-grlkk --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-grlkk -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-22 23:04:36: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-22 23:08:42: Pod/oomkill-7df4bd888d-gwbqz: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-gwbqz_triagem-lab(8242ec4f-32c5-44d9-85b3-6d701e64a142)
- 2026-12-22 23:09:03: pod oomkill-7df4bd888d-grlkk: container app: último término OOMKilled, exit 137; 1 restart(s)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-22 23:04:36

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-22 23:04:36 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-22 23:09:04 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-22 23:04:36 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-grlkk | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-grlkk/summary.md](pods/oomkill-7df4bd888d-grlkk/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 23:04:36 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-22 23:04:36 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-22 23:04:36 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-22 23:04:36 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gwbqz |
| 2026-12-22 23:04:36 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-gwbqz to triagem-worker2 |
| 2026-12-22 23:04:36 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 23:04:41 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.283s (4.283s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 23:07:31 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Created: Container created (6x, primeiro em 2026-12-22 23:04:41) |
| 2026-12-22 23:07:31 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Started: Container started (6x, primeiro em 2026-12-22 23:04:41) |
| 2026-12-22 23:07:31 | Pod/oomkill-7df4bd888d-gwbqz | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-22 23:04:41) |
| 2026-12-22 23:08:42 | Pod/oomkill-7df4bd888d-gwbqz | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-gwbqz_triagem-lab(8242ec4f-32c5-44d9-85b3-6d701e64a142) (7x, primeiro em 2026-12-22 23:04:42) |
| 2026-12-22 23:08:58 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-grlkk |
| 2026-12-22 23:09:04 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-gwbqz não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-gwbqz se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
