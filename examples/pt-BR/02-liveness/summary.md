# Evidências: pod triagem-lab/liveness-7b94f5649c-x76wk

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:37:06
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-x76wk`, resolvido como Pod triagem-lab/liveness-7b94f5649c-x76wk
  - Pod triagem-lab/liveness-7b94f5649c-x76wk existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2026-12-26 15:36:45
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 12x em Pod/liveness-7b94f5649c-x76wk, último em 2026-12-26 15:36:45; BackOff 6x em Pod/liveness-7b94f5649c-x76wk, último em 2026-12-26 15:36:46
- Log de `web`: 48 linha(s) coletada(s), 2 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 48 linha(s) coletada(s), 2 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 15:36:46: condição Ready=False (ContainersNotReady)
- 2026-12-26 15:36:46: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:36:45: Pod/liveness-7b94f5649c-x76wk: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2026-12-26 15:36:46: Pod/liveness-7b94f5649c-x76wk: BackOff 6x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-x76wk_triagem-lab(cdade05f-05a8-4df4-a3b2-9fe5da38d210)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-x76wk, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-x76wk`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-x76wk -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 15:34:24
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-26 15:34:24, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-26 15:36:45 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:25 |  |
| Initialized | True |  | 2026-12-26 15:34:24 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:36:46 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:36:46 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 15:34:24 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:19 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 130 Mi | 2.2% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-x76wk | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-8l6ww | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-hz8vk | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-l2dr6 | Running | 0/1 | 4 | StartError | 8 Mi |
| kube-system/kindnet-xs9h2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5tzrj | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-kccdc | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:09 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 15:34:19 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 15:34:24 | Pod/liveness-7b94f5649c-x76wk | pod criado |
| 2026-12-26 15:34:24 | Pod/liveness-7b94f5649c-x76wk | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-x76wk to triagem-worker2 |
| 2026-12-26 15:34:24 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-x76wk |
| 2026-12-26 15:34:25 | Pod/liveness-7b94f5649c-x76wk | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 15:34:29 | Pod/liveness-7b94f5649c-x76wk | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.397s (4.397s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 15:36:34 | container/web | execução anterior iniciou |
| 2026-12-26 15:36:34 | Pod/liveness-7b94f5649c-x76wk | [Normal] Created: Container created (6x, primeiro em 2026-12-26 15:34:29) |
| 2026-12-26 15:36:34 | Pod/liveness-7b94f5649c-x76wk | [Normal] Started: Container started (6x, primeiro em 2026-12-26 15:34:29) |
| 2026-12-26 15:36:34 | Pod/liveness-7b94f5649c-x76wk | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 15:34:40) |
| 2026-12-26 15:36:45 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 15:36:45 |
| 2026-12-26 15:36:45 | Pod/liveness-7b94f5649c-x76wk | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2026-12-26 15:34:35) |
| 2026-12-26 15:36:45 | Pod/liveness-7b94f5649c-x76wk | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-26 15:34:40) |
| 2026-12-26 15:36:46 | Pod/liveness-7b94f5649c-x76wk | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-x76wk_triagem-lab(cdade05f-05a8-4df4-a3b2-9fe5da38d210) (6x, primeiro em 2026-12-26 15:35:10) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4978 bytes).

### web, execução anterior (previous)

48 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4978 bytes).

````
2026-12-26T18:36:34.695577301Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 37
2026-12-26T18:36:34.695616215Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 38
2026-12-26T18:36:34.695678086Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 39
2026-12-26T18:36:34.695698585Z 2026/12/26 18:36:34 [notice] 1#1: start worker process 40
2026-12-26T18:36:40.061586322Z 2026/12/26 18:36:40 [error] 38#38: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-26T18:36:45.062238277Z 2026/12/26 18:36:45 [error] 37#37: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-26T18:36:45.062336687Z 10.244.2.1 - - [26/Dec/2026:18:36:45 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-26T18:36:45.071676889Z 2026/12/26 18:36:45 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T18:36:45.071713136Z 2026/12/26 18:36:45 [notice] 37#37: gracefully shutting down
2026-12-26T18:36:45.071724844Z 2026/12/26 18:36:45 [notice] 37#37: exiting
2026-12-26T18:36:45.071726760Z 2026/12/26 18:36:45 [notice] 38#38: gracefully shutting down
2026-12-26T18:36:45.071730427Z 2026/12/26 18:36:45 [notice] 38#38: exiting
2026-12-26T18:36:45.071927331Z 2026/12/26 18:36:45 [notice] 37#37: exit
2026-12-26T18:36:45.071935497Z 2026/12/26 18:36:45 [notice] 38#38: exit
2026-12-26T18:36:45.072513961Z 2026/12/26 18:36:45 [notice] 39#39: gracefully shutting down
2026-12-26T18:36:45.072557500Z 2026/12/26 18:36:45 [notice] 39#39: exiting
2026-12-26T18:36:45.072663910Z 2026/12/26 18:36:45 [notice] 39#39: exit
2026-12-26T18:36:45.073702927Z 2026/12/26 18:36:45 [notice] 40#40: gracefully shutting down
2026-12-26T18:36:45.074021532Z 2026/12/26 18:36:45 [notice] 40#40: exiting
2026-12-26T18:36:45.074696448Z 2026/12/26 18:36:45 [notice] 40#40: exit
2026-12-26T18:36:45.082345339Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T18:36:45.082366880Z 2026/12/26 18:36:45 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T18:36:45.086084895Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T18:36:45.086100977Z 2026/12/26 18:36:45 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T18:36:45.087969192Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T18:36:45.088011315Z 2026/12/26 18:36:45 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T18:36:45.088014106Z 2026/12/26 18:36:45 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-26T18:36:45.088173596Z 2026/12/26 18:36:45 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T18:36:45.088178179Z 2026/12/26 18:36:45 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T18:36:45.088342127Z 2026/12/26 18:36:45 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
