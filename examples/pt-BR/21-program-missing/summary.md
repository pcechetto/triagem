# Evidências: pod triagem-lab/noprogram-595fddb85c-skjjd

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 12:28:23
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.12.0-12-g94a8f86
- Alvo recebido: `triagem-lab/noprogram-595fddb85c-skjjd`, resolvido como Pod triagem-lab/noprogram-595fddb85c-skjjd
  - Pod triagem-lab/noprogram-595fddb85c-skjjd existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerNotStarting: Pod/noprogram-595fddb85c-skjjd, container app

O container app não inicia: o programa "/app/server" não está no container: a imagem não o tem, ou um volume montado sobre o diretório dele o esconde.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-skjjd`
- confira o caminho na imagem, por exemplo no Dockerfile; uma linha de shell, com cd ou &&, precisa de sh -c antes
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Fatos principais

- 2026-12-24 12:27:11: container app: último término StartError, exit 128; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-24 12:24:18: condição Ready=False (ContainersNotReady)
- 2026-12-24 12:24:18: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 12:28:22: Pod/noprogram-595fddb85c-skjjd: BackOff 7x; última mensagem: Back-off restarting failed container app in pod noprogram-595fddb85c-skjjd_triagem-lab(1e32c925-fcf3-46a3-a434-9bd0bbcc064e)
- 2026-12-24 12:27:11: Pod/noprogram-595fddb85c-skjjd: Failed 6x; última mensagem: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 12:24:18
- Owner: Deployment/noprogram (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/noprogram-595fddb85c (revisão 1, criado em 2026-12-24 12:24:18, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, fim 2026-12-24 12:27:11 | cpu=10m, memory=8Mi | memory=32Mi |

- app, mensagem do último término: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 12:24:18 |  |
| Initialized | True |  | 2026-12-24 12:24:18 |  |
| Ready | False | ContainersNotReady | 2026-12-24 12:24:18 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 12:24:18 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 12:24:18 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 12:11:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 12:11:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 12:11:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 12:11:49 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-skjjd | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6krcc | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-66wch | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kc8t9 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-2hxzd | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-mmzz2 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 12:11:39 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 12:11:49 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 12:24:18 | Pod/noprogram-595fddb85c-skjjd | pod criado |
| 2026-12-24 12:24:18 | Pod/noprogram-595fddb85c-skjjd | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-skjjd to triagem-worker |
| 2026-12-24 12:24:18 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-skjjd |
| 2026-12-24 12:27:11 | container/app | execução anterior terminou: StartError, exit 128, fim 2026-12-24 12:27:11 |
| 2026-12-24 12:27:11 | Pod/noprogram-595fddb85c-skjjd | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (6x, primeiro em 2026-12-24 12:24:18) |
| 2026-12-24 12:27:11 | Pod/noprogram-595fddb85c-skjjd | [Normal] Created: Container created (6x, primeiro em 2026-12-24 12:24:18) |
| 2026-12-24 12:27:11 | Pod/noprogram-595fddb85c-skjjd | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, primeiro em 2026-12-24 12:24:18) |
| 2026-12-24 12:28:22 | Pod/noprogram-595fddb85c-skjjd | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-skjjd_triagem-lab(1e32c925-fcf3-46a3-a434-9bd0bbcc064e) (7x, primeiro em 2026-12-24 12:24:20) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
