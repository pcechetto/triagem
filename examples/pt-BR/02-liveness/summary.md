# Evidências: pod triagem-lab/liveness-7b94f5649c-4qkqx

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 16:29:11
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-4qkqx`, resolvido como Pod triagem-lab/liveness-7b94f5649c-4qkqx
  - Pod triagem-lab/liveness-7b94f5649c-4qkqx existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-4qkqx, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-4qkqx`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-4qkqx -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-24 16:29:06: condição Ready=False (ContainersNotReady)
- 2026-12-24 16:29:06: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:29:06: Pod/liveness-7b94f5649c-4qkqx: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-24 16:29:06: Pod/liveness-7b94f5649c-4qkqx: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-4qkqx_triagem-lab(dd621e4c-6f3c-4509-a80a-639daacc626d)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 16:26:36
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-24 16:26:36, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-24 16:29:06 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:36 |  |
| Initialized | True |  | 2026-12-24 16:26:36 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:29:06 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:29:06 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 16:26:36 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:32 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-4qkqx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-nvnvb | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c4js2 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7k82j | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-wkfgp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-fb4nv | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 16:26:22 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 16:26:32 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 16:26:36 | Pod/liveness-7b94f5649c-4qkqx | pod criado |
| 2026-12-24 16:26:36 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-4qkqx to triagem-worker |
| 2026-12-24 16:26:36 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 16:26:36 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-4qkqx |
| 2026-12-24 16:26:41 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.06s (5.06s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 16:28:56 | container/web | execução anterior iniciou |
| 2026-12-24 16:28:56 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Created: Container created (6x, primeiro em 2026-12-24 16:26:41) |
| 2026-12-24 16:28:56 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Started: Container started (6x, primeiro em 2026-12-24 16:26:41) |
| 2026-12-24 16:28:56 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 16:26:51) |
| 2026-12-24 16:29:06 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-24 16:29:06 |
| 2026-12-24 16:29:06 | Pod/liveness-7b94f5649c-4qkqx | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-24 16:26:46) |
| 2026-12-24 16:29:06 | Pod/liveness-7b94f5649c-4qkqx | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-24 16:26:51) |
| 2026-12-24 16:29:06 | Pod/liveness-7b94f5649c-4qkqx | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-4qkqx_triagem-lab(dd621e4c-6f3c-4509-a80a-639daacc626d) (6x, primeiro em 2026-12-24 16:27:21) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-24T19:28:56.622740157Z 2026/12/24 19:28:56 [notice] 1#1: start worker processes
2026-12-24T19:28:56.622740907Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 37
2026-12-24T19:28:56.622741490Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 38
2026-12-24T19:28:56.622741990Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 39
2026-12-24T19:28:56.622744782Z 2026/12/24 19:28:56 [notice] 1#1: start worker process 40
2026-12-24T19:29:01.492446554Z 2026/12/24 19:29:01 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T19:29:06.493298528Z 10.244.3.1 - - [24/Dec/2026:19:29:06 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T19:29:06.493331157Z 2026/12/24 19:29:06 [error] 39#39: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T19:29:06.506348886Z 2026/12/24 19:29:06 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T19:29:06.506379056Z 2026/12/24 19:29:06 [notice] 37#37: gracefully shutting down
2026-12-24T19:29:06.506382764Z 2026/12/24 19:29:06 [notice] 37#37: exiting
2026-12-24T19:29:06.506384681Z 2026/12/24 19:29:06 [notice] 37#37: exit
2026-12-24T19:29:06.508034535Z 2026/12/24 19:29:06 [notice] 38#38: gracefully shutting down
2026-12-24T19:29:06.508049037Z 2026/12/24 19:29:06 [notice] 38#38: exiting
2026-12-24T19:29:06.508050954Z 2026/12/24 19:29:06 [notice] 39#39: gracefully shutting down
2026-12-24T19:29:06.508052621Z 2026/12/24 19:29:06 [notice] 39#39: exiting
2026-12-24T19:29:06.508054121Z 2026/12/24 19:29:06 [notice] 39#39: exit
2026-12-24T19:29:06.509279885Z 2026/12/24 19:29:06 [notice] 40#40: gracefully shutting down
2026-12-24T19:29:06.509296637Z 2026/12/24 19:29:06 [notice] 38#38: exit
2026-12-24T19:29:06.509299637Z 2026/12/24 19:29:06 [notice] 40#40: exiting
2026-12-24T19:29:06.509414067Z 2026/12/24 19:29:06 [notice] 40#40: exit
2026-12-24T19:29:06.515460045Z 2026/12/24 19:29:06 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T19:29:06.515486923Z 2026/12/24 19:29:06 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T19:29:06.524409061Z 2026/12/24 19:29:06 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T19:29:06.524422063Z 2026/12/24 19:29:06 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T19:29:06.524424063Z 2026/12/24 19:29:06 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T19:29:06.524426647Z 2026/12/24 19:29:06 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-24T19:29:06.528312671Z 2026/12/24 19:29:06 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T19:29:06.528323298Z 2026/12/24 19:29:06 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T19:29:06.528433685Z 2026/12/24 19:29:06 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
