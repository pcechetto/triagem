# Evidence: pod triagem-lab/oomkill-7df4bd888d-hpk9s

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-26 15:37:06
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.16.0-4-g66af68f
- Target received: `triagem-lab/oomkill-7df4bd888d-hpk9s`, resolved as Pod triagem-lab/oomkill-7df4bd888d-hpk9s
  - Pod triagem-lab/oomkill-7df4bd888d-hpk9s exists

## What was observed

- Phase: Running, on node triagem-worker
- Ready containers: 0/1 (`app` waiting (CrashLoopBackOff))
- Restarts: 4
- Last termination: `app` OOMKilled, exit 137, end 2026-12-26 15:36:01
- Pod conditions in False: Ready (ContainersNotReady), ContainersReady (ContainersNotReady)
- Warning events: BackOff 6x on Pod/oomkill-7df4bd888d-hpk9s, last at 2026-12-26 15:37:02
- Log of `app`: empty
- Log of the previous run of `app`: empty

### Key facts

- 2026-12-26 15:36:01: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-26 15:36:01: condition Ready=False (ContainersNotReady)
- 2026-12-26 15:36:01: condition ContainersReady=False (ContainersNotReady)
- 2026-12-26 15:37:02: Pod/oomkill-7df4bd888d-hpk9s: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-hpk9s_triagem-lab(666d9fb9-1701-4d9c-bfa8-30bfb377b1eb)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-hpk9s, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-26T18:36:01Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands shown only read; any change is up to you):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-hpk9s --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-hpk9s -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-26 15:34:24
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-26 15:34:24, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-26 15:36:01 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-26 15:34:25 |  |
| Initialized | True |  | 2026-12-26 15:34:24 |  |
| Ready | False | ContainersNotReady | 2026-12-26 15:36:01 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-26 15:36:01 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-26 15:34:24 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-26 15:34:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-26 15:34:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-26 15:34:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-26 15:34:20 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 154 Mi | 2.6% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-qr62z | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-hpk9s | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-dbj6v | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-c8lhr | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/migration-g8hq9 | Failed | 0/1 | 0 | - | 8 Mi |
| triagem-lab/readiness-855686655b-w8sh8 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-9w8gp | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-99n2w | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-26 15:34:10 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-26 15:34:20 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-26 15:34:24 | Pod/oomkill-7df4bd888d-hpk9s | pod created |
| 2026-12-26 15:34:24 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-hpk9s to triagem-worker |
| 2026-12-26 15:34:24 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-hpk9s |
| 2026-12-26 15:34:25 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-26 15:34:31 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.865s (5.865s including waiting). Image size: 18585591 bytes. |
| 2026-12-26 15:36:01 | container/app | previous run started |
| 2026-12-26 15:36:01 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-26 15:36:01 |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Created: Container created (5x, first at 2026-12-26 15:34:31) |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Started: Container started (5x, first at 2026-12-26 15:34:31) |
| 2026-12-26 15:36:01 | Pod/oomkill-7df4bd888d-hpk9s | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-26 15:34:31) |
| 2026-12-26 15:37:02 | Pod/oomkill-7df4bd888d-hpk9s | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-hpk9s_triagem-lab(666d9fb9-1701-4d9c-bfa8-30bfb377b1eb) (6x, first at 2026-12-26 15:34:32) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
