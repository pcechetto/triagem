# Evidências: pod triagem-lab/startup-ccfb9f6d9-xlvd2

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 13:08:17
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-xlvd2`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-xlvd2
  - Pod triagem-lab/startup-ccfb9f6d9-xlvd2 existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 5
- Último término: `web` Completed, exit 0, fim 2026-12-26 13:07:21
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 18x em Pod/startup-ccfb9f6d9-xlvd2, último em 2026-12-26 13:07:21; BackOff 6x em Pod/startup-ccfb9f6d9-xlvd2, último em 2026-12-26 13:07:21
- Log de `web`: 40 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 40 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 13:05:09: condição Ready=False (ContainersNotReady)
- 2026-12-26 13:05:09: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 13:07:21: Pod/startup-ccfb9f6d9-xlvd2: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-26 13:07:21: Pod/startup-ccfb9f6d9-xlvd2: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-xlvd2_triagem-lab(86974c90-5811-402b-ae90-46ca8e43fea5)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-xlvd2, container web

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

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-xlvd2`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-xlvd2 -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-26 13:05:09
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-26 13:05:09, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 5 | Completed, exit 0, fim 2026-12-26 13:07:21 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 13:05:09 |  |
| Initialized | True |  | 2026-12-26 13:05:09 |  |
| Ready | False | ContainersNotReady | 2026-12-26 13:05:09 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 13:05:09 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 13:05:09 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 13:04:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 13:04:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 13:04:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 13:05:07 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-dp7tb | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-jmpqr | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-96vzs | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xlvd2 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-sscnf | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-79sjx | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-mdzkp | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 13:04:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-26 13:05:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-26 13:05:09 | Pod/startup-ccfb9f6d9-xlvd2 | pod criado |
| 2026-12-26 13:05:09 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-xlvd2 to triagem-worker2 |
| 2026-12-26 13:05:09 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 13:05:09 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-xlvd2 |
| 2026-12-26 13:05:19 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.059s (10.012s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 13:07:13 | container/web | execução anterior iniciou |
| 2026-12-26 13:07:13 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Created: Container created (6x, primeiro em 2026-12-26 13:05:19) |
| 2026-12-26 13:07:13 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Started: Container started (6x, primeiro em 2026-12-26 13:05:19) |
| 2026-12-26 13:07:13 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 13:05:27) |
| 2026-12-26 13:07:21 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 13:07:21 |
| 2026-12-26 13:07:21 | Pod/startup-ccfb9f6d9-xlvd2 | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, primeiro em 2026-12-26 13:05:21) |
| 2026-12-26 13:07:21 | Pod/startup-ccfb9f6d9-xlvd2 | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-26 13:05:27) |
| 2026-12-26 13:07:21 | Pod/startup-ccfb9f6d9-xlvd2 | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-xlvd2_triagem-lab(86974c90-5811-402b-ae90-46ca8e43fea5) (6x, primeiro em 2026-12-26 13:05:45) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3798 bytes).

### web, execução anterior (previous)

40 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3798 bytes).

````
2026-12-26T16:07:13.549012697Z 2026/12/26 16:07:13 [notice] 1#1: nginx/1.27.5
2026-12-26T16:07:13.549015823Z 2026/12/26 16:07:13 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-26T16:07:13.549016573Z 2026/12/26 16:07:13 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T16:07:13.549017240Z 2026/12/26 16:07:13 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T16:07:13.549050452Z 2026/12/26 16:07:13 [notice] 1#1: start worker processes
2026-12-26T16:07:13.549088624Z 2026/12/26 16:07:13 [notice] 1#1: start worker process 38
2026-12-26T16:07:13.549226600Z 2026/12/26 16:07:13 [notice] 1#1: start worker process 39
2026-12-26T16:07:13.549228850Z 2026/12/26 16:07:13 [notice] 1#1: start worker process 40
2026-12-26T16:07:13.549229517Z 2026/12/26 16:07:13 [notice] 1#1: start worker process 41
2026-12-26T16:07:21.609259281Z 2026/12/26 16:07:21 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T16:07:21.609316288Z 2026/12/26 16:07:21 [notice] 38#38: gracefully shutting down
2026-12-26T16:07:21.609319246Z 2026/12/26 16:07:21 [notice] 39#39: gracefully shutting down
2026-12-26T16:07:21.609321872Z 2026/12/26 16:07:21 [notice] 40#40: gracefully shutting down
2026-12-26T16:07:21.609325580Z 2026/12/26 16:07:21 [notice] 38#38: exiting
2026-12-26T16:07:21.609327456Z 2026/12/26 16:07:21 [notice] 39#39: exiting
2026-12-26T16:07:21.609329289Z 2026/12/26 16:07:21 [notice] 40#40: exiting
2026-12-26T16:07:21.609331081Z 2026/12/26 16:07:21 [notice] 39#39: exit
2026-12-26T16:07:21.609332831Z 2026/12/26 16:07:21 [notice] 38#38: exit
2026-12-26T16:07:21.609334706Z 2026/12/26 16:07:21 [notice] 40#40: exit
2026-12-26T16:07:21.610563269Z 2026/12/26 16:07:21 [notice] 41#41: gracefully shutting down
2026-12-26T16:07:21.610582980Z 2026/12/26 16:07:21 [notice] 41#41: exiting
2026-12-26T16:07:21.610584730Z 2026/12/26 16:07:21 [notice] 41#41: exit
2026-12-26T16:07:21.631199390Z 2026/12/26 16:07:21 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T16:07:21.631227601Z 2026/12/26 16:07:21 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T16:07:21.631296151Z 2026/12/26 16:07:21 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T16:07:21.631308778Z 2026/12/26 16:07:21 [notice] 1#1: signal 29 (SIGIO) received
2026-12-26T16:07:21.635064432Z 2026/12/26 16:07:21 [notice] 1#1: signal 17 (SIGCHLD) received from 41
2026-12-26T16:07:21.636229696Z 2026/12/26 16:07:21 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T16:07:21.636248073Z 2026/12/26 16:07:21 [notice] 1#1: worker process 41 exited with code 0
2026-12-26T16:07:21.636251782Z 2026/12/26 16:07:21 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
