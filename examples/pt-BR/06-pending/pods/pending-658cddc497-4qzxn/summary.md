# Evidências: pod triagem-lab/pending-658cddc497-4qzxn

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 18:35:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodUnschedulable: Pod/pending-658cddc497-4qzxn

O pod não pode ser agendado: nenhum nó atende aos requisitos dele (1 node(s) had untolerated taint(s), 2 Insufficient memory); o pod pede mais do recurso memory do que os nós têm livre (app=64Gi); alguns nós têm taints que o pod não tolera (esperado nos nós do control plane).

Evidências:

- `evidence.json` `/pod/conditions/0/reason`: `Unschedulable`
- `evidence.json` `/pod/conditions/0/message`: `0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.`
- `evidence.json` `/pod/containers/0/requests/memory`: `64Gi`

Próximos passos (os comandos só leem):

- compare os requests com o que cada nó já tem alocado: `kubectl describe nodes`
- depois reduza os requests ou aumente a capacidade do cluster
- liste os taints de cada nó: `kubectl get nodes -o custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key`

## Fatos principais

- pod sem nó atribuído (fase Pending)
- 2026-12-16 18:28:04: condição PodScheduled=False (Unschedulable)
- 2026-12-16 18:32:44: Pod/pending-658cddc497-4qzxn: FailedScheduling 4x; última mensagem: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: não agendado
- QoS: Burstable
- Criado em: 2026-12-16 18:28:04
- Owner: Deployment/pending (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/pending-658cddc497 (revisão 1, criado em 2026-12-16 18:28:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | unknown | false | 0 | - | cpu=10m, memory=64Gi | memory=64Gi |

### Configuração dos containers

- **app**: imagem `busybox:1.36`
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: nunca iniciou (sem status); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodScheduled | False | Unschedulable | 2026-12-16 18:28:04 | 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 18:28:04 | Pod/pending-658cddc497-4qzxn | pod criado |
| 2026-12-16 18:28:04 | Pod/pending-658cddc497-4qzxn | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:28:04 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-4qzxn |
| 2026-12-16 18:28:12 | Pod/pending-658cddc497-4qzxn | [Warning] FailedScheduling: 0/3 nodes are available: 1 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:32:44 | Pod/pending-658cddc497-4qzxn | [Warning] FailedScheduling: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. (2x, primeiro em 2026-12-16 18:28:12) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
