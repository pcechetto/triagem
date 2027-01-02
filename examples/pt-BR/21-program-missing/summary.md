# Evidências: pod triagem-lab/noprogram-595fddb85c-qkd54

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:43:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/noprogram-595fddb85c-qkd54`, resolvido como Pod triagem-lab/noprogram-595fddb85c-qkd54
  - Pod triagem-lab/noprogram-595fddb85c-qkd54 existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` StartError, exit 128, fim 2027-01-01 22:41:58
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Failed 6x em Pod/noprogram-595fddb85c-qkd54, último em 2027-01-01 22:41:58; BackOff 8x em Pod/noprogram-595fddb85c-qkd54, último em 2027-01-01 22:43:07
- Log de `app`: vazio
- Log da execução anterior de `app`: vazio

### Fatos principais

- 2027-01-01 22:41:58: container app: último término StartError, exit 128; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2027-01-01 22:38:40: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:38:40: condição ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:43:07: Pod/noprogram-595fddb85c-qkd54: BackOff 8x; última mensagem: Back-off restarting failed container app in pod noprogram-595fddb85c-qkd54_triagem-lab(540c5fa2-07cc-45e8-976b-06137a867191)
- 2027-01-01 22:41:58: Pod/noprogram-595fddb85c-qkd54: Failed 6x; última mensagem: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerNotStarting: Pod/noprogram-595fddb85c-qkd54, container app

O container app não inicia: o programa "/app/server" não está no container: a imagem não o tem, ou um volume montado sobre o diretório dele o esconde.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-qkd54`
- confira o caminho na imagem, por exemplo no Dockerfile; uma linha de shell, com cd ou &&, precisa de sh -c antes
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2027-01-01 22:38:40
- Owner: Deployment/noprogram (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/noprogram-595fddb85c (revisão 1, criado em 2027-01-01 22:38:40, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, fim 2027-01-01 22:41:58 | cpu=10m, memory=8Mi | memory=32Mi |

- app, mensagem do último término: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:40 |  |
| Initialized | True |  | 2027-01-01 22:38:40 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:40 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:40 | containers with unready status: [app] |
| PodScheduled | True |  | 2027-01-01 22:38:40 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 315m | 7.9% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-qkd54 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-7bn9d | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7crb8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7wnw6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7xsn7 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-gvbxp | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kcgbf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-w7pgf | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-926br | Running | 1/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-2qqpf | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nwr2p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-fjxpq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-jlmk4 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-d2g65 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-442xf | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6dbnq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bzrtm | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cflcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kn5mc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-qjrwq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xl6k4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zf66v | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-gfcfn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-6mvzp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2027-01-01 22:38:40 | Pod/noprogram-595fddb85c-qkd54 | pod criado |
| 2027-01-01 22:38:40 | Pod/noprogram-595fddb85c-qkd54 | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-qkd54 to triagem-worker2 |
| 2027-01-01 22:38:40 | Pod/noprogram-595fddb85c-qkd54 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2027-01-01 22:38:40 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-qkd54 |
| 2027-01-01 22:38:54 | Pod/noprogram-595fddb85c-qkd54 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.016s (13.661s including waiting). Image size: 1906887 bytes. |
| 2027-01-01 22:41:58 | container/app | execução anterior terminou: StartError, exit 128, fim 2027-01-01 22:41:58 |
| 2027-01-01 22:41:58 | Pod/noprogram-595fddb85c-qkd54 | [Normal] Created: Container created (6x, primeiro em 2027-01-01 22:38:54) |
| 2027-01-01 22:41:58 | Pod/noprogram-595fddb85c-qkd54 | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, primeiro em 2027-01-01 22:38:54) |
| 2027-01-01 22:41:58 | Pod/noprogram-595fddb85c-qkd54 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2027-01-01 22:38:54) |
| 2027-01-01 22:43:07 | Pod/noprogram-595fddb85c-qkd54 | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-qkd54_triagem-lab(540c5fa2-07cc-45e8-976b-06137a867191) (8x, primeiro em 2027-01-01 22:38:55) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
