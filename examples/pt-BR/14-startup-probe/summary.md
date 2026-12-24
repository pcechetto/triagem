# Evidências: pod triagem-lab/startup-ccfb9f6d9-9qjk5

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 19:58:27
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.14.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-9qjk5`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-9qjk5
  - Pod triagem-lab/startup-ccfb9f6d9-9qjk5 existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-24 19:57:11
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/startup-ccfb9f6d9-9qjk5, último em 2026-12-24 19:55:42; Unhealthy 19x em Pod/startup-ccfb9f6d9-9qjk5, último em 2026-12-24 19:57:05
- Log de `web`: 40 linha(s) coletada(s), 0 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `web`: 40 linha(s) coletada(s), 0 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-24 19:53:08: condição Ready=False (ContainersNotReady)
- 2026-12-24 19:53:08: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:57:05: Pod/startup-ccfb9f6d9-9qjk5: Unhealthy 19x; última mensagem: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused
- 2026-12-24 19:55:42: Pod/startup-ccfb9f6d9-9qjk5: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-9qjk5_triagem-lab(9bb7deb6-bc32-4458-8c78-668c391ef3d8)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-9qjk5, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-9qjk5`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-9qjk5 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-24 19:53:08
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-24 19:53:08, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-24 19:57:11 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:53:09 |  |
| Initialized | True |  | 2026-12-24 19:53:08 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:53:08 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 19:53:08 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 416 Mi | 7.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | Pod/startup-ccfb9f6d9-9qjk5 | pod criado |
| 2026-12-24 19:53:08 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-9qjk5 to triagem-worker2 |
| 2026-12-24 19:53:08 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-9qjk5 |
| 2026-12-24 19:53:09 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 19:53:46 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 975ms (37.452s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 19:55:35 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Created: Container created (6x, primeiro em 2026-12-24 19:53:46) |
| 2026-12-24 19:55:35 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Started: Container started (6x, primeiro em 2026-12-24 19:53:46) |
| 2026-12-24 19:55:35 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 19:53:54) |
| 2026-12-24 19:55:41 | Pod/startup-ccfb9f6d9-9qjk5 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-24 19:53:53) |
| 2026-12-24 19:55:42 | Pod/startup-ccfb9f6d9-9qjk5 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-9qjk5_triagem-lab(9bb7deb6-bc32-4458-8c78-668c391ef3d8) (6x, primeiro em 2026-12-24 19:54:11) |
| 2026-12-24 19:57:04 | container/web | execução anterior iniciou |
| 2026-12-24 19:57:05 | Pod/startup-ccfb9f6d9-9qjk5 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.7:8080/healthz": dial tcp 10.244.1.7:8080: connect: connection refused (19x, primeiro em 2026-12-24 19:53:47) |
| 2026-12-24 19:57:11 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-24 19:57:11 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-24T22:57:04.162677183Z 2026/12/24 22:57:04 [notice] 1#1: nginx/1.27.5
2026-12-24T22:57:04.162679475Z 2026/12/24 22:57:04 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T22:57:04.162680600Z 2026/12/24 22:57:04 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T22:57:04.162681309Z 2026/12/24 22:57:04 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T22:57:04.162697272Z 2026/12/24 22:57:04 [notice] 1#1: start worker processes
2026-12-24T22:57:04.163363215Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 37
2026-12-24T22:57:04.163366007Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 38
2026-12-24T22:57:04.163367091Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 39
2026-12-24T22:57:04.163367674Z 2026/12/24 22:57:04 [notice] 1#1: start worker process 40
2026-12-24T22:57:11.958476529Z 2026/12/24 22:57:11 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T22:57:11.958596478Z 2026/12/24 22:57:11 [notice] 38#38: gracefully shutting down
2026-12-24T22:57:11.958603896Z 2026/12/24 22:57:11 [notice] 39#39: gracefully shutting down
2026-12-24T22:57:11.958629820Z 2026/12/24 22:57:11 [notice] 39#39: exiting
2026-12-24T22:57:11.958633154Z 2026/12/24 22:57:11 [notice] 38#38: exiting
2026-12-24T22:57:11.959388523Z 2026/12/24 22:57:11 [notice] 39#39: exit
2026-12-24T22:57:11.959416489Z 2026/12/24 22:57:11 [notice] 38#38: exit
2026-12-24T22:57:11.959420865Z 2026/12/24 22:57:11 [notice] 37#37: gracefully shutting down
2026-12-24T22:57:11.959423282Z 2026/12/24 22:57:11 [notice] 37#37: exiting
2026-12-24T22:57:11.959425491Z 2026/12/24 22:57:11 [notice] 37#37: exit
2026-12-24T22:57:11.960120094Z 2026/12/24 22:57:11 [notice] 40#40: gracefully shutting down
2026-12-24T22:57:11.960132264Z 2026/12/24 22:57:11 [notice] 40#40: exiting
2026-12-24T22:57:11.960245586Z 2026/12/24 22:57:11 [notice] 40#40: exit
2026-12-24T22:57:11.976363196Z 2026/12/24 22:57:11 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-24T22:57:11.976415460Z 2026/12/24 22:57:11 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T22:57:11.976430256Z 2026/12/24 22:57:11 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T22:57:11.976441009Z 2026/12/24 22:57:11 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T22:57:11.978041229Z 2026/12/24 22:57:11 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T22:57:11.978056650Z 2026/12/24 22:57:11 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T22:57:11.978063819Z 2026/12/24 22:57:11 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T22:57:11.978220777Z 2026/12/24 22:57:11 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
