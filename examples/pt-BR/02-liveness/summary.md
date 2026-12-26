# Evidências: pod triagem-lab/liveness-7b94f5649c-2w492

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:07:50
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-2w492`, resolvido como Pod triagem-lab/liveness-7b94f5649c-2w492
  - Pod triagem-lab/liveness-7b94f5649c-2w492 existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-26 16:07:16
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 14x em Pod/liveness-7b94f5649c-2w492, último em 2026-12-26 16:07:16; BackOff 9x em Pod/liveness-7b94f5649c-2w492, último em 2026-12-26 16:07:16
- Log de `web`: 46 linha(s) coletada(s), 2 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 46 linha(s) coletada(s), 2 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 16:07:16: condição Ready=False (ContainersNotReady)
- 2026-12-26 16:07:16: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:07:16: Pod/liveness-7b94f5649c-2w492: Unhealthy 14x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 16:07:16: Pod/liveness-7b94f5649c-2w492: BackOff 9x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-2w492_triagem-lab(34e852d3-ef03-40f1-827a-146ac16a625a)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-2w492, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-2w492`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-2w492 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 16:03:30
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-26 16:03:30, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-26 16:07:16 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:31 |  |
| Initialized | True |  | 2026-12-26 16:03:30 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:07:16 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:07:16 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 16:03:30 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-2w492 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-j2vtg | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2pgm5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-kqldv | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-d8bpn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jdldt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kgr4p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-psd27 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s86r5 | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-qk9zw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-r5s7c | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-56qsh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6j5qq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6jq7f | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-c8zln | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d5nx4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dx296 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f7wvh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lkwjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pkkm8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-q9bl5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-swz58 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xp5l2 | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 16:03:30 | Pod/liveness-7b94f5649c-2w492 | pod criado |
| 2026-12-26 16:03:30 | Pod/liveness-7b94f5649c-2w492 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-2w492 to triagem-worker |
| 2026-12-26 16:03:30 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-2w492 |
| 2026-12-26 16:03:31 | Pod/liveness-7b94f5649c-2w492 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 16:03:35 | Pod/liveness-7b94f5649c-2w492 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.288s (4.288s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 16:05:38 | Pod/liveness-7b94f5649c-2w492 | [Normal] Created: Container created (6x, primeiro em 2026-12-26 16:03:35) |
| 2026-12-26 16:05:38 | Pod/liveness-7b94f5649c-2w492 | [Normal] Started: Container started (6x, primeiro em 2026-12-26 16:03:35) |
| 2026-12-26 16:05:38 | Pod/liveness-7b94f5649c-2w492 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 16:03:46) |
| 2026-12-26 16:05:46 | Pod/liveness-7b94f5649c-2w492 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-26 16:03:46) |
| 2026-12-26 16:07:08 | container/web | execução anterior iniciou |
| 2026-12-26 16:07:16 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 16:07:16 |
| 2026-12-26 16:07:16 | Pod/liveness-7b94f5649c-2w492 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, primeiro em 2026-12-26 16:03:41) |
| 2026-12-26 16:07:16 | Pod/liveness-7b94f5649c-2w492 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-2w492_triagem-lab(34e852d3-ef03-40f1-827a-146ac16a625a) (9x, primeiro em 2026-12-26 16:04:16) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-26T19:07:08.569130825Z 2026/12/26 19:07:08 [notice] 1#1: start worker processes
2026-12-26T19:07:08.569473197Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 37
2026-12-26T19:07:08.569476280Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 38
2026-12-26T19:07:08.569476905Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 39
2026-12-26T19:07:08.569477405Z 2026/12/26 19:07:08 [notice] 1#1: start worker process 40
2026-12-26T19:07:11.233840109Z 2026/12/26 19:07:11 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.4.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.4.2:80"
2026-12-26T19:07:16.235520109Z 2026/12/26 19:07:16 [error] 40#40: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.4.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.4.2:80"
2026-12-26T19:07:16.235648025Z 10.244.4.1 - - [26/Dec/2026:19:07:16 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T19:07:16.245044942Z 2026/12/26 19:07:16 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T19:07:16.245807727Z 2026/12/26 19:07:16 [notice] 37#37: gracefully shutting down
2026-12-26T19:07:16.245828351Z 2026/12/26 19:07:16 [notice] 37#37: exiting
2026-12-26T19:07:16.245831560Z 2026/12/26 19:07:16 [notice] 38#38: gracefully shutting down
2026-12-26T19:07:16.245833393Z 2026/12/26 19:07:16 [notice] 38#38: exiting
2026-12-26T19:07:16.245835435Z 2026/12/26 19:07:16 [notice] 37#37: exit
2026-12-26T19:07:16.245837476Z 2026/12/26 19:07:16 [notice] 38#38: exit
2026-12-26T19:07:16.245839351Z 2026/12/26 19:07:16 [notice] 39#39: gracefully shutting down
2026-12-26T19:07:16.245845268Z 2026/12/26 19:07:16 [notice] 39#39: exiting
2026-12-26T19:07:16.245847351Z 2026/12/26 19:07:16 [notice] 39#39: exit
2026-12-26T19:07:16.246797885Z 2026/12/26 19:07:16 [notice] 40#40: gracefully shutting down
2026-12-26T19:07:16.246812218Z 2026/12/26 19:07:16 [notice] 40#40: exiting
2026-12-26T19:07:16.246814051Z 2026/12/26 19:07:16 [notice] 40#40: exit
2026-12-26T19:07:16.254795731Z 2026/12/26 19:07:16 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T19:07:16.254823064Z 2026/12/26 19:07:16 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T19:07:16.254825439Z 2026/12/26 19:07:16 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T19:07:16.256902962Z 2026/12/26 19:07:16 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T19:07:16.256916795Z 2026/12/26 19:07:16 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T19:07:16.256931628Z 2026/12/26 19:07:16 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T19:07:16.258929902Z 2026/12/26 19:07:16 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T19:07:16.258939611Z 2026/12/26 19:07:16 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T19:07:16.259086484Z 2026/12/26 19:07:16 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
