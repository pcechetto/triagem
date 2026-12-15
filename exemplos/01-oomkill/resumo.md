# Evidências: pod triagem-lab/oomkill-6bfff64ccd-64j7m

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 21:30:52
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: 025092c-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-64j7m`, resolvido como Pod triagem-lab/oomkill-6bfff64ccd-64j7m
  - Pod triagem-lab/oomkill-6bfff64ccd-64j7m existe

## Fatos principais

- 2026-12-14 21:26:54: container app: último término OOMKilled, exit 137; 9 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-14 21:26:54: condição Ready=False (ContainersNotReady)
- 2026-12-14 21:26:54: condição ContainersReady=False (ContainersNotReady)
- 2026-12-14 21:29:43: Pod/oomkill-6bfff64ccd-64j7m: BackOff 24x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-64j7m_triagem-lab(5ac011d4-8e3b-4010-9ed2-a7caa5e3a535)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 21:05:36
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-14 20:00:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | OOMKilled, exit 137, fim 2026-12-14 21:26:54 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:bc21b0346f53`)
  - sem probes
  - env: `SENHA_FAKE` (literal, valor redigido)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 21:05:37 |  |
| Initialized | True |  | 2026-12-14 21:05:36 |  |
| Ready | False | ContainersNotReady | 2026-12-14 21:26:54 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 21:26:54 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-14 21:05:36 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:35 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-ppvgk | Running | 0/1 | 10 | Error | 8 Mi |
| triagem-lab/oomkill-6bfff64ccd-64j7m | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| triagem-lab/readiness-5c86f76c84-qg7kv | Running | 1/2 | 1 | Completed | 24 Mi |
| kube-system/kindnet-xxpss | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-754b865557-rkwvw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:41:48 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-42s58 |
| 2026-12-14 21:04:17 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-bmqp6 |
| 2026-12-14 21:05:03 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-4hlc6 |
| 2026-12-14 21:05:36 | Pod/oomkill-6bfff64ccd-64j7m | pod criado |
| 2026-12-14 21:05:36 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-64j7m to triagem-worker |
| 2026-12-14 21:05:36 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-64j7m |
| 2026-12-14 21:21:53 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Started: Container started (9x, primeiro em 2026-12-14 21:05:37) |
| 2026-12-14 21:26:54 | container/app | execução anterior iniciou |
| 2026-12-14 21:26:54 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-14 21:26:54 |
| 2026-12-14 21:26:54 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (10x, primeiro em 2026-12-14 21:05:37) |
| 2026-12-14 21:26:54 | Pod/oomkill-6bfff64ccd-64j7m | [Normal] Created: Container created (10x, primeiro em 2026-12-14 21:05:37) |
| 2026-12-14 21:29:43 | Pod/oomkill-6bfff64ccd-64j7m | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-64j7m_triagem-lab(5ac011d4-8e3b-4010-9ed2-a7caa5e3a535) (24x, primeiro em 2026-12-14 21:05:38) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
