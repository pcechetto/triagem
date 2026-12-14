# Evidências: pod triagem-lab/imagepull-754b865557-rkwvw

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `triagem-lab/imagepull-754b865557-rkwvw`, resolvido como Pod triagem-lab/imagepull-754b865557-rkwvw
  - Pod triagem-lab/imagepull-754b865557-rkwvw existe

## Pod

- Fase: Pending
- Containers prontos: 0/1
- Nó: triagem-worker
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/imagepull (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/imagepull-754b865557 (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| web | waiting (ImagePullBackOff) | false | 0 | - | cpu=20m, memory=16Mi | memory=64Mi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:40 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [web] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:00:39 | containers with unready status: [web] |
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
| 2026-12-14 20:00:39 | Pod/imagepull-754b865557-rkwvw | pod criado |
| 2026-12-14 20:00:39 | Pod/imagepull-754b865557-rkwvw | [Normal] Scheduled: Successfully assigned triagem-lab/imagepull-754b865557-rkwvw to triagem-worker |
| 2026-12-14 20:00:39 | ReplicaSet/imagepull-754b865557 | [Normal] SuccessfulCreate: Created pod: imagepull-754b865557-rkwvw |
| 2026-12-14 20:03:52 | Pod/imagepull-754b865557-rkwvw | [Normal] Pulling: Pulling image "nginx:tag-inexistente-0000" (5x, primeiro em 2026-12-14 20:00:40) |
| 2026-12-14 20:03:53 | Pod/imagepull-754b865557-rkwvw | [Warning] Failed: Failed to pull image "nginx:tag-inexistente-0000": rpc error: code = NotFound desc = failed to pull and unpack image "docker.io/library/nginx:tag-inexistente-0000": failed to resolve reference "docker.io/library/nginx:tag-inexistente-0000": docker.io/library/nginx:tag-inexistente-0000: not found (5x, primeiro em 2026-12-14 20:00:50) |
| 2026-12-14 20:03:53 | Pod/imagepull-754b865557-rkwvw | [Warning] Failed: Error: ErrImagePull (5x, primeiro em 2026-12-14 20:00:50) |
| 2026-12-14 20:40:43 | Pod/imagepull-754b865557-rkwvw | [Normal] BackOff: Back-off pulling image "nginx:tag-inexistente-0000" (174x, primeiro em 2026-12-14 20:00:50) |
| 2026-12-14 20:40:58 | Pod/imagepull-754b865557-rkwvw | [Warning] Failed: Error: ImagePullBackOff (175x, primeiro em 2026-12-14 20:00:50) |

## Lacunas da coleta

- container web nunca iniciou (ImagePullBackOff); sem logs
- métricas de Pod/imagepull-754b865557-rkwvw: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
- métricas de Node/triagem-worker: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
