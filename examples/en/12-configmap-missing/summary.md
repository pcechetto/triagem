# Evidence: pod triagem-lab/configmap-7d9f8c569f-zkd8k

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-23 23:11:13
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.12.0
- Target received: `triagem-lab/configmap-7d9f8c569f-zkd8k`, resolved as Pod triagem-lab/configmap-7d9f8c569f-zkd8k
  - Pod triagem-lab/configmap-7d9f8c569f-zkd8k exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-zkd8k, container app

Container app does not start: it references ConfigMap app-settings, not found in namespace triagem-lab.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/6/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Next steps (the commands only read):

- check whether ConfigMap app-settings exists in the namespace: `kubectl -n triagem-lab get configmap app-settings`
- if a deploy step creates it (Helm, Kustomize, External Secrets or another operator), check that step for this namespace; triagem does not read ConfigMaps or Secrets
- see whether the reference came with a new revision: `kubectl -n triagem-lab rollout history deployment/configmap`

## Key facts

- container app in waiting: CreateContainerConfigError
- 2026-12-23 23:08:09: condition Ready=False (ContainersNotReady)
- 2026-12-23 23:08:09: condition ContainersReady=False (ContainersNotReady)
- 2026-12-23 23:11:00: Pod/configmap-7d9f8c569f-zkd8k: Failed 14x; last message: Error: configmap "app-settings" not found

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-23 23:08:09
- Owner: Deployment/configmap (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/configmap-7d9f8c569f (revision 1, created at 2026-12-23 23:08:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CreateContainerConfigError) | false | 0 | - | cpu=10m, memory=16Mi | memory=32Mi |

### Container configuration

- **app**: image `busybox:1.36`
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted), `DB_HOST` (configMap app-settings/db-host)
  - logs: never started (CreateContainerConfigError); no logs

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-23 23:08:09 |  |
| Initialized | True |  | 2026-12-23 23:08:09 |  |
| Ready | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-23 23:08:09 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-23 23:08:09 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-23 23:07:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-23 23:07:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-23 23:07:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-23 23:08:03 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-g7jxt | Running | 1/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-qkzpm | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-7g7hf | Running | 0/1 | 4 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-8lfvf | Running | 1/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-mzthv | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-zkd8k | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-23 23:07:53 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-23 23:08:03 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-23 23:08:09 | Pod/configmap-7d9f8c569f-zkd8k | pod created |
| 2026-12-23 23:08:09 | Pod/configmap-7d9f8c569f-zkd8k | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-zkd8k to triagem-worker2 |
| 2026-12-23 23:08:09 | Pod/configmap-7d9f8c569f-zkd8k | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-23 23:08:09 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-zkd8k |
| 2026-12-23 23:08:17 | Pod/configmap-7d9f8c569f-zkd8k | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.925s (8.193s including waiting). Image size: 1906887 bytes. |
| 2026-12-23 23:11:00 | Pod/configmap-7d9f8c569f-zkd8k | [Warning] Failed: Error: configmap "app-settings" not found (14x, first at 2026-12-23 23:08:17) |
| 2026-12-23 23:11:00 | Pod/configmap-7d9f8c569f-zkd8k | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (13x, first at 2026-12-23 23:08:18) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
