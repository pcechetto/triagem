# Evidências: pod triagem-lab/pending-98dbd8d9f-mslsf

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: não agendado
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/pending (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/pending-98dbd8d9f (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | sem-status | false | 0 | - | cpu=10m, memory=64Gi | memory=64Gi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodScheduled | False | Unschedulable | 2026-12-14 20:00:39 | 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:39 | Pod/pending-98dbd8d9f-mslsf | pod criado |
| 2026-12-14 20:00:39 | ReplicaSet/pending-98dbd8d9f | [Normal] SuccessfulCreate: Created pod: pending-98dbd8d9f-mslsf |
| 2026-12-14 20:40:43 | Pod/pending-98dbd8d9f-mslsf | [Warning] FailedScheduling: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. (9x, primeiro em 2026-12-14 20:00:39) |

## Lacunas da coleta

- container app nunca iniciou (sem status); sem logs
- métricas de Pod/pending-98dbd8d9f-mslsf: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
- pod não agendado em nenhum nó (spec.nodeName vazio); sem dados de nó
