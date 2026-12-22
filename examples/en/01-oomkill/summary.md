# Evidence: pod triagem-lab/oomkill-7df4bd888d-tkp9t

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-22 20:19:37
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.10.1
- Target received: `triagem-lab/oomkill-7df4bd888d-tkp9t`, resolved as Pod triagem-lab/oomkill-7df4bd888d-tkp9t
  - Pod triagem-lab/oomkill-7df4bd888d-tkp9t exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-tkp9t, container app

Container app was killed for using more memory than its limit (64Mi), 1 min ago: the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/lastTermination/finishedAt`: `2026-12-22T23:18:24Z`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-tkp9t --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-tkp9t -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-22 20:18:24: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-22 20:18:25: condition Ready=False (ContainersNotReady)
- 2026-12-22 20:18:25: condition ContainersReady=False (ContainersNotReady)
- 2026-12-22 20:19:33: Pod/oomkill-7df4bd888d-tkp9t: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-tkp9t_triagem-lab(7431a6d0-ba4f-43d7-b1ad-71d77fdda959)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-22 20:16:54
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-22 20:16:54, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-22 20:18:24 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-22 20:16:54 |  |
| Initialized | True |  | 2026-12-22 20:16:54 |  |
| Ready | False | ContainersNotReady | 2026-12-22 20:18:25 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-22 20:18:25 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-22 20:16:54 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-22 20:16:40 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-22 20:16:40 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-22 20:16:40 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-22 20:16:52 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 240m | 6.0% | 0 | 0.0% |
| memory | 5.8 Gi | 170 Mi | 2.9% | 384 Mi | 6.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 9 | 8.2% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, those of the network plugin, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/startup-ccfb9f6d9-f8wb9 | Running | 0/1 | 5 | Completed | 16 Mi |
| triagem-lab/oomkill-7df4bd888d-tkp9t | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-t2xxn | Running | 1/1 | 0 | - | 50 Mi |
| triagem-lab/imagepull-949f7965b-dg4rf | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/initwait-8699d6c4b4-dfhfb | Pending | 0/1 | 0 | PodInitializing | 16 Mi |
| triagem-lab/readiness-855686655b-kst2j | Running | 1/2 | 0 | - | 24 Mi |
| triagem-lab/sandbox-865b6874bf-6b7pn | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |
| triagem-lab/volume-585856555d-4mbzw | Pending | 0/1 | 0 | ContainerCreating | 8 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-22 20:16:42 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-22 20:16:52 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-22 20:16:54 | Pod/oomkill-7df4bd888d-tkp9t | pod created |
| 2026-12-22 20:16:54 | Pod/oomkill-7df4bd888d-tkp9t | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-tkp9t to triagem-worker2 |
| 2026-12-22 20:16:54 | Pod/oomkill-7df4bd888d-tkp9t | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-22 20:16:54 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-tkp9t |
| 2026-12-22 20:17:00 | Pod/oomkill-7df4bd888d-tkp9t | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 5.194s (5.194s including waiting). Image size: 18585591 bytes. |
| 2026-12-22 20:18:24 | container/app | previous run started |
| 2026-12-22 20:18:24 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-22 20:18:24 |
| 2026-12-22 20:18:24 | Pod/oomkill-7df4bd888d-tkp9t | [Normal] Created: Container created (5x, first at 2026-12-22 20:17:00) |
| 2026-12-22 20:18:24 | Pod/oomkill-7df4bd888d-tkp9t | [Normal] Started: Container started (5x, first at 2026-12-22 20:17:00) |
| 2026-12-22 20:18:24 | Pod/oomkill-7df4bd888d-tkp9t | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-22 20:17:00) |
| 2026-12-22 20:19:33 | Pod/oomkill-7df4bd888d-tkp9t | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-tkp9t_triagem-lab(7431a6d0-ba4f-43d7-b1ad-71d77fdda959) (6x, first at 2026-12-22 20:17:01) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
