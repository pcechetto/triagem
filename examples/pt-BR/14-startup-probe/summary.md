# Evidências: pod triagem-lab/startup-ccfb9f6d9-8cz5m

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2027-01-01 22:41:46
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.18.1
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-8cz5m`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-8cz5m
  - Pod triagem-lab/startup-ccfb9f6d9-8cz5m existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2027-01-01 22:40:45
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 18x em Pod/startup-ccfb9f6d9-8cz5m, último em 2027-01-01 22:40:45; BackOff 6x em Pod/startup-ccfb9f6d9-8cz5m, último em 2027-01-01 22:40:46
- Log de `web`: 42 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 42 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2027-01-01 22:38:39: condição Ready=False (ContainersNotReady)
- 2027-01-01 22:38:39: condição ContainersReady=False (ContainersNotReady)
- 2027-01-01 22:40:45: Pod/startup-ccfb9f6d9-8cz5m: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2027-01-01 22:40:46: Pod/startup-ccfb9f6d9-8cz5m: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-8cz5m_triagem-lab(193a2b93-d20e-4d32-a0a1-d114dc2d1d35)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-8cz5m, container web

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

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-8cz5m`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-8cz5m -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2027-01-01 22:38:39
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2027-01-01 22:38:39, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2027-01-01 22:40:45 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2027-01-01 22:38:39 |  |
| Initialized | True |  | 2027-01-01 22:38:39 |  |
| Ready | False | ContainersNotReady | 2027-01-01 22:38:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2027-01-01 22:38:39 | containers with unready status: [web] |
| PodScheduled | True |  | 2027-01-01 22:38:39 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2027-01-01 22:38:25 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2027-01-01 22:38:25 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2027-01-01 22:38:25 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2027-01-01 22:38:37 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 260m | 6.5% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-lqs8q | Running | 1/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-bvtsv | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-5cc5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-8cz5m | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/rollout-657959664b-4k4ts | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fhbnv | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-fm882 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-j66jn | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-twmr8 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-x7np4 | Running | 0/1 | 4 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-zttfq | Running | 0/1 | 4 | Error | 8 Mi |
| kube-system/kindnet-6nx9p | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-bpm4q | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-4b8rk | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-9v48h | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f465l | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-gsbmb | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-h4k75 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lfgc7 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lwlns | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rbhcq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rk6wc | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rpqc4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-rzfdg | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-sl2w4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-wbb8t | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2027-01-01 22:38:27 | Node/triagem-worker | [Normal] Starting:  |
| 2027-01-01 22:38:37 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2027-01-01 22:38:39 | Pod/startup-ccfb9f6d9-8cz5m | pod criado |
| 2027-01-01 22:38:39 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-8cz5m to triagem-worker |
| 2027-01-01 22:38:39 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2027-01-01 22:38:39 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-8cz5m |
| 2027-01-01 22:38:48 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.041s (9.066s including waiting). Image size: 21832241 bytes. |
| 2027-01-01 22:40:37 | container/web | execução anterior iniciou |
| 2027-01-01 22:40:37 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Created: Container created (6x, primeiro em 2027-01-01 22:38:48) |
| 2027-01-01 22:40:37 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Started: Container started (6x, primeiro em 2027-01-01 22:38:48) |
| 2027-01-01 22:40:37 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2027-01-01 22:38:57) |
| 2027-01-01 22:40:45 | container/web | execução anterior terminou: Completed, exit 0, fim 2027-01-01 22:40:45 |
| 2027-01-01 22:40:45 | Pod/startup-ccfb9f6d9-8cz5m | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, primeiro em 2027-01-01 22:38:51) |
| 2027-01-01 22:40:45 | Pod/startup-ccfb9f6d9-8cz5m | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2027-01-01 22:38:57) |
| 2027-01-01 22:40:46 | Pod/startup-ccfb9f6d9-8cz5m | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-8cz5m_triagem-lab(193a2b93-d20e-4d32-a0a1-d114dc2d1d35) (6x, primeiro em 2027-01-01 22:39:15) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3992 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3992 bytes).

````
2027-01-02T01:40:37.888741817Z 2027/01/02 01:40:37 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2027-01-02T01:40:37.888742400Z 2027/01/02 01:40:37 [notice] 1#1: OS: Linux 6.8.0-117-generic
2027-01-02T01:40:37.888743317Z 2027/01/02 01:40:37 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2027-01-02T01:40:37.888743776Z 2027/01/02 01:40:37 [notice] 1#1: start worker processes
2027-01-02T01:40:37.888744276Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 37
2027-01-02T01:40:37.888744734Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 38
2027-01-02T01:40:37.888745192Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 39
2027-01-02T01:40:37.888747901Z 2027/01/02 01:40:37 [notice] 1#1: start worker process 40
2027-01-02T01:40:45.698676593Z 2027/01/02 01:40:45 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2027-01-02T01:40:45.700151847Z 2027/01/02 01:40:45 [notice] 37#37: gracefully shutting down
2027-01-02T01:40:45.700182141Z 2027/01/02 01:40:45 [notice] 37#37: exiting
2027-01-02T01:40:45.700184933Z 2027/01/02 01:40:45 [notice] 40#40: gracefully shutting down
2027-01-02T01:40:45.700187141Z 2027/01/02 01:40:45 [notice] 40#40: exiting
2027-01-02T01:40:45.700189475Z 2027/01/02 01:40:45 [notice] 37#37: exit
2027-01-02T01:40:45.700190891Z 2027/01/02 01:40:45 [notice] 40#40: exit
2027-01-02T01:40:45.700192475Z 2027/01/02 01:40:45 [notice] 38#38: gracefully shutting down
2027-01-02T01:40:45.700194308Z 2027/01/02 01:40:45 [notice] 38#38: exiting
2027-01-02T01:40:45.700195933Z 2027/01/02 01:40:45 [notice] 38#38: exit
2027-01-02T01:40:45.700845430Z 2027/01/02 01:40:45 [notice] 39#39: gracefully shutting down
2027-01-02T01:40:45.700924393Z 2027/01/02 01:40:45 [notice] 39#39: exiting
2027-01-02T01:40:45.701049442Z 2027/01/02 01:40:45 [notice] 39#39: exit
2027-01-02T01:40:45.713450675Z 2027/01/02 01:40:45 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2027-01-02T01:40:45.713486011Z 2027/01/02 01:40:45 [notice] 1#1: worker process 40 exited with code 0
2027-01-02T01:40:45.713993749Z 2027/01/02 01:40:45 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2027-01-02T01:40:45.714008375Z 2027/01/02 01:40:45 [notice] 1#1: worker process 37 exited with code 0
2027-01-02T01:40:45.714059503Z 2027/01/02 01:40:45 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2027-01-02T01:40:45.718380842Z 2027/01/02 01:40:45 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2027-01-02T01:40:45.718417386Z 2027/01/02 01:40:45 [notice] 1#1: worker process 38 exited with code 0
2027-01-02T01:40:45.718572395Z 2027/01/02 01:40:45 [notice] 1#1: worker process 39 exited with code 0
2027-01-02T01:40:45.718588854Z 2027/01/02 01:40:45 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
