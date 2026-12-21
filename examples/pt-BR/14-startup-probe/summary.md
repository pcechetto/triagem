# Evidências: pod triagem-lab/startup-ccfb9f6d9-j4pwf

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-21 19:49:24
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.7.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-j4pwf`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-j4pwf
  - Pod triagem-lab/startup-ccfb9f6d9-j4pwf existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-j4pwf, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/6/message`: `Startup probe failed: Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused`
- `evidence.json` `/events/6/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/7/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-j4pwf`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-j4pwf -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-21 19:45:04: condição Ready=False (ContainersNotReady)
- 2026-12-21 19:45:04: condição ContainersReady=False (ContainersNotReady)
- 2026-12-21 19:46:59: Pod/startup-ccfb9f6d9-j4pwf: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused
- 2026-12-21 19:48:07: Pod/startup-ccfb9f6d9-j4pwf: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-j4pwf_triagem-lab(76f33df1-91f6-4617-a701-e67c8646b7c7)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-21 19:45:04
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-21 19:45:04, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-21 19:48:29 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-21 19:45:05 |  |
| Initialized | True |  | 2026-12-21 19:45:04 |  |
| Ready | False | ContainersNotReady | 2026-12-21 19:45:04 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 19:45:04 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-21 19:45:04 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 19:39:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 19:39:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 19:39:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 19:40:07 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-j4pwf | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-h4jgn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-htnkw | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-6vpzg | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-254gf | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-21 19:39:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 19:40:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 19:45:04 | Pod/startup-ccfb9f6d9-j4pwf | pod criado |
| 2026-12-21 19:45:04 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-j4pwf to triagem-worker2 |
| 2026-12-21 19:45:04 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-j4pwf |
| 2026-12-21 19:46:51 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Created: Container created (6x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:46:51 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Started: Container started (6x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:46:59 | Pod/startup-ccfb9f6d9-j4pwf | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.15:8080/healthz": dial tcp 10.244.1.15:8080: connect: connection refused (18x, primeiro em 2026-12-21 19:45:08) |
| 2026-12-21 19:46:59 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-21 19:45:14) |
| 2026-12-21 19:48:07 | Pod/startup-ccfb9f6d9-j4pwf | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-j4pwf_triagem-lab(76f33df1-91f6-4617-a701-e67c8646b7c7) (7x, primeiro em 2026-12-21 19:45:32) |
| 2026-12-21 19:48:22 | container/web | execução anterior iniciou |
| 2026-12-21 19:48:22 | Pod/startup-ccfb9f6d9-j4pwf | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (7x, primeiro em 2026-12-21 19:45:05) |
| 2026-12-21 19:48:29 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-21 19:48:29 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-21T22:48:22.633486101Z 2026/12/21 22:48:22 [notice] 1#1: nginx/1.27.5
2026-12-21T22:48:22.633486893Z 2026/12/21 22:48:22 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-21T22:48:22.633487518Z 2026/12/21 22:48:22 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-21T22:48:22.633488101Z 2026/12/21 22:48:22 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-21T22:48:22.633745316Z 2026/12/21 22:48:22 [notice] 1#1: start worker processes
2026-12-21T22:48:22.633753567Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 37
2026-12-21T22:48:22.634039616Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 38
2026-12-21T22:48:22.634173119Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 39
2026-12-21T22:48:22.634179494Z 2026/12/21 22:48:22 [notice] 1#1: start worker process 40
2026-12-21T22:48:29.035758090Z 2026/12/21 22:48:29 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-21T22:48:29.035863509Z 2026/12/21 22:48:29 [notice] 39#39: gracefully shutting down
2026-12-21T22:48:29.035872510Z 2026/12/21 22:48:29 [notice] 37#37: gracefully shutting down
2026-12-21T22:48:29.035875968Z 2026/12/21 22:48:29 [notice] 39#39: exiting
2026-12-21T22:48:29.035877010Z 2026/12/21 22:48:29 [notice] 37#37: exiting
2026-12-21T22:48:29.037358297Z 2026/12/21 22:48:29 [notice] 37#37: exit
2026-12-21T22:48:29.037391423Z 2026/12/21 22:48:29 [notice] 39#39: exit
2026-12-21T22:48:29.037394131Z 2026/12/21 22:48:29 [notice] 38#38: gracefully shutting down
2026-12-21T22:48:29.037395006Z 2026/12/21 22:48:29 [notice] 38#38: exiting
2026-12-21T22:48:29.037568052Z 2026/12/21 22:48:29 [notice] 38#38: exit
2026-12-21T22:48:29.038343280Z 2026/12/21 22:48:29 [notice] 40#40: gracefully shutting down
2026-12-21T22:48:29.038401698Z 2026/12/21 22:48:29 [notice] 40#40: exiting
2026-12-21T22:48:29.038521743Z 2026/12/21 22:48:29 [notice] 40#40: exit
2026-12-21T22:48:29.056881540Z 2026/12/21 22:48:29 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-21T22:48:29.056924624Z 2026/12/21 22:48:29 [notice] 1#1: worker process 39 exited with code 0
2026-12-21T22:48:29.056931833Z 2026/12/21 22:48:29 [notice] 1#1: worker process 40 exited with code 0
2026-12-21T22:48:29.056934791Z 2026/12/21 22:48:29 [notice] 1#1: signal 29 (SIGIO) received
2026-12-21T22:48:29.060743387Z 2026/12/21 22:48:29 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-21T22:48:29.060764638Z 2026/12/21 22:48:29 [notice] 1#1: worker process 37 exited with code 0
2026-12-21T22:48:29.060786096Z 2026/12/21 22:48:29 [notice] 1#1: worker process 38 exited with code 0
2026-12-21T22:48:29.060969934Z 2026/12/21 22:48:29 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
