# Evidências: pod triagem-lab/startup-ccfb9f6d9-w2v7k

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 18:20:33
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1-5-g9eb7dea
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-w2v7k`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-w2v7k
  - Pod triagem-lab/startup-ccfb9f6d9-w2v7k existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-24 18:19:46
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/startup-ccfb9f6d9-w2v7k, último em 2026-12-24 18:18:10; Unhealthy 19x em Pod/startup-ccfb9f6d9-w2v7k, último em 2026-12-24 18:19:40
- Log de `web`: 42 linha(s) coletada(s), 0 com error, erro, fatal, panic, exception, caused by ou traceback
- Log da execução anterior de `web`: 42 linha(s) coletada(s), 0 com error, erro, fatal, panic, exception, caused by ou traceback

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-24 18:16:09: condição Ready=False (ContainersNotReady)
- 2026-12-24 18:16:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:19:40: Pod/startup-ccfb9f6d9-w2v7k: Unhealthy 19x; última mensagem: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-24 18:18:10: Pod/startup-ccfb9f6d9-w2v7k: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-w2v7k_triagem-lab(58f59c47-0d24-4c0e-873f-5f4b6fe6e571)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-w2v7k, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-w2v7k`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-w2v7k -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 18:16:09
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-24 18:16:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-24 18:19:46 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:16:10 |  |
| Initialized | True |  | 2026-12-24 18:16:09 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:16:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:16:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 18:16:09 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 10 | 9.1% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-d9srr | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-w2v7k | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-6hkg5 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2wfkr | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-nxh4z | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-6z8h6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-7cw9r | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/sandbox-865b6874bf-f9ctg | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-fj4fm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 18:16:09 | Pod/startup-ccfb9f6d9-w2v7k | pod criado |
| 2026-12-24 18:16:09 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-w2v7k to triagem-worker |
| 2026-12-24 18:16:09 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-w2v7k |
| 2026-12-24 18:16:10 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 18:16:20 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.069s (9.655s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 18:18:03 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Created: Container created (6x, primeiro em 2026-12-24 18:16:20) |
| 2026-12-24 18:18:03 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Started: Container started (6x, primeiro em 2026-12-24 18:16:20) |
| 2026-12-24 18:18:03 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 18:16:28) |
| 2026-12-24 18:18:10 | Pod/startup-ccfb9f6d9-w2v7k | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-24 18:16:28) |
| 2026-12-24 18:18:10 | Pod/startup-ccfb9f6d9-w2v7k | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-w2v7k_triagem-lab(58f59c47-0d24-4c0e-873f-5f4b6fe6e571) (6x, primeiro em 2026-12-24 18:16:46) |
| 2026-12-24 18:19:37 | container/web | execução anterior iniciou |
| 2026-12-24 18:19:40 | Pod/startup-ccfb9f6d9-w2v7k | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (19x, primeiro em 2026-12-24 18:16:22) |
| 2026-12-24 18:19:46 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-24 18:19:46 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3992 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-24T21:19:37.415368289Z 2026/12/24 21:19:37 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T21:19:37.415368997Z 2026/12/24 21:19:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T21:19:37.415369914Z 2026/12/24 21:19:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T21:19:37.415542626Z 2026/12/24 21:19:37 [notice] 1#1: start worker processes
2026-12-24T21:19:37.415546584Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 37
2026-12-24T21:19:37.415547459Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 38
2026-12-24T21:19:37.415548043Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 39
2026-12-24T21:19:37.415548668Z 2026/12/24 21:19:37 [notice] 1#1: start worker process 40
2026-12-24T21:19:46.260682030Z 2026/12/24 21:19:46 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T21:19:46.260735989Z 2026/12/24 21:19:46 [notice] 38#38: gracefully shutting down
2026-12-24T21:19:46.260738739Z 2026/12/24 21:19:46 [notice] 37#37: gracefully shutting down
2026-12-24T21:19:46.260741573Z 2026/12/24 21:19:46 [notice] 38#38: exiting
2026-12-24T21:19:46.260743239Z 2026/12/24 21:19:46 [notice] 37#37: exiting
2026-12-24T21:19:46.260744823Z 2026/12/24 21:19:46 [notice] 37#37: exit
2026-12-24T21:19:46.260746489Z 2026/12/24 21:19:46 [notice] 38#38: exit
2026-12-24T21:19:46.262157139Z 2026/12/24 21:19:46 [notice] 39#39: gracefully shutting down
2026-12-24T21:19:46.262187181Z 2026/12/24 21:19:46 [notice] 39#39: exiting
2026-12-24T21:19:46.262190056Z 2026/12/24 21:19:46 [notice] 39#39: exit
2026-12-24T21:19:46.262191765Z 2026/12/24 21:19:46 [notice] 40#40: gracefully shutting down
2026-12-24T21:19:46.262194348Z 2026/12/24 21:19:46 [notice] 40#40: exiting
2026-12-24T21:19:46.262196390Z 2026/12/24 21:19:46 [notice] 40#40: exit
2026-12-24T21:19:46.274105390Z 2026/12/24 21:19:46 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T21:19:46.274130849Z 2026/12/24 21:19:46 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T21:19:46.274999698Z 2026/12/24 21:19:46 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T21:19:46.275013823Z 2026/12/24 21:19:46 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T21:19:46.275062866Z 2026/12/24 21:19:46 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T21:19:46.275067074Z 2026/12/24 21:19:46 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-24T21:19:46.276963357Z 2026/12/24 21:19:46 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-24T21:19:46.277011025Z 2026/12/24 21:19:46 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T21:19:46.277141652Z 2026/12/24 21:19:46 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
