# Evidence: pod triagem-lab/configmap-7d9f8c569f-sq459

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:57:42
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/configmap-7d9f8c569f-sq459`, resolved as Pod triagem-lab/configmap-7d9f8c569f-sq459
  - Pod triagem-lab/configmap-7d9f8c569f-sq459 exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-sq459, container app

Container app does not start: it references ConfigMap app-settings, not found in namespace triagem-lab.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/9/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Next steps (the commands only read):

- check whether ConfigMap app-settings exists in the namespace: `kubectl -n triagem-lab get configmap app-settings`
- if a deploy step creates it (Helm, Kustomize, External Secrets or another operator), check that step for this namespace; triagem does not read ConfigMaps or Secrets
- see whether the reference came with a new revision: `kubectl -n triagem-lab rollout history deployment/configmap`

## Key facts

- container app in waiting: CreateContainerConfigError
- 2026-12-22 00:18:52: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:18:52: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:54:35: Pod/configmap-7d9f8c569f-sq459: Failed 151x; last message: Error: configmap "app-settings" not found

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/configmap (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/configmap-7d9f8c569f (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:18:52 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:54:31 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:54:31 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:54:31 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:54:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 202 Mi | 3.4% | 800 Mi | 13.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-77lsj | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-cqnct | Running | 0/1 | 12 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-wksrj | Running | 0/1 | 12 | Completed | 16 Mi |
| kube-system/kindnet-2hhn6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-7djhz | Running | 1/1 | 0 | - | 32 Mi |
| triagem/triagem-7bcb4c4c96-7h2hg | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/configmap-7d9f8c569f-sq459 | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:41 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/configmap-7d9f8c569f-sq459 | pod created |
| 2026-12-22 00:18:52 | Pod/configmap-7d9f8c569f-sq459 | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-sq459 to triagem-worker |
| 2026-12-22 00:18:52 | Pod/configmap-7d9f8c569f-sq459 | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-22 00:18:52 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-sq459 |
| 2026-12-22 00:19:23 | Pod/configmap-7d9f8c569f-sq459 | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.372s (31.021s including waiting). Image size: 1906887 bytes. |
| 2026-12-22 00:53:18 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:02) |
| 2026-12-22 00:54:21 | Pod/configmap-7d9f8c569f-sq459 | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (149x, first at 2026-12-22 00:19:24) |
| 2026-12-22 00:54:21 | Node/triagem-worker | [Normal] NodeNotReady: Node triagem-worker status is now: NodeNotReady (2x, first at 2026-12-22 00:42:36) |
| 2026-12-22 00:54:31 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady (3x, first at 2026-12-22 00:18:51) |
| 2026-12-22 00:54:35 | Pod/configmap-7d9f8c569f-sq459 | [Warning] Failed: Error: configmap "app-settings" not found (151x, first at 2026-12-22 00:19:23) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
