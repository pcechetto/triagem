# Evidências: pod triagem-lab/liveness-7b94f5649c-xf6fc

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 23:05:10
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-xf6fc`, resolvido como Pod triagem-lab/liveness-7b94f5649c-xf6fc
  - Pod triagem-lab/liveness-7b94f5649c-xf6fc existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-xf6fc, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-xf6fc`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-xf6fc -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-16 23:04:41: condição Ready=False (ContainersNotReady)
- 2026-12-16 23:04:41: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 23:04:41: Pod/liveness-7b94f5649c-xf6fc: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 23:04:41: Pod/liveness-7b94f5649c-xf6fc: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-xf6fc_triagem-lab(1075577d-1efd-455a-96aa-1453a35d4ad4)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-16 23:02:15
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-16 23:02:15, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-16 23:04:41 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 23:02:16 |  |
| Initialized | True |  | 2026-12-16 23:02:15 |  |
| Ready | False | ContainersNotReady | 2026-12-16 23:04:41 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 23:04:41 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 23:02:15 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 23:01:58 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 23:01:58 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 23:01:58 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 23:02:11 | kubelet is posting ready status |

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
| triagem-lab/crashloop-7c6cd645cc-784rw | Running | 1/1 | 5 | Error | 8 Mi |
| triagem-lab/liveness-7b94f5649c-xf6fc | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-p5cz4 | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-2nxrz | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 23:02:01 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-16 23:02:11 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-16 23:02:15 | Pod/liveness-7b94f5649c-xf6fc | pod criado |
| 2026-12-16 23:02:15 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-xf6fc to triagem-worker2 |
| 2026-12-16 23:02:15 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-xf6fc |
| 2026-12-16 23:02:16 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 23:02:20 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.521s (4.521s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 23:04:31 | container/web | execução anterior iniciou |
| 2026-12-16 23:04:31 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Created: Container created (6x, primeiro em 2026-12-16 23:02:20) |
| 2026-12-16 23:04:31 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Started: Container started (6x, primeiro em 2026-12-16 23:02:20) |
| 2026-12-16 23:04:31 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 23:02:31) |
| 2026-12-16 23:04:41 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-16 23:04:41 |
| 2026-12-16 23:04:41 | Pod/liveness-7b94f5649c-xf6fc | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-16 23:02:26) |
| 2026-12-16 23:04:41 | Pod/liveness-7b94f5649c-xf6fc | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-16 23:02:31) |
| 2026-12-16 23:04:41 | Pod/liveness-7b94f5649c-xf6fc | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-xf6fc_triagem-lab(1075577d-1efd-455a-96aa-1453a35d4ad4) (6x, primeiro em 2026-12-16 23:03:01) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4692 bytes).

### web, execução anterior (previous)

45 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4692 bytes).

````
2026-12-17T02:04:31.379812354Z 2026/12/17 02:04:31 [notice] 1#1: start worker processes
2026-12-17T02:04:31.379853989Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 38
2026-12-17T02:04:31.379974104Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 39
2026-12-17T02:04:31.379998443Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 40
2026-12-17T02:04:31.380117057Z 2026/12/17 02:04:31 [notice] 1#1: start worker process 41
2026-12-17T02:04:36.111108168Z 2026/12/17 02:04:36 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T02:04:41.111787587Z 2026/12/17 02:04:41 [error] 40#40: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T02:04:41.111960878Z 10.244.2.1 - - [17/Dec/2026:02:04:41 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-17T02:04:41.123145045Z 2026/12/17 02:04:41 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-17T02:04:41.123605988Z 2026/12/17 02:04:41 [notice] 38#38: gracefully shutting down
2026-12-17T02:04:41.123609697Z 2026/12/17 02:04:41 [notice] 39#39: gracefully shutting down
2026-12-17T02:04:41.124467110Z 2026/12/17 02:04:41 [notice] 38#38: exiting
2026-12-17T02:04:41.124480905Z 2026/12/17 02:04:41 [notice] 40#40: gracefully shutting down
2026-12-17T02:04:41.124483364Z 2026/12/17 02:04:41 [notice] 39#39: exiting
2026-12-17T02:04:41.124485072Z 2026/12/17 02:04:41 [notice] 41#41: gracefully shutting down
2026-12-17T02:04:41.124486823Z 2026/12/17 02:04:41 [notice] 40#40: exiting
2026-12-17T02:04:41.124488115Z 2026/12/17 02:04:41 [notice] 41#41: exiting
2026-12-17T02:04:41.124489574Z 2026/12/17 02:04:41 [notice] 38#38: exit
2026-12-17T02:04:41.124490866Z 2026/12/17 02:04:41 [notice] 39#39: exit
2026-12-17T02:04:41.124492116Z 2026/12/17 02:04:41 [notice] 40#40: exit
2026-12-17T02:04:41.124493366Z 2026/12/17 02:04:41 [notice] 41#41: exit
2026-12-17T02:04:41.136033242Z 2026/12/17 02:04:41 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-17T02:04:41.136043495Z 2026/12/17 02:04:41 [notice] 1#1: worker process 38 exited with code 0
2026-12-17T02:04:41.136049163Z 2026/12/17 02:04:41 [notice] 1#1: worker process 39 exited with code 0
2026-12-17T02:04:41.136050455Z 2026/12/17 02:04:41 [notice] 1#1: worker process 41 exited with code 0
2026-12-17T02:04:41.136123847Z 2026/12/17 02:04:41 [notice] 1#1: signal 29 (SIGIO) received
2026-12-17T02:04:41.136126598Z 2026/12/17 02:04:41 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-17T02:04:41.137845591Z 2026/12/17 02:04:41 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-17T02:04:41.137852634Z 2026/12/17 02:04:41 [notice] 1#1: worker process 40 exited with code 0
2026-12-17T02:04:41.137919859Z 2026/12/17 02:04:41 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
