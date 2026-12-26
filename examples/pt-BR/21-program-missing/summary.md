# Evidências: pod triagem-lab/noprogram-595fddb85c-l2dr6

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:38:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/noprogram-595fddb85c-l2dr6`, resolvido como Pod triagem-lab/noprogram-595fddb85c-l2dr6
  - Pod triagem-lab/noprogram-595fddb85c-l2dr6 existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `app` StartError, exit 128, fim 2026-12-26 15:37:29
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Failed 6x em Pod/noprogram-595fddb85c-l2dr6, último em 2026-12-26 15:37:29; BackOff 8x em Pod/noprogram-595fddb85c-l2dr6, último em 2026-12-26 15:38:39
- Log de `app`: vazio
- Log da execução anterior de `app`: vazio

### Fatos principais

- 2026-12-26 15:37:29: container app: último término StartError, exit 128; 5 restart(s)
- container app em waiting: CrashLoopBackOff
- 2026-12-26 15:34:26: condição Ready=False (ContainersNotReady)
- 2026-12-26 15:34:26: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:38:39: Pod/noprogram-595fddb85c-l2dr6: BackOff 8x; última mensagem: Back-off restarting failed container app in pod noprogram-595fddb85c-l2dr6_triagem-lab(2a556cef-ac41-4af8-b47d-daecc1d1c96f)
- 2026-12-26 15:37:29: Pod/noprogram-595fddb85c-l2dr6: Failed 6x; última mensagem: Error: failed to create containerd task: failed to create shim task: OCI runtime … o start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### ContainerNotStarting: Pod/noprogram-595fddb85c-l2dr6, container app

O container app não inicia: o programa "/app/server" não está no container: a imagem não o tem, ou um volume montado sobre o diretório dele o esconde.

Evidências:

- `evidence.json` `/pod/containers/0/state/reason`: `CrashLoopBackOff`
- `evidence.json` `/pod/containers/0/lastTermination/reason`: `StartError`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `128`
- `evidence.json` `/pod/containers/0/lastTermination/message`: `failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /…`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja o comando, os argumentos e os eventos recentes: `kubectl -n triagem-lab describe pod noprogram-595fddb85c-l2dr6`
- confira o caminho na imagem, por exemplo no Dockerfile; uma linha de shell, com cd ou &&, precisa de sh -c antes
- compare com a imagem das revisões anteriores: `kubectl -n triagem-lab rollout history deployment/noprogram`

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 15:34:26
- Owner: Deployment/noprogram (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/noprogram-595fddb85c (revisão 1, criado em 2026-12-26 15:34:26, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | StartError, exit 128, fim 2026-12-26 15:37:29 | cpu=10m, memory=8Mi | memory=32Mi |

- app, mensagem do último término: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory

### Configuração dos containers

- **app**: imagem `busybox:1.36` (digest `sha256:73aaf090f3d8`)
  - sem probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: log atual vazio; log anterior vazio

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:26 |  |
| Initialized | True |  | 2026-12-26 15:34:26 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:34:26 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:34:26 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 15:34:26 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:19 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-f7trb | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:34:26 | Pod/noprogram-595fddb85c-l2dr6 | pod criado |
| 2026-12-26 15:34:26 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Scheduled: Successfully assigned triagem-lab/noprogram-595fddb85c-l2dr6 to triagem-worker2 |
| 2026-12-26 15:34:26 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-26 15:34:26 | ReplicaSet/noprogram-595fddb85c | [Normal] SuccessfulCreate: Created pod: noprogram-595fddb85c-l2dr6 |
| 2026-12-26 15:34:36 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.006s (10.405s including waiting). Image size: 1906887 bytes. |
| 2026-12-26 15:37:29 | container/app | execução anterior terminou: StartError, exit 128, fim 2026-12-26 15:37:29 |
| 2026-12-26 15:37:29 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Created: Container created (6x, primeiro em 2026-12-26 15:34:36) |
| 2026-12-26 15:37:29 | Pod/noprogram-595fddb85c-l2dr6 | [Warning] Failed: Error: failed to create containerd task: failed to create shim task: OCI runtime create failed: runc create failed: unable to start container process: error during container init: exec: "/app/server": stat /app/server: no such file or directory (6x, primeiro em 2026-12-26 15:34:36) |
| 2026-12-26 15:37:29 | Pod/noprogram-595fddb85c-l2dr6 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 15:34:37) |
| 2026-12-26 15:38:39 | Pod/noprogram-595fddb85c-l2dr6 | [Warning] BackOff: Back-off restarting failed container app in pod noprogram-595fddb85c-l2dr6_triagem-lab(2a556cef-ac41-4af8-b47d-daecc1d1c96f) (8x, primeiro em 2026-12-26 15:34:38) |

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
