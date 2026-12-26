# Evidências: pod triagem-lab/startup-ccfb9f6d9-kxtsp

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 17:48:26
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.17.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-kxtsp`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-kxtsp
  - Pod triagem-lab/startup-ccfb9f6d9-kxtsp existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2026-12-26 17:47:33
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 18x em Pod/startup-ccfb9f6d9-kxtsp, último em 2026-12-26 17:47:33; BackOff 6x em Pod/startup-ccfb9f6d9-kxtsp, último em 2026-12-26 17:47:34
- Log de `web`: 43 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 43 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 17:45:21: condição Ready=False (ContainersNotReady)
- 2026-12-26 17:45:21: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 17:47:33: Pod/startup-ccfb9f6d9-kxtsp: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-26 17:47:34: Pod/startup-ccfb9f6d9-kxtsp: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-kxtsp_triagem-lab(de2a6683-f19d-4318-9186-a10c26b19dbe)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-kxtsp, container web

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

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-kxtsp`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-kxtsp -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 17:45:21
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-26 17:45:21, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-26 17:47:33 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 17:45:21 |  |
| Initialized | True |  | 2026-12-26 17:45:21 |  |
| Ready | False | ContainersNotReady | 2026-12-26 17:45:21 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 17:45:21 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 17:45:21 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 17:45:04 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 17:45:04 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 17:45:04 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 17:45:17 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 255m | 6.4% | 0 | 0.0% |
| memory | 5.8 Gi | 274 Mi | 4.6% | 832 Mi | 14.1% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 26 | 23.6% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-ssths | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-kxtsp | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-p8fr8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-9p7rh | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-52rhm | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6d25p | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-6rqnl | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-77mvc | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-dmpcg | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jf4vb | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-xlrhp | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-4k5vt | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-5nh9p | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-5qxbd | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9dnf7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-bcbzn | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-cxts7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d6tlp | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-fmlwv | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-ftl6n | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gwrs4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-hgq4g | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-jcxs5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-s8hn7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-trd7j | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 17:45:07 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 17:45:17 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 17:45:21 | Pod/startup-ccfb9f6d9-kxtsp | pod criado |
| 2026-12-26 17:45:21 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-kxtsp to triagem-worker2 |
| 2026-12-26 17:45:21 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 17:45:21 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-kxtsp |
| 2026-12-26 17:45:32 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 975ms (10.423s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 17:47:25 | container/web | execução anterior iniciou |
| 2026-12-26 17:47:25 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Created: Container created (6x, primeiro em 2026-12-26 17:45:32) |
| 2026-12-26 17:47:25 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Started: Container started (6x, primeiro em 2026-12-26 17:45:32) |
| 2026-12-26 17:47:25 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 17:45:39) |
| 2026-12-26 17:47:33 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 17:47:33 |
| 2026-12-26 17:47:33 | Pod/startup-ccfb9f6d9-kxtsp | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, primeiro em 2026-12-26 17:45:33) |
| 2026-12-26 17:47:33 | Pod/startup-ccfb9f6d9-kxtsp | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-26 17:45:39) |
| 2026-12-26 17:47:34 | Pod/startup-ccfb9f6d9-kxtsp | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-kxtsp_triagem-lab(de2a6683-f19d-4318-9186-a10c26b19dbe) (6x, primeiro em 2026-12-26 17:45:57) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4094 bytes).

### web, execução anterior (previous)

43 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4094 bytes).

````
2026-12-26T20:47:25.451122236Z 2026/12/26 20:47:25 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T20:47:25.451130778Z 2026/12/26 20:47:25 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T20:47:25.451193279Z 2026/12/26 20:47:25 [notice] 1#1: start worker processes
2026-12-26T20:47:25.451283947Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 37
2026-12-26T20:47:25.451335406Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 38
2026-12-26T20:47:25.451400366Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 39
2026-12-26T20:47:25.451688247Z 2026/12/26 20:47:25 [notice] 1#1: start worker process 40
2026-12-26T20:47:33.701523398Z 2026/12/26 20:47:33 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T20:47:33.701543940Z 2026/12/26 20:47:33 [notice] 38#38: gracefully shutting down
2026-12-26T20:47:33.701546231Z 2026/12/26 20:47:33 [notice] 38#38: exiting
2026-12-26T20:47:33.701547273Z 2026/12/26 20:47:33 [notice] 37#37: gracefully shutting down
2026-12-26T20:47:33.701548106Z 2026/12/26 20:47:33 [notice] 40#40: gracefully shutting down
2026-12-26T20:47:33.701548982Z 2026/12/26 20:47:33 [notice] 37#37: exiting
2026-12-26T20:47:33.701549773Z 2026/12/26 20:47:33 [notice] 40#40: exiting
2026-12-26T20:47:33.701550565Z 2026/12/26 20:47:33 [notice] 38#38: exit
2026-12-26T20:47:33.701551357Z 2026/12/26 20:47:33 [notice] 37#37: exit
2026-12-26T20:47:33.701552190Z 2026/12/26 20:47:33 [notice] 40#40: exit
2026-12-26T20:47:33.701552982Z 2026/12/26 20:47:33 [notice] 39#39: gracefully shutting down
2026-12-26T20:47:33.701553815Z 2026/12/26 20:47:33 [notice] 39#39: exiting
2026-12-26T20:47:33.701853028Z 2026/12/26 20:47:33 [notice] 39#39: exit
2026-12-26T20:47:33.712204117Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T20:47:33.712214742Z 2026/12/26 20:47:33 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T20:47:33.714447654Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T20:47:33.714455154Z 2026/12/26 20:47:33 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T20:47:33.714457405Z 2026/12/26 20:47:33 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T20:47:33.716675691Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T20:47:33.716685567Z 2026/12/26 20:47:33 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T20:47:33.716698775Z 2026/12/26 20:47:33 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T20:47:33.716700442Z 2026/12/26 20:47:33 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T20:47:33.716701859Z 2026/12/26 20:47:33 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
