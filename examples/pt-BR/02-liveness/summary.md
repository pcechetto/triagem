# Evidências: pod triagem-lab/liveness-7b94f5649c-l4bsp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 22:21:16
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.8.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-l4bsp`, resolvido como Pod triagem-lab/liveness-7b94f5649c-l4bsp
  - Pod triagem-lab/liveness-7b94f5649c-l4bsp existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-l4bsp, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-l4bsp`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-l4bsp -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-21 22:20:04: condição Ready=False (ContainersNotReady)
- 2026-12-21 22:20:04: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:20:03: Pod/liveness-7b94f5649c-l4bsp: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-21 22:21:04: Pod/liveness-7b94f5649c-l4bsp: BackOff 5x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-l4bsp_triagem-lab(25e57615-6da5-482e-8b44-85a121411d4d)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-21 22:18:28
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-21 22:18:28, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-21 22:20:03 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:28 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:20:04 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:20:04 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 192 Mi | 3.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-l4bsp | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-49c5c | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7xqvc | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-7jpqp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-glc67 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/liveness-7b94f5649c-l4bsp | pod criado |
| 2026-12-21 22:18:28 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-l4bsp to triagem-worker |
| 2026-12-21 22:18:28 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-21 22:18:28 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-l4bsp |
| 2026-12-21 22:18:33 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.897s (4.897s including waiting). Image size: 21832241 bytes. |
| 2026-12-21 22:19:53 | container/web | execução anterior iniciou |
| 2026-12-21 22:19:53 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Created: Container created (6x, primeiro em 2026-12-21 22:18:33) |
| 2026-12-21 22:19:53 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Started: Container started (6x, primeiro em 2026-12-21 22:18:33) |
| 2026-12-21 22:19:53 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-21 22:18:43) |
| 2026-12-21 22:20:03 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-21 22:20:03 |
| 2026-12-21 22:20:03 | Pod/liveness-7b94f5649c-l4bsp | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-21 22:18:38) |
| 2026-12-21 22:20:03 | Pod/liveness-7b94f5649c-l4bsp | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-21 22:18:43) |
| 2026-12-21 22:21:04 | Pod/liveness-7b94f5649c-l4bsp | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-l4bsp_triagem-lab(25e57615-6da5-482e-8b44-85a121411d4d) (5x, primeiro em 2026-12-21 22:19:13) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-22T01:19:53.491343837Z 2026/12/22 01:19:53 [notice] 1#1: start worker processes
2026-12-22T01:19:53.491346085Z 2026/12/22 01:19:53 [notice] 1#1: start worker process 37
2026-12-22T01:19:53.491346668Z 2026/12/22 01:19:53 [notice] 1#1: start worker process 38
2026-12-22T01:19:53.491347126Z 2026/12/22 01:19:53 [notice] 1#1: start worker process 39
2026-12-22T01:19:53.491347625Z 2026/12/22 01:19:53 [notice] 1#1: start worker process 40
2026-12-22T01:19:58.366310026Z 2026/12/22 01:19:58 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-22T01:20:03.366199264Z 2026/12/22 01:20:03 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-22T01:20:03.366409563Z 10.244.3.1 - - [22/Dec/2026:01:20:03 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T01:20:03.377385912Z 2026/12/22 01:20:03 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T01:20:03.377421177Z 2026/12/22 01:20:03 [notice] 37#37: gracefully shutting down
2026-12-22T01:20:03.377433334Z 2026/12/22 01:20:03 [notice] 40#40: gracefully shutting down
2026-12-22T01:20:03.377435541Z 2026/12/22 01:20:03 [notice] 39#39: gracefully shutting down
2026-12-22T01:20:03.377438705Z 2026/12/22 01:20:03 [notice] 37#37: exiting
2026-12-22T01:20:03.377440579Z 2026/12/22 01:20:03 [notice] 40#40: exiting
2026-12-22T01:20:03.377442202Z 2026/12/22 01:20:03 [notice] 39#39: exiting
2026-12-22T01:20:03.377443909Z 2026/12/22 01:20:03 [notice] 39#39: exit
2026-12-22T01:20:03.377445491Z 2026/12/22 01:20:03 [notice] 37#37: exit
2026-12-22T01:20:03.377447157Z 2026/12/22 01:20:03 [notice] 40#40: exit
2026-12-22T01:20:03.377448739Z 2026/12/22 01:20:03 [notice] 38#38: gracefully shutting down
2026-12-22T01:20:03.377450321Z 2026/12/22 01:20:03 [notice] 38#38: exiting
2026-12-22T01:20:03.377451945Z 2026/12/22 01:20:03 [notice] 38#38: exit
2026-12-22T01:20:03.388782900Z 2026/12/22 01:20:03 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T01:20:03.388806632Z 2026/12/22 01:20:03 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T01:20:03.390405462Z 2026/12/22 01:20:03 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T01:20:03.390422949Z 2026/12/22 01:20:03 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T01:20:03.390428070Z 2026/12/22 01:20:03 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T01:20:03.390468123Z 2026/12/22 01:20:03 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T01:20:03.392484886Z 2026/12/22 01:20:03 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T01:20:03.392500416Z 2026/12/22 01:20:03 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T01:20:03.392601339Z 2026/12/22 01:20:03 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
