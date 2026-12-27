# Evidências: pod triagem-lab/startup-ccfb9f6d9-2v26k

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:14
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-2v26k`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-2v26k
  - Pod triagem-lab/startup-ccfb9f6d9-2v26k existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 7
- Último término: `web` Completed, exit 0, fim 2026-12-26 23:29:53
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 18x em Pod/startup-ccfb9f6d9-2v26k, último em 2026-12-26 23:25:35; BackOff 10x em Pod/startup-ccfb9f6d9-2v26k, último em 2026-12-26 23:29:06
- Log de `web`: 41 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 41 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 23:23:23: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:23:23: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:25:35: Pod/startup-ccfb9f6d9-2v26k: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-26 23:29:06: Pod/startup-ccfb9f6d9-2v26k: BackOff 10x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-2v26k_triagem-lab(8b833c1a-37f8-41c2-b3c1-40435a95b68f)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-2v26k, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/8/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/8/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `7`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-2v26k`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-2v26k -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 23:23:23
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-26 23:23:23, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 7 | Completed, exit 0, fim 2026-12-26 23:29:53 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:23 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:23:23 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:23:23 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 23:23:23 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:29:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:29:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:29:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:29:16 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 305m | 7.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 24 | 21.8% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-2v26k | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-6d85t | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7h82b | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-b2b9x | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-bdvxx | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-cqpwr | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-mh65h | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-tzdkv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-x7qs2 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-rstbb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-ght5p | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-vdc7r | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-nfltc | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/rollout-79b87db4b8-5kqvt | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-5vvv8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6fq77 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6g6pc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-blgq7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dtmdc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftld6 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-n8twb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-v65qp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-zbrlw | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/volume-585856555d-4kdf5 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 23:23:23 | Pod/startup-ccfb9f6d9-2v26k | pod criado |
| 2026-12-26 23:23:23 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-2v26k to triagem-worker2 |
| 2026-12-26 23:23:23 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 23:23:23 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-2v26k |
| 2026-12-26 23:23:37 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 986ms (13.692s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 23:25:29 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Created: Container created (6x, primeiro em 2026-12-26 23:23:37) |
| 2026-12-26 23:25:29 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Started: Container started (6x, primeiro em 2026-12-26 23:23:37) |
| 2026-12-26 23:25:35 | Pod/startup-ccfb9f6d9-2v26k | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, primeiro em 2026-12-26 23:23:38) |
| 2026-12-26 23:25:35 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-26 23:23:44) |
| 2026-12-26 23:28:55 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-26 23:29:06 | Pod/startup-ccfb9f6d9-2v26k | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-2v26k_triagem-lab(8b833c1a-37f8-41c2-b3c1-40435a95b68f) (10x, primeiro em 2026-12-26 23:24:02) |
| 2026-12-26 23:29:16 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (2x, primeiro em 2026-12-26 23:23:18) |
| 2026-12-26 23:29:47 | container/web | execução anterior iniciou |
| 2026-12-26 23:29:47 | Pod/startup-ccfb9f6d9-2v26k | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-26 23:23:44) |
| 2026-12-26 23:29:53 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 23:29:53 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3900 bytes).

### web, execução anterior (previous)

41 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3900 bytes).

````
2026-12-27T02:29:47.177025058Z 2026/12/27 02:29:47 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-27T02:29:47.177025558Z 2026/12/27 02:29:47 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-27T02:29:47.177026100Z 2026/12/27 02:29:47 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-27T02:29:47.177046223Z 2026/12/27 02:29:47 [notice] 1#1: start worker processes
2026-12-27T02:29:47.177082179Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 37
2026-12-27T02:29:47.177116218Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 38
2026-12-27T02:29:47.177192421Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 39
2026-12-27T02:29:47.177193213Z 2026/12/27 02:29:47 [notice] 1#1: start worker process 40
2026-12-27T02:29:53.429205469Z 2026/12/27 02:29:53 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-27T02:29:53.429220009Z 2026/12/27 02:29:53 [notice] 37#37: gracefully shutting down
2026-12-27T02:29:53.429221801Z 2026/12/27 02:29:53 [notice] 37#37: exiting
2026-12-27T02:29:53.429222676Z 2026/12/27 02:29:53 [notice] 37#37: exit
2026-12-27T02:29:53.429223426Z 2026/12/27 02:29:53 [notice] 38#38: gracefully shutting down
2026-12-27T02:29:53.429224218Z 2026/12/27 02:29:53 [notice] 38#38: exiting
2026-12-27T02:29:53.429225051Z 2026/12/27 02:29:53 [notice] 38#38: exit
2026-12-27T02:29:53.429232259Z 2026/12/27 02:29:53 [notice] 39#39: gracefully shutting down
2026-12-27T02:29:53.429233883Z 2026/12/27 02:29:53 [notice] 39#39: exiting
2026-12-27T02:29:53.429234633Z 2026/12/27 02:29:53 [notice] 39#39: exit
2026-12-27T02:29:53.429303129Z 2026/12/27 02:29:53 [notice] 40#40: gracefully shutting down
2026-12-27T02:29:53.429308212Z 2026/12/27 02:29:53 [notice] 40#40: exiting
2026-12-27T02:29:53.429359000Z 2026/12/27 02:29:53 [notice] 40#40: exit
2026-12-27T02:29:53.443726518Z 2026/12/27 02:29:53 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-27T02:29:53.443732934Z 2026/12/27 02:29:53 [notice] 1#1: worker process 39 exited with code 0
2026-12-27T02:29:53.443734017Z 2026/12/27 02:29:53 [notice] 1#1: worker process 40 exited with code 0
2026-12-27T02:29:53.443735601Z 2026/12/27 02:29:53 [notice] 1#1: signal 29 (SIGIO) received
2026-12-27T02:29:53.443736642Z 2026/12/27 02:29:53 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-27T02:29:53.446025187Z 2026/12/27 02:29:53 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-27T02:29:53.446032770Z 2026/12/27 02:29:53 [notice] 1#1: worker process 37 exited with code 0
2026-12-27T02:29:53.446034062Z 2026/12/27 02:29:53 [notice] 1#1: worker process 38 exited with code 0
2026-12-27T02:29:53.446043644Z 2026/12/27 02:29:53 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
