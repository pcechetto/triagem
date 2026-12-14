# Evidências: pod triagem-lab/liveness-7f5857cbdf-6qttw

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `triagem-lab/liveness-7f5857cbdf-6qttw`, resolvido como Pod triagem-lab/liveness-7f5857cbdf-6qttw
  - Pod triagem-lab/liveness-7f5857cbdf-6qttw existe

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/liveness (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7f5857cbdf (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 19 | Completed, exit 0, fim 2026-12-14 20:40:09 | cpu=20m, memory=16Mi | memory=64Mi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:39 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:40:10 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:40:10 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-14 20:00:39 |  |

## Nó do pod: triagem-worker2

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:36 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 6053288Ki | 74Mi | 1.3% | 96Mi | 1.6% |
| ephemeral-storage | 41954803712 | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

| Pod | Fase | Prontos | Restarts | Reason recente |
|---|---|---|---|---|
| triagem-lab/liveness-7f5857cbdf-6qttw | Running | 0/1 | 19 | Completed |
| triagem-lab/crashloop-79d86df4bc-8fk9z | Running | 0/1 | 12 | Error |
| kube-system/kindnet-l98ff | Running | 1/1 | 0 | - |
| kube-system/kube-proxy-dw49p | Running | 1/1 | 0 | - |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeHasSufficientMemory: Node triagem-worker2 status is now: NodeHasSufficientMemory (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeHasNoDiskPressure: Node triagem-worker2 status is now: NodeHasNoDiskPressure (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeHasSufficientPID: Node triagem-worker2 status is now: NodeHasSufficientPID (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeAllocatableEnforced: Updated Node Allocatable limit across pods |
| 2026-12-14 20:00:26 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-14 20:00:27 | Node/triagem-worker2 | [Normal] RegisteredNode: Node triagem-worker2 event: Registered Node triagem-worker2 in Controller |
| 2026-12-14 20:00:36 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-14 20:00:39 | Pod/liveness-7f5857cbdf-6qttw | pod criado |
| 2026-12-14 20:00:39 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7f5857cbdf-6qttw to triagem-worker2 |
| 2026-12-14 20:00:39 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-14 20:00:39 | ReplicaSet/liveness-7f5857cbdf | [Normal] SuccessfulCreate: Created pod: liveness-7f5857cbdf-6qttw |
| 2026-12-14 20:00:44 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.686s (4.687s including waiting). Image size: 21832241 bytes. |
| 2026-12-14 20:02:48 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Created: Container created (6x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:02:48 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Started: Container started (6x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:02:59 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-14 20:00:54) |
| 2026-12-14 20:07:29 | Pod/liveness-7f5857cbdf-6qttw | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, primeiro em 2026-12-14 20:00:49) |
| 2026-12-14 20:39:50 | Pod/liveness-7f5857cbdf-6qttw | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (18x, primeiro em 2026-12-14 20:00:54) |
| 2026-12-14 20:39:59 | container/web | execução anterior iniciou |
| 2026-12-14 20:40:09 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-14 20:40:09 |
| 2026-12-14 20:41:18 | Pod/liveness-7f5857cbdf-6qttw | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7f5857cbdf-6qttw_triagem-lab(5331fbe6-ef51-427d-9166-c7e2be71c3b3) (45x, primeiro em 2026-12-14 20:01:24) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Últimas 30 linhas. Completo em `bruto/logs/web.log` (4862 bytes).

````
2026-12-14T23:39:59.969203639Z 2026/12/14 23:39:59 [notice] 1#1: start worker process 39
2026-12-14T23:39:59.969239389Z 2026/12/14 23:39:59 [notice] 1#1: start worker process 40
2026-12-14T23:40:04.849173032Z 2026/12/14 23:40:04 [error] 37#37: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-14T23:40:04.849265532Z 10.244.1.1 - - [14/Dec/2026:23:40:04 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"
2026-12-14T23:40:09.849899412Z 2026/12/14 23:40:09 [error] 39#39: *2 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-14T23:40:09.849916828Z 10.244.1.1 - - [14/Dec/2026:23:40:09 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"
2026-12-14T23:40:09.858848094Z 2026/12/14 23:40:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-14T23:40:09.858895052Z 2026/12/14 23:40:09 [notice] 37#37: gracefully shutting down
2026-12-14T23:40:09.858897511Z 2026/12/14 23:40:09 [notice] 38#38: gracefully shutting down
2026-12-14T23:40:09.860443256Z 2026/12/14 23:40:09 [notice] 37#37: exiting
2026-12-14T23:40:09.860478840Z 2026/12/14 23:40:09 [notice] 38#38: exiting
2026-12-14T23:40:09.860481590Z 2026/12/14 23:40:09 [notice] 37#37: exit
2026-12-14T23:40:09.860482715Z 2026/12/14 23:40:09 [notice] 38#38: exit
2026-12-14T23:40:09.860484840Z 2026/12/14 23:40:09 [notice] 39#39: gracefully shutting down
2026-12-14T23:40:09.860486131Z 2026/12/14 23:40:09 [notice] 39#39: exiting
2026-12-14T23:40:09.860487090Z 2026/12/14 23:40:09 [notice] 39#39: exit
2026-12-14T23:40:09.860488048Z 2026/12/14 23:40:09 [notice] 40#40: gracefully shutting down
2026-12-14T23:40:09.860826505Z 2026/12/14 23:40:09 [notice] 40#40: exiting
2026-12-14T23:40:09.860848214Z 2026/12/14 23:40:09 [notice] 40#40: exit
2026-12-14T23:40:09.873156428Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-14T23:40:09.873204386Z 2026/12/14 23:40:09 [notice] 1#1: worker process 37 exited with code 0
2026-12-14T23:40:09.873265636Z 2026/12/14 23:40:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-14T23:40:09.873366303Z 2026/12/14 23:40:09 [notice] 1#1: signal 29 (SIGIO) received
2026-12-14T23:40:09.873373219Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-14T23:40:09.876062836Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-14T23:40:09.876087878Z 2026/12/14 23:40:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-14T23:40:09.876150294Z 2026/12/14 23:40:09 [notice] 1#1: signal 29 (SIGIO) received
2026-12-14T23:40:09.878320663Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-14T23:40:09.878335163Z 2026/12/14 23:40:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-14T23:40:09.878484246Z 2026/12/14 23:40:09 [notice] 1#1: exit
````

### web, execução anterior (previous)

Últimas 30 linhas. Completo em `bruto/logs/web.previous.log` (4862 bytes).

````
2026-12-14T23:39:59.969203639Z 2026/12/14 23:39:59 [notice] 1#1: start worker process 39
2026-12-14T23:39:59.969239389Z 2026/12/14 23:39:59 [notice] 1#1: start worker process 40
2026-12-14T23:40:04.849173032Z 2026/12/14 23:40:04 [error] 37#37: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-14T23:40:04.849265532Z 10.244.1.1 - - [14/Dec/2026:23:40:04 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"
2026-12-14T23:40:09.849899412Z 2026/12/14 23:40:09 [error] 39#39: *2 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-14T23:40:09.849916828Z 10.244.1.1 - - [14/Dec/2026:23:40:09 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"
2026-12-14T23:40:09.858848094Z 2026/12/14 23:40:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-14T23:40:09.858895052Z 2026/12/14 23:40:09 [notice] 37#37: gracefully shutting down
2026-12-14T23:40:09.858897511Z 2026/12/14 23:40:09 [notice] 38#38: gracefully shutting down
2026-12-14T23:40:09.860443256Z 2026/12/14 23:40:09 [notice] 37#37: exiting
2026-12-14T23:40:09.860478840Z 2026/12/14 23:40:09 [notice] 38#38: exiting
2026-12-14T23:40:09.860481590Z 2026/12/14 23:40:09 [notice] 37#37: exit
2026-12-14T23:40:09.860482715Z 2026/12/14 23:40:09 [notice] 38#38: exit
2026-12-14T23:40:09.860484840Z 2026/12/14 23:40:09 [notice] 39#39: gracefully shutting down
2026-12-14T23:40:09.860486131Z 2026/12/14 23:40:09 [notice] 39#39: exiting
2026-12-14T23:40:09.860487090Z 2026/12/14 23:40:09 [notice] 39#39: exit
2026-12-14T23:40:09.860488048Z 2026/12/14 23:40:09 [notice] 40#40: gracefully shutting down
2026-12-14T23:40:09.860826505Z 2026/12/14 23:40:09 [notice] 40#40: exiting
2026-12-14T23:40:09.860848214Z 2026/12/14 23:40:09 [notice] 40#40: exit
2026-12-14T23:40:09.873156428Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-14T23:40:09.873204386Z 2026/12/14 23:40:09 [notice] 1#1: worker process 37 exited with code 0
2026-12-14T23:40:09.873265636Z 2026/12/14 23:40:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-14T23:40:09.873366303Z 2026/12/14 23:40:09 [notice] 1#1: signal 29 (SIGIO) received
2026-12-14T23:40:09.873373219Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-14T23:40:09.876062836Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-14T23:40:09.876087878Z 2026/12/14 23:40:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-14T23:40:09.876150294Z 2026/12/14 23:40:09 [notice] 1#1: signal 29 (SIGIO) received
2026-12-14T23:40:09.878320663Z 2026/12/14 23:40:09 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-14T23:40:09.878335163Z 2026/12/14 23:40:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-14T23:40:09.878484246Z 2026/12/14 23:40:09 [notice] 1#1: exit
````

## Lacunas da coleta

- métricas de Pod/liveness-7f5857cbdf-6qttw: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
- métricas de Node/triagem-worker2: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
