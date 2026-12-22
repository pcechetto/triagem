# Evidências: pod triagem-lab/startup-ccfb9f6d9-25bcg

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 22:22:44
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.8.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-25bcg`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-25bcg
  - Pod triagem-lab/startup-ccfb9f6d9-25bcg existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-25bcg, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/10/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/10/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/11/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-25bcg`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-25bcg -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-21 22:18:28: condição Ready=False (ContainersNotReady)
- 2026-12-21 22:18:28: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:20:35: Pod/startup-ccfb9f6d9-25bcg: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-21 22:21:41: Pod/startup-ccfb9f6d9-25bcg: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-25bcg_triagem-lab(2ba14040-d0df-400e-b9d7-f62e454e03b2)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-21 22:18:28
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-21 22:18:28, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-21 22:22:05 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:29 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-25bcg | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-4kldw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-gjdtf | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-976g2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-s8q74 | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/startup-ccfb9f6d9-25bcg | pod criado |
| 2026-12-21 22:18:28 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-25bcg to triagem-worker2 |
| 2026-12-21 22:18:28 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-25bcg |
| 2026-12-21 22:18:29 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-21 22:18:43 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.051s (14.684s including waiting). Image size: 21832241 bytes. |
| 2026-12-21 22:20:28 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Created: Container created (6x, primeiro em 2026-12-21 22:18:43) |
| 2026-12-21 22:20:28 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Started: Container started (6x, primeiro em 2026-12-21 22:18:43) |
| 2026-12-21 22:20:28 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-21 22:18:50) |
| 2026-12-21 22:20:35 | Pod/startup-ccfb9f6d9-25bcg | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, primeiro em 2026-12-21 22:18:44) |
| 2026-12-21 22:20:35 | Pod/startup-ccfb9f6d9-25bcg | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-21 22:18:50) |
| 2026-12-21 22:21:41 | Pod/startup-ccfb9f6d9-25bcg | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-25bcg_triagem-lab(2ba14040-d0df-400e-b9d7-f62e454e03b2) (7x, primeiro em 2026-12-21 22:19:08) |
| 2026-12-21 22:21:58 | container/web | execução anterior iniciou |
| 2026-12-21 22:22:05 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-21 22:22:05 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3992 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-22T01:21:58.754034035Z 2026/12/22 01:21:58 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T01:21:58.754034828Z 2026/12/22 01:21:58 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T01:21:58.754035413Z 2026/12/22 01:21:58 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T01:21:58.754054190Z 2026/12/22 01:21:58 [notice] 1#1: start worker processes
2026-12-22T01:21:58.754124754Z 2026/12/22 01:21:58 [notice] 1#1: start worker process 37
2026-12-22T01:21:58.754139317Z 2026/12/22 01:21:58 [notice] 1#1: start worker process 38
2026-12-22T01:21:58.754200408Z 2026/12/22 01:21:58 [notice] 1#1: start worker process 39
2026-12-22T01:21:58.754452450Z 2026/12/22 01:21:58 [notice] 1#1: start worker process 40
2026-12-22T01:22:05.147154049Z 2026/12/22 01:22:05 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T01:22:05.147202649Z 2026/12/22 01:22:05 [notice] 37#37: gracefully shutting down
2026-12-22T01:22:05.147204693Z 2026/12/22 01:22:05 [notice] 38#38: gracefully shutting down
2026-12-22T01:22:05.147214622Z 2026/12/22 01:22:05 [notice] 37#37: exiting
2026-12-22T01:22:05.147216166Z 2026/12/22 01:22:05 [notice] 38#38: exiting
2026-12-22T01:22:05.147218335Z 2026/12/22 01:22:05 [notice] 39#39: gracefully shutting down
2026-12-22T01:22:05.147220296Z 2026/12/22 01:22:05 [notice] 39#39: exiting
2026-12-22T01:22:05.147221756Z 2026/12/22 01:22:05 [notice] 39#39: exit
2026-12-22T01:22:05.147223049Z 2026/12/22 01:22:05 [notice] 37#37: exit
2026-12-22T01:22:05.147224801Z 2026/12/22 01:22:05 [notice] 38#38: exit
2026-12-22T01:22:05.147374441Z 2026/12/22 01:22:05 [notice] 40#40: gracefully shutting down
2026-12-22T01:22:05.147382534Z 2026/12/22 01:22:05 [notice] 40#40: exiting
2026-12-22T01:22:05.147495713Z 2026/12/22 01:22:05 [notice] 40#40: exit
2026-12-22T01:22:05.161667994Z 2026/12/22 01:22:05 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T01:22:05.161688227Z 2026/12/22 01:22:05 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T01:22:05.163667295Z 2026/12/22 01:22:05 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T01:22:05.163678684Z 2026/12/22 01:22:05 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T01:22:05.163681187Z 2026/12/22 01:22:05 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T01:22:05.165635976Z 2026/12/22 01:22:05 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T01:22:05.165643818Z 2026/12/22 01:22:05 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T01:22:05.165666137Z 2026/12/22 01:22:05 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T01:22:05.165843644Z 2026/12/22 01:22:05 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
