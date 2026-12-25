# Evidence: pod triagem-lab/oomkill-7df4bd888d-z6c5b

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-25 09:36:44
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.15.1
- Target received: `triagem-lab/oomkill-7df4bd888d-z6c5b`, resolved as Pod triagem-lab/oomkill-7df4bd888d-z6c5b
  - Pod triagem-lab/oomkill-7df4bd888d-z6c5b exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 4
- Last termination: `app` OOMKilled, exit 137, end 2026-12-25 09:35:25
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/oomkill-7df4bd888d-z6c5b, last at 2026-12-25 09:36:42
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2026-12-25 09:35:25: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-25 09:35:25: condition Ready=False (ContainersNotReady)
- 2026-12-25 09:35:25: condition ContainersReady=False (ContainersNotReady)
- 2026-12-25 09:36:42: Pod/oomkill-7df4bd888d-z6c5b: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-z6c5b_triagem-lab(49fcbaf0-a74f-4b2c-b7ec-2f3de901cf14)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-z6c5b, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-25T12:35:25Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-z6c5b --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-z6c5b -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-25 09:33:50
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-25 09:33:50, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-25 09:35:25 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-25 09:33:50 |  |
| Initialized | True |  | 2026-12-25 09:33:50 |  |
| Ready | False | ContainersNotReady | 2026-12-25 09:35:25 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-25 09:35:25 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-25 09:33:50 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-25 09:33:34 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-25 09:33:34 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-25 09:33:34 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-25 09:33:45 | kubelet is posting ready status |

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
| triagem-lab/noprogram-595fddb85c-fkv8x | Running | 0/1 | 4 | StartError | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-z6c5b | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-rvvnn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-q2cqx | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-4g8l2 | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/migration-c965h | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-dx7k6 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-4xpcm | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-dwwwr | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-25 09:33:35 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-25 09:33:45 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-25 09:33:50 | Pod/oomkill-7df4bd888d-z6c5b | pod created |
| 2026-12-25 09:33:50 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-z6c5b to triagem-worker |
| 2026-12-25 09:33:50 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-25 09:33:50 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-z6c5b |
| 2026-12-25 09:33:55 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.766s (4.766s including waiting). Image size: 18585591 bytes. |
| 2026-12-25 09:35:24 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Created: Container created (5x, first at 2026-12-25 09:33:55) |
| 2026-12-25 09:35:24 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-25 09:33:55) |
| 2026-12-25 09:35:25 | container/app | previous run started |
| 2026-12-25 09:35:25 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-25 09:35:25 |
| 2026-12-25 09:35:25 | Pod/oomkill-7df4bd888d-z6c5b | [Normal] Started: Container started (5x, first at 2026-12-25 09:33:55) |
| 2026-12-25 09:36:42 | Pod/oomkill-7df4bd888d-z6c5b | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-z6c5b_triagem-lab(49fcbaf0-a74f-4b2c-b7ec-2f3de901cf14) (6x, first at 2026-12-25 09:33:56) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
