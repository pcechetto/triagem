# Evidências: pod triagem-lab/startup-ccfb9f6d9-jg7bh

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 23:09:05
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.11.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-jg7bh`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-jg7bh
  - Pod triagem-lab/startup-ccfb9f6d9-jg7bh existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-jg7bh, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-jg7bh`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-jg7bh -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 23:04:36: condição Ready=False (ContainersNotReady)
- 2026-12-22 23:04:36: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 23:06:34: Pod/startup-ccfb9f6d9-jg7bh: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused
- 2026-12-22 23:07:42: Pod/startup-ccfb9f6d9-jg7bh: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-jg7bh_triagem-lab(7384034c-1df7-4ed4-824c-200ff8f7ef81)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 23:04:36
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-22 23:04:36, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-22 23:08:04 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 23:04:37 |  |
| Initialized | True |  | 2026-12-22 23:04:36 |  |
| Ready | False | ContainersNotReady | 2026-12-22 23:04:36 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 23:04:36 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 23:04:36 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 23:04:20 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 23:04:20 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 23:04:20 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 23:04:32 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-jg7bh | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-thssb | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-mxkp8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-nplrf | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-fqzzm | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-896hk | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-8xjnz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 23:04:22 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 23:04:32 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 23:04:36 | Pod/startup-ccfb9f6d9-jg7bh | pod criado |
| 2026-12-22 23:04:36 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-jg7bh to triagem-worker2 |
| 2026-12-22 23:04:36 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-jg7bh |
| 2026-12-22 23:04:37 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 23:04:50 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 989ms (13.559s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 23:06:27 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Created: Container created (6x, primeiro em 2026-12-22 23:04:50) |
| 2026-12-22 23:06:27 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Started: Container started (6x, primeiro em 2026-12-22 23:04:50) |
| 2026-12-22 23:06:27 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-22 23:04:58) |
| 2026-12-22 23:06:34 | Pod/startup-ccfb9f6d9-jg7bh | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused (18x, primeiro em 2026-12-22 23:04:52) |
| 2026-12-22 23:06:34 | Pod/startup-ccfb9f6d9-jg7bh | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-22 23:04:58) |
| 2026-12-22 23:07:42 | Pod/startup-ccfb9f6d9-jg7bh | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-jg7bh_triagem-lab(7384034c-1df7-4ed4-824c-200ff8f7ef81) (7x, primeiro em 2026-12-22 23:05:16) |
| 2026-12-22 23:07:55 | container/web | execução anterior iniciou |
| 2026-12-22 23:08:04 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 23:08:04 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4186 bytes).

### web, execução anterior (previous)

44 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4186 bytes).

````
2026-12-23T02:07:56.005249434Z 2026/12/23 02:07:56 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-23T02:07:56.005250142Z 2026/12/23 02:07:56 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-23T02:07:56.005264861Z 2026/12/23 02:07:56 [notice] 1#1: start worker processes
2026-12-23T02:07:56.005506355Z 2026/12/23 02:07:56 [notice] 1#1: start worker process 37
2026-12-23T02:07:56.005507856Z 2026/12/23 02:07:56 [notice] 1#1: start worker process 38
2026-12-23T02:07:56.005508440Z 2026/12/23 02:07:56 [notice] 1#1: start worker process 39
2026-12-23T02:07:56.005509024Z 2026/12/23 02:07:56 [notice] 1#1: start worker process 40
2026-12-23T02:08:04.110026245Z 2026/12/23 02:08:04 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-23T02:08:04.110118086Z 2026/12/23 02:08:04 [notice] 37#37: gracefully shutting down
2026-12-23T02:08:04.110121838Z 2026/12/23 02:08:04 [notice] 38#38: gracefully shutting down
2026-12-23T02:08:04.110124339Z 2026/12/23 02:08:04 [notice] 37#37: exiting
2026-12-23T02:08:04.110125632Z 2026/12/23 02:08:04 [notice] 38#38: exiting
2026-12-23T02:08:04.111115914Z 2026/12/23 02:08:04 [notice] 38#38: exit
2026-12-23T02:08:04.111146555Z 2026/12/23 02:08:04 [notice] 37#37: exit
2026-12-23T02:08:04.111151725Z 2026/12/23 02:08:04 [notice] 39#39: gracefully shutting down
2026-12-23T02:08:04.111153184Z 2026/12/23 02:08:04 [notice] 39#39: exiting
2026-12-23T02:08:04.111154393Z 2026/12/23 02:08:04 [notice] 39#39: exit
2026-12-23T02:08:04.111657122Z 2026/12/23 02:08:04 [notice] 40#40: gracefully shutting down
2026-12-23T02:08:04.111744043Z 2026/12/23 02:08:04 [notice] 40#40: exiting
2026-12-23T02:08:04.111839053Z 2026/12/23 02:08:04 [notice] 40#40: exit
2026-12-23T02:08:04.127583976Z 2026/12/23 02:08:04 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-23T02:08:04.127622372Z 2026/12/23 02:08:04 [notice] 1#1: worker process 39 exited with code 0
2026-12-23T02:08:04.130415290Z 2026/12/23 02:08:04 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-23T02:08:04.130445306Z 2026/12/23 02:08:04 [notice] 1#1: worker process 37 exited with code 0
2026-12-23T02:08:04.131469982Z 2026/12/23 02:08:04 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-23T02:08:04.131481530Z 2026/12/23 02:08:04 [notice] 1#1: worker process 38 exited with code 0
2026-12-23T02:08:04.131514298Z 2026/12/23 02:08:04 [notice] 1#1: signal 29 (SIGIO) received  [repeated 3 times]
2026-12-23T02:08:04.134570483Z 2026/12/23 02:08:04 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-23T02:08:04.134582322Z 2026/12/23 02:08:04 [notice] 1#1: worker process 40 exited with code 0
2026-12-23T02:08:04.134840294Z 2026/12/23 02:08:04 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
