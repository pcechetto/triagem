# Evidências: pod triagem-lab/liveness-7b94f5649c-pdzjn

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-16 22:58:57
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.4.0-dirty
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-pdzjn`, resolvido como Pod triagem-lab/liveness-7b94f5649c-pdzjn
  - Pod triagem-lab/liveness-7b94f5649c-pdzjn existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-pdzjn, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-pdzjn`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-pdzjn -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-16 22:58:36: condição Ready=False (ContainersNotReady)
- 2026-12-16 22:58:36: condição ContainersReady=False (ContainersNotReady)
- 2026-12-16 22:58:35: Pod/liveness-7b94f5649c-pdzjn: Unhealthy 14x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-16 22:58:36: Pod/liveness-7b94f5649c-pdzjn: BackOff 9x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-pdzjn_triagem-lab(05449f3b-8a6d-4769-a30e-908f8bceb3b8)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 22:54:39
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-16 22:54:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-16 22:58:35 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 22:54:40 |  |
| Initialized | True |  | 2026-12-16 22:54:40 |  |
| Ready | False | ContainersNotReady | 2026-12-16 22:58:36 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 22:58:36 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-16 22:54:39 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 22:54:13 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 22:54:13 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 22:54:13 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 22:54:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-pdzjn | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5fnlm | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-htltz | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-mmffj | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-4rzb8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 22:54:16 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 22:54:26 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 22:54:39 | Pod/liveness-7b94f5649c-pdzjn | pod criado |
| 2026-12-16 22:54:39 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-pdzjn |
| 2026-12-16 22:54:40 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-pdzjn to triagem-worker |
| 2026-12-16 22:54:40 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-16 22:54:45 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.073s (5.073s including waiting). Image size: 21832241 bytes. |
| 2026-12-16 22:56:55 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Created: Container created (6x, primeiro em 2026-12-16 22:54:45) |
| 2026-12-16 22:56:55 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Started: Container started (6x, primeiro em 2026-12-16 22:54:45) |
| 2026-12-16 22:56:55 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-16 22:54:55) |
| 2026-12-16 22:57:05 | Pod/liveness-7b94f5649c-pdzjn | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-16 22:54:55) |
| 2026-12-16 22:58:26 | container/web | execução anterior iniciou |
| 2026-12-16 22:58:35 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-16 22:58:35 |
| 2026-12-16 22:58:35 | Pod/liveness-7b94f5649c-pdzjn | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, primeiro em 2026-12-16 22:54:50) |
| 2026-12-16 22:58:36 | Pod/liveness-7b94f5649c-pdzjn | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-pdzjn_triagem-lab(05449f3b-8a6d-4769-a30e-908f8bceb3b8) (9x, primeiro em 2026-12-16 22:55:25) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-17T01:58:26.447041533Z 2026/12/17 01:58:26 [notice] 1#1: start worker processes
2026-12-17T01:58:26.447042200Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 38
2026-12-17T01:58:26.447042700Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 39
2026-12-17T01:58:26.447043325Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 40
2026-12-17T01:58:26.447043783Z 2026/12/17 01:58:26 [notice] 1#1: start worker process 41
2026-12-17T01:58:30.315387019Z 2026/12/17 01:58:30 [error] 39#39: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T01:58:35.315106086Z 2026/12/17 01:58:35 [error] 41#41: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-17T01:58:35.315229961Z 10.244.2.1 - - [17/Dec/2026:01:58:35 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-17T01:58:35.326077897Z 2026/12/17 01:58:35 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-17T01:58:35.326114022Z 2026/12/17 01:58:35 [notice] 41#41: gracefully shutting down
2026-12-17T01:58:35.326981940Z 2026/12/17 01:58:35 [notice] 41#41: exiting
2026-12-17T01:58:35.327035023Z 2026/12/17 01:58:35 [notice] 38#38: gracefully shutting down
2026-12-17T01:58:35.327037357Z 2026/12/17 01:58:35 [notice] 38#38: exiting
2026-12-17T01:58:35.327038607Z 2026/12/17 01:58:35 [notice] 41#41: exit
2026-12-17T01:58:35.327039523Z 2026/12/17 01:58:35 [notice] 38#38: exit
2026-12-17T01:58:35.327040440Z 2026/12/17 01:58:35 [notice] 39#39: gracefully shutting down
2026-12-17T01:58:35.327041315Z 2026/12/17 01:58:35 [notice] 39#39: exiting
2026-12-17T01:58:35.327043023Z 2026/12/17 01:58:35 [notice] 39#39: exit
2026-12-17T01:58:35.327044607Z 2026/12/17 01:58:35 [notice] 40#40: gracefully shutting down
2026-12-17T01:58:35.327045732Z 2026/12/17 01:58:35 [notice] 40#40: exiting
2026-12-17T01:58:35.327046607Z 2026/12/17 01:58:35 [notice] 40#40: exit
2026-12-17T01:58:35.343612011Z 2026/12/17 01:58:35 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-17T01:58:35.343659219Z 2026/12/17 01:58:35 [notice] 1#1: worker process 40 exited with code 0
2026-12-17T01:58:35.343667844Z 2026/12/17 01:58:35 [notice] 1#1: worker process 41 exited with code 0
2026-12-17T01:58:35.344090428Z 2026/12/17 01:58:35 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-17T01:58:35.344117387Z 2026/12/17 01:58:35 [notice] 1#1: worker process 38 exited with code 0
2026-12-17T01:58:35.344120095Z 2026/12/17 01:58:35 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-17T01:58:35.345347972Z 2026/12/17 01:58:35 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-17T01:58:35.345535598Z 2026/12/17 01:58:35 [notice] 1#1: worker process 39 exited with code 0
2026-12-17T01:58:35.345764806Z 2026/12/17 01:58:35 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
