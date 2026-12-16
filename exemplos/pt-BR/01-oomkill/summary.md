# Evidências: pod triagem-lab/oomkill-6bfff64ccd-cpztk

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 12:41:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-6-g0feff32-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-cpztk`, resolvido como Pod triagem-lab/oomkill-6bfff64ccd-cpztk
  - Pod triagem-lab/oomkill-6bfff64ccd-cpztk existe

## Fatos principais

- 2026-12-16 12:41:44: container app: último término OOMKilled, exit 137; 1 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-16 12:41:45: condição Ready=False (ContainersNotReady)
- 2026-12-16 12:41:45: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 12:41:46: Pod/oomkill-6bfff64ccd-cpztk: BackOff 2x; última mensagem: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 12:41:38
- Owner: Deployment/oomkill (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (revisão 1, criado em 2026-12-16 12:41:38, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 1 | OOMKilled, exit 137, fim 2026-12-16 12:41:44 | cpu=50m, memory=32Mi | memory=64Mi |

### Configuração dos containers

- **app**: imagem `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - sem probes
  - env: `SENHA_FAKE` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 12:41:39 |  |
| Initialized | True |  | 2026-12-16 12:41:38 |  |
| Ready | False | ContainersNotReady | 2026-12-16 12:41:45 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 12:41:45 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 12:41:38 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 12:40:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 12:40:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 12:40:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 12:41:04 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/oomkill-6bfff64ccd-cpztk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-kh5t9 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-gdc8k | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-qzflp | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-5jhh6 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 12:40:54 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 12:41:04 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 12:41:38 | Pod/oomkill-6bfff64ccd-cpztk | pod criado |
| 2026-12-16 12:41:38 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-cpztk to triagem-worker2 |
| 2026-12-16 12:41:38 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-cpztk |
| 2026-12-16 12:41:39 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 12:41:44 | container/app | execução anterior iniciou |
| 2026-12-16 12:41:44 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-16 12:41:44 |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.412s (5.412s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Created: Container created (2x, primeiro em 2026-12-16 12:41:44) |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Started: Container started (2x, primeiro em 2026-12-16 12:41:44) |
| 2026-12-16 12:41:44 | Pod/oomkill-6bfff64ccd-cpztk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-16 12:41:46 | Pod/oomkill-6bfff64ccd-cpztk | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-cpztk_triagem-lab(7ded7b9d-aab2-4591-924a-c3f6fc79d95b) (2x, primeiro em 2026-12-16 12:41:45) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
