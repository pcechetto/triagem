# Evidências: pod triagem-lab/pending-658cddc497-8jb69

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:41:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## O que foi observado

- Fase: Pending, sem nó
- Containers prontos: 0/1 (`app` unknown)
- Restarts: 0
- Último término: nenhum registrado
- Condições do pod em False: PodScheduled (Unschedulable)
- Eventos Warning: FailedScheduling 10x em Pod/pending-658cddc497-8jb69, último em 2027-01-01 22:39:10
- Log de `app`: nunca iniciou (sem status); sem logs

### Fatos principais

- pod sem nó atribuído (fase Pending)
- 2027-01-01 22:38:39: condição PodScheduled=False (Unschedulable)
- 2027-01-01 22:39:10: Pod/pending-658cddc497-8jb69: FailedScheduling 10x; última mensagem: 0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### PodUnschedulable: Pod/pending-658cddc497-8jb69

O pod não pode ser agendado: nenhum nó atende aos requisitos dele (2 Insufficient memory, 2 node(s) had untolerated taint(s)); o pod pede mais do recurso memory do que os nós têm livre (app=64Gi); alguns nós têm taints que o pod não tolera, e o scheduler não diz quais.

Evidências:

- `evidence.json` `/pod/conditions/0/reason`: `Unschedulable`
- `evidence.json` `/pod/conditions/0/message`: `0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling.`
- `evidence.json` `/pod/containers/0/requests/memory`: `64Gi`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- compare os requests com o que cada nó já tem alocado: `kubectl describe nodes`
- depois reduza os requests ou aumente a capacidade do cluster
- liste os taints de cada nó: `kubectl get nodes -o 'custom-columns=NAME:.metadata.name,TAINTS:.spec.taints[*].key'`

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: não agendado
- QoS: Burstable
- Criado em: 2027-01-01 22:38:39
- Owner: Deployment/pending (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/pending-658cddc497 (revisão 1, criado em 2027-01-01 22:38:38, réplicas prontas 0/1) → Pod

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
| PodScheduled | False | Unschedulable | 2027-01-01 22:38:39 | 0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling. |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:39 | Pod/pending-658cddc497-8jb69 | pod criado |
| 2027-01-01 22:38:39 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-8jb69 |
| 2027-01-01 22:39:10 | Pod/pending-658cddc497-8jb69 | [Warning] FailedScheduling: 0/4 nodes are available: 2 Insufficient memory, 2 node(s) had untolerated taint(s). preemption: 0/4 nodes are available: 4 Preemption is not helpful for scheduling. (10x, primeiro em 2027-01-01 22:38:39) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
