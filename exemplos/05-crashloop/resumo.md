# Evidências: pod triagem-lab/crashloop-79d86df4bc-8fk9z

> Coleta automática somente leitura. Contém apenas dados observados, sem diagnóstico.

- Coletado em: 2026-12-14 20:41:48
- Fuso dos horários: America/Sao_Paulo (UTC-03:00)
- Contexto: `triagem-sa@kind-triagem`
- Versão do cluster: v1.37.0
- Versão do triagem: e37c370-dirty
- Alvo recebido: `crashloop-79d86df4bc-8fk9z`, resolvido como Pod triagem-lab/crashloop-79d86df4bc-8fk9z
  - namespace triagem-lab encontrado buscando "crashloop-79d86df4bc-8fk9z" em todos os namespaces
  - Pod triagem-lab/crashloop-79d86df4bc-8fk9z existe

## Pod

- Fase: Running
- Containers prontos: 0/1
- Nó: triagem-worker2
- QoS: Burstable
- Criado em: 2026-12-14 20:00:39
- Owner: Deployment/crashloop (réplicas prontas 0/1, atualizadas 1) → ReplicaSet/crashloop-79d86df4bc (réplicas prontas 0/1) → Pod

### Containers

| Container | Estado | Ready | Restarts | Último término | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 12 | Error, exit 1, fim 2026-12-14 20:37:03 | cpu=10m, memory=8Mi | memory=32Mi |

### Condições do pod

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-14 20:00:39 |  |
| Initialized | True |  | 2026-12-14 20:00:39 |  |
| Ready | False | ContainersNotReady | 2026-12-14 20:37:03 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-14 20:37:03 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-14 20:00:39 |  |

## Nó do pod: triagem-worker2

### Condições do nó

| Condição | Status | Reason | Desde | Mensagem |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-14 20:00:23 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-14 20:00:23 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-14 20:00:23 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-14 20:00:36 | kubelet is posting ready status |

### Alocação (soma dos pods não terminados contra allocatable)

| Recurso | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 130m | 3.3% | 0 | 0.0% |
| memory | 6053288Ki | 74Mi | 1.3% | 96Mi | 1.6% |
| ephemeral-storage | 41954803712 | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 4 | 3.6% | - | - |

### Pods do nó (por restarts)

| Pod | Fase | Prontos | Restarts | Reason recente |
|---|---|---|---|---|
| triagem-lab/liveness-7f5857cbdf-6qttw | Running | 0/1 | 19 | Completed |
| triagem-lab/crashloop-79d86df4bc-8fk9z | Running | 0/1 | 12 | Error |
| kube-system/kindnet-l98ff | Running | 1/1 | 0 | - |
| kube-system/kube-proxy-dw49p | Running | 1/1 | 0 | - |

## Linha do tempo

Eventos do Kubernetes expiram (padrão de 1h no kube-apiserver); a ausência de um evento antigo não prova que ele não ocorreu.

| Horário | Origem | Fato |
|---|---|---|
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeHasSufficientMemory: Node triagem-worker2 status is now: NodeHasSufficientMemory (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeHasNoDiskPressure: Node triagem-worker2 status is now: NodeHasNoDiskPressure (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeHasSufficientPID: Node triagem-worker2 status is now: NodeHasSufficientPID (3x, primeiro em 2026-12-14 20:00:23) |
| 2026-12-14 20:00:23 | Node/triagem-worker2 | [Normal] NodeAllocatableEnforced: Updated Node Allocatable limit across pods |
| 2026-12-14 20:00:26 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-14 20:00:27 | Node/triagem-worker2 | [Normal] RegisteredNode: Node triagem-worker2 event: Registered Node triagem-worker2 in Controller |
| 2026-12-14 20:00:36 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-14 20:00:39 | Pod/crashloop-79d86df4bc-8fk9z | pod criado |
| 2026-12-14 20:00:39 | Pod/crashloop-79d86df4bc-8fk9z | [Normal] Scheduled: Successfully assigned triagem-lab/crashloop-79d86df4bc-8fk9z to triagem-worker2 |
| 2026-12-14 20:00:39 | Pod/crashloop-79d86df4bc-8fk9z | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-14 20:00:39 | ReplicaSet/crashloop-79d86df4bc | [Normal] SuccessfulCreate: Created pod: crashloop-79d86df4bc-8fk9z |
| 2026-12-14 20:00:48 | Pod/crashloop-79d86df4bc-8fk9z | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.733s (8.336s including waiting). Image size: 1906887 bytes. |
| 2026-12-14 20:16:41 | Pod/crashloop-79d86df4bc-8fk9z | [Normal] Created: Container created (9x, primeiro em 2026-12-14 20:00:48) |
| 2026-12-14 20:16:41 | Pod/crashloop-79d86df4bc-8fk9z | [Normal] Started: Container started (9x, primeiro em 2026-12-14 20:00:48) |
| 2026-12-14 20:37:03 | container/app | execução anterior iniciou |
| 2026-12-14 20:37:03 | container/app | execução anterior terminou: Error, exit 1, fim 2026-12-14 20:37:03 |
| 2026-12-14 20:37:03 | Pod/crashloop-79d86df4bc-8fk9z | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (12x, primeiro em 2026-12-14 20:00:48) |
| 2026-12-14 20:41:17 | Pod/crashloop-79d86df4bc-8fk9z | [Warning] BackOff: Back-off restarting failed container app in pod crashloop-79d86df4bc-8fk9z_triagem-lab(38d29dda-50c3-4f51-8ad7-badd601b3185) (40x, primeiro em 2026-12-14 20:00:49) |

## Logs

As linhas trazem o horário do kubelet em UTC, diferente do fuso usado no resto deste resumo.

### app, execução atual

Últimas 2 linhas. Completo em `bruto/logs/app.log` (114 bytes).

````
2026-12-14T23:37:03.660764618Z iniciando aplicação
2026-12-14T23:37:03.660764535Z erro: variavel DB_URL ausente
````

### app, execução anterior (previous)

Últimas 2 linhas. Completo em `bruto/logs/app.previous.log` (114 bytes).

````
2026-12-14T23:37:03.660764618Z iniciando aplicação
2026-12-14T23:37:03.660764535Z erro: variavel DB_URL ausente
````

## Lacunas da coleta

- métricas de Pod/crashloop-79d86df4bc-8fk9z: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
- métricas de Node/triagem-worker2: sem permissão em metrics.k8s.io (deploy/rbac-metricas.yaml não aplicado)
