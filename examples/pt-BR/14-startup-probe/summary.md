# Evidências: pod triagem-lab/startup-ccfb9f6d9-8bkhv

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 00:57:42
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-8bkhv`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-8bkhv
  - Pod triagem-lab/startup-ccfb9f6d9-8bkhv existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-8bkhv, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/7/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/7/count`: `22`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `17`
- `evidence.json` `/events/6/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-8bkhv`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-8bkhv -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 00:18:52: condição Ready=False (ContainersNotReady)
- 2026-12-22 00:18:52: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:57:17: Pod/startup-ccfb9f6d9-8bkhv: BackOff 38x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-8bkhv_triagem-lab(b39b984e-8469-4c61-baa1-d72cb29e270f)
- 2026-12-22 00:27:40: Pod/startup-ccfb9f6d9-8bkhv: Unhealthy 22x; última mensagem: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-22 00:18:52
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-22 00:18:52, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 17 | Completed, exit 0, fim 2026-12-22 00:55:55 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:51:41 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:51:41 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:51:41 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:51:41 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-8bkhv | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-rp2cj | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-44k7n | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-v8bpv | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pcvzp | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-gqh84 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-8nc5r | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 00:18:40 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/startup-ccfb9f6d9-8bkhv | pod criado |
| 2026-12-22 00:18:52 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-8bkhv to triagem-worker2 |
| 2026-12-22 00:18:52 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 00:18:52 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-8bkhv |
| 2026-12-22 00:21:15 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.002s (2m22.48s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 00:22:58 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Started: Container started (6x, primeiro em 2026-12-22 00:21:15) |
| 2026-12-22 00:23:04 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-22 00:21:22) |
| 2026-12-22 00:27:40 | Pod/startup-ccfb9f6d9-8bkhv | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (22x, primeiro em 2026-12-22 00:21:16) |
| 2026-12-22 00:43:53 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Created: Container created (13x, primeiro em 2026-12-22 00:21:15) |
| 2026-12-22 00:50:01 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 00:51:13 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (5x, primeiro em 2026-12-22 00:20:02) |
| 2026-12-22 00:51:41 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (6x, primeiro em 2026-12-22 00:18:50) |
| 2026-12-22 00:55:40 | Pod/startup-ccfb9f6d9-8bkhv | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (16x, primeiro em 2026-12-22 00:21:22) |
| 2026-12-22 00:55:46 | container/web | execução anterior iniciou |
| 2026-12-22 00:55:55 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 00:55:55 |
| 2026-12-22 00:57:17 | Pod/startup-ccfb9f6d9-8bkhv | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-8bkhv_triagem-lab(b39b984e-8469-4c61-baa1-d72cb29e270f) (38x, primeiro em 2026-12-22 00:21:40) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-22T03:55:46.976303833Z 2026/12/22 03:55:46 [notice] 1#1: nginx/1.27.5
2026-12-22T03:55:46.976304916Z 2026/12/22 03:55:46 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T03:55:46.976305625Z 2026/12/22 03:55:46 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T03:55:46.976306291Z 2026/12/22 03:55:46 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T03:55:46.976508376Z 2026/12/22 03:55:46 [notice] 1#1: start worker processes
2026-12-22T03:55:46.976510626Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 37
2026-12-22T03:55:46.976511168Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 38
2026-12-22T03:55:46.976511626Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 39
2026-12-22T03:55:46.976512043Z 2026/12/22 03:55:46 [notice] 1#1: start worker process 40
2026-12-22T03:55:55.896556592Z 2026/12/22 03:55:55 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T03:55:55.897125388Z 2026/12/22 03:55:55 [notice] 37#37: gracefully shutting down
2026-12-22T03:55:55.897132721Z 2026/12/22 03:55:55 [notice] 37#37: exiting
2026-12-22T03:55:55.897235764Z 2026/12/22 03:55:55 [notice] 40#40: gracefully shutting down
2026-12-22T03:55:55.897242305Z 2026/12/22 03:55:55 [notice] 40#40: exiting
2026-12-22T03:55:55.897246805Z 2026/12/22 03:55:55 [notice] 37#37: exit
2026-12-22T03:55:55.898033769Z 2026/12/22 03:55:55 [notice] 40#40: exit
2026-12-22T03:55:55.898046561Z 2026/12/22 03:55:55 [notice] 38#38: gracefully shutting down
2026-12-22T03:55:55.898051228Z 2026/12/22 03:55:55 [notice] 38#38: exiting
2026-12-22T03:55:55.898175895Z 2026/12/22 03:55:55 [notice] 38#38: exit
2026-12-22T03:55:55.898780941Z 2026/12/22 03:55:55 [notice] 39#39: gracefully shutting down
2026-12-22T03:55:55.898794525Z 2026/12/22 03:55:55 [notice] 39#39: exiting
2026-12-22T03:55:55.898897275Z 2026/12/22 03:55:55 [notice] 39#39: exit
2026-12-22T03:55:55.914156592Z 2026/12/22 03:55:55 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T03:55:55.914218134Z 2026/12/22 03:55:55 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T03:55:55.914220217Z 2026/12/22 03:55:55 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T03:55:55.916025647Z 2026/12/22 03:55:55 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-22T03:55:55.916031605Z 2026/12/22 03:55:55 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T03:55:55.916034230Z 2026/12/22 03:55:55 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T03:55:55.916034938Z 2026/12/22 03:55:55 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T03:55:55.916103314Z 2026/12/22 03:55:55 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
