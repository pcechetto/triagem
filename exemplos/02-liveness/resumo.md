# Evidências: pod triagem-lab/liveness-7f5857cbdf-5jvfr

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-15 10:11:49
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3
- Alvo recebido: `triagem-lab/liveness-7f5857cbdf-5jvfr`, resolvido como Pod triagem-lab/liveness-7f5857cbdf-5jvfr
  - Pod triagem-lab/liveness-7f5857cbdf-5jvfr existe

## Fatos principais

- 2026-12-15 10:11:47: Pod/liveness-7f5857cbdf-5jvfr: Unhealthy 4x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Fase: Running
- Containers prontos: 1/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-15 10:11:22
- Owner: Deployment/liveness (revisão 1, réplicas prontas 1/1, atualizadas 1) → ReplicaSet/liveness-7f5857cbdf (revisão 1, criado em 2026-12-15 10:11:22, réplicas prontas 1/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-15 10:11:47 | true | 2 | Completed, exit 0, fim 2026-12-15 10:11:47 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/nao-existe (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-15 10:11:22 |  |
| Initialized | True |  | 2026-12-15 10:11:22 |  |
| Ready | True |  | 2026-12-15 10:11:27 |  |
| ContainersReady | True |  | 2026-12-15 10:11:27 |  |
| PodScheduled | True |  | 2026-12-15 10:11:22 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-15 10:11:05 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-15 10:11:05 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-15 10:11:05 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-15 10:11:18 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 150m | 3.8% | 0 | 0.0% |
| memory | 5.8 Gi | 90 Mi | 1.5% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/crashloop-77bb5f6585-sbchn | Running | 0/1 | 2 | Error | 8 Mi |
| triagem-lab/liveness-7f5857cbdf-5jvfr | Running | 1/1 | 2 | Completed | 16 Mi |
| kube-system/kindnet-v9pzx | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-hn56h | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-lrs5v | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-15 10:11:08 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-15 10:11:18 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-15 10:11:22 | Pod/liveness-7f5857cbdf-5jvfr | pod criado |
| 2026-12-15 10:11:22 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7f5857cbdf-5jvfr to triagem-worker |
| 2026-12-15 10:11:22 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-15 10:11:22 | ReplicaSet/liveness-7f5857cbdf | [Normal] SuccessfulCreate: Created pod: liveness-7f5857cbdf-5jvfr |
| 2026-12-15 10:11:27 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.952s (4.952s including waiting). Image size: 21832241 bytes. |
| 2026-12-15 10:11:37 | container/web | execução anterior iniciou |
| 2026-12-15 10:11:47 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-15 10:11:47 |
| 2026-12-15 10:11:47 | container/web | execução atual iniciou |
| 2026-12-15 10:11:47 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Created: Container created (3x, primeiro em 2026-12-15 10:11:27) |
| 2026-12-15 10:11:47 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Started: Container started (3x, primeiro em 2026-12-15 10:11:27) |
| 2026-12-15 10:11:47 | Pod/liveness-7f5857cbdf-5jvfr | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (4x, primeiro em 2026-12-15 10:11:32) |
| 2026-12-15 10:11:47 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Killing: Container web failed liveness probe, will be restarted (2x, primeiro em 2026-12-15 10:11:37) |
| 2026-12-15 10:11:47 | Pod/liveness-7f5857cbdf-5jvfr | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-15 10:11:37) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

19 linhas no total; abaixo as últimas 19 distintas (repetidas condensadas). Completo em `bruto/logs/web.log` (1960 bytes).

````
2026-12-15T13:11:47.512628910Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-15T13:11:47.512640159Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-15T13:11:47.512922626Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-15T13:11:47.515571232Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-15T13:11:47.519656460Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-15T13:11:47.519665917Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-15T13:11:47.519666709Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-15T13:11:47.520646844Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-15T13:11:47.521043714Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-15T13:11:47.524278959Z 2026/12/15 13:11:47 [notice] 1#1: using the "epoll" event method
2026-12-15T13:11:47.524287416Z 2026/12/15 13:11:47 [notice] 1#1: nginx/1.27.5
2026-12-15T13:11:47.524288833Z 2026/12/15 13:11:47 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-15T13:11:47.524289541Z 2026/12/15 13:11:47 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-15T13:11:47.524290666Z 2026/12/15 13:11:47 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-15T13:11:47.524311580Z 2026/12/15 13:11:47 [notice] 1#1: start worker processes
2026-12-15T13:11:47.524354992Z 2026/12/15 13:11:47 [notice] 1#1: start worker process 37
2026-12-15T13:11:47.524384155Z 2026/12/15 13:11:47 [notice] 1#1: start worker process 38
2026-12-15T13:11:47.524470978Z 2026/12/15 13:11:47 [notice] 1#1: start worker process 39
2026-12-15T13:11:47.524472936Z 2026/12/15 13:11:47 [notice] 1#1: start worker process 40
````

### web, execução anterior (previous)

46 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `bruto/logs/web.previous.log` (4760 bytes).

````
2026-12-15T13:11:37.532355796Z 2026/12/15 13:11:37 [notice] 1#1: start worker processes
2026-12-15T13:11:37.532357671Z 2026/12/15 13:11:37 [notice] 1#1: start worker process 37
2026-12-15T13:11:37.532358296Z 2026/12/15 13:11:37 [notice] 1#1: start worker process 38
2026-12-15T13:11:37.532358754Z 2026/12/15 13:11:37 [notice] 1#1: start worker process 39
2026-12-15T13:11:37.532359212Z 2026/12/15 13:11:37 [notice] 1#1: start worker process 40
2026-12-15T13:11:42.427155321Z 2026/12/15 13:11:42 [error] 37#37: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-15T13:11:47.426727122Z 2026/12/15 13:11:47 [error] 39#39: *2 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.1.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.1.2:80"
2026-12-15T13:11:47.426872314Z 10.244.1.1 - - [15/Dec/2026:13:11:47 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repetida 2 vezes]
2026-12-15T13:11:47.435300116Z 2026/12/15 13:11:47 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-15T13:11:47.436037154Z 2026/12/15 13:11:47 [notice] 37#37: gracefully shutting down
2026-12-15T13:11:47.436065484Z 2026/12/15 13:11:47 [notice] 37#37: exiting
2026-12-15T13:11:47.436067859Z 2026/12/15 13:11:47 [notice] 37#37: exit
2026-12-15T13:11:47.436069984Z 2026/12/15 13:11:47 [notice] 38#38: gracefully shutting down
2026-12-15T13:11:47.436071817Z 2026/12/15 13:11:47 [notice] 38#38: exiting
2026-12-15T13:11:47.436073233Z 2026/12/15 13:11:47 [notice] 38#38: exit
2026-12-15T13:11:47.436344160Z 2026/12/15 13:11:47 [notice] 39#39: gracefully shutting down
2026-12-15T13:11:47.437541353Z 2026/12/15 13:11:47 [notice] 39#39: exiting
2026-12-15T13:11:47.437562725Z 2026/12/15 13:11:47 [notice] 40#40: gracefully shutting down
2026-12-15T13:11:47.437564850Z 2026/12/15 13:11:47 [notice] 40#40: exiting
2026-12-15T13:11:47.437566808Z 2026/12/15 13:11:47 [notice] 39#39: exit
2026-12-15T13:11:47.437568599Z 2026/12/15 13:11:47 [notice] 40#40: exit
2026-12-15T13:11:47.448802864Z 2026/12/15 13:11:47 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-15T13:11:47.448821778Z 2026/12/15 13:11:47 [notice] 1#1: worker process 38 exited with code 0
2026-12-15T13:11:47.451013979Z 2026/12/15 13:11:47 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-15T13:11:47.451023103Z 2026/12/15 13:11:47 [notice] 1#1: worker process 37 exited with code 0
2026-12-15T13:11:47.451024728Z 2026/12/15 13:11:47 [notice] 1#1: worker process 40 exited with code 0
2026-12-15T13:11:47.451037018Z 2026/12/15 13:11:47 [notice] 1#1: signal 29 (SIGIO) received  [repetida 2 vezes]
2026-12-15T13:11:47.453013036Z 2026/12/15 13:11:47 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-15T13:11:47.453020243Z 2026/12/15 13:11:47 [notice] 1#1: worker process 39 exited with code 0
2026-12-15T13:11:47.453094693Z 2026/12/15 13:11:47 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
