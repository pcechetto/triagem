# Evidence: pod triagem-lab/oomkill-7df4bd888d-h96kf

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 00:56:45
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.0
- Target received: `triagem-lab/oomkill-7df4bd888d-h96kf`, resolved as Pod triagem-lab/oomkill-7df4bd888d-h96kf
  - Pod triagem-lab/oomkill-7df4bd888d-h96kf exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-h96kf, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `11`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-h96kf --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-h96kf -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 00:53:01: container app: last termination OOMKilled, exit 137; 11 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 00:53:02: condition Ready=False (ContainersNotReady)
- 2026-12-22 00:53:02: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 00:53:02: Pod/oomkill-7df4bd888d-h96kf: BackOff 31x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-h96kf_triagem-lab(9156098d-4a35-477b-bdd6-73bd38167964)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 00:18:52
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-22 00:18:52, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 11 | OOMKilled, exit 137, end 2026-12-22 00:53:01 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 00:18:52 |  |
| Initialized | True |  | 2026-12-22 00:18:52 |  |
| Ready | False | ContainersNotReady | 2026-12-22 00:53:02 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 00:53:02 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 00:18:52 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 00:51:41 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 00:51:41 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 00:51:41 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 00:51:41 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 230m | 5.8% | 0 | 0.0% |
| memory | 5.8 Gi | 162 Mi | 2.7% | 352 Mi | 6.0% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 8 | 7.3% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-8bkhv | Running | 0/1 | 17 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-h96kf | Running | 0/1 | 11 | OOMKilled | 32 Mi |
| kube-system/kindnet-44k7n | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-v8bpv | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-pcvzp | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-gqh84 | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-8nc5r | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 00:18:40 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | pod created |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-h96kf to triagem-worker2 |
| 2026-12-22 00:18:52 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 00:18:52 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-h96kf |
| 2026-12-22 00:21:05 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 2m13.331s (2m13.331s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 00:37:24 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Created: Container created (9x, first at 2026-12-22 00:21:05) |
| 2026-12-22 00:37:24 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Started: Container started (9x, first at 2026-12-22 00:21:05) |
| 2026-12-22 00:50:01 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 00:51:13 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (5x, first at 2026-12-22 00:20:02) |
| 2026-12-22 00:51:41 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (6x, first at 2026-12-22 00:18:50) |
| 2026-12-22 00:53:01 | container/app | previous run started |
| 2026-12-22 00:53:01 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-22 00:53:01 |
| 2026-12-22 00:53:01 | Pod/oomkill-7df4bd888d-h96kf | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (11x, first at 2026-12-22 00:21:06) |
| 2026-12-22 00:53:02 | Pod/oomkill-7df4bd888d-h96kf | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-h96kf_triagem-lab(9156098d-4a35-477b-bdd6-73bd38167964) (31x, first at 2026-12-22 00:21:07) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
