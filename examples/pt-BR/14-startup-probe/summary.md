# Evidências: pod triagem-lab/startup-ccfb9f6d9-xnldk

> Coleta automática somente leitura: dados observados, mais hipóteses de regras fixas que citam esses dados.

- Coletado em: 2026-12-25 09:38:36
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.15.1
- Alvo recebido: `triagem-lab/startup-ccfb9f6d9-xnldk`, resolvido como Pod triagem-lab/startup-ccfb9f6d9-xnldk
  - Pod triagem-lab/startup-ccfb9f6d9-xnldk existe

## O que foi observado

- Fase: Running, no nó triagem-worker2
- Containers prontos: 0/1 (`web` waiting (CrashLoopBackOff))
- Restarts: 6
- Último término: `web` Completed, exit 0, fim 2026-12-25 09:37:30
- Condições do pod em False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Eventos Warning: Unhealthy 18x em Pod/startup-ccfb9f6d9-xnldk, último em 2026-12-25 09:36:00; BackOff 7x em Pod/startup-ccfb9f6d9-xnldk, último em 2026-12-25 09:37:08
- Log de `web`: 42 linha(s) coletada(s), 0 reconhecida(s) como linha de erro
- Log da execução anterior de `web`: 42 linha(s) coletada(s), 0 reconhecida(s) como linha de erro

### Fatos principais

- container web em waiting: CrashLoopBackOff
- 2026-12-25 09:33:50: condição Ready=False (ContainersNotReady)
- 2026-12-25 09:33:50: condição ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:36:00: Pod/startup-ccfb9f6d9-xnldk: Unhealthy 18x; última mensagem: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused
- 2026-12-25 09:37:08: Pod/startup-ccfb9f6d9-xnldk: BackOff 7x; última mensagem: Back-off restarting failed container web in pod startup-ccfb9f6d9-xnldk_triagem-lab(490fff2e-2d48-4c08-9b4e-997779360674)

## Hipóteses

Vêm de regras fixas e não são causa raiz confirmada: confira a evidência citada antes de agir.

### StartupProbeFailing: Pod/startup-ccfb9f6d9-xnldk, container web

O kubelet reinicia o container web porque a startup probe dele falha (Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused) antes de a aplicação subir: a probe (httpGet http :8080/healthz) dá 9 s para ela iniciar (initialDelaySeconds 0 + failureThreshold 3 × periodSeconds 3), então a aplicação provavelmente precisa de mais tempo, ou a porta ou o caminho da probe estão errados; o último término dele (Completed, código 0) é o kubelet parando o container, não uma falha da própria aplicação.

Evidências:

- `evidence.json` `/events/9/message`: `Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused`
- `evidence.json` `/events/9/count`: `18`
- `evidence.json` `/pod/containers/0/probes/0/action`: `httpGet http :8080/healthz`
- `evidence.json` `/pod/containers/0/probes/0/initialDelaySeconds`: `0`
- `evidence.json` `/pod/containers/0/probes/0/failureThreshold`: `3`
- `evidence.json` `/pod/containers/0/probes/0/periodSeconds`: `3`
- `evidence.json` `/pod/containers/0/restartCount`: `6`
- `evidence.json` `/events/10/message`: `Container web failed startup probe, will be restarted`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `0`

Próximos passos (os comandos citados só leem; as mudanças ficam por sua conta):

