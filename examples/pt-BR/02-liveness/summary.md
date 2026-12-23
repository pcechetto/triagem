# Evidências: pod triagem-lab/liveness-7b94f5649c-kl7c4

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 23:07:33
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-kl7c4`, resolvido como Pod triagem-lab/liveness-7b94f5649c-kl7c4
  - Pod triagem-lab/liveness-7b94f5649c-kl7c4 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-kl7c4, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/10/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/10/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-kl7c4`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-kl7c4 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 23:06:17: condição Ready=False (ContainersNotReady)
- 2026-12-22 23:06:17: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:06:16: Pod/liveness-7b94f5649c-kl7c4: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-22 23:07:22: Pod/liveness-7b94f5649c-kl7c4: BackOff 5x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-kl7c4_triagem-lab(4992dcbf-6e84-4219-9a68-b5261606b08d)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 23:04:36
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-22 23:04:36, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-22 23:06:16 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:04:36 |  |
| Initialized | True |  | 2026-12-22 23:04:36 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:06:17 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:06:17 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 23:04:36 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:31 | kubelet is posting ready status |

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
| triagem-lab/exitszero-6765dbb7cb-rk69n | Running | 1/1 | 5 | Completed | 16 Mi |
| triagem-lab/liveness-7b94f5649c-kl7c4 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-nzg2q | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-gv9vj | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-p6d9s | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 23:04:19 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-22 23:04:21 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 23:04:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 23:04:36 | Pod/liveness-7b94f5649c-kl7c4 | pod criado |
| 2026-12-22 23:04:36 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-kl7c4 to triagem-worker |
| 2026-12-22 23:04:36 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 23:04:36 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-kl7c4 |
| 2026-12-22 23:04:44 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.149s (7.538s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 23:06:06 | container/web | execução anterior iniciou |
| 2026-12-22 23:06:06 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Created: Container created (6x, primeiro em 2026-12-22 23:04:44) |
| 2026-12-22 23:06:06 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Started: Container started (6x, primeiro em 2026-12-22 23:04:44) |
| 2026-12-22 23:06:06 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-22 23:04:56) |
| 2026-12-22 23:06:16 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 23:06:16 |
| 2026-12-22 23:06:16 | Pod/liveness-7b94f5649c-kl7c4 | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-22 23:04:51) |
| 2026-12-22 23:06:16 | Pod/liveness-7b94f5649c-kl7c4 | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-22 23:04:56) |
| 2026-12-22 23:07:22 | Pod/liveness-7b94f5649c-kl7c4 | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-kl7c4_triagem-lab(4992dcbf-6e84-4219-9a68-b5261606b08d) (5x, primeiro em 2026-12-22 23:05:26) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-23T02:06:06.780996273Z 2026/12/23 02:06:06 [notice] 1#1: start worker processes
2026-12-23T02:06:06.781012350Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 37
2026-12-23T02:06:06.781013892Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 38
2026-12-23T02:06:06.781014808Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 39
2026-12-23T02:06:06.781015683Z 2026/12/23 02:06:06 [notice] 1#1: start worker process 40
2026-12-23T02:06:11.692998366Z 2026/12/23 02:06:11 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-23T02:06:16.693101800Z 2026/12/23 02:06:16 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2026-12-23T02:06:16.693253172Z 10.244.3.1 - - [23/Dec/2026:02:06:16 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-23T02:06:16.704039093Z 2026/12/23 02:06:16 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-23T02:06:16.704091203Z 2026/12/23 02:06:16 [notice] 38#38: gracefully shutting down
2026-12-23T02:06:16.704097993Z 2026/12/23 02:06:16 [notice] 38#38: exiting
2026-12-23T02:06:16.704116029Z 2026/12/23 02:06:16 [notice] 40#40: gracefully shutting down
2026-12-23T02:06:16.704118737Z 2026/12/23 02:06:16 [notice] 37#37: gracefully shutting down
2026-12-23T02:06:16.704121569Z 2026/12/23 02:06:16 [notice] 40#40: exiting
2026-12-23T02:06:16.704124443Z 2026/12/23 02:06:16 [notice] 37#37: exiting
2026-12-23T02:06:16.704127484Z 2026/12/23 02:06:16 [notice] 40#40: exit
2026-12-23T02:06:16.704130067Z 2026/12/23 02:06:16 [notice] 38#38: exit
2026-12-23T02:06:16.704132608Z 2026/12/23 02:06:16 [notice] 37#37: exit
2026-12-23T02:06:16.704135482Z 2026/12/23 02:06:16 [notice] 39#39: gracefully shutting down
2026-12-23T02:06:16.704138231Z 2026/12/23 02:06:16 [notice] 39#39: exiting
2026-12-23T02:06:16.704140814Z 2026/12/23 02:06:16 [notice] 39#39: exit
2026-12-23T02:06:16.713487656Z 2026/12/23 02:06:16 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-23T02:06:16.713524896Z 2026/12/23 02:06:16 [notice] 1#1: worker process 40 exited with code 0
2026-12-23T02:06:16.714246934Z 2026/12/23 02:06:16 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-23T02:06:16.714260388Z 2026/12/23 02:06:16 [notice] 1#1: worker process 38 exited with code 0
2026-12-23T02:06:16.714271385Z 2026/12/23 02:06:16 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-23T02:06:16.716222855Z 2026/12/23 02:06:16 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-23T02:06:16.716234851Z 2026/12/23 02:06:16 [notice] 1#1: worker process 39 exited with code 0
2026-12-23T02:06:16.716281421Z 2026/12/23 02:06:16 [notice] 1#1: worker process 37 exited with code 0
2026-12-23T02:06:16.716458119Z 2026/12/23 02:06:16 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
