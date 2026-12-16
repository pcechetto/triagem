# Evidências: pod triagem-lab/liveness-7f5857cbdf-2lcgx

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-16 11:56:03
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: v0.2.3-2-gdd1ef88-dirty
- Alvo recebido: `triagem-lab/liveness-7f5857cbdf-2lcgx`, resolvido como Pod triagem-lab/liveness-7f5857cbdf-2lcgx
  - Pod triagem-lab/liveness-7f5857cbdf-2lcgx existe

## Fatos principais

- 2026-12-16 11:56:01: Pod/liveness-7f5857cbdf-2lcgx: Unhealthy 3x; última mensagem: Liveness probe failed: HTTP probe failed with statuscode: 404

## Pod

- Fase: Running
- Containers prontos: 1/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-16 11:55:46
- Owner: Deployment/liveness (revisão 1, réplicas prontas 1/1, atualizadas 1) → ReplicaSet/liveness-7f5857cbdf (revisão 1, criado em 2026-12-16 11:55:46, réplicas prontas 1/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-16 11:55:56 | true | 1 | Completed, exit 0, fim 2026-12-16 11:55:56 | cpu=20m, memory=16Mi | memory=64Mi |

### Configuração dos containers

- **web**: imagem `nginx:1.27-alpine` (digest `sha256:65645c7bb6a0`)
  - liveness: httpGet http :80/nao-existe (início 3s, período 5s, timeout 1s, falhas 2)
  - env: `SENHA_FAKE` (literal, valor redigido)

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 11:55:46 |  |
| Initialized | True |  | 2026-12-16 11:55:46 |  |
| Ready | True |  | 2026-12-16 11:55:46 |  |
| ContainersReady | True |  | 2026-12-16 11:55:46 |  |
| PodScheduled | True |  | 2026-12-16 11:55:46 |  |

## Nó do pod: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 11:52:29 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 11:52:29 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 11:52:29 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 11:52:40 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 170m | 4.3% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

Listados: pods do namespace triagem-lab, pods com restarts ou não prontos e os 5 maiores em request de memória. Omitidos: 0.

| Pod | Fase | Prontos | Restarts | Reason recente | Request de memória |
|---|---|---|---|---|---|
| triagem-lab/liveness-7f5857cbdf-2lcgx | Running | 1/1 | 1 | Completed | 16 Mi |
| kube-system/kindnet-wlzff | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-x9htq | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-754b865557-hnzt7 | Pending | 0/1 | 0 | ErrImagePull | 16 Mi |
| triagem-lab/readiness-5c86f76c84-b7fnj | Running | 1/2 | 0 | - | 24 Mi |

## Linha do tempo

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-16 11:52:30 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 11:52:40 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 11:55:46 | Pod/liveness-7f5857cbdf-2lcgx | pod criado |
| 2026-12-16 11:55:46 | container/web | execução anterior iniciou |
| 2026-12-16 11:55:46 | Pod/liveness-7f5857cbdf-2lcgx | [Normal] Scheduled: Successfully assigned triagem-lab/liveness-7f5857cbdf-2lcgx to triagem-worker |
| 2026-12-16 11:55:46 | ReplicaSet/liveness-7f5857cbdf | [Normal] SuccessfulCreate: Created pod: liveness-7f5857cbdf-2lcgx |
| 2026-12-16 11:55:56 | container/web | execução anterior terminou: Completed, exit 0, fim 2026-12-16 11:55:56 |
| 2026-12-16 11:55:56 | container/web | execução atual iniciou |
| 2026-12-16 11:55:56 | Pod/liveness-7f5857cbdf-2lcgx | [Normal] Pulled: Container image "nginx:1.27-alpine" already present on machine and can be accessed by the pod (2x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:55:56 | Pod/liveness-7f5857cbdf-2lcgx | [Normal] Created: Container created (2x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:55:56 | Pod/liveness-7f5857cbdf-2lcgx | [Normal] Started: Container started (2x, primeiro em 2026-12-16 11:55:46) |
| 2026-12-16 11:55:56 | Pod/liveness-7f5857cbdf-2lcgx | [Normal] Killing: Container web failed liveness probe, will be restarted |
| 2026-12-16 11:56:01 | Pod/liveness-7f5857cbdf-2lcgx | [Warning] Unhealthy: Liveness probe failed: HTTP probe failed with statuscode: 404 (3x, primeiro em 2026-12-16 11:55:51) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

21 linhas no total; abaixo as últimas 21 distintas (repetidas condensadas). Completo em `raw/logs/web.log` (2344 bytes).

````
2026-12-16T14:55:56.810296947Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-16T14:55:56.810306317Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-16T14:55:56.810628390Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-16T14:55:56.813151544Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-16T14:55:56.817529178Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-16T14:55:56.817593392Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-16T14:55:56.817624792Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-16T14:55:56.818388872Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-16T14:55:56.818771703Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-16T14:55:56.821939960Z 2026/12/16 14:55:56 [notice] 1#1: using the "epoll" event method
2026-12-16T14:55:56.821945207Z 2026/12/16 14:55:56 [notice] 1#1: nginx/1.27.5
2026-12-16T14:55:56.821946290Z 2026/12/16 14:55:56 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-16T14:55:56.821946790Z 2026/12/16 14:55:56 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-16T14:55:56.821947456Z 2026/12/16 14:55:56 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-16T14:55:56.821956368Z 2026/12/16 14:55:56 [notice] 1#1: start worker processes
2026-12-16T14:55:56.822008506Z 2026/12/16 14:55:56 [notice] 1#1: start worker process 37
2026-12-16T14:55:56.822040446Z 2026/12/16 14:55:56 [notice] 1#1: start worker process 38
2026-12-16T14:55:56.822289851Z 2026/12/16 14:55:56 [notice] 1#1: start worker process 39
2026-12-16T14:55:56.822354274Z 2026/12/16 14:55:56 [notice] 1#1: start worker process 40
2026-12-16T14:56:01.716191157Z 10.244.2.1 - - [16/Dec/2026:14:56:01 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"
2026-12-16T14:56:01.716193031Z 2026/12/16 14:56:01 [error] 37#37: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.2.7:80"
````

### web, execução anterior (previous)

47 linhas no total; abaixo as últimas 30 distintas (repetidas condensadas). Completo em `raw/logs/web.previous.log` (4862 bytes).

````
2026-12-16T14:55:46.949547200Z 2026/12/16 14:55:46 [notice] 1#1: start worker process 37
2026-12-16T14:55:46.949547950Z 2026/12/16 14:55:46 [notice] 1#1: start worker process 38
2026-12-16T14:55:46.949548575Z 2026/12/16 14:55:46 [notice] 1#1: start worker process 39
2026-12-16T14:55:46.949549158Z 2026/12/16 14:55:46 [notice] 1#1: start worker process 40
2026-12-16T14:55:51.716508360Z 2026/12/16 14:55:51 [error] 37#37: *1 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.2.7:80"
2026-12-16T14:55:56.719109019Z 2026/12/16 14:55:56 [error] 38#38: *2 open() "/usr/share/nginx/html/nao-existe" failed (2: No such file or directory), client: 10.244.2.1, server: localhost, request: "GET /nao-existe HTTP/1.1", host: "10.244.2.7:80"
2026-12-16T14:55:56.719213794Z 10.244.2.1 - - [16/Dec/2026:14:55:56 +0000] "GET /nao-existe HTTP/1.1" 404 153 "-" "kube-probe/1.37" "-"  [repetida 2 vezes]
2026-12-16T14:55:56.734640851Z 2026/12/16 14:55:56 [notice] 1#1: signal 3 (SIGQUIT) received, shutting down
2026-12-16T14:55:56.735112175Z 2026/12/16 14:55:56 [notice] 38#38: gracefully shutting down
2026-12-16T14:55:56.735120670Z 2026/12/16 14:55:56 [notice] 38#38: exiting
2026-12-16T14:55:56.735152653Z 2026/12/16 14:55:56 [notice] 37#37: gracefully shutting down
2026-12-16T14:55:56.735155485Z 2026/12/16 14:55:56 [notice] 37#37: exiting
2026-12-16T14:55:56.735157900Z 2026/12/16 14:55:56 [notice] 38#38: exit
2026-12-16T14:55:56.735160773Z 2026/12/16 14:55:56 [notice] 40#40: gracefully shutting down
2026-12-16T14:55:56.735162981Z 2026/12/16 14:55:56 [notice] 40#40: exiting
2026-12-16T14:55:56.735165104Z 2026/12/16 14:55:56 [notice] 40#40: exit
2026-12-16T14:55:56.735167478Z 2026/12/16 14:55:56 [notice] 37#37: exit
2026-12-16T14:55:56.735170268Z 2026/12/16 14:55:56 [notice] 39#39: gracefully shutting down
2026-12-16T14:55:56.735172392Z 2026/12/16 14:55:56 [notice] 39#39: exiting
2026-12-16T14:55:56.735174516Z 2026/12/16 14:55:56 [notice] 39#39: exit
2026-12-16T14:55:56.744704358Z 2026/12/16 14:55:56 [notice] 1#1: signal 17 (SIGCHLD) received from 39
2026-12-16T14:55:56.744748333Z 2026/12/16 14:55:56 [notice] 1#1: worker process 39 exited with code 0
2026-12-16T14:55:56.746518776Z 2026/12/16 14:55:56 [notice] 1#1: signal 17 (SIGCHLD) received from 38
2026-12-16T14:55:56.746604896Z 2026/12/16 14:55:56 [notice] 1#1: worker process 37 exited with code 0
2026-12-16T14:55:56.746607727Z 2026/12/16 14:55:56 [notice] 1#1: worker process 38 exited with code 0
2026-12-16T14:55:56.746609102Z 2026/12/16 14:55:56 [notice] 1#1: signal 29 (SIGIO) received  [repetida 2 vezes]
2026-12-16T14:55:56.746610559Z 2026/12/16 14:55:56 [notice] 1#1: signal 17 (SIGCHLD) received from 37
2026-12-16T14:55:56.746645540Z 2026/12/16 14:55:56 [notice] 1#1: signal 17 (SIGCHLD) received from 40
2026-12-16T14:55:56.746694430Z 2026/12/16 14:55:56 [notice] 1#1: worker process 40 exited with code 0
2026-12-16T14:55:56.746852593Z 2026/12/16 14:55:56 [notice] 1#1: exit
````

## Lacunas da coleta

- uso real de CPU e memória indisponível (sem permissão em metrics.k8s.io); só há requests e limits configurados

## Notas

- Horários do JSON em UTC.
- Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento não prova que o fato não ocorreu.
- O Kubernetes guarda só o último término de cada container; términos anteriores aparecem apenas em restartCount.
- Valores de variáveis de ambiente foram redigidos e credenciais conhecidas foram mascaradas nos logs.
- Coleta somente leitura e sem diagnóstico: o pacote registra fatos observados e lacunas da coleta.