- veja a configuração da probe e os eventos recentes: `kubectl -n triagem-lab describe pod startup-ccfb9f6d9-xnldk`
- veja até onde a aplicação chegou antes de o kubelet pará-la: `kubectl -n triagem-lab logs startup-ccfb9f6d9-xnldk -c web --previous`
- confira se a porta e o caminho da probe existem na aplicação e se failureThreshold × periodSeconds cobre o tempo real de inicialização dela; as probes de liveness e readiness só rodam depois que a startup probe passa

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-25 09:33:50
- Owner: Deployment/startup (revisão 1, réplicas prontas 0/1, atualizadas 1) → ReplicaSet/startup-ccfb9f6d9 (revisão 1, criado em 2026-12-25 09:33:50, réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (CrashLoopBackOff) | false | 6 | Completed, exit 0, fim 2026-12-25 09:37:30 | cpu=10m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - startup: httpGet http :8080/healthz (início 0s, período 3s, timeout 1s, falhas 3)
  - env: `FAKE_PASSWORD` (literal, redacted)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 09:33:51 |  |
| Initialized | True |  | 2026-12-25 09:33:50 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:33:50 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:33:50 | containers with unready status: [web] |
| PodScheduled | True |  | 2026-12-25 09:33:50 |  |

## Nó do pod: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:46 | kubelet is posting ready status |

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
| triagem-lab/liveness-7b94f5649c-5s8m5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xnldk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5mvgs | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-vpgw6 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-2mqbf | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-klwkl | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-nf28b | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-25 09:33:36 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 09:33:46 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/startup-ccfb9f6d9-xnldk | pod criado |
| 2026-12-25 09:33:50 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Scheduled: Successfully assigned triagem-lab/startup-ccfb9f6d9-xnldk to triagem-worker2 |
| 2026-12-25 09:33:50 | ReplicaSet/startup-ccfb9f6d9 | [Normal] SuccessfulCreate: Created pod: startup-ccfb9f6d9-xnldk |
| 2026-12-25 09:33:51 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-25 09:34:01 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 983ms (9.868s including waiting). Image size: 21832241 bytes. |
| 2026-12-25 09:35:52 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Created: Container created (6x, primeiro em 2026-12-25 09:34:01) |
| 2026-12-25 09:35:52 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (5x, primeiro em 2026-12-25 09:34:09) |
| 2026-12-25 09:35:53 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Started: Container started (6x, primeiro em 2026-12-25 09:34:01) |
| 2026-12-25 09:36:00 | Pod/startup-ccfb9f6d9-xnldk | [Warning] Unhealthy: Startup probe failed: Get "http://10.244.3.5:8080/healthz": dial tcp 10.244.3.5:8080: connect: connection refused (18x, primeiro em 2026-12-25 09:34:03) |
| 2026-12-25 09:36:00 | Pod/startup-ccfb9f6d9-xnldk | [Normal] Killing: Container web failed startup probe, will be restarted (6x, primeiro em 2026-12-25 09:34:09) |
| 2026-12-25 09:37:08 | Pod/startup-ccfb9f6d9-xnldk | [Warning] BackOff: Back-off restarting failed container web in pod startup-ccfb9f6d9-xnldk_triagem-lab(490fff2e-2d48-4c08-9b4e-997779360674) (7x, primeiro em 2026-12-25 09:34:27) |
| 2026-12-25 09:37:22 | container/web | execução anterior iniciou |
| 2026-12-25 09:37:30 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-25 09:37:30 |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Mesmo conteúdo da execução anterior, ignorando horários. Completo em `raw/logs/web.log` (3992 bytes).

### web, execução anterior (previous)

42 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (3992 bytes).

````
2026-12-25T12:37:22.031664024Z 2026/12/25 12:37:22 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-25T12:37:22.031664566Z 2026/12/25 12:37:22 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-25T12:37:22.031666149Z 2026/12/25 12:37:22 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-25T12:37:22.031690441Z 2026/12/25 12:37:22 [notice] 1#1: start worker processes
2026-12-25T12:37:22.031868023Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 38
2026-12-25T12:37:22.031869356Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 39
2026-12-25T12:37:22.031869939Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 40
2026-12-25T12:37:22.031870523Z 2026/12/25 12:37:22 [notice] 1#1: start worker process 41
2026-12-25T12:37:30.075233328Z 2026/12/25 12:37:30 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-25T12:37:30.075282661Z 2026/12/25 12:37:30 [notice] 38#38: gracefully shutting down
2026-12-25T12:37:30.075284577Z 2026/12/25 12:37:30 [notice] 40#40: gracefully shutting down
2026-12-25T12:37:30.075285911Z 2026/12/25 12:37:30 [notice] 41#41: gracefully shutting down
2026-12-25T12:37:30.075288077Z 2026/12/25 12:37:30 [notice] 38#38: exiting
2026-12-25T12:37:30.075289036Z 2026/12/25 12:37:30 [notice] 40#40: exiting
2026-12-25T12:37:30.075289952Z 2026/12/25 12:37:30 [notice] 41#41: exiting
2026-12-25T12:37:30.075290827Z 2026/12/25 12:37:30 [notice] 40#40: exit
2026-12-25T12:37:30.075291911Z 2026/12/25 12:37:30 [notice] 38#38: exit
2026-12-25T12:37:30.075292786Z 2026/12/25 12:37:30 [notice] 41#41: exit
2026-12-25T12:37:30.075293661Z 2026/12/25 12:37:30 [notice] 39#39: gracefully shutting down
2026-12-25T12:37:30.075294577Z 2026/12/25 12:37:30 [notice] 39#39: exiting
2026-12-25T12:37:30.075295494Z 2026/12/25 12:37:30 [notice] 39#39: exit
2026-12-25T12:37:30.087159905Z 2026/12/25 12:37:30 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-25T12:37:30.087215447Z 2026/12/25 12:37:30 [notice] 1#1: worker process 38 exited with code 0
2026-12-25T12:37:30.089814469Z 2026/12/25 12:37:30 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-25T12:37:30.089835510Z 2026/12/25 12:37:30 [notice] 1#1: worker process 40 exited with code 0
2026-12-25T12:37:30.089842635Z 2026/12/25 12:37:30 [notice] 1#1: signal 29 (SIGIO) received  [repeated 2 times]
2026-12-25T12:37:30.093277276Z 2026/12/25 12:37:30 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-25T12:37:30.093293943Z 2026/12/25 12:37:30 [notice] 1#1: worker process 39 exited with code 0
2026-12-25T12:37:30.093317401Z 2026/12/25 12:37:30 [notice] 1#1: worker process 41 exited with code 0
2026-12-25T12:37:30.093320234Z 2026/12/25 12:37:30 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (metrics-server ausente ou sem dados); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- As hipóteses vêm de regras fixas sobre os dados coletados; cada uma cita a evidência, e nenhuma é causa raiz confirmada.
