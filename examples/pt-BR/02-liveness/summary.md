# Evidências: pod triagem-lab/liveness-7b94f5649c-n6qj4

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 15:12:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.2
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-n6qj4`, resolvido como Pod triagem-lab/liveness-7b94f5649c-n6qj4
  - Pod triagem-lab/liveness-7b94f5649c-n6qj4 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-n6qj4, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/11/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/11/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-n6qj4`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-n6qj4 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-18 15:12:33: condição Ready=False (ContainersNotReady)
- 2026-12-18 15:12:33: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 15:12:32: Pod/liveness-7b94f5649c-n6qj4: Unhealthy 14x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-18 15:12:33: Pod/liveness-7b94f5649c-n6qj4: BackOff 9x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-n6qj4_triagem-lab(46ec1753-b504-49ef-b64d-bdd0f16440e2)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-18 15:08:42
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-18 15:08:42, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-18 15:12:32 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 15:08:42 |  |
| Initialized | True |  | 2026-12-18 15:08:42 |  |
| Ready | False | ContainersNotReady | 2026-12-18 15:12:33 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 15:12:33 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-18 15:08:42 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 15:07:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 15:07:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 15:07:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 15:08:07 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-n6qj4 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hzr5p | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-k2b2k | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-dvs4j | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 15:07:55 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-18 15:07:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 15:08:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 15:08:42 | Pod/liveness-7b94f5649c-n6qj4 | pod criado |
| 2026-12-18 15:08:42 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-n6qj4 to triagem-worker2 |
| 2026-12-18 15:08:42 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-18 15:08:42 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-n6qj4 |
| 2026-12-18 15:08:52 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.639s (9.25s including waiting). Image size: 21832241 bytes. |
| 2026-12-18 15:10:47 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Created: Container created (6x, primeiro em 2026-12-18 15:08:52) |
| 2026-12-18 15:10:47 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Started: Container started (6x, primeiro em 2026-12-18 15:08:52) |
| 2026-12-18 15:10:47 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-18 15:09:02) |
| 2026-12-18 15:10:57 | Pod/liveness-7b94f5649c-n6qj4 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-18 15:09:02) |
| 2026-12-18 15:12:22 | container/web | execução anterior iniciou |
| 2026-12-18 15:12:32 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-18 15:12:32 |
| 2026-12-18 15:12:32 | Pod/liveness-7b94f5649c-n6qj4 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, primeiro em 2026-12-18 15:08:57) |
| 2026-12-18 15:12:33 | Pod/liveness-7b94f5649c-n6qj4 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-n6qj4_triagem-lab(46ec1753-b504-49ef-b64d-bdd0f16440e2) (9x, primeiro em 2026-12-18 15:09:32) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-18T18:12:22.682531974Z 2026/12/18 18:12:22 [notice] 1#1: start worker processes
2026-12-18T18:12:22.682554553Z 2026/12/18 18:12:22 [notice] 1#1: start worker process 37
2026-12-18T18:12:22.682593171Z 2026/12/18 18:12:22 [notice] 1#1: start worker process 38
2026-12-18T18:12:22.682716065Z 2026/12/18 18:12:22 [notice] 1#1: start worker process 39
2026-12-18T18:12:22.682717439Z 2026/12/18 18:12:22 [notice] 1#1: start worker process 40
2026-12-18T18:12:27.725470247Z 2026/12/18 18:12:27 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-18T18:12:32.726648654Z 2026/12/18 18:12:32 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-18T18:12:32.726735890Z 10.244.3.1 - - [18/Dec/2026:18:12:32 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-18T18:12:32.737396895Z 2026/12/18 18:12:32 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-18T18:12:32.737433056Z 2026/12/18 18:12:32 [notice] 37#37: gracefully shutting down
2026-12-18T18:12:32.737434930Z 2026/12/18 18:12:32 [notice] 38#38: gracefully shutting down
2026-12-18T18:12:32.737436597Z 2026/12/18 18:12:32 [notice] 39#39: gracefully shutting down
2026-12-18T18:12:32.737438846Z 2026/12/18 18:12:32 [notice] 38#38: exiting
2026-12-18T18:12:32.737439888Z 2026/12/18 18:12:32 [notice] 37#37: exiting
2026-12-18T18:12:32.737441138Z 2026/12/18 18:12:32 [notice] 39#39: exiting
2026-12-18T18:12:32.737442179Z 2026/12/18 18:12:32 [notice] 39#39: exit
2026-12-18T18:12:32.737443221Z 2026/12/18 18:12:32 [notice] 38#38: exit
2026-12-18T18:12:32.737444304Z 2026/12/18 18:12:32 [notice] 37#37: exit
2026-12-18T18:12:32.737579115Z 2026/12/18 18:12:32 [notice] 40#40: gracefully shutting down
2026-12-18T18:12:32.737663435Z 2026/12/18 18:12:32 [notice] 40#40: exiting
2026-12-18T18:12:32.737824158Z 2026/12/18 18:12:32 [notice] 40#40: exit
2026-12-18T18:12:32.748564983Z 2026/12/18 18:12:32 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-18T18:12:32.748584980Z 2026/12/18 18:12:32 [notice] 1#1: worker process 38 exited with code 0
2026-12-18T18:12:32.752428226Z 2026/12/18 18:12:32 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-18T18:12:32.752449181Z 2026/12/18 18:12:32 [notice] 1#1: worker process 39 exited with code 0
2026-12-18T18:12:32.752504714Z 2026/12/18 18:12:32 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-18T18:12:32.753067038Z 2026/12/18 18:12:32 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-18T18:12:32.753079411Z 2026/12/18 18:12:32 [notice] 1#1: worker process 37 exited with code 0
2026-12-18T18:12:32.753081661Z 2026/12/18 18:12:32 [notice] 1#1: worker process 40 exited with code 0
2026-12-18T18:12:32.753083369Z 2026/12/18 18:12:32 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
