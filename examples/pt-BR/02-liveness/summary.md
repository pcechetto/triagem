# Evidências: pod triagem-lab/liveness-7b94f5649c-bbbfs

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 13:46:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-16-gcd2e5a5-dirty
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-bbbfs`, resolvido como Pod triagem-lab/liveness-7b94f5649c-bbbfs
  - Pod triagem-lab/liveness-7b94f5649c-bbbfs existe

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-16 13:46:39: condição Ready=False (ContainersNotReady)
- 2026-12-16 13:46:39: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 13:46:39: Pod/liveness-7b94f5649c-bbbfs: Unhealthy 16x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 13:45:49: Pod/liveness-7b94f5649c-bbbfs: BackOff 10x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-bbbfs_triagem-lab(28687125-9bfe-43d3-8b22-d6a5b30c3eec)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 13:39:44
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-16 13:39:44, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 7 | Completed, exit 0, fim 2026-12-16 13:46:39 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 13:39:44 |  |
| Initialized | True |  | 2026-12-16 13:39:44 |  |
| Ready | False | ContainersNotReady | 2026-12-16 13:46:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 13:46:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 13:39:44 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 13:39:27 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 13:39:27 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 13:39:27 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 13:39:39 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 5.8 Gi | 74 Mi | 1.3% | 96 Mi | 1.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-bbbfs | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hwdf5 | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-hksx7 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-r96ld | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 13:39:29 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 13:39:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 13:39:44 | Pod/liveness-7b94f5649c-bbbfs | pod criado |
| 2026-12-16 13:39:44 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-bbbfs to triagem-worker |
| 2026-12-16 13:39:44 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 13:39:44 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-bbbfs |
| 2026-12-16 13:39:49 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.852s (4.852s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 13:41:54 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Created: Container created (6x, primeiro em 2026-12-16 13:39:49) |
| 2026-12-16 13:41:54 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Started: Container started (6x, primeiro em 2026-12-16 13:39:49) |
| 2026-12-16 13:42:04 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-16 13:39:59) |
| 2026-12-16 13:45:49 | Pod/liveness-7b94f5649c-bbbfs | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-bbbfs_triagem-lab(28687125-9bfe-43d3-8b22-d6a5b30c3eec) (10x, primeiro em 2026-12-16 13:40:29) |
| 2026-12-16 13:46:31 | container/web | execução anterior iniciou |
| 2026-12-16 13:46:31 | Pod/liveness-7b94f5649c-bbbfs | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-16 13:39:59) |
| 2026-12-16 13:46:39 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-16 13:46:39 |
| 2026-12-16 13:46:39 | Pod/liveness-7b94f5649c-bbbfs | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, primeiro em 2026-12-16 13:39:54) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-16T16:46:31.731459554Z 2026/12/16 16:46:31 [notice] 1#1: start worker processes
2026-12-16T16:46:31.731529021Z 2026/12/16 16:46:31 [notice] 1#1: start worker process 37
2026-12-16T16:46:31.731931822Z 2026/12/16 16:46:31 [notice] 1#1: start worker process 38
2026-12-16T16:46:31.731993871Z 2026/12/16 16:46:31 [notice] 1#1: start worker process 39
2026-12-16T16:46:31.731995580Z 2026/12/16 16:46:31 [notice] 1#1: start worker process 40
2026-12-16T16:46:34.462721776Z 2026/12/16 16:46:34 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.2:80"
2026-12-16T16:46:39.463044570Z 2026/12/16 16:46:39 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.2:80"
2026-12-16T16:46:39.463111329Z 10.244.1.1 - - [16/Dec/2026:16:46:39 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-16T16:46:39.469085592Z 2026/12/16 16:46:39 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-16T16:46:39.469821774Z 2026/12/16 16:46:39 [notice] 40#40: gracefully shutting down
2026-12-16T16:46:39.469834068Z 2026/12/16 16:46:39 [notice] 40#40: exiting
2026-12-16T16:46:39.469835443Z 2026/12/16 16:46:39 [notice] 40#40: exit
2026-12-16T16:46:39.469836485Z 2026/12/16 16:46:39 [notice] 37#37: gracefully shutting down
2026-12-16T16:46:39.469837360Z 2026/12/16 16:46:39 [notice] 37#37: exiting
2026-12-16T16:46:39.469838277Z 2026/12/16 16:46:39 [notice] 37#37: exit
2026-12-16T16:46:39.469931581Z 2026/12/16 16:46:39 [notice] 38#38: gracefully shutting down
2026-12-16T16:46:39.469938332Z 2026/12/16 16:46:39 [notice] 38#38: exiting
2026-12-16T16:46:39.470026385Z 2026/12/16 16:46:39 [notice] 39#39: gracefully shutting down
2026-12-16T16:46:39.470029427Z 2026/12/16 16:46:39 [notice] 38#38: exit
2026-12-16T16:46:39.470030344Z 2026/12/16 16:46:39 [notice] 39#39: exiting
2026-12-16T16:46:39.470110438Z 2026/12/16 16:46:39 [notice] 39#39: exit
2026-12-16T16:46:39.481310697Z 2026/12/16 16:46:39 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-16T16:46:39.481328074Z 2026/12/16 16:46:39 [notice] 1#1: worker process 40 exited with code 0
2026-12-16T16:46:39.484337688Z 2026/12/16 16:46:39 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-16T16:46:39.484345397Z 2026/12/16 16:46:39 [notice] 1#1: worker process 38 exited with code 0
2026-12-16T16:46:39.484346731Z 2026/12/16 16:46:39 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-16T16:46:39.485022322Z 2026/12/16 16:46:39 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-16T16:46:39.485026406Z 2026/12/16 16:46:39 [notice] 1#1: worker process 37 exited with code 0
2026-12-16T16:46:39.485027364Z 2026/12/16 16:46:39 [notice] 1#1: worker process 39 exited with code 0
2026-12-16T16:46:39.485096790Z 2026/12/16 16:46:39 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
