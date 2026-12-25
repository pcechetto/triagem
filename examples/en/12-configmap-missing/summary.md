# Evidence: pod triagem-lab/configmap-7d9f8c569f-nf28b

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:38:36
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/configmap-7d9f8c569f-nf28b`, resolved as Pod triagem-lab/configmap-7d9f8c569f-nf28b
  - Pod triagem-lab/configmap-7d9f8c569f-nf28b exists

## What was observed

- Phase: Pending, on node triagem-worker2
- Ready containers: 0/1 (`app` waiting (CreateContainerConfigError))
- Restarts: 0
- Last termination: none recorded
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: Failed 22x on Pod/configmap-7d9f8c569f-nf28b, last at 2026-12-25 09:38:31
- Log of `app`: never started (CreateContainerConfigError); no logs

### Key facts

- container app in waiting: CreateContainerConfigError: configmap "app-settings" not found
- 2026-12-25 09:33:50: condition Ready=False (ContainersNotReady)
- 2026-12-25 09:33:50: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:38:31: Pod/configmap-7d9f8c569f-nf28b: Failed 22x; last message: Error: configmap "app-settings" not found

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### ConfigMapOrSecretMissing: Pod/configmap-7d9f8c569f-nf28b, container app

Container app does not start: it references ConfigMap app-settings, not found in namespace triagem-lab.

Evidence:

- `evidence.json` `/pod/containers/0/state/reason`: `CreateContainerConfigError`
- `evidence.json` `/pod/containers/0/state/message`: `configmap "app-settings" not found`
- `evidence.json` `/events/6/message`: `Error: configmap "app-settings" not found`
- `evidence.json` `/pod/containers/0/env/1/source`: `configMap app-settings/db-host`

Next steps (the commands shown only read; any change is up to you):

- check whether ConfigMap app-settings exists in the namespace: `kubectl -n triagem-lab get configmap app-settings`
- if a deploy step creates it (Helm, Kustomize, External Secrets or another operator), check that step for this namespace; triagem does not read ConfigMaps or Secrets
- see whether the reference came with a new revision: `kubectl -n triagem-lab rollout history deployment/configmap`

## Pod

- Phase: Pending
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-25 09:33:50
- Owner: Deployment/configmap (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/configmap-7d9f8c569f (revision 1, created at 2026-12-25 09:33:50, replicas ready 0/1) → Pod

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
| PodReadyToStartContainers | True |  | 2026-12-25 09:33:50 |  |
| Initialized | True |  | 2026-12-25 09:33:50 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:33:50 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:33:50 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 09:33:50 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:46 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5s8m5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-xnldk | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-5mvgs | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/exitszero-6765dbb7cb-vpgw6 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-2mqbf | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-klwkl | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-nf28b | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:36 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-25 09:33:46 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/configmap-7d9f8c569f-nf28b | pod created |
| 2026-12-25 09:33:50 | Pod/configmap-7d9f8c569f-nf28b | [Normal] Scheduled: Successfully assigned triagem-lab/configmap-7d9f8c569f-nf28b to triagem-worker2 |
| 2026-12-25 09:33:50 | Pod/configmap-7d9f8c569f-nf28b | [Normal] Pulling: Pulling image "busybox:1.36" |
| 2026-12-25 09:33:50 | ReplicaSet/configmap-7d9f8c569f | [Normal] SuccessfulCreate: Created pod: configmap-7d9f8c569f-nf28b |
| 2026-12-25 09:34:00 | Pod/configmap-7d9f8c569f-nf28b | [Normal] Pulled: Successfully pulled image "busybox:1.36" in 1.056s (9.041s including waiting). Image size: 1906887 bytes. |
| 2026-12-25 09:38:31 | Pod/configmap-7d9f8c569f-nf28b | [Warning] Failed: Error: configmap "app-settings" not found (22x, first at 2026-12-25 09:34:00) |
| 2026-12-25 09:38:31 | Pod/configmap-7d9f8c569f-nf28b | [Normal] Pulled: Container image "busybox:1.36" already present on machine and can be accessed by the pod (21x, first at 2026-12-25 09:34:00) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
