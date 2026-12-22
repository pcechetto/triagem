# Evidências: deploy triagem-lab/pending

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:57:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.0
- Alvo recebido: `triagem-lab/pending`, resolvido como Deployment triagem-lab/pending
  - Pod triagem-lab/pending não existe
  - Deployment triagem-lab/pending existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodUnschedulable: Pod/pending-658cddc497-pmnzr

Pod pending-658cddc497-pmnzr: o pod não pode ser agendado: nenhum nó atende aos requisitos dele (2 Insufficient memory, 2 node(s) had untolerated taint(s)); o pod pede mais do recurso memory do que os nós têm livre (app=64Gi); alguns nós têm taints que o pod não tolera (esperado nos nós do control plane).

Evidências:

- `pods/pending-658cddc497-pmnzr/evidence.json` `/pod/conditions/0/reason`: `Unschedulable`
- `pods/pending-658cddc497-pmnzr/evidence.json` `/pod/conditions/0/message`: `0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.`
- `pods/pending-658cddc497-pmnzr/evidence.json` `/events/2/message`: `0/4 nodes are available: 1 Insufficient memory, 3 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.`
- `pods/pending-658cddc497-pmnzr/evidence.json` `/pod/containers/0/requests/memory`: `64Gi`

Próximos passos (os comandos só leem):

- compare os requests com o que cada nó já tem alocado: `kubectl describe nodes`
- depois reduza os requests ou aumente a capacidade do cluster
- liste os taints de cada nó: `kubectl get nodes -o custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key`

## Fatos principais

- deployment com 0 de 1 réplicas prontas
- 2026-12-22 00:18:53: condição Available=False (MinimumReplicasUnavailable)
- 2026-12-22 00:28:54: condição Progressing=False (ProgressDeadlineExceeded)
- 2026-12-22 00:18:52: revisão atual 1 criada (app=busybox:1.36)
- 2026-12-22 00:54:22: Pod/pending-658cddc497-pmnzr: FailedScheduling 81x; última mensagem: 0/4 nodes are available: 1 Insufficient memory, 3 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.

## Deployment

- Réplicas: desejadas 1, prontas 0, atualizadas 1, disponíveis 0, indisponíveis 1
- Revisão atual: 1
- Estratégia: RollingUpdate
- Criado em: 2026-12-22 00:18:52

### Condições do deployment

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| Available | False | MinimumReplicasUnavailable | 2026-12-22 00:18:53 | Deployment does not have minimum availability. |
| Progressing | False | ProgressDeadlineExceeded | 2026-12-22 00:28:54 | ReplicaSet "pending-658cddc497" has timed out progressing. |

### ReplicaSets (revisão mais recente primeiro)

| ReplicaSet | Revisão | Atual | Prontas | Imagens | Criado em |
|---|---|---|---|---|---|
| pending-658cddc497 | 1 | true | 0/1 | app=busybox:1.36 | 2026-12-22 00:18:52 |

### Pods coletados

pods problemáticos (não prontos, com restarts ou Pending): 1 de 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Pacote |
|---|---|---|---|---|---|
| pending-658cddc497-pmnzr | Pending | 0/1 | 0 | - | [pods/pending-658cddc497-pmnzr/summary.md](pods/pending-658cddc497-pmnzr/summary.md) |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 00:18:52 | ReplicaSet/pending-658cddc497 | ReplicaSet criado (revisão 1: app=busybox:1.36) |
| 2026-12-22 00:18:52 | Deployment/pending | [Normal] ScalingReplicaSet: Scaled up replica set pending-658cddc497 from 0 to 1 |
| 2026-12-22 00:18:52 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-pmnzr |
| 2026-12-22 00:18:53 | Deployment/pending | condição Available=False (MinimumReplicasUnavailable) |
| 2026-12-22 00:28:54 | Deployment/pending | condição Progressing=False (ProgressDeadlineExceeded) |

## Lacunas da coleta

Nenhuma.

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
