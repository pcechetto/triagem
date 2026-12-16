# Evidências: pod triagem-lab/pending-658cddc497-jb8hb

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Fatos principais

- pod sem nó atribuído (fase Pending)
- 2026-12-16 13:39:44: condição PodScheduled=False (Unschedulable)
- 2026-12-16 13:44:05: Pod/pending-658cddc497-jb8hb: FailedScheduling 2x; última mensagem: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: não agendado
- QoS: Burstable
- Criado em: 2026-12-16 13:39:44
- Owner: Deployment/pending (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/pending-658cddc497 (revisão 1, criado em 2026-12-16 13:39:44, réplicas prontas 0/1) → Pod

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
| PodScheduled | False | Unschedulable | 2026-12-16 13:39:44 | 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:44 | Pod/pending-658cddc497-jb8hb | pod criado |
| 2026-12-16 13:39:44 | ReplicaSet/pending-658cddc497 | [Normal] SuccessfulCreate: Created pod: pending-658cddc497-jb8hb |
| 2026-12-16 13:44:05 | Pod/pending-658cddc497-jb8hb | [Warning] FailedScheduling: 0/3 nodes are available: 1 node(s) had untolerated taint(s), 2 Insufficient memory. preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. (2x, primeiro em 2026-12-16 13:39:44) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
