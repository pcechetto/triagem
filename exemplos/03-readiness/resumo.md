# Evidências: pod triagem-lab/readiness-5c86f76c84-qg7kv

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `triagem-lab/readiness-5c86f76c84-qg7kv`, resolvido como Pod triagem-lab/readiness-5c86f76c84-qg7kv
  - Pod triagem-lab/readiness-5c86f76c84-qg7kv existe

## Pod

- Fase: Running
- Containers prontos: 1/2
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/readiness (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/readiness-5c86f76c84 (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | running desde 2026-12-14 20:00:49 | true | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |
| sidecar | running desde 2026-12-14 20:00:54 | false | 0 | - | cpu=10m, memory=8Mi | memory=32Mi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:39 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [sidecar] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [sidecar] |
| PodScheduled | True |  | 2026-12-14 20:00:39 |  |

## Nó do pod: triagem-worker

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:35 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 6053288Ki | 122Mi | 2.1% | 224Mi | 3.8% |
| ephemeral-storage | 41954803712 | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Pods do nó (por restarts)

| Pod | Fase | Prontos | Restarts | Reason recente |
|---|---|---|---|---|
| triagem-lab/oomkill-6bfff64ccd-h6rl2 | Running | 0/1 | 12 | OOMKilled |
| kube-system/kindnet-xxpss | Running | 1/1 | 0 | - |
| kube-system/kube-proxy-6hjhr | Running | 1/1 | 0 | - |
| triagem-lab/imagepull-754b865557-rkwvw | Pending | 0/1 | 0 | ImagePullBackOff |
| triagem-lab/readiness-5c86f76c84-qg7kv | Running | 1/2 | 0 | - |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:23 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-14 20:00:23 | Node/triagem-worker | [Normal] NodeHasSufficientMemory: Node triagem-worker status is now: NodeHasSufficientMemory (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker | [Normal] NodeHasNoDiskPressure: Node triagem-worker status is now: NodeHasNoDiskPressure (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker | [Normal] NodeHasSufficientPID: Node triagem-worker status is now: NodeHasSufficientPID (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker | [Normal] NodeAllocatableEnforced: Updated Node Allocatable limit across pods |
| 2026-12-14 20:00:25 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-14 20:00:27 | Node/triagem-worker | [Normal] RegisteredNode: Node triagem-worker event: Registered Node triagem-worker in Controller |
| 2026-12-14 20:00:35 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-14 20:00:39 | Pod/readiness-5c86f76c84-qg7kv | pod criado |
| 2026-12-14 20:00:39 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Scheduled: Successfully assigned triagem-lab/readiness-5c86f76c84-qg7kv to triagem-worker |
| 2026-12-14 20:00:39 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Pulling: Pulling image "nginx:1.27-alpine" |
| 2026-12-14 20:00:39 | ReplicaSet/readiness-5c86f76c84 | [Normal] SuccessfulCreate: Created pod: readiness-5c86f76c84-qg7kv |
| 2026-12-14 20:00:49 | container/web | execução atual iniciou |
| 2026-12-14 20:00:49 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Pulled: Successfully pulled image "nginx:1.27-alpine" in 4.507s (9.276s including waiting). Image size: 21832241 bytes. |
| 2026-12-14 20:00:49 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Created: Container created |
| 2026-12-14 20:00:49 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Started: Container started |
| 2026-12-14 20:00:49 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-14 20:00:54 | container/sidecar | execução atual iniciou |
| 2026-12-14 20:00:54 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.981s (4.926s including waiting). Image size: 1906887 bytes. |
| 2026-12-14 20:00:54 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Created: Container created |
| 2026-12-14 20:00:54 | Pod/readiness-5c86f76c84-qg7kv | [Normal] Started: Container started |
| 2026-12-14 20:40:58 | Pod/readiness-5c86f76c84-qg7kv | [Warning] Unhealthy: Readiness probe failed: cat: can't open '/tmp/pronto': No such file or directory  (496x, primeiro em 2026-12-14 20:00:54) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### web, execução atual

Últimas 19 linhas. Completo em `bruto/logs/web.log` (1960 bytes).

````
2026-12-14T23:00:49.281150746Z /docker-entrypoint.sh: /docker-entrypoint.d/ is not empty, will attempt to perform configuration
2026-12-14T23:00:49.281161079Z /docker-entrypoint.sh: Looking for shell scripts in /docker-entrypoint.d/
2026-12-14T23:00:49.281509570Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/10-listen-on-ipv6-by-default.sh
2026-12-14T23:00:49.283823215Z 10-listen-on-ipv6-by-default.sh: info: Getting the checksum of /etc/nginx/conf.d/default.conf
2026-12-14T23:00:49.287822022Z 10-listen-on-ipv6-by-default.sh: info: Enabled listen on IPv6 in /etc/nginx/conf.d/default.conf
2026-12-14T23:00:49.287873270Z /docker-entrypoint.sh: Sourcing /docker-entrypoint.d/15-local-resolvers.envsh
2026-12-14T23:00:49.287934769Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/20-envsubst-on-templates.sh
2026-12-14T23:00:49.288688123Z /docker-entrypoint.sh: Launching /docker-entrypoint.d/30-tune-worker-processes.sh
2026-12-14T23:00:49.289049280Z /docker-entrypoint.sh: Configuration complete; ready for start up
2026-12-14T23:00:49.292423687Z 2026/12/14 23:00:49 [notice] 1#1: using the "epoll" event method
2026-12-14T23:00:49.292430937Z 2026/12/14 23:00:49 [notice] 1#1: nginx/1.27.5
2026-12-14T23:00:49.292432145Z 2026/12/14 23:00:49 [notice] 1#1: built by gcc 14.2.0 (Alpine 14.2.0) 
2026-12-14T23:00:49.292432728Z 2026/12/14 23:00:49 [notice] 1#1: OS: Linux 6.8.0-117-generic
2026-12-14T23:00:49.292433478Z 2026/12/14 23:00:49 [notice] 1#1: getrlimit(RLIMIT_NOFILE): 1073741816:1073741816
2026-12-14T23:00:49.292436103Z 2026/12/14 23:00:49 [notice] 1#1: start worker processes
2026-12-14T23:00:49.292480477Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 37
2026-12-14T23:00:49.292523726Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 38
2026-12-14T23:00:49.292566350Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 39
2026-12-14T23:00:49.292604932Z 2026/12/14 23:00:49 [notice] 1#1: start worker process 40
````

### sidecar, execução atual

Últimas 1 linhas. Completo em `bruto/logs/sidecar.log` (48 bytes).

````
2026-12-14T23:00:54.244812622Z sidecar iniciado
````

## Lacunas da coleta

- métricas de Pod/readiness-5c86f76c84-qg7kv: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
- métricas de Node/triagem-worker: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
