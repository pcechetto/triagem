# Evidências: pod triagem-lab/startup-ccfb9f6d9-lgh46

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 13:55:54
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.9.1
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-lgh46`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-lgh46
  - Pod triagem-lab/startup-ccfb9f6d9-lgh46 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-lgh46, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/8/message`: `Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused`
- `evidence.json` `/events/8/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `13`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-lgh46`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-lgh46 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 13:29:40: condição Ready=False (ContainersNotReady)
- 2026-12-22 13:29:40: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:55:08: Pod/startup-ccfb9f6d9-lgh46: BackOff 34x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-lgh46_triagem-lab(f92cd269-cf8e-45a3-85aa-b3741110cf95)
- 2026-12-22 13:32:04: Pod/startup-ccfb9f6d9-lgh46: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 13:29:40
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-22 13:29:40, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 13 | Completed, exit 0, fim 2026-12-22 13:52:28 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:29:40 |  |
| Initialized | True |  | 2026-12-22 13:29:40 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:29:40 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 13:29:40 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:29:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:29:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:29:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:29:39 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 218 Mi | 3.7% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-lgh46 | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-sp4br | Running | 0/1 | 9 | Error | 8 Mi |
| kube-system/kindnet-hpk62 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-mmvk2 | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7ccc546d87-m77wp | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-xxq4j | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-l59gr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-c245d | Pending | 0/1 | 0 | PodInitializing | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 13:29:28 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 13:29:39 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 13:29:40 | Pod/startup-ccfb9f6d9-lgh46 | pod criado |
| 2026-12-22 13:29:40 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-lgh46 to triagem-worker |
| 2026-12-22 13:29:40 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 13:29:40 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-lgh46 |
| 2026-12-22 13:29:58 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 5.721s (17.829s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 13:31:57 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Created: Container created (6x, primeiro em 2026-12-22 13:29:58) |
| 2026-12-22 13:31:57 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Started: Container started (6x, primeiro em 2026-12-22 13:29:58) |
| 2026-12-22 13:32:04 | Pod/startup-ccfb9f6d9-lgh46 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused (18x, primeiro em 2026-12-22 13:30:01) |
| 2026-12-22 13:32:04 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-22 13:30:07) |
| 2026-12-22 13:52:11 | Pod/startup-ccfb9f6d9-lgh46 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (12x, primeiro em 2026-12-22 13:30:07) |
| 2026-12-22 13:52:19 | container/web | execução anterior iniciou |
| 2026-12-22 13:52:28 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 13:52:28 |
| 2026-12-22 13:55:08 | Pod/startup-ccfb9f6d9-lgh46 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-lgh46_triagem-lab(f92cd269-cf8e-45a3-85aa-b3741110cf95) (34x, primeiro em 2026-12-22 13:30:25) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-22T16:52:19.664750799Z 2026/12/22 16:52:19 [notice] 1#1: nginx/1.27.5
2026-12-22T16:52:19.664752424Z 2026/12/22 16:52:19 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T16:52:19.664753341Z 2026/12/22 16:52:19 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T16:52:19.664756716Z 2026/12/22 16:52:19 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T16:52:19.664779091Z 2026/12/22 16:52:19 [notice] 1#1: start worker processes
2026-12-22T16:52:19.664839591Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 37
2026-12-22T16:52:19.664887966Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 38
2026-12-22T16:52:19.665244217Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 39
2026-12-22T16:52:19.665247259Z 2026/12/22 16:52:19 [notice] 1#1: start worker process 40
2026-12-22T16:52:28.566108954Z 2026/12/22 16:52:28 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T16:52:28.566198788Z 2026/12/22 16:52:28 [notice] 37#37: gracefully shutting down
2026-12-22T16:52:28.566201455Z 2026/12/22 16:52:28 [notice] 39#39: gracefully shutting down
2026-12-22T16:52:28.566202830Z 2026/12/22 16:52:28 [notice] 38#38: gracefully shutting down
2026-12-22T16:52:28.566205121Z 2026/12/22 16:52:28 [notice] 37#37: exiting
2026-12-22T16:52:28.566206080Z 2026/12/22 16:52:28 [notice] 39#39: exiting
2026-12-22T16:52:28.566207288Z 2026/12/22 16:52:28 [notice] 38#38: exiting
2026-12-22T16:52:28.566208205Z 2026/12/22 16:52:28 [notice] 37#37: exit
2026-12-22T16:52:28.566209996Z 2026/12/22 16:52:28 [notice] 38#38: exit
2026-12-22T16:52:28.566211163Z 2026/12/22 16:52:28 [notice] 39#39: exit
2026-12-22T16:52:28.566212288Z 2026/12/22 16:52:28 [notice] 40#40: gracefully shutting down
2026-12-22T16:52:28.566213246Z 2026/12/22 16:52:28 [notice] 40#40: exiting
2026-12-22T16:52:28.566214246Z 2026/12/22 16:52:28 [notice] 40#40: exit
2026-12-22T16:52:28.580150121Z 2026/12/22 16:52:28 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T16:52:28.580177704Z 2026/12/22 16:52:28 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T16:52:28.580186454Z 2026/12/22 16:52:28 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T16:52:28.580189579Z 2026/12/22 16:52:28 [notice] 1#1: signal 29 (SIGIO) received
2026-12-22T16:52:28.582041376Z 2026/12/22 16:52:28 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T16:52:28.582208293Z 2026/12/22 16:52:28 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T16:52:28.582211585Z 2026/12/22 16:52:28 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T16:52:28.582213460Z 2026/12/22 16:52:28 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
