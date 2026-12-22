# Evidências: pod triagem-lab/startup-ccfb9f6d9-rwxg9

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-22 18:19:51
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.10.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-rwxg9`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-rwxg9
  - Pod triagem-lab/startup-ccfb9f6d9-rwxg9 existe

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-rwxg9, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos só leem):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-rwxg9`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-rwxg9 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-22 18:16:54: condição Ready=False (ContainersNotReady)
- 2026-12-22 18:16:54: condição ContainersReady=False (ContainersNotReady)
- 2026-12-22 18:19:04: Pod/startup-ccfb9f6d9-rwxg9: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused
- 2026-12-22 18:19:04: Pod/startup-ccfb9f6d9-rwxg9: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-rwxg9_triagem-lab(3101ad53-bec7-4487-97ce-38391832087e)

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-22 18:16:54
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-22 18:16:54, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-22 18:19:04 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 18:16:55 |  |
| Initialized | True |  | 2026-12-22 18:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 18:16:54 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 18:16:54 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-22 18:16:54 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 18:16:37 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 18:16:37 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 18:16:37 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 18:16:50 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-6sjsx | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-rwxg9 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-g6jwl | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-kgxsq | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-47xrh | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-hz4xg | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-22 18:16:40 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 18:16:50 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-22 18:16:54 | Pod/startup-ccfb9f6d9-rwxg9 | pod criado |
| 2026-12-22 18:16:54 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-rwxg9 to triagem-worker |
| 2026-12-22 18:16:54 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-rwxg9 |
| 2026-12-22 18:16:55 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-22 18:17:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.089s (9.681s including waiting). Image size: 21832241 bytes. |
| 2026-12-22 18:18:56 | container/web | execução anterior iniciou |
| 2026-12-22 18:18:56 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Created: Container created (6x, primeiro em 2026-12-22 18:17:04) |
| 2026-12-22 18:18:56 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Started: Container started (6x, primeiro em 2026-12-22 18:17:04) |
| 2026-12-22 18:18:56 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-22 18:17:13) |
| 2026-12-22 18:19:04 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-22 18:19:04 |
| 2026-12-22 18:19:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.2.5:8080/healthz": dial tcp 10.244.2.5:8080: connect: connection refused (18x, primeiro em 2026-12-22 18:17:07) |
| 2026-12-22 18:19:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-22 18:17:13) |
| 2026-12-22 18:19:04 | Pod/startup-ccfb9f6d9-rwxg9 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-rwxg9_triagem-lab(3101ad53-bec7-4487-97ce-38391832087e) (6x, primeiro em 2026-12-22 18:17:31) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3992 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-22T21:18:56.575901897Z 2026/12/22 21:18:56 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-22T21:18:56.575902605Z 2026/12/22 21:18:56 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-22T21:18:56.575903480Z 2026/12/22 21:18:56 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-22T21:18:56.576093982Z 2026/12/22 21:18:56 [notice] 1#1: start worker processes
2026-12-22T21:18:56.576097065Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 37
2026-12-22T21:18:56.576097814Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 38
2026-12-22T21:18:56.576098356Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 39
2026-12-22T21:18:56.576098856Z 2026/12/22 21:18:56 [notice] 1#1: start worker process 40
2026-12-22T21:19:04.115478716Z 2026/12/22 21:19:04 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-22T21:19:04.115529415Z 2026/12/22 21:19:04 [notice] 37#37: gracefully shutting down
2026-12-22T21:19:04.115533081Z 2026/12/22 21:19:04 [notice] 37#37: exiting
2026-12-22T21:19:04.115534414Z 2026/12/22 21:19:04 [notice] 37#37: exit
2026-12-22T21:19:04.115544121Z 2026/12/22 21:19:04 [notice] 38#38: gracefully shutting down
2026-12-22T21:19:04.115545329Z 2026/12/22 21:19:04 [notice] 38#38: exiting
2026-12-22T21:19:04.115628355Z 2026/12/22 21:19:04 [notice] 38#38: exit
2026-12-22T21:19:04.116095145Z 2026/12/22 21:19:04 [notice] 39#39: gracefully shutting down
2026-12-22T21:19:04.116121348Z 2026/12/22 21:19:04 [notice] 39#39: exiting
2026-12-22T21:19:04.116254199Z 2026/12/22 21:19:04 [notice] 39#39: exit
2026-12-22T21:19:04.117124081Z 2026/12/22 21:19:04 [notice] 40#40: gracefully shutting down
2026-12-22T21:19:04.117198484Z 2026/12/22 21:19:04 [notice] 40#40: exiting
2026-12-22T21:19:04.117283427Z 2026/12/22 21:19:04 [notice] 40#40: exit
2026-12-22T21:19:04.127116247Z 2026/12/22 21:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-22T21:19:04.127147283Z 2026/12/22 21:19:04 [notice] 1#1: worker process 37 exited with code 0
2026-12-22T21:19:04.127155156Z 2026/12/22 21:19:04 [notice] 1#1: worker process 39 exited with code 0
2026-12-22T21:19:04.127842197Z 2026/12/22 21:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-22T21:19:04.127857111Z 2026/12/22 21:19:04 [notice] 1#1: worker process 38 exited with code 0
2026-12-22T21:19:04.127864484Z 2026/12/22 21:19:04 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-22T21:19:04.131039610Z 2026/12/22 21:19:04 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-22T21:19:04.131074520Z 2026/12/22 21:19:04 [notice] 1#1: worker process 40 exited with code 0
2026-12-22T21:19:04.131219452Z 2026/12/22 21:19:04 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
