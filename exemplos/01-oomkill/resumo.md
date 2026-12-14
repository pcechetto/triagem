# Evidências: pod triagem-lab/oomkill-6bfff64ccd-h6rl2

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `triagem-lab/oomkill-6bfff64ccd-h6rl2`, resolvido como Pod triagem-lab/oomkill-6bfff64ccd-h6rl2
  - Pod triagem-lab/oomkill-6bfff64ccd-h6rl2 existe

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/oomkill (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/oomkill-6bfff64ccd (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 12 | OOMKilled, exit 137, fim 2026-12-14 20:36:57 | cpu=50m, memory=32Mi | memory=64Mi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:39 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:36:57 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:36:57 | containers with unready status: [app] |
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
| 2026-12-14 20:00:39 | Pod/oomkill-6bfff64ccd-h6rl2 | pod criado |
| 2026-12-14 20:00:39 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-6bfff64ccd-h6rl2 to triagem-worker |
| 2026-12-14 20:00:39 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-14 20:00:39 | ReplicaSet/oomkill-6bfff64ccd | [Normal] SuccessfulCreate: Created pod: oomkill-6bfff64ccd-h6rl2 |
| 2026-12-14 20:00:44 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.811s (4.811s including waiting). Image size: 18578230 bytes. |
| 2026-12-14 20:16:38 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Created: Container created (9x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:16:38 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Started: Container started (9x, primeiro em 2026-12-14 20:00:44) |
| 2026-12-14 20:36:57 | container/app | execução anterior iniciou |
| 2026-12-14 20:36:57 | container/app | execução anterior terminou: OOMKilled, exit 137, fim 2026-12-14 20:36:57 |
| 2026-12-14 20:36:57 | Pod/oomkill-6bfff64ccd-h6rl2 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (12x, primeiro em 2026-12-14 20:00:45) |
| 2026-12-14 20:40:52 | Pod/oomkill-6bfff64ccd-h6rl2 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-6bfff64ccd-h6rl2_triagem-lab(4d5ed1eb-8621-47c5-b68f-f60da4d7d72e) (40x, primeiro em 2026-12-14 20:00:46) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Últimas 0 linhas. Completo em `bruto/logs/app.log` (0 bytes).

````
````

### app, execução anterior (previous)

Últimas 0 linhas. Completo em `bruto/logs/app.previous.log` (0 bytes).

````
````

## Lacunas da coleta

- métricas de Pod/oomkill-6bfff64ccd-h6rl2: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
- métricas de Node/triagem-worker: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
