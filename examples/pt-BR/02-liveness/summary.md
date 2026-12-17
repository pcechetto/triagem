# Evidências: pod triagem-lab/liveness-7b94f5649c-v6xd9

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 18:35:39
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.3.0-1-g09a384e-dirty
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-v6xd9`, resolvido como Pod triagem-lab/liveness-7b94f5649c-v6xd9
  - Pod triagem-lab/liveness-7b94f5649c-v6xd9 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-v6xd9, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/13/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/13/count`: `16`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `7`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-v6xd9`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-v6xd9 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-16 18:35:04: condição Ready=False (ContainersNotReady)
- 2026-12-16 18:35:04: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 18:35:03: Pod/liveness-7b94f5649c-v6xd9: Unhealthy 16x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 18:34:16: Pod/liveness-7b94f5649c-v6xd9: BackOff 10x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-v6xd9_triagem-lab(4d65a804-e160-4dd7-bab6-2560c41c7d60)
- 2026-12-16 18:28:04: Pod/liveness-7b94f5649c-v6xd9: FailedScheduling 1x; última mensagem: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 18:28:04
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-16 18:28:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 7 | Completed, exit 0, fim 2026-12-16 18:35:03 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 18:28:13 |  |
| Initialized | True |  | 2026-12-16 18:28:12 |  |
| Ready | False | ContainersNotReady | 2026-12-16 18:35:04 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 18:35:04 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 18:28:12 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 18:28:01 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 18:28:01 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 18:28:01 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 18:28:12 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 114 Mi | 1.9% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-v6xd9 | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-7dgvw | Running | 0/1 | 6 | Error | 8 Mi |
| kube-system/kindnet-swfqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-k4skp | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-xh6j5 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 18:28:00 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 18:28:02 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 18:28:04 | Pod/liveness-7b94f5649c-v6xd9 | pod criado |
| 2026-12-16 18:28:04 | Pod/liveness-7b94f5649c-v6xd9 | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 18:28:04 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-v6xd9 |
| 2026-12-16 18:28:12 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-v6xd9 to triagem-worker |
| 2026-12-16 18:28:12 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 18:28:13 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 18:28:18 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.778s (4.778s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 18:30:16 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Created: Container created (6x, primeiro em 2026-12-16 18:28:18) |
| 2026-12-16 18:30:16 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Started: Container started (6x, primeiro em 2026-12-16 18:28:18) |
| 2026-12-16 18:30:28 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-16 18:28:28) |
| 2026-12-16 18:34:16 | Pod/liveness-7b94f5649c-v6xd9 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-v6xd9_triagem-lab(4d65a804-e160-4dd7-bab6-2560c41c7d60) (10x, primeiro em 2026-12-16 18:28:58) |
| 2026-12-16 18:34:55 | container/web | execução anterior iniciou |
| 2026-12-16 18:34:55 | Pod/liveness-7b94f5649c-v6xd9 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-16 18:28:28) |
| 2026-12-16 18:35:03 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-16 18:35:03 |
| 2026-12-16 18:35:03 | Pod/liveness-7b94f5649c-v6xd9 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, primeiro em 2026-12-16 18:28:23) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-16T21:34:55.940917220Z 2026/12/16 21:34:55 [notice] 1#1: start worker processes
2026-12-16T21:34:55.941024012Z 2026/12/16 21:34:55 [notice] 1#1: start worker process 37
2026-12-16T21:34:55.941026346Z 2026/12/16 21:34:55 [notice] 1#1: start worker process 38
2026-12-16T21:34:55.941101096Z 2026/12/16 21:34:55 [notice] 1#1: start worker process 39
2026-12-16T21:34:55.941410807Z 2026/12/16 21:34:55 [notice] 1#1: start worker process 40
2026-12-16T21:34:58.168445467Z 2026/12/16 21:34:58 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.3:80"
2026-12-16T21:35:03.169056575Z 2026/12/16 21:35:03 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.3:80"
2026-12-16T21:35:03.169066658Z 10.244.1.1 - - [16/Dec/2026:21:35:03 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-16T21:35:03.180535821Z 2026/12/16 21:35:03 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-16T21:35:03.180583821Z 2026/12/16 21:35:03 [notice] 37#37: gracefully shutting down
2026-12-16T21:35:03.180593488Z 2026/12/16 21:35:03 [notice] 37#37: exiting
2026-12-16T21:35:03.180676114Z 2026/12/16 21:35:03 [notice] 38#38: gracefully shutting down
2026-12-16T21:35:03.180688697Z 2026/12/16 21:35:03 [notice] 38#38: exiting
2026-12-16T21:35:03.180691364Z 2026/12/16 21:35:03 [notice] 37#37: exit
2026-12-16T21:35:03.180693405Z 2026/12/16 21:35:03 [notice] 38#38: exit
2026-12-16T21:35:03.180695530Z 2026/12/16 21:35:03 [notice] 40#40: gracefully shutting down
2026-12-16T21:35:03.180697405Z 2026/12/16 21:35:03 [notice] 40#40: exiting
2026-12-16T21:35:03.180698989Z 2026/12/16 21:35:03 [notice] 39#39: gracefully shutting down
2026-12-16T21:35:03.180700530Z 2026/12/16 21:35:03 [notice] 39#39: exiting
2026-12-16T21:35:03.180702155Z 2026/12/16 21:35:03 [notice] 40#40: exit
2026-12-16T21:35:03.180703989Z 2026/12/16 21:35:03 [notice] 39#39: exit
2026-12-16T21:35:03.191537564Z 2026/12/16 21:35:03 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-16T21:35:03.191569856Z 2026/12/16 21:35:03 [notice] 1#1: worker process 38 exited with code 0
2026-12-16T21:35:03.191651690Z 2026/12/16 21:35:03 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-16T21:35:03.191654315Z 2026/12/16 21:35:03 [notice] 1#1: worker process 39 exited with code 0
2026-12-16T21:35:03.191656273Z 2026/12/16 21:35:03 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-16T21:35:03.193199575Z 2026/12/16 21:35:03 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-16T21:35:03.193213659Z 2026/12/16 21:35:03 [notice] 1#1: worker process 37 exited with code 0
2026-12-16T21:35:03.193271618Z 2026/12/16 21:35:03 [notice] 1#1: worker process 40 exited with code 0
2026-12-16T21:35:03.193434119Z 2026/12/16 21:35:03 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
