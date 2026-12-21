# Evidências: pod triagem-lab/liveness-7b94f5649c-gwvt2

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 19:49:16
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.7.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-gwvt2`, resolvido como Pod triagem-lab/liveness-7b94f5649c-gwvt2
  - Pod triagem-lab/liveness-7b94f5649c-gwvt2 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-gwvt2, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/8/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/8/count`: `14`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `6`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-gwvt2`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-gwvt2 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-21 19:48:09: condição Ready=False (ContainersNotReady)
- 2026-12-21 19:48:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 19:48:09: Pod/liveness-7b94f5649c-gwvt2: Unhealthy 14x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-21 19:48:09: Pod/liveness-7b94f5649c-gwvt2: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-gwvt2_triagem-lab(5ba3a638-9529-4b19-b87f-bb09b80fe61e)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-21 19:45:04
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-21 19:45:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-21 19:48:09 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 19:45:04 |  |
| Initialized | True |  | 2026-12-21 19:45:04 |  |
| Ready | False | ContainersNotReady | 2026-12-21 19:48:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 19:48:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-21 19:45:04 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 19:39:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 19:39:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 19:39:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 19:40:08 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-gwvt2 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-9clz8 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-n6tsp | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-hgw64 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-4k8xw | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 19:39:58 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-21 19:40:08 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-21 19:45:04 | Pod/liveness-7b94f5649c-gwvt2 | pod criado |
| 2026-12-21 19:45:04 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-gwvt2 to triagem-worker |
| 2026-12-21 19:45:04 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-gwvt2 |
| 2026-12-21 19:46:24 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Created: Container created (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:46:24 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Started: Container started (6x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:46:34 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-21 19:45:14) |
| 2026-12-21 19:47:59 | container/web | execução anterior iniciou |
| 2026-12-21 19:47:59 | Pod/liveness-7b94f5649c-gwvt2 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-21 19:45:04) |
| 2026-12-21 19:48:09 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-21 19:48:09 |
| 2026-12-21 19:48:09 | Pod/liveness-7b94f5649c-gwvt2 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (14x, primeiro em 2026-12-21 19:45:09) |
| 2026-12-21 19:48:09 | Pod/liveness-7b94f5649c-gwvt2 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-gwvt2_triagem-lab(5ba3a638-9529-4b19-b87f-bb09b80fe61e) (6x, primeiro em 2026-12-21 19:45:44) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4980 bytes).

### web, execução anterior (previous)

48 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4980 bytes).

````
2026-12-21T22:47:59.709998350Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 38
2026-12-21T22:47:59.710208273Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 39
2026-12-21T22:47:59.710210690Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 40
2026-12-21T22:47:59.710211315Z 2026/12/21 22:47:59 [notice] 1#1: start worker process 41
2026-12-21T22:48:04.659620592Z 2026/12/21 22:48:04 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.12:80"
2026-12-21T22:48:09.659035392Z 2026/12/21 22:48:09 [error] 39#39: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.12:80"
2026-12-21T22:48:09.659112894Z 10.244.3.1 - - [21/Dec/2026:22:48:09 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-21T22:48:09.668266776Z 2026/12/21 22:48:09 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-21T22:48:09.668312611Z 2026/12/21 22:48:09 [notice] 38#38: gracefully shutting down
2026-12-21T22:48:09.668315736Z 2026/12/21 22:48:09 [notice] 41#41: gracefully shutting down
2026-12-21T22:48:09.668319111Z 2026/12/21 22:48:09 [notice] 38#38: exiting
2026-12-21T22:48:09.668321027Z 2026/12/21 22:48:09 [notice] 41#41: exiting
2026-12-21T22:48:09.668784624Z 2026/12/21 22:48:09 [notice] 40#40: gracefully shutting down
2026-12-21T22:48:09.668798416Z 2026/12/21 22:48:09 [notice] 40#40: exiting
2026-12-21T22:48:09.668800791Z 2026/12/21 22:48:09 [notice] 41#41: exit
2026-12-21T22:48:09.668802583Z 2026/12/21 22:48:09 [notice] 38#38: exit
2026-12-21T22:48:09.668804333Z 2026/12/21 22:48:09 [notice] 39#39: gracefully shutting down
2026-12-21T22:48:09.668805874Z 2026/12/21 22:48:09 [notice] 40#40: exit
2026-12-21T22:48:09.668807708Z 2026/12/21 22:48:09 [notice] 39#39: exiting
2026-12-21T22:48:09.668809333Z 2026/12/21 22:48:09 [notice] 39#39: exit
2026-12-21T22:48:09.679515550Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-21T22:48:09.679579927Z 2026/12/21 22:48:09 [notice] 1#1: worker process 39 exited with code 0
2026-12-21T22:48:09.680558454Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-21T22:48:09.680597872Z 2026/12/21 22:48:09 [notice] 1#1: worker process 38 exited with code 0
2026-12-21T22:48:09.681498022Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-21T22:48:09.681536190Z 2026/12/21 22:48:09 [notice] 1#1: worker process 41 exited with code 0
2026-12-21T22:48:09.681539232Z 2026/12/21 22:48:09 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-21T22:48:09.683420534Z 2026/12/21 22:48:09 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-21T22:48:09.683441368Z 2026/12/21 22:48:09 [notice] 1#1: worker process 40 exited with code 0
2026-12-21T22:48:09.683591122Z 2026/12/21 22:48:09 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
