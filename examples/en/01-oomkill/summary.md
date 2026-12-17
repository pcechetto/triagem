# Evidence: pod triagem-lab/oomkill-7df4bd888d-7wngw

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-16 21:17:43
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.4.0
- Target received: `triagem-lab/oomkill-7df4bd888d-7wngw`, resolved as Pod triagem-lab/oomkill-7df4bd888d-7wngw
  - Pod triagem-lab/oomkill-7df4bd888d-7wngw exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-7wngw, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `5`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-7wngw --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-7wngw -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-16 21:16:16: container app: last termination OOMKilled, exit 137; 5 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-16 21:16:16: condition Ready=False (ContainersNotReady)
- 2026-12-16 21:16:16: condition ContainersReady=False (ContainersNotReady)
- 2026-12-16 21:17:39: Pod/oomkill-7df4bd888d-7wngw: BackOff 7x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-7wngw_triagem-lab(0f9fcfd4-16df-4c02-a892-a1c4599b70f4)
- 2026-12-16 21:12:50: Pod/oomkill-7df4bd888d-7wngw: FailedScheduling 1x; last message: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling.

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-16 21:12:50
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-16 21:12:50, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 5 | OOMKilled, exit 137, end 2026-12-16 21:16:16 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:cacea6413405`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-16 21:12:58 |  |
| Initialized | True |  | 2026-12-16 21:12:57 |  |
| Ready | False | ContainersNotReady | 2026-12-16 21:16:16 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-16 21:16:16 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-16 21:12:57 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-16 21:12:46 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-16 21:12:46 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-16 21:12:46 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-16 21:12:57 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 320 Mi | 5.4% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-t2xnb | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-c6jt6 | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-7wngw | Running | 0/1 | 5 | OOMKilled | 32 Mi |
| kube-system/kindnet-t5jjz | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-nr9pn | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-hpl48 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-16 21:12:45 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-16 21:12:47 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-16 21:12:50 | Pod/oomkill-7df4bd888d-7wngw | pod created |
| 2026-12-16 21:12:50 | Pod/oomkill-7df4bd888d-7wngw | [Warning] FailedScheduling: 0/3 nodes are available: 3 node(s) had untolerated taint(s). preemption: 0/3 nodes are available: 3 Preemption is not helpful for scheduling. |
| 2026-12-16 21:12:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-7wngw |
| 2026-12-16 21:12:57 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-7wngw to triagem-worker |
| 2026-12-16 21:12:57 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-16 21:12:58 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-16 21:13:11 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.427s (13.673s including waiting). Image size: 18585591 bytes. |
| 2026-12-16 21:16:15 | container/app | previous run started |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Created: Container created (6x, first at 2026-12-16 21:13:11) |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Started: Container started (6x, first at 2026-12-16 21:13:11) |
| 2026-12-16 21:16:15 | Pod/oomkill-7df4bd888d-7wngw | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-16 21:13:12) |
| 2026-12-16 21:16:16 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-16 21:16:16 |
| 2026-12-16 21:17:39 | Pod/oomkill-7df4bd888d-7wngw | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-7wngw_triagem-lab(0f9fcfd4-16df-4c02-a892-a1c4599b70f4) (7x, first at 2026-12-16 21:13:13) |

## Collection gaps

- real CPU and memory usage unavailable (no permission on metrics.k8s.io); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
