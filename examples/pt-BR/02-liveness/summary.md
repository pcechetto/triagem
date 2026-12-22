# Evidências: pod triagem-lab/liveness-7b94f5649c-6sjsx

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 18:19:43
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.10.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-6sjsx`, resolvido como Pod triagem-lab/liveness-7b94f5649c-6sjsx
  - Pod triagem-lab/liveness-7b94f5649c-6sjsx existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-6sjsx, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-6sjsx`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-6sjsx -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 18:19:09: condição Ready=False (ContainersNotReady)
- 2026-12-22 18:19:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:09: Pod/liveness-7b94f5649c-6sjsx: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-22 18:19:09: Pod/liveness-7b94f5649c-6sjsx: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-6sjsx_triagem-lab(3f43bce7-3da5-44c3-ad7c-f540ae257d0f)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 18:16:54
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-22 18:16:54, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-22 18:19:09 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 18:16:54 |  |
| Initialized | True |  | 2026-12-22 18:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:19:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:19:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 18:16:54 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 18:16:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 18:16:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 18:16:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 18:16:50 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 192 Mi | 3.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-6sjsx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-rwxg9 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g6jwl | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-47xrh | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-hz4xg | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 18:16:40 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 18:16:50 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 18:16:54 | Pod/liveness-7b94f5649c-6sjsx | pod criado |
| 2026-12-22 18:16:54 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-6sjsx to triagem-worker |
| 2026-12-22 18:16:54 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 18:16:54 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-6sjsx |
| 2026-12-22 18:16:59 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.306s (4.306s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 18:18:58 | container/web | execução anterior iniciou |
| 2026-12-22 18:18:58 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Created: Container created (6x, primeiro em 2026-12-22 18:16:59) |
| 2026-12-22 18:18:58 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Started: Container started (6x, primeiro em 2026-12-22 18:16:59) |
| 2026-12-22 18:18:58 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-22 18:17:09) |
| 2026-12-22 18:19:09 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 18:19:09 |
| 2026-12-22 18:19:09 | Pod/liveness-7b94f5649c-6sjsx | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-22 18:17:04) |
| 2026-12-22 18:19:09 | Pod/liveness-7b94f5649c-6sjsx | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-22 18:17:09) |
| 2026-12-22 18:19:09 | Pod/liveness-7b94f5649c-6sjsx | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-6sjsx_triagem-lab(3f43bce7-3da5-44c3-ad7c-f540ae257d0f) (6x, primeiro em 2026-12-22 18:17:39) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4590 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-22T21:18:58.583202473Z 2026/12/22 21:18:58 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T21:18:58.583203014Z 2026/12/22 21:18:58 [notice] 1#1: start worker processes
2026-12-22T21:18:58.583203514Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 37
2026-12-22T21:18:58.583204056Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 38
2026-12-22T21:18:58.583204514Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 39
2026-12-22T21:18:58.583205055Z 2026/12/22 21:18:58 [notice] 1#1: start worker process 40
2026-12-22T21:19:04.659173075Z 2026/12/22 21:19:04 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T21:19:09.658626724Z 2026/12/22 21:19:09 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T21:19:09.658660301Z 10.244.2.1 - - [22/Dec/2026:21:19:09 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T21:19:09.667919682Z 2026/12/22 21:19:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T21:19:09.669043740Z 2026/12/22 21:19:09 [notice] 37#37: gracefully shutting down
2026-12-22T21:19:09.669064278Z 2026/12/22 21:19:09 [notice] 38#38: gracefully shutting down
2026-12-22T21:19:09.669067444Z 2026/12/22 21:19:09 [notice] 37#37: exiting
2026-12-22T21:19:09.669069569Z 2026/12/22 21:19:09 [notice] 39#39: gracefully shutting down
2026-12-22T21:19:09.669071110Z 2026/12/22 21:19:09 [notice] 38#38: exiting
2026-12-22T21:19:09.669072569Z 2026/12/22 21:19:09 [notice] 39#39: exiting
2026-12-22T21:19:09.669074152Z 2026/12/22 21:19:09 [notice] 39#39: exit
2026-12-22T21:19:09.669075901Z 2026/12/22 21:19:09 [notice] 38#38: exit
2026-12-22T21:19:09.669077484Z 2026/12/22 21:19:09 [notice] 37#37: exit
2026-12-22T21:19:09.670318981Z 2026/12/22 21:19:09 [notice] 40#40: gracefully shutting down
2026-12-22T21:19:09.670341894Z 2026/12/22 21:19:09 [notice] 40#40: exiting
2026-12-22T21:19:09.670343894Z 2026/12/22 21:19:09 [notice] 40#40: exit
2026-12-22T21:19:09.680348397Z 2026/12/22 21:19:09 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T21:19:09.680391181Z 2026/12/22 21:19:09 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T21:19:09.680395139Z 2026/12/22 21:19:09 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T21:19:09.682099890Z 2026/12/22 21:19:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T21:19:09.682124469Z 2026/12/22 21:19:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T21:19:09.682210038Z 2026/12/22 21:19:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T21:19:09.682228285Z 2026/12/22 21:19:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T21:19:09.682482450Z 2026/12/22 21:19:09 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
