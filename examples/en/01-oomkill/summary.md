# Evidence: pod triagem-lab/oomkill-7df4bd888d-dfj5s

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 13:55:49
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.9.1
- Target received: `triagem-lab/oomkill-7df4bd888d-dfj5s`, resolved as Pod triagem-lab/oomkill-7df4bd888d-dfj5s
  - Pod triagem-lab/oomkill-7df4bd888d-dfj5s exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-dfj5s, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-22T16:54:42Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-dfj5s --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-dfj5s -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 13:54:42: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 13:54:42: condition Ready=False (ContainersNotReady)
- 2026-12-22 13:54:42: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 13:55:48: Pod/oomkill-7df4bd888d-dfj5s: BackOff 5x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-dfj5s_triagem-lab(5756a909-402a-4901-b081-e2a67a1baf88)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 13:53:22
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-22 13:29:39, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-22 13:54:42 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 13:53:22 |  |
| Initialized | True |  | 2026-12-22 13:53:22 |  |
| Ready | False | ContainersNotReady | 2026-12-22 13:54:42 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 13:54:42 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 13:53:22 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 13:38:07 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 13:38:07 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 13:38:07 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 13:38:07 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 220m | 5.5% | 0 | 0.0% |
| memory | 5.8 Gi | 146 Mi | 2.5% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 7 | 6.4% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-5qrzt | Running | 0/1 | 13 | Completed | 16 Mi |
| triagem-lab/exitszero-6765dbb7cb-2lhqg | Running | 0/1 | 9 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-dfj5s | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-7m6d2 | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/readiness-855686655b-cgwpg | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/volume-585856555d-mkd9d | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 13:29:25 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-22 13:29:27 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 13:29:39 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-dxwc9 |
| 2026-12-22 13:37:50 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady (2x, first at 2026-12-22 13:32:20) |
| 2026-12-22 13:37:57 | Node/triagem-worker2 | [Normal] NodeNotReady: Node triagem-worker2 status is now: NodeNotReady |
| 2026-12-22 13:38:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady (3x, first at 2026-12-22 13:29:37) |
| 2026-12-22 13:50:11 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-qp42x |
| 2026-12-22 13:53:22 | Pod/oomkill-7df4bd888d-dfj5s | pod created |
| 2026-12-22 13:53:22 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-dfj5s to triagem-worker2 |
| 2026-12-22 13:53:22 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-dfj5s |
| 2026-12-22 13:54:42 | container/app | previous run started |
| 2026-12-22 13:54:42 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-22 13:54:42 |
| 2026-12-22 13:54:42 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (5x, first at 2026-12-22 13:53:22) |
| 2026-12-22 13:54:42 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Created: Container created (5x, first at 2026-12-22 13:53:22) |
| 2026-12-22 13:54:42 | Pod/oomkill-7df4bd888d-dfj5s | [Normal] Started: Container started (5x, first at 2026-12-22 13:53:22) |
| 2026-12-22 13:55:48 | Pod/oomkill-7df4bd888d-dfj5s | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-dfj5s_triagem-lab(5756a909-402a-4901-b081-e2a67a1baf88) (5x, first at 2026-12-22 13:53:24) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
