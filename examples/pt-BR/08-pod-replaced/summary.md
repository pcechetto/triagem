# Evidências: deploy triagem-lab/oomkill

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 16:29:44
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1
- Alvo recebido: `triagem-lab/oomkill-7df4bd888d-txkvq`, resolvido como Deployment triagem-lab/oomkill (derivado do pod oomkill-7df4bd888d-txkvq)
  - Pod triagem-lab/oomkill-7df4bd888d-txkvq não existe
  - Deployment triagem-lab/oomkill-7df4bd888d-txkvq não existe
  - nome casa com <deployment>-<hash>-<sufixo>; Deployment triagem-lab/oomkill derivado existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-mthnb, container app

Pod oomkill-7df4bd888d-mthnb: o container app foi morto por usar mais memória que o limite (64Mi), há <1 min: provavelmente o processo precisa de mais memória que isso, ou tem vazamento.

Evidências:

- `pods/oomkill-7df4bd888d-mthnb/evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `pods/oomkill-7df4bd888d-mthnb/evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `pods/oomkill-7df4bd888d-mthnb/evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T19:29:42Z`
- `pods/oomkill-7df4bd888d-mthnb/evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `pods/oomkill-7df4bd888d-mthnb/evidence.json` `/pod/containers/0/restartCount`: `1`

Próximos passos (os comandos só leem):

- compare o uso atual com o limite: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-mthnb --containers`
- veja o que o container fez antes de ser morto: `kubectl -n triagem-lab logs oomkill-7df4bd888d-mthnb -c app --previous`
- depois aumente o limite ou descubra o que cresce (histórico de uso no monitoramento, configuração de heap ou cache da aplicação)

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-24 16:29:44: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-24 16:26:36: revisão atual 1 criada (app=python:3.12-alpine)
- 2026-12-24 16:29:22: Pod/oomkill-7df4bd888d-txkvq: BackOff 7x; última mensagem: Back-off restarting failed container app in pod oomkill-7df4bd888d-txkvq_triagem-lab(3f37e929-3012-4df2-90d8-c69ba0f6ca3e)
- 2026-12-24 16:29:42: pod oomkill-7df4bd888d-mthnb: container app: último término OOMKilled, exit 137; 1 restart(s)
- 2026-12-24 16:29:43: pod oomkill-7df4bd888d-mthnb: container app terminado: OOMKilled, exit 137

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-24 16:26:36

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Progressing | True | NewReplicaSetAvailable | 2026-12-24 16:26:36 | ReplicaSet "oomkill-7df4bd888d" has successfully progressed. |
| Available | False | MinimumReplicasUnavailable | 2026-12-24 16:29:44 | Deployment does not have minimum availability. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| oomkill-7df4bd888d | 1 | true | 0/1 | app=python:3.12-alpine | 2026-12-24 16:26:36 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| oomkill-7df4bd888d-mthnb | Running | 0/1 | 1 | OOMKilled | [pods/oomkill-7df4bd888d-mthnb/summary.md](pods/oomkill-7df4bd888d-mthnb/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 16:26:36 | ReplicaSet/oomkill-7df4bd888d | ReplicaSet criado (revisão 1: app=python:3.12-alpine) |
| 2026-12-24 16:26:36 | Deployment/oomkill | condição Progressing=True (NewReplicaSetAvailable) |
| 2026-12-24 16:26:36 | Deployment/oomkill | [Normal] ScalingReplicaSet: Scaled up replica set oomkill-7df4bd888d from 0 to 1 |
| 2026-12-24 16:26:36 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-txkvq |
| 2026-12-24 16:26:36 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-txkvq to triagem-worker2 |
| 2026-12-24 16:26:36 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 16:26:41 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.791s (4.791s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 16:29:22 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Created: Container created (6x, primeiro em 2026-12-24 16:26:41) |
| 2026-12-24 16:29:22 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Started: Container started (6x, primeiro em 2026-12-24 16:26:41) |
| 2026-12-24 16:29:22 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 16:26:41) |
| 2026-12-24 16:29:22 | Pod/oomkill-7df4bd888d-txkvq | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-txkvq_triagem-lab(3f37e929-3012-4df2-90d8-c69ba0f6ca3e) (7x, primeiro em 2026-12-24 16:26:42) |
| 2026-12-24 16:29:37 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-mthnb |
| 2026-12-24 16:29:44 | Deployment/oomkill | condição Available=False (MinimumReplicasUnavailable) |

## Lacunas da coleta

- pod triagem-lab/oomkill-7df4bd888d-txkvq não existe mais no cluster; coletado o Deployment oomkill derivado do nome
- logs do pod oomkill-7df4bd888d-txkvq se perderam com a remoção do pod

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
