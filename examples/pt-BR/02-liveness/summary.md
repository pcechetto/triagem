# Evidências: pod triagem-lab/liveness-7b94f5649c-d9srr

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 18:19:05
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1-5-g9eb7dea
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-d9srr`, resolvido como Pod triagem-lab/liveness-7b94f5649c-d9srr
  - Pod triagem-lab/liveness-7b94f5649c-d9srr existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2026-12-24 18:17:44
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 12x em Pod/liveness-7b94f5649c-d9srr, último em 2026-12-24 18:17:44; BackOff 4x em Pod/liveness-7b94f5649c-d9srr, último em 2026-12-24 18:17:45
- Log de `web`: 44 linha(s) coletada(s), 2 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `web`: 44 linha(s) coletada(s), 2 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-24 18:17:45: condição Ready=False (ContainersNotReady)
- 2026-12-24 18:17:45: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:17:44: Pod/liveness-7b94f5649c-d9srr: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-24 18:17:45: Pod/liveness-7b94f5649c-d9srr: BackOff 4x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-d9srr_triagem-lab(6e12781f-3920-449d-ad15-31cbd0b2fb74)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-d9srr, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-d9srr`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-d9srr -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 18:16:09
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-24 18:16:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-24 18:17:44 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:09 |  |
| Initialized | True |  | 2026-12-24 18:16:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:17:45 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:17:45 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 4 | Completed | 16 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/liveness-7b94f5649c-d9srr | pod criado |
| 2026-12-24 18:16:09 | Pod/liveness-7b94f5649c-d9srr | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-d9srr to triagem-worker |
| 2026-12-24 18:16:09 | Pod/liveness-7b94f5649c-d9srr | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 18:16:09 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-d9srr |
| 2026-12-24 18:16:14 | Pod/liveness-7b94f5649c-d9srr | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.741s (4.741s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 18:17:34 | container/web | execução anterior iniciou |
| 2026-12-24 18:17:34 | Pod/liveness-7b94f5649c-d9srr | [Normal] Created: Container created (6x, primeiro em 2026-12-24 18:16:14) |
| 2026-12-24 18:17:34 | Pod/liveness-7b94f5649c-d9srr | [Normal] Started: Container started (6x, primeiro em 2026-12-24 18:16:14) |
| 2026-12-24 18:17:34 | Pod/liveness-7b94f5649c-d9srr | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 18:16:24) |
| 2026-12-24 18:17:44 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-24 18:17:44 |
| 2026-12-24 18:17:44 | Pod/liveness-7b94f5649c-d9srr | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-24 18:16:19) |
| 2026-12-24 18:17:44 | Pod/liveness-7b94f5649c-d9srr | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-24 18:16:24) |
| 2026-12-24 18:17:45 | Pod/liveness-7b94f5649c-d9srr | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-d9srr_triagem-lab(6e12781f-3920-449d-ad15-31cbd0b2fb74) (4x, primeiro em 2026-12-24 18:16:54) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4590 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-24T21:17:34.924695263Z 2026/12/24 21:17:34 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T21:17:34.924696055Z 2026/12/24 21:17:34 [notice] 1#1: start worker processes
2026-12-24T21:17:34.924696596Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 37
2026-12-24T21:17:34.924714846Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 38
2026-12-24T21:17:34.924731054Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 39
2026-12-24T21:17:34.924769221Z 2026/12/24 21:17:34 [notice] 1#1: start worker process 40
2026-12-24T21:17:39.843984017Z 2026/12/24 21:17:39 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T21:17:44.844063602Z 2026/12/24 21:17:44 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-24T21:17:44.844095060Z 10.244.3.1 - - [24/Dec/2026:21:17:44 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T21:17:44.858463352Z 2026/12/24 21:17:44 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T21:17:44.858517561Z 2026/12/24 21:17:44 [notice] 37#37: gracefully shutting down
2026-12-24T21:17:44.858520019Z 2026/12/24 21:17:44 [notice] 38#38: gracefully shutting down
2026-12-24T21:17:44.858521935Z 2026/12/24 21:17:44 [notice] 40#40: gracefully shutting down
2026-12-24T21:17:44.858525144Z 2026/12/24 21:17:44 [notice] 40#40: exiting
2026-12-24T21:17:44.858526894Z 2026/12/24 21:17:44 [notice] 39#39: gracefully shutting down
2026-12-24T21:17:44.858528852Z 2026/12/24 21:17:44 [notice] 39#39: exiting
2026-12-24T21:17:44.858530894Z 2026/12/24 21:17:44 [notice] 37#37: exiting
2026-12-24T21:17:44.858532394Z 2026/12/24 21:17:44 [notice] 40#40: exit
2026-12-24T21:17:44.858533852Z 2026/12/24 21:17:44 [notice] 38#38: exiting
2026-12-24T21:17:44.858535310Z 2026/12/24 21:17:44 [notice] 38#38: exit
2026-12-24T21:17:44.859857719Z 2026/12/24 21:17:44 [notice] 39#39: exit
2026-12-24T21:17:44.859900761Z 2026/12/24 21:17:44 [notice] 37#37: exit
2026-12-24T21:17:44.872588813Z 2026/12/24 21:17:44 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T21:17:44.872644062Z 2026/12/24 21:17:44 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T21:17:44.872717437Z 2026/12/24 21:17:44 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T21:17:44.875521713Z 2026/12/24 21:17:44 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T21:17:44.877269661Z 2026/12/24 21:17:44 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T21:17:44.877287994Z 2026/12/24 21:17:44 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T21:17:44.877290369Z 2026/12/24 21:17:44 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T21:17:44.877293161Z 2026/12/24 21:17:44 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
