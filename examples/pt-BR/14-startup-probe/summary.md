# Evidências: pod triagem-lab/startup-ccfb9f6d9-57cl4

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-23 23:11:13
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.12.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-57cl4`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-57cl4
  - Pod triagem-lab/startup-ccfb9f6d9-57cl4 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-57cl4, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-57cl4`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-57cl4 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-23 23:08:09: condição Ready=False (ContainersNotReady)
- 2026-12-23 23:08:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-23 23:10:42: Pod/startup-ccfb9f6d9-57cl4: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused
- 2026-12-23 23:10:42: Pod/startup-ccfb9f6d9-57cl4: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-57cl4_triagem-lab(bb5450b8-2bf7-44bd-8878-348267c77bbc)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-23 23:08:09
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-23 23:08:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-23 23:10:42 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 23:08:09 |  |
| Initialized | True |  | 2026-12-23 23:08:09 |  |
| Ready | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-23 23:08:09 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 23:07:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 23:07:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 23:07:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 23:08:04 | kubelet is posting ready status |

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
| triagem-lab/startup-ccfb9f6d9-57cl4 | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-cvrbv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-bbtmq | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-v5q5r | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-ll7df | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-nv55z | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-2cvrj | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-23 23:07:54 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-23 23:08:04 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-23 23:08:09 | Pod/startup-ccfb9f6d9-57cl4 | pod criado |
| 2026-12-23 23:08:09 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-57cl4 to triagem-worker |
| 2026-12-23 23:08:09 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-23 23:08:09 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-57cl4 |
| 2026-12-23 23:08:25 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 2.146s (15.847s including waiting). Image size: 21832241 bytes. |
| 2026-12-23 23:10:35 | container/web | execução anterior iniciou |
| 2026-12-23 23:10:35 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Created: Container created (6x, primeiro em 2026-12-23 23:08:25) |
| 2026-12-23 23:10:35 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Started: Container started (6x, primeiro em 2026-12-23 23:08:25) |
| 2026-12-23 23:10:35 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-23 23:08:33) |
| 2026-12-23 23:10:42 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-23 23:10:42 |
| 2026-12-23 23:10:42 | Pod/startup-ccfb9f6d9-57cl4 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.2.6:8080/healthz": dial tcp 10.244.2.6:8080: connect: connection refused (18x, primeiro em 2026-12-23 23:08:27) |
| 2026-12-23 23:10:42 | Pod/startup-ccfb9f6d9-57cl4 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-23 23:08:33) |
| 2026-12-23 23:10:42 | Pod/startup-ccfb9f6d9-57cl4 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-57cl4_triagem-lab(bb5450b8-2bf7-44bd-8878-348267c77bbc) (7x, primeiro em 2026-12-23 23:08:51) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-24T02:10:35.588430793Z 2026/12/24 02:10:35 [notice] 1#1: nginx/1.27.5
2026-12-24T02:10:35.588432168Z 2026/12/24 02:10:35 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-24T02:10:35.588433126Z 2026/12/24 02:10:35 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-24T02:10:35.588434168Z 2026/12/24 02:10:35 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-24T02:10:35.588435001Z 2026/12/24 02:10:35 [notice] 1#1: start worker processes
2026-12-24T02:10:35.589199291Z 2026/12/24 02:10:35 [notice] 1#1: start worker process 37
2026-12-24T02:10:35.589206083Z 2026/12/24 02:10:35 [notice] 1#1: start worker process 38
2026-12-24T02:10:35.589209083Z 2026/12/24 02:10:35 [notice] 1#1: start worker process 39
2026-12-24T02:10:35.589209833Z 2026/12/24 02:10:35 [notice] 1#1: start worker process 40
2026-12-24T02:10:42.614291011Z 2026/12/24 02:10:42 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-24T02:10:42.614488261Z 2026/12/24 02:10:42 [notice] 37#37: gracefully shutting down
2026-12-24T02:10:42.614496719Z 2026/12/24 02:10:42 [notice] 38#38: gracefully shutting down
2026-12-24T02:10:42.614499052Z 2026/12/24 02:10:42 [notice] 39#39: gracefully shutting down
2026-12-24T02:10:42.614542385Z 2026/12/24 02:10:42 [notice] 37#37: exiting
2026-12-24T02:10:42.614546344Z 2026/12/24 02:10:42 [notice] 38#38: exiting
2026-12-24T02:10:42.614548677Z 2026/12/24 02:10:42 [notice] 39#39: exiting
2026-12-24T02:10:42.614570969Z 2026/12/24 02:10:42 [notice] 37#37: exit
2026-12-24T02:10:42.614573927Z 2026/12/24 02:10:42 [notice] 38#38: exit
2026-12-24T02:10:42.616457880Z 2026/12/24 02:10:42 [notice] 40#40: gracefully shutting down
2026-12-24T02:10:42.616541463Z 2026/12/24 02:10:42 [notice] 40#40: exiting
2026-12-24T02:10:42.616544130Z 2026/12/24 02:10:42 [notice] 40#40: exit
2026-12-24T02:10:42.616545755Z 2026/12/24 02:10:42 [notice] 39#39: exit
2026-12-24T02:10:42.628261224Z 2026/12/24 02:10:42 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-24T02:10:42.628309599Z 2026/12/24 02:10:42 [notice] 1#1: worker process 38 exited with code 0
2026-12-24T02:10:42.628320141Z 2026/12/24 02:10:42 [notice] 1#1: signal 29 (SIGIO) received
2026-12-24T02:10:42.630164177Z 2026/12/24 02:10:42 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-24T02:10:42.630180302Z 2026/12/24 02:10:42 [notice] 1#1: worker process 37 exited with code 0
2026-12-24T02:10:42.630244761Z 2026/12/24 02:10:42 [notice] 1#1: worker process 39 exited with code 0
2026-12-24T02:10:42.630291344Z 2026/12/24 02:10:42 [notice] 1#1: worker process 40 exited with code 0
2026-12-24T02:10:42.630458218Z 2026/12/24 02:10:42 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
