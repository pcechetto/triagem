# Evidências: pod triagem-lab/oomkill-6bfff64ccd-8g44p

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-15 10:11:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)

## Fatos principais

- 2026-12-15 10:11:49: condição Ready=False (ContainersNotReady)
- 2026-12-15 10:11:49: condição ContainersReady=False (ContainersNotReady)

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-15 10:11:49
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-15 10:11:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (ContainerCreating) | false | 0 | - | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine`
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: nunca iniciou (ContainerCreating); sem logs

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-15 10:11:49 |  |
| Initialized | True |  | 2026-12-15 10:11:49 |  |
| Ready | False | ContainersNotReady | 2026-12-15 10:11:49 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-15 10:11:49 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-15 10:11:49 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-15 10:11:05 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-15 10:11:05 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-15 10:11:05 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-15 10:11:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-sbchn | Running | 0/1 | 2 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-5jvfr | Running | 1/1 | 2 | Completed | 16 Mi |
| kube-system/kindnet-v9pzx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-754b865557-lrs5v | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/oomkill-6bfff64ccd-8g44p | Pending | 0/1 | 0 | ContainerCreating | 32 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-15 10:11:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-15 10:11:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-15 10:11:22 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-td5xn |
| 2026-12-15 10:11:49 | Pod/oomkill-6bfff64ccd-8g44p | pod criado |
| 2026-12-15 10:11:49 | Pod/oomkill-6bfff64ccd-8g44p | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-8g44p to triagem-worker |
| 2026-12-15 10:11:49 | Pod/oomkill-6bfff64ccd-8g44p | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-15 10:11:49 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-8g44p |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
