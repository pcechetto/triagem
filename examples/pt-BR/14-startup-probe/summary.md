# Evidências: pod triagem-lab/startup-ccfb9f6d9-j2vtg

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-26 16:08:09
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.16.0-4-g66af68f
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-j2vtg`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-j2vtg
  - Pod triagem-lab/startup-ccfb9f6d9-j2vtg existe

## O que foi observado

- Fase: Running, no nó triagem-worker
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-26 16:07:01
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: BackOff 6x em Pod/startup-ccfb9f6d9-j2vtg, último em 2026-12-26 16:05:29; Unhealthy 19x em Pod/startup-ccfb9f6d9-j2vtg, último em 2026-12-26 16:06:55
- Log de `web`: 43 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 43 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-26 16:03:31: condição Ready=False (ContainersNotReady)
- 2026-12-26 16:03:31: condição ContainersReady=False (ContainersNotReady)
- 2026-12-26 16:06:55: Pod/startup-ccfb9f6d9-j2vtg: Unhealthy 19x; última mensagem: Startup probe failed: Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused
- 2026-12-26 16:05:29: Pod/startup-ccfb9f6d9-j2vtg: BackOff 6x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-j2vtg_triagem-lab(4b812cd3-aba6-4198-9327-b439f40583b1)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-j2vtg, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/11/message`: `Startup probe failed: Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused`
- `evidence.json` `/events/11/count`: `19`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/9/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-j2vtg`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-j2vtg -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-26 16:03:31
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-26 16:03:31, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-26 16:07:01 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 16:03:31 |  |
| Initialized | True |  | 2026-12-26 16:03:31 |  |
| Ready | False | ContainersNotReady | 2026-12-26 16:03:31 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 16:03:31 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-26 16:03:31 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 16:03:16 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 16:03:16 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 16:03:16 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 16:03:29 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 265m | 6.6% | 0 | 0.0% |
| memory | 5.8 Gi | 282 Mi | 4.8% | 864 Mi | 14.6% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 27 | 24.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos, os do plugin de rede e os 5 maiores em request de memória. Omitidos: 1.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-2w492 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-j2vtg | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-pxpbx | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-2pgm5 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/noprogram-595fddb85c-kqldv | Running | 0/1 | 5 | StartError | 8 Mi |
| triagem-lab/rollout-657959664b-2b2kc | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-c2994 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-d8bpn | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-jdldt | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-kgr4p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-psd27 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/rollout-657959664b-s86r5 | Running | 0/1 | 5 | Error | 8 Mi |
| kube-system/kindnet-qk9zw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-r5s7c | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/rollout-79b87db4b8-56qsh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6j5qq | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-6jq7f | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-c8zln | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-d5nx4 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-dx296 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-f7wvh | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-lkwjx | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-pkkm8 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-q9bl5 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-swz58 | Running | 1/1 | 0 | - | 8 Mi |
| triagem-lab/rollout-79b87db4b8-xp5l2 | Running | 1/1 | 0 | - | 8 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-26 16:03:19 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 16:03:29 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 16:03:31 | Pod/startup-ccfb9f6d9-j2vtg | pod criado |
| 2026-12-26 16:03:31 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-j2vtg to triagem-worker |
| 2026-12-26 16:03:31 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-26 16:03:31 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-j2vtg |
| 2026-12-26 16:03:41 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 1.094s (9.445s including waiting). Image size: 21832241 bytes. |
| 2026-12-26 16:05:21 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Created: Container created (6x, primeiro em 2026-12-26 16:03:41) |
| 2026-12-26 16:05:21 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Started: Container started (6x, primeiro em 2026-12-26 16:03:41) |
| 2026-12-26 16:05:21 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-26 16:03:49) |
| 2026-12-26 16:05:28 | Pod/startup-ccfb9f6d9-j2vtg | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-26 16:03:49) |
| 2026-12-26 16:05:29 | Pod/startup-ccfb9f6d9-j2vtg | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-j2vtg_triagem-lab(4b812cd3-aba6-4198-9327-b439f40583b1) (6x, primeiro em 2026-12-26 16:04:07) |
| 2026-12-26 16:06:53 | container/web | execução anterior iniciou |
| 2026-12-26 16:06:55 | Pod/startup-ccfb9f6d9-j2vtg | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.4.5:8080/healthz": dial tcp 10.244.4.5:8080: connect: connection refused (19x, primeiro em 2026-12-26 16:03:43) |
| 2026-12-26 16:07:01 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-26 16:07:01 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (4094 bytes).

### web, execução anterior (previous)

43 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4094 bytes).

````
2026-12-26T19:06:53.551834573Z 2026/12/26 19:06:53 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-26T19:06:53.551835240Z 2026/12/26 19:06:53 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-26T19:06:53.551851032Z 2026/12/26 19:06:53 [notice] 1#1: start worker processes
2026-12-26T19:06:53.551886198Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 37
2026-12-26T19:06:53.552006572Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 38
2026-12-26T19:06:53.552007739Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 39
2026-12-26T19:06:53.552008447Z 2026/12/26 19:06:53 [notice] 1#1: start worker process 40
2026-12-26T19:07:01.687789575Z 2026/12/26 19:07:01 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-26T19:07:01.687943615Z 2026/12/26 19:07:01 [notice] 38#38: gracefully shutting down
2026-12-26T19:07:01.687955240Z 2026/12/26 19:07:01 [notice] 38#38: exiting
2026-12-26T19:07:01.687958115Z 2026/12/26 19:07:01 [notice] 39#39: gracefully shutting down
2026-12-26T19:07:01.687960656Z 2026/12/26 19:07:01 [notice] 37#37: gracefully shutting down
2026-12-26T19:07:01.687964198Z 2026/12/26 19:07:01 [notice] 39#39: exiting
2026-12-26T19:07:01.687967240Z 2026/12/26 19:07:01 [notice] 37#37: exiting
2026-12-26T19:07:01.689110563Z 2026/12/26 19:07:01 [notice] 37#37: exit
2026-12-26T19:07:01.689124938Z 2026/12/26 19:07:01 [notice] 38#38: exit
2026-12-26T19:07:01.689127480Z 2026/12/26 19:07:01 [notice] 39#39: exit
2026-12-26T19:07:01.689131355Z 2026/12/26 19:07:01 [notice] 40#40: gracefully shutting down
2026-12-26T19:07:01.689134854Z 2026/12/26 19:07:01 [notice] 40#40: exiting
2026-12-26T19:07:01.689138188Z 2026/12/26 19:07:01 [notice] 40#40: exit
2026-12-26T19:07:01.701199082Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-26T19:07:01.701287373Z 2026/12/26 19:07:01 [notice] 1#1: worker process 37 exited with code 0
2026-12-26T19:07:01.701504746Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-26T19:07:01.701572662Z 2026/12/26 19:07:01 [notice] 1#1: worker process 38 exited with code 0
2026-12-26T19:07:01.701586412Z 2026/12/26 19:07:01 [notice] 1#1: worker process 39 exited with code 0
2026-12-26T19:07:01.701653995Z 2026/12/26 19:07:01 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-26T19:07:01.701666828Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-26T19:07:01.703894933Z 2026/12/26 19:07:01 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-26T19:07:01.703906392Z 2026/12/26 19:07:01 [notice] 1#1: worker process 40 exited with code 0
2026-12-26T19:07:01.704088223Z 2026/12/26 19:07:01 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
