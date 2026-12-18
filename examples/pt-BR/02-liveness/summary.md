# Evidências: pod triagem-lab/liveness-7b94f5649c-wnhlk

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-18 11:27:35
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.5.1
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-wnhlk`, resolvido como Pod triagem-lab/liveness-7b94f5649c-wnhlk
  - Pod triagem-lab/liveness-7b94f5649c-wnhlk existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-wnhlk, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-wnhlk`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-wnhlk -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-18 11:27:00: condição Ready=False (ContainersNotReady)
- 2026-12-18 11:27:00: condição ContainersReady=False (ContainersNotReady)
- 2026-12-18 11:27:00: Pod/liveness-7b94f5649c-wnhlk: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-18 11:27:00: Pod/liveness-7b94f5649c-wnhlk: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-wnhlk_triagem-lab(be857e89-0d06-4886-9ea9-bde2b6ca0d6c)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-18 11:24:49
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-18 11:24:49, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-18 11:27:00 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 11:24:50 |  |
| Initialized | True |  | 2026-12-18 11:24:49 |  |
| Ready | False | ContainersNotReady | 2026-12-18 11:27:00 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 11:27:00 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-18 11:24:49 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 11:24:33 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 11:24:33 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 11:24:33 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 11:24:45 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-wnhlk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-fpjbj | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-bmngm | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-6cd9z | Running | 1/1 | 0 | - | 0 |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-18 11:24:35 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 11:24:45 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 11:24:49 | Pod/liveness-7b94f5649c-wnhlk | pod criado |
| 2026-12-18 11:24:49 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-wnhlk to triagem-worker2 |
| 2026-12-18 11:24:49 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-wnhlk |
| 2026-12-18 11:24:50 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-18 11:24:54 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.559s (4.559s including waiting). Image size: 21832241 bytes. |
| 2026-12-18 11:26:51 | container/web | execução anterior iniciou |
| 2026-12-18 11:26:51 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Created: Container created (6x, primeiro em 2026-12-18 11:24:54) |
| 2026-12-18 11:26:51 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Started: Container started (6x, primeiro em 2026-12-18 11:24:54) |
| 2026-12-18 11:26:51 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-18 11:25:05) |
| 2026-12-18 11:27:00 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-18 11:27:00 |
| 2026-12-18 11:27:00 | Pod/liveness-7b94f5649c-wnhlk | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-18 11:25:00) |
| 2026-12-18 11:27:00 | Pod/liveness-7b94f5649c-wnhlk | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-18 11:25:05) |
| 2026-12-18 11:27:00 | Pod/liveness-7b94f5649c-wnhlk | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-wnhlk_triagem-lab(be857e89-0d06-4886-9ea9-bde2b6ca0d6c) (6x, primeiro em 2026-12-18 11:25:35) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4590 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4590 bytes).

````
2026-12-18T14:26:51.244649999Z 2026/12/18 14:26:51 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-18T14:26:51.244660708Z 2026/12/18 14:26:51 [notice] 1#1: start worker processes
2026-12-18T14:26:51.244693210Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 37
2026-12-18T14:26:51.244765464Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 38
2026-12-18T14:26:51.244832134Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 39
2026-12-18T14:26:51.244912930Z 2026/12/18 14:26:51 [notice] 1#1: start worker process 40
2026-12-18T14:26:55.179742078Z 2026/12/18 14:26:55 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-18T14:27:00.180545638Z 2026/12/18 14:27:00 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-18T14:27:00.180545596Z 10.244.2.1 - - [18/Dec/2026:14:27:00 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-18T14:27:00.196258962Z 2026/12/18 14:27:00 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-18T14:27:00.196331632Z 2026/12/18 14:27:00 [notice] 38#38: gracefully shutting down
2026-12-18T14:27:00.196334298Z 2026/12/18 14:27:00 [notice] 37#37: gracefully shutting down
2026-12-18T14:27:00.196336173Z 2026/12/18 14:27:00 [notice] 38#38: exiting
2026-12-18T14:27:00.196337173Z 2026/12/18 14:27:00 [notice] 37#37: exiting
2026-12-18T14:27:00.196338007Z 2026/12/18 14:27:00 [notice] 40#40: gracefully shutting down
2026-12-18T14:27:00.196338965Z 2026/12/18 14:27:00 [notice] 37#37: exit
2026-12-18T14:27:00.196339882Z 2026/12/18 14:27:00 [notice] 40#40: exiting
2026-12-18T14:27:00.196340674Z 2026/12/18 14:27:00 [notice] 38#38: exit
2026-12-18T14:27:00.196341465Z 2026/12/18 14:27:00 [notice] 40#40: exit
2026-12-18T14:27:00.196939407Z 2026/12/18 14:27:00 [notice] 39#39: gracefully shutting down
2026-12-18T14:27:00.197158624Z 2026/12/18 14:27:00 [notice] 39#39: exiting
2026-12-18T14:27:00.197660229Z 2026/12/18 14:27:00 [notice] 39#39: exit
2026-12-18T14:27:00.207843905Z 2026/12/18 14:27:00 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-18T14:27:00.207872156Z 2026/12/18 14:27:00 [notice] 1#1: worker process 40 exited with code 0
2026-12-18T14:27:00.207879448Z 2026/12/18 14:27:00 [notice] 1#1: signal 29 (SIGIO) received
2026-12-18T14:27:00.213626605Z 2026/12/18 14:27:00 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-18T14:27:00.213640564Z 2026/12/18 14:27:00 [notice] 1#1: worker process 37 exited with code 0
2026-12-18T14:27:00.213642730Z 2026/12/18 14:27:00 [notice] 1#1: worker process 38 exited with code 0
2026-12-18T14:27:00.213644481Z 2026/12/18 14:27:00 [notice] 1#1: worker process 39 exited with code 0
2026-12-18T14:27:00.213646147Z 2026/12/18 14:27:00 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
