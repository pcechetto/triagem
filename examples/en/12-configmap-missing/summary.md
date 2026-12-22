# Evidence: pod triagem-lab/configmap-7d9f8c569f-gjdtf

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-21 22:22:43
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.8.0
- Target received: `triagem-lab/configmap-7d9f8c569f-gjdtf`, resolved as Pod triagem-lab/configmap-7d9f8c569f-gjdtf
  - Pod triagem-lab/configmap-7d9f8c569f-gjdtf exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-gjdtf, container app

Container app does not start: it references ConfigMap app-settings, not found in namespace triagem-lab.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/7/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Next steps (the commands only read):

- check whether ConfigMap app-settings exists in the namespace: `kubectl -n triagem-lab get configmap app-settings`
- if a deploy step creates it (Helm, Kustomize, External Secrets or another operator), check that step for this namespace; triagem does not read ConfigMaps or Secrets
- see whether the reference came with a new revision: `kubectl -n triagem-lab rollout history deployment/configmap`

## Key facts

- container app in waiting: CreateContainerConfigError
- 2026-12-21 22:18:28: condition Ready=False (ContainersNotReady)
- 2026-12-21 22:18:28: condition ContainersReady=False (ContainersNotReady)
- 2026-12-21 22:22:38: Pod/configmap-7d9f8c569f-gjdtf: Failed 20x; last message: Error: configmap "app-settings" not found

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-21 22:18:28
- Owner: Deployment/configmap (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/configmap-7d9f8c569f (revision 1, created at 2026-12-21 22:18:28, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-21 22:18:29 |  |
| Initialized | True |  | 2026-12-21 22:18:28 |  |
| Ready | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-21 22:18:28 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-21 22:18:28 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-21 22:18:14 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-21 22:18:14 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-21 22:18:14 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-21 22:18:26 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 160m | 4.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-25bcg | Running | 0/1 | 6 | Completed | 16 Mi |
| kube-system/kindnet-4kldw | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-gjdtf | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-976g2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-s8q74 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-21 22:18:14 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-21 22:18:16 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-21 22:18:26 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-21 22:18:28 | Pod/configmap-7d9f8c569f-gjdtf | pod created |
| 2026-12-21 22:18:28 | Pod/configmap-7d9f8c569f-gjdtf | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-gjdtf to triagem-worker2 |
| 2026-12-21 22:18:28 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-gjdtf |
| 2026-12-21 22:18:29 | Pod/configmap-7d9f8c569f-gjdtf | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-21 22:18:41 | Pod/configmap-7d9f8c569f-gjdtf | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 3.644s (12.622s including waiting). Image size: 1906887 bytes. |
| 2026-12-21 22:22:38 | Pod/configmap-7d9f8c569f-gjdtf | [Warning] Failed: Error: configmap "app-settings" not found (20x, first at 2026-12-21 22:18:41) |
| 2026-12-21 22:22:38 | Pod/configmap-7d9f8c569f-gjdtf | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (19x, first at 2026-12-21 22:18:42) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
