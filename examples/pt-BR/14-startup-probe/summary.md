# Evidências: pod triagem-lab/startup-ccfb9f6d9-wv5mt

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 07:49:22
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-wv5mt`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-wv5mt
  - Pod triagem-lab/startup-ccfb9f6d9-wv5mt existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-25 07:48:21
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/startup-ccfb9f6d9-wv5mt, último em 2026-12-25 07:46:43; Unhealthy 19x em Pod/startup-ccfb9f6d9-wv5mt, último em 2026-12-25 07:48:15
- Log de `web`: 40 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 40 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-25 07:44:48: condição Ready=False (ContainersNotReady)
- 2026-12-25 07:44:48: condição ContainersReady=False (ContainersNotReady)
- 2026-12-25 07:48:15: Pod/startup-ccfb9f6d9-wv5mt: Unhealthy 19x; última mensagem: Startup probe failed: Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused
- 2026-12-25 07:46:43: Pod/startup-ccfb9f6d9-wv5mt: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-wv5mt_triagem-lab(d55611d2-9930-49da-9120-ad3067e55ccb)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-wv5mt, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-wv5mt`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-wv5mt -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-25 07:44:48
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-25 07:44:48, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-25 07:48:21 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 07:44:48 |  |
| Initialized | True |  | 2026-12-25 07:44:48 |  |
| Ready | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 07:44:48 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-25 07:44:48 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 07:44:30 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 07:44:30 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 07:44:30 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 07:44:43 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-8n95c | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-wv5mt | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-czfkn | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-6kqdj | Running | 0/1 | 5 | StartError | 8 Mi |
| kube-system/kindnet-gjnf5 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-mlsr9 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-m7kjn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 07:44:33 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 07:44:43 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 07:44:48 | Pod/startup-ccfb9f6d9-wv5mt | pod criado |
| 2026-12-25 07:44:48 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-wv5mt to triagem-worker |
| 2026-12-25 07:44:48 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 07:44:48 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-wv5mt |
| 2026-12-25 07:44:56 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.08s (7.49s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 07:46:35 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Created: Container created (6x, primeiro em 2026-12-25 07:44:56) |
| 2026-12-25 07:46:35 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Started: Container started (6x, primeiro em 2026-12-25 07:44:56) |
| 2026-12-25 07:46:35 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-25 07:45:03) |
| 2026-12-25 07:46:42 | Pod/startup-ccfb9f6d9-wv5mt | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-25 07:45:03) |
| 2026-12-25 07:46:43 | Pod/startup-ccfb9f6d9-wv5mt | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-wv5mt_triagem-lab(d55611d2-9930-49da-9120-ad3067e55ccb) (6x, primeiro em 2026-12-25 07:45:21) |
| 2026-12-25 07:48:13 | container/web | execução anterior iniciou |
| 2026-12-25 07:48:15 | Pod/startup-ccfb9f6d9-wv5mt | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.4:8080/healthz": dial tcp 10.244.3.4:8080: connect: connection refused (19x, primeiro em 2026-12-25 07:44:57) |
| 2026-12-25 07:48:21 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-25 07:48:21 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-25T10:48:13.883302422Z 2026/12/25 10:48:13 [notice] 1#1: nginx/1.27.5
2026-12-25T10:48:13.883303547Z 2026/12/25 10:48:13 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-25T10:48:13.883304130Z 2026/12/25 10:48:13 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-25T10:48:13.883304880Z 2026/12/25 10:48:13 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T10:48:13.883329171Z 2026/12/25 10:48:13 [notice] 1#1: start worker processes
2026-12-25T10:48:13.883374044Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 37
2026-12-25T10:48:13.883455083Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 38
2026-12-25T10:48:13.883456332Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 39
2026-12-25T10:48:13.883482998Z 2026/12/25 10:48:13 [notice] 1#1: start worker process 40
2026-12-25T10:48:21.741904869Z 2026/12/25 10:48:21 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-25T10:48:21.741952159Z 2026/12/25 10:48:21 [notice] 37#37: gracefully shutting down
2026-12-25T10:48:21.741954201Z 2026/12/25 10:48:21 [notice] 38#38: gracefully shutting down
2026-12-25T10:48:21.741955743Z 2026/12/25 10:48:21 [notice] 39#39: gracefully shutting down
2026-12-25T10:48:21.741957617Z 2026/12/25 10:48:21 [notice] 37#37: exiting
2026-12-25T10:48:21.741958742Z 2026/12/25 10:48:21 [notice] 38#38: exiting
2026-12-25T10:48:21.741959992Z 2026/12/25 10:48:21 [notice] 39#39: exiting
2026-12-25T10:48:21.741961367Z 2026/12/25 10:48:21 [notice] 38#38: exit
2026-12-25T10:48:21.741962451Z 2026/12/25 10:48:21 [notice] 37#37: exit
2026-12-25T10:48:21.741963576Z 2026/12/25 10:48:21 [notice] 40#40: gracefully shutting down
2026-12-25T10:48:21.741964659Z 2026/12/25 10:48:21 [notice] 40#40: exiting
2026-12-25T10:48:21.741965784Z 2026/12/25 10:48:21 [notice] 40#40: exit
2026-12-25T10:48:21.741966825Z 2026/12/25 10:48:21 [notice] 39#39: exit
2026-12-25T10:48:21.750935582Z 2026/12/25 10:48:21 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-25T10:48:21.750977705Z 2026/12/25 10:48:21 [notice] 1#1: worker process 38 exited with code 0
2026-12-25T10:48:21.750992996Z 2026/12/25 10:48:21 [notice] 1#1: worker process 40 exited with code 0
2026-12-25T10:48:21.751104492Z 2026/12/25 10:48:21 [notice] 1#1: signal 29 (SIGIO) received
2026-12-25T10:48:21.752856928Z 2026/12/25 10:48:21 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-25T10:48:21.752877427Z 2026/12/25 10:48:21 [notice] 1#1: worker process 37 exited with code 0
2026-12-25T10:48:21.752949508Z 2026/12/25 10:48:21 [notice] 1#1: worker process 39 exited with code 0
2026-12-25T10:48:21.753094836Z 2026/12/25 10:48:21 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
