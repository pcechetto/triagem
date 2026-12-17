# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 21:17:50
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.4.0
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-7wngw`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-7wngw)
  - Pod triagem-lab/oomkill-7df4bd888d-7wngw não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-7wngw não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-klfbj, container app

Pod oomkill-7df4bd888d-klfbj: o container app foi morto por usar mais memória que o limite (64Mi): provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-klfbj/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-klfbj --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-klfbj -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- 2026-12-16 21:12:50: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-16 21:17:39: Pod/oomkill-7df4bd888d-7wngw: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-7wngw_triagem-lab(0f9fcfd4-16df-4c02-a892-a1c4599b70f4)
- 2026-12-16 21:12:50: Pod/oomkill-7df4bd888d-7wngw: FailedScheduling 1x; última mensagem: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.
- 2026-12-16 21:17:48: pod oomkill-7df4bd888d-klfbj: container app: último término OOMKilled, exit 137; 1 restart(s)

## Deployment

- Réplicas: desejadas 1, prontas 1, atualizadas 1, disponíveis 1, indisponíveis 0
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-16 21:12:50

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-16 21:12:50 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | True | MinimumReplicasAvailable | 2026-12-16 21:17:49 | Deployment has minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 1/1 | app=python:3.12-alpine | 2026-12-16 21:12:50 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-klfbj | Running | 1/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-klfbj/summary.md](pods/oomkill-7df4bd888d-klfbj/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 21:12:50 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-16 21:12:50 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-16 21:12:50 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-16 21:12:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7wngw |
| 2026-12-16 21:12:50 | Pod/oomkill-7df4bd888d-7wngw | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:57 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7wngw to triagem-worker |
| 2026-12-16 21:12:58 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 21:13:11 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.427s (13.673s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Created: Container created (6x, primeiro em 2026-12-16 21:13:11) |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Started: Container started (6x, primeiro em 2026-12-16 21:13:11) |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 21:13:12) |
| 2026-12-16 21:17:39 | Pod/oomkill-7df4bd888d-7wngw | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7wngw_triagem-lab(0f9fcfd4-16df-4c02-a892-a1c4599b70f4) (7x, primeiro em 2026-12-16 21:13:13) |
| 2026-12-16 21:17:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-klfbj |
| 2026-12-16 21:17:49 | Deployment/oomkill | condição Available=True (MinimumReplicasAvailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-7wngw não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-7wngw se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
