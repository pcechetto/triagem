# Evidence: pod triagem-lab/oomkill-7df4bd888d-gqgkl

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-24 19:58:26
- Timezone: America/Sao_Paulo (UTC-03:00)

## What was observed

- Phase: Running, on node triagem-worker2
- Ready containers: 0/1 (`app` terminated: OOMKilled, exit 137, end 2026-12-24 19:58:25)
- Restarts: 1
- Last termination: `app` OOMKilled, exit 137, end 2026-12-24 19:58:24
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 1x on Pod/oomkill-7df4bd888d-gqgkl, last at 2026-12-24 19:58:26
- Log of `app`: empty
- Log of the previous run of `app`: could not be read

### Key facts

- 2026-12-24 19:58:24: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-24 19:58:25: container app terminated: OOMKilled, exit 137
- 2026-12-24 19:58:26: condition Ready=False (ContainersNotReady)
- 2026-12-24 19:58:26: condition ContainersReady=False (ContainersNotReady)
- 2026-12-24 19:58:26: Pod/oomkill-7df4bd888d-gqgkl: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-gqgkl_triagem-lab(e1cbacab-5150-4bd2-8ee1-6248e2d0a695)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-gqgkl, container app

Container app was killed for using more memory than its limit (64Mi), <1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-24T22:58:24Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-gqgkl --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-gqgkl -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-24 19:58:19
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-24 19:53:08, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-24 19:58:25 | false | 1 | OOMKilled, exit 137, end 2026-12-24 19:58:24 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-24 19:58:20 |  |
| Initialized | True |  | 2026-12-24 19:58:19 |  |
| Ready | False | ContainersNotReady | 2026-12-24 19:58:26 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-24 19:58:26 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-24 19:58:19 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-24 19:52:42 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-24 19:52:42 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-24 19:52:42 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-24 19:52:54 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 416 Mi | 7.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-zdx2s | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/startup-ccfb9f6d9-9qjk5 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-gqgkl | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-tgwx6 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/configmap-7d9f8c569f-c74fk | Pending | 0/1 | 0 | CreateContainerConfigError | 16 Mi |
| triagem-lab/imagepull-949f7965b-9gjsr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-st6xv | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-t74kl | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-24 19:52:44 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-24 19:52:54 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-24 19:53:08 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-6gpbp |
| 2026-12-24 19:58:19 | Pod/oomkill-7df4bd888d-gqgkl | pod created |
| 2026-12-24 19:58:19 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-gqgkl to triagem-worker2 |
| 2026-12-24 19:58:19 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-gqgkl |
| 2026-12-24 19:58:20 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-24 19:58:24 | container/app | previous run started |
| 2026-12-24 19:58:24 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-24 19:58:24 |
| 2026-12-24 19:58:24 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.281s (4.281s including waiting). Image size: 18585591 bytes. |
| 2026-12-24 19:58:25 | container/app | ended: OOMKilled, exit 137, end 2026-12-24 19:58:25 |
| 2026-12-24 19:58:25 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Created: Container created (2x, first at 2026-12-24 19:58:24) |
| 2026-12-24 19:58:25 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Started: Container started (2x, first at 2026-12-24 19:58:24) |
| 2026-12-24 19:58:25 | Pod/oomkill-7df4bd888d-gqgkl | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-24 19:58:26 | Pod/oomkill-7df4bd888d-gqgkl | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-gqgkl_triagem-lab(e1cbacab-5150-4bd2-8ee1-6248e2d0a695) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits
- previous log of container app unavailable: unable to retrieve container logs for containerd://e2ca5a8141b0a40d5875357c80d9b81d3c3c737bc54086f8268cc7dd6fd03739

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
