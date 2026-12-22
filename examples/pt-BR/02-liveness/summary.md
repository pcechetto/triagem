# Evidências: pod triagem-lab/liveness-7b94f5649c-77lsj

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:56:45
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.0
- Alvo recebido: `triagem-lab/liveness-7b94f5649c-77lsj`, resolvido como Pod triagem-lab/liveness-7b94f5649c-77lsj
  - Pod triagem-lab/liveness-7b94f5649c-77lsj existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### LivenessProbeFailing: Pod/liveness-7b94f5649c-77lsj, container web

O kubelet reinicia o container web porque a liveness probe falha (HTTP probe failed with statuscode: 404): provavelmente a probe (httpGet http :80/does-not-exist) não corresponde ao que a aplicação serve, ou a aplicação não responde a tempo.

Evidências:

- `evidence.json` `/events/13/message`: `Liveness probe failed: HTTP probe failed with statuscode: 404`
- `evidence.json` `/events/13/count`: `34`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :80/does-not-exist`
- `evidence.json` `/pod/containers/0/restartCount`: `17`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod liveness-7b94f5649c-77lsj`
- veja o que a aplicação registrou antes de reiniciar: `kubectl -n triagem-lab logs liveness-7b94f5649c-77lsj -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação, e se initialDelaySeconds e timeoutSeconds dão tempo suficiente

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 00:54:42: condição Ready=False (ContainersNotReady)
- 2026-12-22 00:54:42: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:49:51: Pod/liveness-7b94f5649c-77lsj: BackOff 36x; última mensagem: Back-off restarting failed container web in pod liveness-7b94f5649c-77lsj_triagem-lab(5c00fe23-6fdc-4eb7-9a21-cebf5ad9f9c8)
- 2026-12-22 00:54:32: Pod/liveness-7b94f5649c-77lsj: Unhealthy 34x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 00:18:52
- Owner: Deployment/liveness (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/liveness-7b94f5649c (revisão 1, criado em 2026-12-22 00:18:52, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 17 | Completed, exit 0, fim 2026-12-22 00:54:42 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/does-not-exist (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:54:42 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:54:42 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:54:31 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:54:31 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:54:31 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:54:31 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 800 Mi | 13.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-77lsj | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-cqnct | Running | 0/1 | 12 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-wksrj | Running | 0/1 | 12 | Completed | 16 Mi |
| kube-system/kindnet-2hhn6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-7djhz | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7bcb4c4c96-7h2hg | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-sq459 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 00:18:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/liveness-7b94f5649c-77lsj | pod criado |
| 2026-12-22 00:18:52 | Pod/liveness-7b94f5649c-77lsj | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7b94f5649c-77lsj to triagem-worker |
| 2026-12-22 00:18:52 | Pod/liveness-7b94f5649c-77lsj | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 00:18:52 | ReplicaSet/liveness-7b94f5649c | [Normal] SuccessfulCreate: Created pod: liveness-7b94f5649c-77lsj |
| 2026-12-22 00:19:20 | Pod/liveness-7b94f5649c-77lsj | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.415s (27.913s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 00:21:27 | Pod/liveness-7b94f5649c-77lsj | [Normal] Started: Container started (6x, primeiro em 2026-12-22 00:19:20) |
| 2026-12-22 00:21:37 | Pod/liveness-7b94f5649c-77lsj | [Normal] Killing: Container web failed liveness probe, will be restarted (6x, primeiro em 2026-12-22 00:19:32) |
| 2026-12-22 00:49:51 | Pod/liveness-7b94f5649c-77lsj | [Warning] BackOff: Back-off restarting failed container web in pod liveness-7b94f5649c-77lsj_triagem-lab(5c00fe23-6fdc-4eb7-9a21-cebf5ad9f9c8) (36x, primeiro em 2026-12-22 00:20:02) |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, primeiro em 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Pod/liveness-7b94f5649c-77lsj | [Normal] Created: Container created (17x, primeiro em 2026-12-22 00:19:20) |
| 2026-12-22 00:54:21 | Pod/liveness-7b94f5649c-77lsj | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (16x, primeiro em 2026-12-22 00:19:32) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, primeiro em 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, primeiro em 2026-12-22 00:18:51) |
| 2026-12-22 00:54:32 | container/web | execução anterior iniciou |
| 2026-12-22 00:54:32 | Pod/liveness-7b94f5649c-77lsj | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (34x, primeiro em 2026-12-22 00:19:27) |
| 2026-12-22 00:54:42 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 00:54:42 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4784 bytes).

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4784 bytes).

````
2026-12-22T03:54:32.517503229Z 2026/12/22 03:54:32 [notice] 1#1: start worker processes
2026-12-22T03:54:32.517505937Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 37
2026-12-22T03:54:32.517506562Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 38
2026-12-22T03:54:32.517507062Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 39
2026-12-22T03:54:32.517507562Z 2026/12/22 03:54:32 [notice] 1#1: start worker process 40
2026-12-22T03:54:37.441319289Z 2026/12/22 03:54:37 [error] 37#37: *1 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T03:54:42.441407778Z 2026/12/22 03:54:42 [error] 38#38: *2 open() "/usr/share/nginx/html/does-not-exist" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /does-not-exist HTTP/1.1", host: "10.244.2.2:80"
2026-12-22T03:54:42.441511445Z 10.244.2.1 - - [22/Dec/2026:03:54:42 +0000] "GET /does-not-exist HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repeated 2 times]
2026-12-22T03:54:42.450854137Z 2026/12/22 03:54:42 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T03:54:42.450940596Z 2026/12/22 03:54:42 [notice] 38#38: gracefully shutting down
2026-12-22T03:54:42.450944513Z 2026/12/22 03:54:42 [notice] 38#38: exiting
2026-12-22T03:54:42.451995312Z 2026/12/22 03:54:42 [notice] 37#37: gracefully shutting down
2026-12-22T03:54:42.452012687Z 2026/12/22 03:54:42 [notice] 37#37: exiting
2026-12-22T03:54:42.452013812Z 2026/12/22 03:54:42 [notice] 38#38: exit
2026-12-22T03:54:42.452015271Z 2026/12/22 03:54:42 [notice] 37#37: exit
2026-12-22T03:54:42.452016396Z 2026/12/22 03:54:42 [notice] 39#39: gracefully shutting down
2026-12-22T03:54:42.452020979Z 2026/12/22 03:54:42 [notice] 39#39: exiting
2026-12-22T03:54:42.452022521Z 2026/12/22 03:54:42 [notice] 40#40: gracefully shutting down
2026-12-22T03:54:42.452023479Z 2026/12/22 03:54:42 [notice] 40#40: exiting
2026-12-22T03:54:42.452024604Z 2026/12/22 03:54:42 [notice] 39#39: exit
2026-12-22T03:54:42.452026646Z 2026/12/22 03:54:42 [notice] 40#40: exit
2026-12-22T03:54:42.465301449Z 2026/12/22 03:54:42 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T03:54:42.465346783Z 2026/12/22 03:54:42 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T03:54:42.470474195Z 2026/12/22 03:54:42 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T03:54:42.470543820Z 2026/12/22 03:54:42 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T03:54:42.470555695Z 2026/12/22 03:54:42 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T03:54:42.474283139Z 2026/12/22 03:54:42 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T03:54:42.474322056Z 2026/12/22 03:54:42 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T03:54:42.474337347Z 2026/12/22 03:54:42 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T03:54:42.474565057Z 2026/12/22 03:54:42 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
