# Evidências: pod triagem-lab/liveness-7b94f5649c-7kmk6

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 22:04:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.1
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-7kmk6`, resolvido como Pod triagem-lab/liveness-7b94f5649c-7kmk6
  - Pod triagem-lab/liveness-7b94f5649c-7kmk6 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-7kmk6, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-7kmk6`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-7kmk6 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-23 22:03:35: condição Ready=False (ContainersNotReady)
- 2026-12-23 22:03:35: condição ContainersReady=False (ContainersNotReady)
- 2026-12-23 22:03:35: Pod/liveness-7b94f5649c-7kmk6: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-23 22:03:35: Pod/liveness-7b94f5649c-7kmk6: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-7kmk6_triagem-lab(38dbc505-1b27-461e-b655-ae20331762f6)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-23 22:01:24
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-23 22:01:24, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-23 22:03:35 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 22:01:25 |  |
| Initialized | True |  | 2026-12-23 22:01:24 |  |
| Ready | False | ContainersNotReady | 2026-12-23 22:03:35 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 22:03:35 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-23 22:01:24 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 22:01:08 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 22:01:08 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 22:01:08 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 22:01:20 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-7kmk6 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g28xp | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-xq5f2 | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-bxnmv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-x6f2m | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 22:01:10 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-23 22:01:20 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-23 22:01:24 | Pod/liveness-7b94f5649c-7kmk6 | pod criado |
| 2026-12-23 22:01:24 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-7kmk6 to triagem-worker2 |
| 2026-12-23 22:01:24 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-7kmk6 |
| 2026-12-23 22:01:25 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-23 22:01:30 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.54s (5.54s including waiting). Image size: 21832241 bytes. |
| 2026-12-23 22:03:25 | container/web | execução anterior iniciou |
| 2026-12-23 22:03:25 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Created: Container created (6x, primeiro em 2026-12-23 22:01:30) |
| 2026-12-23 22:03:25 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Started: Container started (6x, primeiro em 2026-12-23 22:01:30) |
| 2026-12-23 22:03:25 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-23 22:01:40) |
| 2026-12-23 22:03:35 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-23 22:03:35 |
| 2026-12-23 22:03:35 | Pod/liveness-7b94f5649c-7kmk6 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-23 22:01:35) |
| 2026-12-23 22:03:35 | Pod/liveness-7b94f5649c-7kmk6 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-23 22:01:40) |
| 2026-12-23 22:03:35 | Pod/liveness-7b94f5649c-7kmk6 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-7kmk6_triagem-lab(38dbc505-1b27-461e-b655-ae20331762f6) (6x, primeiro em 2026-12-23 22:02:10) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4590 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-24T01:03:25.461243896Z 2026/12/24 01:03:25 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T01:03:25.461395564Z 2026/12/24 01:03:25 [notice] 1#1: start worker processes
2026-12-24T01:03:25.461399314Z 2026/12/24 01:03:25 [notice] 1#1: start worker process 37
2026-12-24T01:03:25.461400106Z 2026/12/24 01:03:25 [notice] 1#1: start worker process 38
2026-12-24T01:03:25.461438564Z 2026/12/24 01:03:25 [notice] 1#1: start worker process 39
2026-12-24T01:03:25.461544440Z 2026/12/24 01:03:25 [notice] 1#1: start worker process 40
2026-12-24T01:03:30.018063826Z 2026/12/24 01:03:30 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-24T01:03:35.018942040Z 10.244.2.1 - - [24/Dec/2026:01:03:35 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T01:03:35.018944665Z 2026/12/24 01:03:35 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-24T01:03:35.031003190Z 2026/12/24 01:03:35 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T01:03:35.031032024Z 2026/12/24 01:03:35 [notice] 37#37: gracefully shutting down
2026-12-24T01:03:35.031034274Z 2026/12/24 01:03:35 [notice] 38#38: gracefully shutting down
2026-12-24T01:03:35.031036774Z 2026/12/24 01:03:35 [notice] 37#37: exiting
2026-12-24T01:03:35.031038774Z 2026/12/24 01:03:35 [notice] 38#38: exiting
2026-12-24T01:03:35.031158066Z 2026/12/24 01:03:35 [notice] 39#39: gracefully shutting down
2026-12-24T01:03:35.031162691Z 2026/12/24 01:03:35 [notice] 39#39: exiting
2026-12-24T01:03:35.031164275Z 2026/12/24 01:03:35 [notice] 37#37: exit
2026-12-24T01:03:35.031165483Z 2026/12/24 01:03:35 [notice] 38#38: exit
2026-12-24T01:03:35.031166941Z 2026/12/24 01:03:35 [notice] 39#39: exit
2026-12-24T01:03:35.031612902Z 2026/12/24 01:03:35 [notice] 40#40: gracefully shutting down
2026-12-24T01:03:35.031653236Z 2026/12/24 01:03:35 [notice] 40#40: exiting
2026-12-24T01:03:35.031899862Z 2026/12/24 01:03:35 [notice] 40#40: exit
2026-12-24T01:03:35.042991757Z 2026/12/24 01:03:35 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T01:03:35.043022882Z 2026/12/24 01:03:35 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T01:03:35.043039674Z 2026/12/24 01:03:35 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T01:03:35.043749761Z 2026/12/24 01:03:35 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T01:03:35.043764136Z 2026/12/24 01:03:35 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T01:03:35.043770219Z 2026/12/24 01:03:35 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T01:03:35.043773511Z 2026/12/24 01:03:35 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T01:03:35.043938220Z 2026/12/24 01:03:35 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
