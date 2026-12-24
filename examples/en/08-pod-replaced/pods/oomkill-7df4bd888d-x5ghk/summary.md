# Evidence: pod triagem-lab/oomkill-7df4bd888d-x5ghk

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 18:20:33
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` terminated: OOMKilled, exit 137, end 2026-12-24 18:20:31)
- Restarts: 1
- Last termination: `app` OOMKilled, exit 137, end 2026-12-24 18:20:30
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 1x on Pod/oomkill-7df4bd888d-x5ghk, last at 2026-12-24 18:20:32
- Log of `app`: empty
- Log of the previous run of `app`: could not be read

### Key facts

- 2026-12-24 18:20:30: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-24 18:20:31: container app terminated: OOMKilled, exit 137
- 2026-12-24 18:20:32: condition Ready=False (ContainersNotReady)
- 2026-12-24 18:20:32: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 18:20:32: Pod/oomkill-7df4bd888d-x5ghk: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-x5ghk_triagem-lab(1e0aabd6-ede1-4376-ab58-5e46c49bda19)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-x5ghk, container app

Container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T21:20:30Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-x5ghk --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-x5ghk -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 18:20:30
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-24 18:16:09, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-24 18:20:31 | false | 1 | OOMKilled, exit 137, end 2026-12-24 18:20:30 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 18:20:30 |  |
| Initialized | True |  | 2026-12-24 18:20:30 |  |
| Ready | False | ContainersNotReady | 2026-12-24 18:20:32 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 18:20:32 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 18:20:30 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 18:15:51 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 18:15:51 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 18:15:51 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 18:16:05 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 210m | 5.3% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 256 Mi | 4.3% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-x5ghk | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-svcnr | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-jqfht | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-gvgcn | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-96sl7 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-l9b5q | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 18:15:55 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 18:16:05 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 18:16:09 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gf2tf |
| 2026-12-24 18:20:30 | Pod/oomkill-7df4bd888d-x5ghk | pod created |
| 2026-12-24 18:20:30 | container/app | previous run started |
| 2026-12-24 18:20:30 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-24 18:20:30 |
| 2026-12-24 18:20:30 | Pod/oomkill-7df4bd888d-x5ghk | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-x5ghk to triagem-worker2 |
| 2026-12-24 18:20:30 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-x5ghk |
| 2026-12-24 18:20:31 | container/app | ended: OOMKilled, exit 137, end 2026-12-24 18:20:31 |
| 2026-12-24 18:20:31 | Pod/oomkill-7df4bd888d-x5ghk | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (2x, first at 2026-12-24 18:20:30) |
| 2026-12-24 18:20:31 | Pod/oomkill-7df4bd888d-x5ghk | [Normal] Created: Container created (2x, first at 2026-12-24 18:20:30) |
| 2026-12-24 18:20:31 | Pod/oomkill-7df4bd888d-x5ghk | [Normal] Started: Container started (2x, first at 2026-12-24 18:20:30) |
| 2026-12-24 18:20:32 | Pod/oomkill-7df4bd888d-x5ghk | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-x5ghk_triagem-lab(1e0aabd6-ede1-4376-ab58-5e46c49bda19) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- previous log of container app unavailable: unable to retrieve container logs for containerd://66e8721c943d6a7dd28e81ede8bd36b523b39a0484248cd45c2d42a4760c5fa9

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
