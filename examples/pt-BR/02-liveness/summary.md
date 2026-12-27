# Evidências: pod triagem-lab/liveness-7b94f5649c-rqpkc

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 23:32:10
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-rqpkc`, resolvido como Pod triagem-lab/liveness-7b94f5649c-rqpkc
  - Pod triagem-lab/liveness-7b94f5649c-rqpkc existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 7
- Último término: `web` Completed, exit 0, fim 2026-12-26 23:30:12
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 10x em Pod/liveness-7b94f5649c-rqpkc, último em 2026-12-26 23:29:37; Unhealthy 16x em Pod/liveness-7b94f5649c-rqpkc, último em 2026-12-26 23:30:12
- Log de `web`: 44 linha(s) coletada(s), 2 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 44 linha(s) coletada(s), 2 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 23:30:13: condição Ready=False (ContainersNotReady)
- 2026-12-26 23:30:13: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 23:30:12: Pod/liveness-7b94f5649c-rqpkc: Unhealthy 16x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 23:29:37: Pod/liveness-7b94f5649c-rqpkc: BackOff 10x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-rqpkc_triagem-lab(78a921c6-65ab-4e3d-a0b2-b7d88b46d9b0)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-rqpkc, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/12/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/12/count`: `16`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `7`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-rqpkc`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-rqpkc -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 23:23:22
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-26 23:23:22, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 7 | Completed, exit 0, fim 2026-12-26 23:30:12 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 23:23:23 |  |
| Initialized | True |  | 2026-12-26 23:23:22 |  |
| Ready | False | ContainersNotReady | 2026-12-26 23:30:13 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 23:30:13 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 23:23:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 23:23:06 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 23:23:06 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 23:23:06 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 23:23:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 320m | 8.0% | 0 | 0.0% |
| memory | 5.8 Gi | 314 Mi | 5.3% | 896 Mi | 15.2% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 28 | 25.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-rqpkc | Running | 0/1 | 7 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-rxrr7 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-8qdcj | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-glxnz | Running | 0/1 | 6 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2k9m8 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-2x6xg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-67hh9 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-7k2gg | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fbh2k | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-h7k56 | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-sg9zv | Running | 0/1 | 6 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-ntdtc | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-jhkqx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-k7d24 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-mv7th | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5w9p2 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9s4rh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9swpp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bw2bd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cgp2x | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-j8kqs | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-kw27p | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pc4x4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-phq5b | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vfwtx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-vmw72 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/sandbox-865b6874bf-8f4jk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 23:23:06 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-26 23:23:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 23:23:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 23:23:22 | Pod/liveness-7b94f5649c-rqpkc | pod criado |
| 2026-12-26 23:23:22 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-rqpkc to triagem-worker |
| 2026-12-26 23:23:22 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-rqpkc |
| 2026-12-26 23:23:23 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 23:23:27 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.577s (4.577s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 23:25:27 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Created: Container created (6x, primeiro em 2026-12-26 23:23:27) |
| 2026-12-26 23:25:27 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Started: Container started (6x, primeiro em 2026-12-26 23:23:27) |
| 2026-12-26 23:25:37 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-26 23:23:37) |
| 2026-12-26 23:29:37 | Pod/liveness-7b94f5649c-rqpkc | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-rqpkc_triagem-lab(78a921c6-65ab-4e3d-a0b2-b7d88b46d9b0) (10x, primeiro em 2026-12-26 23:23:57) |
| 2026-12-26 23:30:01 | container/web | execução anterior iniciou |
| 2026-12-26 23:30:01 | Pod/liveness-7b94f5649c-rqpkc | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-26 23:23:37) |
| 2026-12-26 23:30:12 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 23:30:12 |
| 2026-12-26 23:30:12 | Pod/liveness-7b94f5649c-rqpkc | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (16x, primeiro em 2026-12-26 23:23:32) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4590 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-27T02:30:01.225565668Z 2026/12/27 02:30:01 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-27T02:30:01.225567251Z 2026/12/27 02:30:01 [notice] 1#1: start worker processes
2026-12-27T02:30:01.225649912Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 37
2026-12-27T02:30:01.225692992Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 38
2026-12-27T02:30:01.225770403Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 39
2026-12-27T02:30:01.226031010Z 2026/12/27 02:30:01 [notice] 1#1: start worker process 40
2026-12-27T02:30:07.934994967Z 2026/12/27 02:30:07 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-27T02:30:12.937485900Z 2026/12/27 02:30:12 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-27T02:30:12.937485900Z 10.244.2.1 - - [27/Dec/2026:02:30:12 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-27T02:30:12.946854899Z 2026/12/27 02:30:12 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-27T02:30:12.946907270Z 2026/12/27 02:30:12 [notice] 37#37: gracefully shutting down
2026-12-27T02:30:12.946909604Z 2026/12/27 02:30:12 [notice] 38#38: gracefully shutting down
2026-12-27T02:30:12.948253716Z 2026/12/27 02:30:12 [notice] 38#38: exiting
2026-12-27T02:30:12.948277381Z 2026/12/27 02:30:12 [notice] 40#40: gracefully shutting down
2026-12-27T02:30:12.948279006Z 2026/12/27 02:30:12 [notice] 37#37: exiting
2026-12-27T02:30:12.948280256Z 2026/12/27 02:30:12 [notice] 40#40: exiting
2026-12-27T02:30:12.948281214Z 2026/12/27 02:30:12 [notice] 38#38: exit
2026-12-27T02:30:12.948282381Z 2026/12/27 02:30:12 [notice] 40#40: exit
2026-12-27T02:30:12.948283797Z 2026/12/27 02:30:12 [notice] 37#37: exit
2026-12-27T02:30:12.948284714Z 2026/12/27 02:30:12 [notice] 39#39: gracefully shutting down
2026-12-27T02:30:12.948285631Z 2026/12/27 02:30:12 [notice] 39#39: exiting
2026-12-27T02:30:12.948286547Z 2026/12/27 02:30:12 [notice] 39#39: exit
2026-12-27T02:30:12.958162844Z 2026/12/27 02:30:12 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-27T02:30:12.958202633Z 2026/12/27 02:30:12 [notice] 1#1: worker process 37 exited with code 0
2026-12-27T02:30:12.958211424Z 2026/12/27 02:30:12 [notice] 1#1: worker process 38 exited with code 0
2026-12-27T02:30:12.958305667Z 2026/12/27 02:30:12 [notice] 1#1: signal 29 (SIGIO) received
2026-12-27T02:30:12.959914636Z 2026/12/27 02:30:12 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-27T02:30:12.959931385Z 2026/12/27 02:30:12 [notice] 1#1: worker process 40 exited with code 0
2026-12-27T02:30:12.960030961Z 2026/12/27 02:30:12 [notice] 1#1: worker process 39 exited with code 0
2026-12-27T02:30:12.960182283Z 2026/12/27 02:30:12 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
