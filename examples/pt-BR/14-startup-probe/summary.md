# Evidências: pod triagem-lab/startup-ccfb9f6d9-nvnvb

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-24 16:29:44
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.13.1
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-nvnvb`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-nvnvb
  - Pod triagem-lab/startup-ccfb9f6d9-nvnvb existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-nvnvb, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-nvnvb`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-nvnvb -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-24 16:26:36: condição Ready=False (ContainersNotReady)
- 2026-12-24 16:26:36: condição ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:28:33: Pod/startup-ccfb9f6d9-nvnvb: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-24 16:29:41: Pod/startup-ccfb9f6d9-nvnvb: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-nvnvb_triagem-lab(4a6ea12e-cb59-4564-84e7-4999dfb8d523)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-24 16:26:36
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-24 16:26:36, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-24 16:28:33 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:37 |  |
| Initialized | True |  | 2026-12-24 16:26:36 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:26:36 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:26:36 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-24 16:26:36 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:32 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-7c6cd645cc-c4js2 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7k82j | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/liveness-7b94f5649c-4qkqx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-nvnvb | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-mthnb | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-wkfgp | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-fb4nv | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-24 16:26:22 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-24 16:26:32 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-24 16:26:36 | Pod/startup-ccfb9f6d9-nvnvb | pod criado |
| 2026-12-24 16:26:36 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-nvnvb to triagem-worker |
| 2026-12-24 16:26:36 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-nvnvb |
| 2026-12-24 16:26:37 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-24 16:26:47 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 979ms (10.341s including waiting). Image size: 21832241 bytes. |
| 2026-12-24 16:28:26 | container/web | execução anterior iniciou |
| 2026-12-24 16:28:26 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Created: Container created (6x, primeiro em 2026-12-24 16:26:47) |
| 2026-12-24 16:28:26 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Started: Container started (6x, primeiro em 2026-12-24 16:26:47) |
| 2026-12-24 16:28:26 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-24 16:26:54) |
| 2026-12-24 16:28:33 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-24 16:28:33 |
| 2026-12-24 16:28:33 | Pod/startup-ccfb9f6d9-nvnvb | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, primeiro em 2026-12-24 16:26:48) |
| 2026-12-24 16:28:33 | Pod/startup-ccfb9f6d9-nvnvb | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-24 16:26:54) |
| 2026-12-24 16:29:41 | Pod/startup-ccfb9f6d9-nvnvb | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-nvnvb_triagem-lab(4a6ea12e-cb59-4564-84e7-4999dfb8d523) (7x, primeiro em 2026-12-24 16:27:12) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3604 bytes).

### web, execução anterior (previous)

38 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3604 bytes).

````
2026-12-24T19:28:26.615629383Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-24T19:28:26.618847056Z 2026/12/24 19:28:26 [notice] 1#1: using the "epoll" event method
2026-12-24T19:28:26.618851557Z 2026/12/24 19:28:26 [notice] 1#1: nginx/1.27.5
2026-12-24T19:28:26.618852848Z 2026/12/24 19:28:26 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T19:28:26.618853432Z 2026/12/24 19:28:26 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T19:28:26.618854182Z 2026/12/24 19:28:26 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T19:28:26.618873810Z 2026/12/24 19:28:26 [notice] 1#1: start worker processes
2026-12-24T19:28:26.619049713Z 2026/12/24 19:28:26 [notice] 1#1: start worker process 37
2026-12-24T19:28:26.619051838Z 2026/12/24 19:28:26 [notice] 1#1: start worker process 38
2026-12-24T19:28:26.619052421Z 2026/12/24 19:28:26 [notice] 1#1: start worker process 39
2026-12-24T19:28:26.619052922Z 2026/12/24 19:28:26 [notice] 1#1: start worker process 40
2026-12-24T19:28:33.900141051Z 2026/12/24 19:28:33 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T19:28:33.900154261Z 2026/12/24 19:28:33 [notice] 39#39: gracefully shutting down
2026-12-24T19:28:33.900156011Z 2026/12/24 19:28:33 [notice] 39#39: exiting
2026-12-24T19:28:33.900156803Z 2026/12/24 19:28:33 [notice] 37#37: gracefully shutting down
2026-12-24T19:28:33.900157553Z 2026/12/24 19:28:33 [notice] 37#37: exiting
2026-12-24T19:28:33.900158303Z 2026/12/24 19:28:33 [notice] 40#40: gracefully shutting down
2026-12-24T19:28:33.900158970Z 2026/12/24 19:28:33 [notice] 40#40: exiting
2026-12-24T19:28:33.900159679Z 2026/12/24 19:28:33 [notice] 37#37: exit
2026-12-24T19:28:33.900160304Z 2026/12/24 19:28:33 [notice] 40#40: exit
2026-12-24T19:28:33.900164513Z 2026/12/24 19:28:33 [notice] 38#38: gracefully shutting down
2026-12-24T19:28:33.900165513Z 2026/12/24 19:28:33 [notice] 38#38: exiting
2026-12-24T19:28:33.900262235Z 2026/12/24 19:28:33 [notice] 38#38: exit
2026-12-24T19:28:33.900266236Z 2026/12/24 19:28:33 [notice] 39#39: exit
2026-12-24T19:28:33.912108830Z 2026/12/24 19:28:33 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T19:28:33.912116873Z 2026/12/24 19:28:33 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T19:28:33.912120665Z 2026/12/24 19:28:33 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T19:28:33.912121666Z 2026/12/24 19:28:33 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T19:28:33.912148544Z 2026/12/24 19:28:33 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T19:28:33.912231306Z 2026/12/24 19:28:33 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
