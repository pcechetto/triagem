# Evidências: pod triagem-lab/startup-ccfb9f6d9-qr62z

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 15:37:14
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-qr62z`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-qr62z
  - Pod triagem-lab/startup-ccfb9f6d9-qr62z existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2026-12-26 15:36:55
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 18x em Pod/startup-ccfb9f6d9-qr62z, último em 2026-12-26 15:36:55; BackOff 7x em Pod/startup-ccfb9f6d9-qr62z, último em 2026-12-26 15:36:55
- Log de `web`: 42 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 42 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 15:34:25: condição Ready=False (ContainersNotReady)
- 2026-12-26 15:34:25: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:36:55: Pod/startup-ccfb9f6d9-qr62z: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused
- 2026-12-26 15:36:55: Pod/startup-ccfb9f6d9-qr62z: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-qr62z_triagem-lab(5f0dda17-e0c4-446a-adee-ac7c352fbd74)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-qr62z, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `5`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-qr62z`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-qr62z -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 15:34:25
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-26 15:34:25, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-26 15:36:55 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:25 |  |
| Initialized | True |  | 2026-12-26 15:34:25 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:34:25 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:34:25 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 15:34:25 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:20 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-qr62z | Running | 0/1 | 5 | Completed | 16 Mi |
| kube-system/kindnet-dbj6v | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c8lhr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-g8hq9 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-w8sh8 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-9w8gp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-99n2w | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 15:34:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 15:34:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 15:34:25 | Pod/startup-ccfb9f6d9-qr62z | pod criado |
| 2026-12-26 15:34:25 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-qr62z to triagem-worker |
| 2026-12-26 15:34:25 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 15:34:25 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-qr62z |
| 2026-12-26 15:34:40 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.044s (14.796s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 15:36:48 | container/web | execução anterior iniciou |
| 2026-12-26 15:36:48 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Created: Container created (6x, primeiro em 2026-12-26 15:34:40) |
| 2026-12-26 15:36:48 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Started: Container started (6x, primeiro em 2026-12-26 15:34:40) |
| 2026-12-26 15:36:48 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 15:34:49) |
| 2026-12-26 15:36:55 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 15:36:55 |
| 2026-12-26 15:36:55 | Pod/startup-ccfb9f6d9-qr62z | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.1.6:8080/healthz": dial tcp 10.244.1.6:8080: connect: connection refused (18x, primeiro em 2026-12-26 15:34:43) |
| 2026-12-26 15:36:55 | Pod/startup-ccfb9f6d9-qr62z | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-26 15:34:49) |
| 2026-12-26 15:36:55 | Pod/startup-ccfb9f6d9-qr62z | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-qr62z_triagem-lab(5f0dda17-e0c4-446a-adee-ac7c352fbd74) (7x, primeiro em 2026-12-26 15:35:07) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3992 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-26T18:36:48.655132697Z 2026/12/26 18:36:48 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-26T18:36:48.655133239Z 2026/12/26 18:36:48 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T18:36:48.655133905Z 2026/12/26 18:36:48 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T18:36:48.655144946Z 2026/12/26 18:36:48 [notice] 1#1: start worker processes
2026-12-26T18:36:48.655301395Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 37
2026-12-26T18:36:48.655302645Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 38
2026-12-26T18:36:48.655303270Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 39
2026-12-26T18:36:48.655303853Z 2026/12/26 18:36:48 [notice] 1#1: start worker process 40
2026-12-26T18:36:55.481541491Z 2026/12/26 18:36:55 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T18:36:55.481994464Z 2026/12/26 18:36:55 [notice] 37#37: gracefully shutting down
2026-12-26T18:36:55.482003630Z 2026/12/26 18:36:55 [notice] 38#38: gracefully shutting down
2026-12-26T18:36:55.482005589Z 2026/12/26 18:36:55 [notice] 40#40: gracefully shutting down
2026-12-26T18:36:55.482007714Z 2026/12/26 18:36:55 [notice] 39#39: gracefully shutting down
2026-12-26T18:36:55.482325528Z 2026/12/26 18:36:55 [notice] 37#37: exiting
2026-12-26T18:36:55.482341652Z 2026/12/26 18:36:55 [notice] 38#38: exiting
2026-12-26T18:36:55.482344610Z 2026/12/26 18:36:55 [notice] 40#40: exiting
2026-12-26T18:36:55.482346652Z 2026/12/26 18:36:55 [notice] 39#39: exiting
2026-12-26T18:36:55.482348526Z 2026/12/26 18:36:55 [notice] 37#37: exit
2026-12-26T18:36:55.482350360Z 2026/12/26 18:36:55 [notice] 40#40: exit
2026-12-26T18:36:55.482352193Z 2026/12/26 18:36:55 [notice] 39#39: exit
2026-12-26T18:36:55.482416356Z 2026/12/26 18:36:55 [notice] 38#38: exit
2026-12-26T18:36:55.490241929Z 2026/12/26 18:36:55 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T18:36:55.490277302Z 2026/12/26 18:36:55 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T18:36:55.492183521Z 2026/12/26 18:36:55 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T18:36:55.492204562Z 2026/12/26 18:36:55 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T18:36:55.492211853Z 2026/12/26 18:36:55 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T18:36:55.496177741Z 2026/12/26 18:36:55 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T18:36:55.496283693Z 2026/12/26 18:36:55 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T18:36:55.496319649Z 2026/12/26 18:36:55 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T18:36:55.496417268Z 2026/12/26 18:36:55 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
