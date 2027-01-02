# Evidências: pod triagem-lab/liveness-7b94f5649c-lqs8q

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:41:20
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-lqs8q`, resolvido como Pod triagem-lab/liveness-7b94f5649c-lqs8q
  - Pod triagem-lab/liveness-7b94f5649c-lqs8q existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2027-01-01 22:40:14
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 12x em Pod/liveness-7b94f5649c-lqs8q, último em 2027-01-01 22:40:14; BackOff 4x em Pod/liveness-7b94f5649c-lqs8q, último em 2027-01-01 22:40:15
- Log de `web`: 45 linha(s) coletada(s), 2 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 45 linha(s) coletada(s), 2 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2027-01-01 22:40:15: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:40:15: condição ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:40:14: Pod/liveness-7b94f5649c-lqs8q: Unhealthy 12x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404
- 2027-01-01 22:40:15: Pod/liveness-7b94f5649c-lqs8q: BackOff 4x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-lqs8q_triagem-lab(94dac54f-7847-4025-a8cd-68e4fc533baa)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-lqs8q, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/9/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/9/count`: `12`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-lqs8q`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-lqs8q -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2027-01-01 22:38:38
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2027-01-01 22:38:38, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2027-01-01 22:40:14 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:38 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:40:15 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:40:15 | containers with unready status: [web] |
| PodScheduled | True |  | 2027-01-01 22:38:38 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 260m | 6.5% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-4k4ts | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fhbnv | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fm882 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-j66jn | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-twmr8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-x7np4 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-zttfq | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-6nx9p | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-bpm4q | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-4b8rk | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9v48h | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f465l | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gsbmb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-h4k75 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lfgc7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lwlns | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rbhcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rk6wc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rpqc4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rzfdg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-sl2w4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-wbb8t | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2027-01-01 22:38:38 | Pod/liveness-7b94f5649c-lqs8q | pod criado |
| 2027-01-01 22:38:38 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-lqs8q to triagem-worker |
| 2027-01-01 22:38:38 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-lqs8q |
| 2027-01-01 22:38:39 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2027-01-01 22:38:43 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.23s (4.23s including waiting). Image size: 21832241 bytes. |
| 2027-01-01 22:40:04 | container/web | execução anterior iniciou |
| 2027-01-01 22:40:04 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Created: Container created (6x, primeiro em 2027-01-01 22:38:43) |
| 2027-01-01 22:40:04 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Started: Container started (6x, primeiro em 2027-01-01 22:38:43) |
| 2027-01-01 22:40:04 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2027-01-01 22:38:54) |
| 2027-01-01 22:40:14 | container/web | execução anterior terminou: Completed, exit 0, fim 2027-01-01 22:40:14 |
| 2027-01-01 22:40:14 | Pod/liveness-7b94f5649c-lqs8q | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (12x, primeiro em 2027-01-01 22:38:49) |
| 2027-01-01 22:40:14 | Pod/liveness-7b94f5649c-lqs8q | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2027-01-01 22:38:54) |
| 2027-01-01 22:40:15 | Pod/liveness-7b94f5649c-lqs8q | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-lqs8q_triagem-lab(94dac54f-7847-4025-a8cd-68e4fc533baa) (4x, primeiro em 2027-01-01 22:39:24) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4692 bytes).

### web, execução anterior (previous)

45 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4692 bytes).

````
2027-01-02T01:40:04.407266859Z 2027/01/02 01:40:04 [notice] 1#1: start worker processes
2027-01-02T01:40:04.407267317Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 37
2027-01-02T01:40:04.407267776Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 38
2027-01-02T01:40:04.407268234Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 39
2027-01-02T01:40:04.407268693Z 2027/01/02 01:40:04 [notice] 1#1: start worker process 40
2027-01-02T01:40:09.279596181Z 2027/01/02 01:40:09 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2027-01-02T01:40:14.279885386Z 2027/01/02 01:40:14 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.3.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.3.2:80"
2027-01-02T01:40:14.279885428Z 10.244.3.1 - - [02/Jan/2027:01:40:14 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2027-01-02T01:40:14.289875765Z 2027/01/02 01:40:14 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2027-01-02T01:40:14.291499073Z 2027/01/02 01:40:14 [notice] 37#37: gracefully shutting down
2027-01-02T01:40:14.291521367Z 2027/01/02 01:40:14 [notice] 37#37: exiting
2027-01-02T01:40:14.291523284Z 2027/01/02 01:40:14 [notice] 38#38: gracefully shutting down
2027-01-02T01:40:14.291524951Z 2027/01/02 01:40:14 [notice] 38#38: exiting
2027-01-02T01:40:14.291526576Z 2027/01/02 01:40:14 [notice] 38#38: exit
2027-01-02T01:40:14.291769854Z 2027/01/02 01:40:14 [notice] 37#37: exit
2027-01-02T01:40:14.291959375Z 2027/01/02 01:40:14 [notice] 39#39: gracefully shutting down
2027-01-02T01:40:14.291963417Z 2027/01/02 01:40:14 [notice] 39#39: exiting
2027-01-02T01:40:14.291977377Z 2027/01/02 01:40:14 [notice] 39#39: exit
2027-01-02T01:40:14.292632576Z 2027/01/02 01:40:14 [notice] 40#40: gracefully shutting down
2027-01-02T01:40:14.292681957Z 2027/01/02 01:40:14 [notice] 40#40: exiting
2027-01-02T01:40:14.292796095Z 2027/01/02 01:40:14 [notice] 40#40: exit
2027-01-02T01:40:14.305125613Z 2027/01/02 01:40:14 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2027-01-02T01:40:14.305137114Z 2027/01/02 01:40:14 [notice] 1#1: worker process 37 exited with code 0
2027-01-02T01:40:14.305138281Z 2027/01/02 01:40:14 [notice] 1#1: worker process 40 exited with code 0
2027-01-02T01:40:14.305143073Z 2027/01/02 01:40:14 [notice] 1#1: signal 29 (SIGIO) received
2027-01-02T01:40:14.305144156Z 2027/01/02 01:40:14 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2027-01-02T01:40:14.307141299Z 2027/01/02 01:40:14 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2027-01-02T01:40:14.307147591Z 2027/01/02 01:40:14 [notice] 1#1: worker process 38 exited with code 0
2027-01-02T01:40:14.307148925Z 2027/01/02 01:40:14 [notice] 1#1: worker process 39 exited with code 0
2027-01-02T01:40:14.307197888Z 2027/01/02 01:40:14 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
