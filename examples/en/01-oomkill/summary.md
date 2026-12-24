# Evidence: pod triagem-lab/oomkill-7df4bd888d-txkvq

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 16:29:11
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.13.1
- Target received: `triagem-lab/oomkill-7df4bd888d-txkvq`, resolved as Pod triagem-lab/oomkill-7df4bd888d-txkvq
  - Pod triagem-lab/oomkill-7df4bd888d-txkvq exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-txkvq, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T19:27:57Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-txkvq --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-txkvq -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-24 16:27:57: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-24 16:27:57: condition Ready=False (ContainersNotReady)
- 2026-12-24 16:27:57: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 16:29:09: Pod/oomkill-7df4bd888d-txkvq: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-txkvq_triagem-lab(3f37e929-3012-4df2-90d8-c69ba0f6ca3e)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 16:26:36
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-24 16:26:36, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-24 16:27:57 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 16:26:36 |  |
| Initialized | True |  | 2026-12-24 16:26:36 |  |
| Ready | False | ContainersNotReady | 2026-12-24 16:27:57 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 16:27:57 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 16:26:36 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 16:26:19 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 16:26:19 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 16:26:19 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 16:26:31 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/noprogram-595fddb85c-477bg | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-txkvq | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-l5mt8 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-p9lnk | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-7hksq | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-7zzw7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-cph4f | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-dc9nz | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-wf577 | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 16:26:19 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-24 16:26:21 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 16:26:31 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 16:26:36 | Pod/oomkill-7df4bd888d-txkvq | pod created |
| 2026-12-24 16:26:36 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-txkvq to triagem-worker2 |
| 2026-12-24 16:26:36 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 16:26:36 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-txkvq |
| 2026-12-24 16:26:41 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.791s (4.791s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 16:27:57 | container/app | previous run started |
| 2026-12-24 16:27:57 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-24 16:27:57 |
| 2026-12-24 16:27:57 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Created: Container created (5x, first at 2026-12-24 16:26:41) |
| 2026-12-24 16:27:57 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Started: Container started (5x, first at 2026-12-24 16:26:41) |
| 2026-12-24 16:27:57 | Pod/oomkill-7df4bd888d-txkvq | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-24 16:26:41) |
| 2026-12-24 16:29:09 | Pod/oomkill-7df4bd888d-txkvq | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-txkvq_triagem-lab(3f37e929-3012-4df2-90d8-c69ba0f6ca3e) (6x, first at 2026-12-24 16:26:42) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
