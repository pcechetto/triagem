# Evidências: pod triagem-lab/noprogram-595fddb85c-2jz4v

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 13:31:47
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.0
- Alvo recebido: `triagem-lab/noprogram-595fddb85c-2jz4v`, resolvido como Pod triagem-lab/noprogram-595fddb85c-2jz4v
  - Pod triagem-lab/noprogram-595fddb85c-2jz4v existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerNotStarting: Pod/noprogram-595fddb85c-2jz4v, container app

O container app não inicia: o programa "/app/server" não está no container: a imagem não o tem, ou um volume montado sobre o diretório dele o esconde.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Próximos passos (os comandos só leem):

- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-2jz4v`
- confira o caminho na imagem, por exemplo no Dockerfile; uma linha de shell, com cd ou &&, precisa de sh -c antes
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Fatos principais

- 2026-12-24 13:30:33: container app: último término StartError, exit 128; 4 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-24 13:28:56: condição Ready=False (ContainersNotReady)
- 2026-12-24 13:28:56: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 13:31:39: Pod/noprogram-595fddb85c-2jz4v: BackOff 6x; última mensagem: Back-off restarting failed container app in pod noprogram-595fddb85c-2jz4v_triagem-lab(cb15d756-38cf-4900-8a7c-5367cf6b1a2c)
- 2026-12-24 13:30:33: Pod/noprogram-595fddb85c-2jz4v: Failed 5x; última mensagem: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 13:28:56
- Owner: Deployment/noprogram (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/noprogram-595fddb85c (revisão 1, criado em 2026-12-24 13:28:56, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | StartError, exit 128, fim 2026-12-24 13:30:33 | cpu=10m, memory=8Mi | memory=32Mi |

- app, mensagem do último término: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 13:28:56 |  |
| Initialized | True |  | 2026-12-24 13:28:56 |  |
| Ready | False | ContainersNotReady | 2026-12-24 13:28:56 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 13:28:56 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 13:28:56 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 13:28:38 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 13:28:38 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 13:28:38 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 13:28:51 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-2jz4v | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-kcg94 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c9wps | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pdczn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-w8fgz | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-pm8gv | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-64r9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-22vch | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 13:28:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 13:28:51 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 13:28:56 | Pod/noprogram-595fddb85c-2jz4v | pod criado |
| 2026-12-24 13:28:56 | Pod/noprogram-595fddb85c-2jz4v | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-2jz4v to triagem-worker |
| 2026-12-24 13:28:56 | Pod/noprogram-595fddb85c-2jz4v | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-24 13:28:56 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-2jz4v |
| 2026-12-24 13:29:10 | Pod/noprogram-595fddb85c-2jz4v | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.044s (13.357s including waiting). Image size: 1906887 bytes. |
| 2026-12-24 13:30:33 | container/app | execução anterior terminou: StartError, exit 128, fim 2026-12-24 13:30:33 |
| 2026-12-24 13:30:33 | Pod/noprogram-595fddb85c-2jz4v | [Normal] Created: Container created (5x, primeiro em 2026-12-24 13:29:10) |
| 2026-12-24 13:30:33 | Pod/noprogram-595fddb85c-2jz4v | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (5x, primeiro em 2026-12-24 13:29:10) |
| 2026-12-24 13:30:33 | Pod/noprogram-595fddb85c-2jz4v | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (4x, primeiro em 2026-12-24 13:29:10) |
| 2026-12-24 13:31:39 | Pod/noprogram-595fddb85c-2jz4v | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-2jz4v_triagem-lab(cb15d756-38cf-4900-8a7c-5367cf6b1a2c) (6x, primeiro em 2026-12-24 13:29:11) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
