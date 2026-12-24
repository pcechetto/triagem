# Evidências: pod triagem-lab/startup-ccfb9f6d9-jl4c2

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 22:05:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.1
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-jl4c2`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-jl4c2
  - Pod triagem-lab/startup-ccfb9f6d9-jl4c2 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-jl4c2, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/10/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/10/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/11/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-jl4c2`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-jl4c2 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-23 22:01:25: condição Ready=False (ContainersNotReady)
- 2026-12-23 22:01:25: condição ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:04:07: Pod/startup-ccfb9f6d9-jl4c2: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-23 22:04:07: Pod/startup-ccfb9f6d9-jl4c2: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-jl4c2_triagem-lab(f8f8dbd8-f7df-48a3-9428-3bf81576f13f)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-23 22:01:25
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-23 22:01:25, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-23 22:05:43 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 22:01:25 |  |
| Initialized | True |  | 2026-12-23 22:01:25 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:01:25 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:01:25 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-23 22:01:25 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 22:01:08 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 22:01:08 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 22:01:08 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 22:01:20 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-jl4c2 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-8ngs8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-m7n5n | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-tqksz | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-d2v8b | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-d8gld | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-j5gkv | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 22:01:08 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-23 22:01:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 22:01:25 | Pod/startup-ccfb9f6d9-jl4c2 | pod criado |
| 2026-12-23 22:01:25 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-jl4c2 to triagem-worker |
| 2026-12-23 22:01:25 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-23 22:01:25 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-jl4c2 |
| 2026-12-23 22:01:40 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.047s (14.618s including waiting). Image size: 21832241 bytes. |
| 2026-12-23 22:04:00 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Created: Container created (6x, primeiro em 2026-12-23 22:01:40) |
| 2026-12-23 22:04:00 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Started: Container started (6x, primeiro em 2026-12-23 22:01:40) |
| 2026-12-23 22:04:00 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-23 22:01:46) |
| 2026-12-23 22:04:07 | Pod/startup-ccfb9f6d9-jl4c2 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, primeiro em 2026-12-23 22:01:40) |
| 2026-12-23 22:04:07 | Pod/startup-ccfb9f6d9-jl4c2 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-23 22:01:46) |
| 2026-12-23 22:04:07 | Pod/startup-ccfb9f6d9-jl4c2 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-jl4c2_triagem-lab(f8f8dbd8-f7df-48a3-9428-3bf81576f13f) (7x, primeiro em 2026-12-23 22:02:04) |
| 2026-12-23 22:05:37 | container/web | execução anterior iniciou |
| 2026-12-23 22:05:43 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-23 22:05:43 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4186 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4186 bytes).

````
2026-12-24T01:05:37.408377177Z 2026/12/24 01:05:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T01:05:37.408377927Z 2026/12/24 01:05:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T01:05:37.408378468Z 2026/12/24 01:05:37 [notice] 1#1: start worker processes
2026-12-24T01:05:37.408381593Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 37
2026-12-24T01:05:37.408808553Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 38
2026-12-24T01:05:37.408816928Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 39
2026-12-24T01:05:37.408818136Z 2026/12/24 01:05:37 [notice] 1#1: start worker process 40
2026-12-24T01:05:43.487607261Z 2026/12/24 01:05:43 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T01:05:43.487660303Z 2026/12/24 01:05:43 [notice] 37#37: gracefully shutting down
2026-12-24T01:05:43.487664844Z 2026/12/24 01:05:43 [notice] 39#39: gracefully shutting down
2026-12-24T01:05:43.487666136Z 2026/12/24 01:05:43 [notice] 37#37: exiting
2026-12-24T01:05:43.487666678Z 2026/12/24 01:05:43 [notice] 39#39: exiting
2026-12-24T01:05:43.487667219Z 2026/12/24 01:05:43 [notice] 38#38: gracefully shutting down
2026-12-24T01:05:43.487667761Z 2026/12/24 01:05:43 [notice] 38#38: exiting
2026-12-24T01:05:43.487668469Z 2026/12/24 01:05:43 [notice] 40#40: gracefully shutting down
2026-12-24T01:05:43.487669303Z 2026/12/24 01:05:43 [notice] 40#40: exiting
2026-12-24T01:05:43.487669803Z 2026/12/24 01:05:43 [notice] 38#38: exit
2026-12-24T01:05:43.487670344Z 2026/12/24 01:05:43 [notice] 37#37: exit
2026-12-24T01:05:43.487670844Z 2026/12/24 01:05:43 [notice] 39#39: exit
2026-12-24T01:05:43.487671344Z 2026/12/24 01:05:43 [notice] 40#40: exit
2026-12-24T01:05:43.493622445Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T01:05:43.493638486Z 2026/12/24 01:05:43 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T01:05:43.495715409Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T01:05:43.495721034Z 2026/12/24 01:05:43 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T01:05:43.497947249Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T01:05:43.497954457Z 2026/12/24 01:05:43 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T01:05:43.497965374Z 2026/12/24 01:05:43 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-24T01:05:43.498682001Z 2026/12/24 01:05:43 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T01:05:43.498686251Z 2026/12/24 01:05:43 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T01:05:43.498687668Z 2026/12/24 01:05:43 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
