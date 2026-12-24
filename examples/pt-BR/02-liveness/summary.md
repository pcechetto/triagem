# Evidências: pod triagem-lab/liveness-7b94f5649c-zdx2s

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:57:29
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-zdx2s`, resolvido como Pod triagem-lab/liveness-7b94f5649c-zdx2s
  - Pod triagem-lab/liveness-7b94f5649c-zdx2s existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-24 19:56:13
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 14x em Pod/liveness-7b94f5649c-zdx2s, último em 2026-12-24 19:56:13; BackOff 8x em Pod/liveness-7b94f5649c-zdx2s, último em 2026-12-24 19:57:29
- Log de `web`: 42 linha(s) coletada(s), 2 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `web`: 42 linha(s) coletada(s), 2 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-24 19:56:13: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:56:13: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:56:13: Pod/liveness-7b94f5649c-zdx2s: Unhealthy 14x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-24 19:57:29: Pod/liveness-7b94f5649c-zdx2s: BackOff 8x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-zdx2s_triagem-lab(8c73af40-3726-4658-ab8c-110f52297079)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-zdx2s, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-zdx2s`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-zdx2s -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-24 19:53:08
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-24 19:56:13 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:08 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:56:13 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:56:13 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/liveness-7b94f5649c-zdx2s | pod criado |
| 2026-12-24 19:53:08 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-zdx2s to triagem-worker2 |
| 2026-12-24 19:53:08 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 19:53:08 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-zdx2s |
| 2026-12-24 19:53:13 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.712s (4.712s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 19:54:33 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Created: Container created (6x, primeiro em 2026-12-24 19:53:13) |
| 2026-12-24 19:54:33 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Started: Container started (6x, primeiro em 2026-12-24 19:53:13) |
| 2026-12-24 19:54:33 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 19:53:23) |
| 2026-12-24 19:54:43 | Pod/liveness-7b94f5649c-zdx2s | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-24 19:53:23) |
| 2026-12-24 19:56:05 | container/web | execução anterior iniciou |
| 2026-12-24 19:56:13 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-24 19:56:13 |
| 2026-12-24 19:56:13 | Pod/liveness-7b94f5649c-zdx2s | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, primeiro em 2026-12-24 19:53:18) |
| 2026-12-24 19:57:29 | Pod/liveness-7b94f5649c-zdx2s | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-zdx2s_triagem-lab(8c73af40-3726-4658-ab8c-110f52297079) (8x, primeiro em 2026-12-24 19:53:53) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4396 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4396 bytes).

````
2026-12-24T22:56:05.169540528Z 2026/12/24 22:56:05 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T22:56:05.169541279Z 2026/12/24 22:56:05 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T22:56:05.169542155Z 2026/12/24 22:56:05 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T22:56:05.169544782Z 2026/12/24 22:56:05 [notice] 1#1: start worker processes
2026-12-24T22:56:05.169734992Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 37
2026-12-24T22:56:05.169737494Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 38
2026-12-24T22:56:05.169738120Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 39
2026-12-24T22:56:05.169738704Z 2026/12/24 22:56:05 [notice] 1#1: start worker process 40
2026-12-24T22:56:08.488757861Z 2026/12/24 22:56:08 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.2:80"
2026-12-24T22:56:13.489485170Z 2026/12/24 22:56:13 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.1.2:80"
2026-12-24T22:56:13.489506061Z 10.244.1.1 - - [24/Dec/2026:22:56:13 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-24T22:56:13.493279222Z 2026/12/24 22:56:13 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T22:56:13.493288312Z 2026/12/24 22:56:13 [notice] 37#37: gracefully shutting down
2026-12-24T22:56:13.493289396Z 2026/12/24 22:56:13 [notice] 37#37: exiting
2026-12-24T22:56:13.493289896Z 2026/12/24 22:56:13 [notice] 37#37: exit
2026-12-24T22:56:13.493395723Z 2026/12/24 22:56:13 [notice] 38#38: gracefully shutting down
2026-12-24T22:56:13.493411026Z 2026/12/24 22:56:13 [notice] 38#38: exiting
2026-12-24T22:56:13.493412444Z 2026/12/24 22:56:13 [notice] 38#38: exit
2026-12-24T22:56:13.493413486Z 2026/12/24 22:56:13 [notice] 39#39: gracefully shutting down
2026-12-24T22:56:13.493729132Z 2026/12/24 22:56:13 [notice] 39#39: exiting
2026-12-24T22:56:13.493732093Z 2026/12/24 22:56:13 [notice] 39#39: exit
2026-12-24T22:56:13.493760655Z 2026/12/24 22:56:13 [notice] 40#40: gracefully shutting down
2026-12-24T22:56:13.493764116Z 2026/12/24 22:56:13 [notice] 40#40: exiting
2026-12-24T22:56:13.493822284Z 2026/12/24 22:56:13 [notice] 40#40: exit
2026-12-24T22:56:13.509718430Z 2026/12/24 22:56:13 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T22:56:13.509733566Z 2026/12/24 22:56:13 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T22:56:13.509737485Z 2026/12/24 22:56:13 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T22:56:13.509738152Z 2026/12/24 22:56:13 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T22:56:13.509752830Z 2026/12/24 22:56:13 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T22:56:13.509814958Z 2026/12/24 22:56:13 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
