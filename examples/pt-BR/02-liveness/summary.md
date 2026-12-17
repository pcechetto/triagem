# Evidências: pod triagem-lab/liveness-7b94f5649c-t2xnb

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 21:17:43
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.4.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-t2xnb`, resolvido como Pod triagem-lab/liveness-7b94f5649c-t2xnb
  - Pod triagem-lab/liveness-7b94f5649c-t2xnb existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-t2xnb, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/12/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/12/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-t2xnb`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-t2xnb -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-16 21:17:08: condição Ready=False (ContainersNotReady)
- 2026-12-16 21:17:08: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 21:17:07: Pod/liveness-7b94f5649c-t2xnb: Unhealthy 14x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 21:17:08: Pod/liveness-7b94f5649c-t2xnb: BackOff 8x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-t2xnb_triagem-lab(12a56ce3-07d0-44ba-9e47-131645247f08)
- 2026-12-16 21:12:50: Pod/liveness-7b94f5649c-t2xnb: FailedScheduling 1x; última mensagem: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 21:12:50
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-16 21:12:50, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-16 21:17:07 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 21:12:58 |  |
| Initialized | True |  | 2026-12-16 21:12:57 |  |
| Ready | False | ContainersNotReady | 2026-12-16 21:17:08 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 21:17:08 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 21:12:57 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 21:12:46 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 21:12:46 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 21:12:46 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 21:12:57 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-t2xnb | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c6jt6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7wngw | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-t5jjz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nr9pn | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-hpl48 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 21:12:45 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 21:12:47 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 21:12:50 | Pod/liveness-7b94f5649c-t2xnb | pod criado |
| 2026-12-16 21:12:50 | Pod/liveness-7b94f5649c-t2xnb | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:50 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-t2xnb |
| 2026-12-16 21:12:57 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-t2xnb to triagem-worker |
| 2026-12-16 21:12:57 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 21:12:58 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 21:13:06 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.427s (8.074s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 21:15:17 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Created: Container created (6x, primeiro em 2026-12-16 21:13:06) |
| 2026-12-16 21:15:17 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Started: Container started (6x, primeiro em 2026-12-16 21:13:06) |
| 2026-12-16 21:15:17 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 21:13:17) |
| 2026-12-16 21:15:27 | Pod/liveness-7b94f5649c-t2xnb | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-16 21:13:17) |
| 2026-12-16 21:16:55 | container/web | execução anterior iniciou |
| 2026-12-16 21:17:07 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-16 21:17:07 |
| 2026-12-16 21:17:07 | Pod/liveness-7b94f5649c-t2xnb | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, primeiro em 2026-12-16 21:13:12) |
| 2026-12-16 21:17:08 | Pod/liveness-7b94f5649c-t2xnb | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-t2xnb_triagem-lab(12a56ce3-07d0-44ba-9e47-131645247f08) (8x, primeiro em 2026-12-16 21:13:48) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4692 bytes).

### web, execução anterior (previous)

45 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4692 bytes).

````
2026-12-17T00:16:56.001015992Z 2026/12/17 00:16:55 [notice] 1#1: start worker processes
2026-12-17T00:16:56.001078325Z 2026/12/17 00:16:55 [notice] 1#1: start worker process 37
2026-12-17T00:16:56.001123907Z 2026/12/17 00:16:55 [notice] 1#1: start worker process 38
2026-12-17T00:16:56.001341696Z 2026/12/17 00:16:55 [notice] 1#1: start worker process 39
2026-12-17T00:16:56.001429736Z 2026/12/17 00:16:55 [notice] 1#1: start worker process 40
2026-12-17T00:17:02.937991931Z 2026/12/17 00:17:02 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.3:80"
2026-12-17T00:17:07.937447100Z 2026/12/17 00:17:07 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.3:80"
2026-12-17T00:17:07.938178632Z 10.244.2.1 - - [17/Dec/2026:00:17:07 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-17T00:17:07.953296378Z 2026/12/17 00:17:07 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-17T00:17:07.953341419Z 2026/12/17 00:17:07 [notice] 37#37: gracefully shutting down
2026-12-17T00:17:07.953344544Z 2026/12/17 00:17:07 [notice] 37#37: exiting
2026-12-17T00:17:07.953345669Z 2026/12/17 00:17:07 [notice] 38#38: gracefully shutting down
2026-12-17T00:17:07.953346669Z 2026/12/17 00:17:07 [notice] 39#39: gracefully shutting down
2026-12-17T00:17:07.953347752Z 2026/12/17 00:17:07 [notice] 38#38: exiting
2026-12-17T00:17:07.953348877Z 2026/12/17 00:17:07 [notice] 39#39: exiting
2026-12-17T00:17:07.953349669Z 2026/12/17 00:17:07 [notice] 37#37: exit
2026-12-17T00:17:07.953350502Z 2026/12/17 00:17:07 [notice] 38#38: exit
2026-12-17T00:17:07.953352168Z 2026/12/17 00:17:07 [notice] 39#39: exit
2026-12-17T00:17:07.953353043Z 2026/12/17 00:17:07 [notice] 40#40: gracefully shutting down
2026-12-17T00:17:07.953353835Z 2026/12/17 00:17:07 [notice] 40#40: exiting
2026-12-17T00:17:07.953354668Z 2026/12/17 00:17:07 [notice] 40#40: exit
2026-12-17T00:17:07.964607594Z 2026/12/17 00:17:07 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-17T00:17:07.964629968Z 2026/12/17 00:17:07 [notice] 1#1: worker process 37 exited with code 0
2026-12-17T00:17:07.964634718Z 2026/12/17 00:17:07 [notice] 1#1: worker process 39 exited with code 0
2026-12-17T00:17:07.964660426Z 2026/12/17 00:17:07 [notice] 1#1: signal 29 (SIGIO) received
2026-12-17T00:17:07.964662218Z 2026/12/17 00:17:07 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-17T00:17:07.966609107Z 2026/12/17 00:17:07 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-17T00:17:07.966613524Z 2026/12/17 00:17:07 [notice] 1#1: worker process 40 exited with code 0
2026-12-17T00:17:07.966616732Z 2026/12/17 00:17:07 [notice] 1#1: worker process 38 exited with code 0
2026-12-17T00:17:07.966719564Z 2026/12/17 00:17:07 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
