# Evidências: pod triagem-lab/liveness-7b94f5649c-dnwbz

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-19 00:37:21
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.6.1
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-dnwbz`, resolvido como Pod triagem-lab/liveness-7b94f5649c-dnwbz
  - Pod triagem-lab/liveness-7b94f5649c-dnwbz existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-dnwbz, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `16`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `11`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-dnwbz`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-dnwbz -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-19 00:32:39: condição Ready=False (ContainersNotReady)
- 2026-12-19 00:32:39: condição ContainersReady=False (ContainersNotReady)
- 2026-12-19 00:35:12: Pod/liveness-7b94f5649c-dnwbz: BackOff 25x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-dnwbz_triagem-lab(cc24a4fa-175a-41c4-ac65-a73adc248503)
- 2026-12-19 00:21:38: Pod/liveness-7b94f5649c-dnwbz: Unhealthy 16x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-19 00:14:43
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-19 00:14:43, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 11 | Completed, exit 0, fim 2026-12-19 00:32:38 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-19 00:14:43 |  |
| Initialized | True |  | 2026-12-19 00:14:43 |  |
| Ready | False | ContainersNotReady | 2026-12-19 00:32:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-19 00:32:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-19 00:14:43 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-19 00:14:21 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-19 00:14:21 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-19 00:14:21 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-19 00:14:34 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 140m | 3.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-dnwbz | Running | 0/1 | 11 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-gstd5 | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-xljkl | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-jwk48 | Running | 1/1 | 0 | - | 0 |
| triagem/alertmanager-8445495cc-frr54 | Running | 1/1 | 0 | - | 32 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-19 00:14:24 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-19 00:14:34 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-19 00:14:43 | Pod/liveness-7b94f5649c-dnwbz | pod criado |
| 2026-12-19 00:14:43 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-dnwbz to triagem-worker2 |
| 2026-12-19 00:14:43 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-19 00:14:43 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-dnwbz |
| 2026-12-19 00:14:48 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.939s (4.939s including waiting). Image size: 21832241 bytes. |
| 2026-12-19 00:16:59 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Created: Container created (6x, primeiro em 2026-12-19 00:14:48) |
| 2026-12-19 00:16:59 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Started: Container started (6x, primeiro em 2026-12-19 00:14:48) |
| 2026-12-19 00:17:08 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-19 00:14:58) |
| 2026-12-19 00:21:38 | Pod/liveness-7b94f5649c-dnwbz | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, primeiro em 2026-12-19 00:14:53) |
| 2026-12-19 00:32:17 | Pod/liveness-7b94f5649c-dnwbz | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (10x, primeiro em 2026-12-19 00:14:58) |
| 2026-12-19 00:32:28 | container/web | execução anterior iniciou |
| 2026-12-19 00:32:38 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-19 00:32:38 |
| 2026-12-19 00:35:12 | Pod/liveness-7b94f5649c-dnwbz | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-dnwbz_triagem-lab(cc24a4fa-175a-41c4-ac65-a73adc248503) (25x, primeiro em 2026-12-19 00:15:28) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-19T03:32:28.970912659Z 2026/12/19 03:32:28 [notice] 1#1: start worker processes
2026-12-19T03:32:28.970915117Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 37
2026-12-19T03:32:28.970915784Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 38
2026-12-19T03:32:28.970916284Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 39
2026-12-19T03:32:28.970916700Z 2026/12/19 03:32:28 [notice] 1#1: start worker process 40
2026-12-19T03:32:33.846665661Z 2026/12/19 03:32:33 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-19T03:32:38.846404239Z 2026/12/19 03:32:38 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-19T03:32:38.846515363Z 10.244.3.1 - - [19/Dec/2026:03:32:38 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-19T03:32:38.856878549Z 2026/12/19 03:32:38 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-19T03:32:38.856918299Z 2026/12/19 03:32:38 [notice] 37#37: gracefully shutting down
2026-12-19T03:32:38.856921632Z 2026/12/19 03:32:38 [notice] 38#38: gracefully shutting down
2026-12-19T03:32:38.856925632Z 2026/12/19 03:32:38 [notice] 38#38: exiting
2026-12-19T03:32:38.856927465Z 2026/12/19 03:32:38 [notice] 39#39: gracefully shutting down
2026-12-19T03:32:38.856928757Z 2026/12/19 03:32:38 [notice] 39#39: exiting
2026-12-19T03:32:38.856929882Z 2026/12/19 03:32:38 [notice] 37#37: exiting
2026-12-19T03:32:38.856935632Z 2026/12/19 03:32:38 [notice] 38#38: exit
2026-12-19T03:32:38.856936924Z 2026/12/19 03:32:38 [notice] 37#37: exit
2026-12-19T03:32:38.856938715Z 2026/12/19 03:32:38 [notice] 39#39: exit
2026-12-19T03:32:38.857161380Z 2026/12/19 03:32:38 [notice] 40#40: gracefully shutting down
2026-12-19T03:32:38.857758499Z 2026/12/19 03:32:38 [notice] 40#40: exiting
2026-12-19T03:32:38.857765707Z 2026/12/19 03:32:38 [notice] 40#40: exit
2026-12-19T03:32:38.874611369Z 2026/12/19 03:32:38 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-19T03:32:38.874625494Z 2026/12/19 03:32:38 [notice] 1#1: worker process 37 exited with code 0
2026-12-19T03:32:38.876511641Z 2026/12/19 03:32:38 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-19T03:32:38.876518183Z 2026/12/19 03:32:38 [notice] 1#1: worker process 39 exited with code 0
2026-12-19T03:32:38.876522183Z 2026/12/19 03:32:38 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-19T03:32:38.876671098Z 2026/12/19 03:32:38 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-19T03:32:38.877367341Z 2026/12/19 03:32:38 [notice] 1#1: worker process 38 exited with code 0
2026-12-19T03:32:38.877377007Z 2026/12/19 03:32:38 [notice] 1#1: worker process 40 exited with code 0
2026-12-19T03:32:38.877379132Z 2026/12/19 03:32:38 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
