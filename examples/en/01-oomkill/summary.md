# Evidence: pod triagem-lab/oomkill-7df4bd888d-5tqxp

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-19 00:37:21
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.6.1
- Target received: `triagem-lab/oomkill-7df4bd888d-5tqxp`, resolved as Pod triagem-lab/oomkill-7df4bd888d-5tqxp
  - Pod triagem-lab/oomkill-7df4bd888d-5tqxp exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-5tqxp, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `9`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-5tqxp --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-5tqxp -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-19 00:35:57: container app: last termination OOMKilled, exit 137; 9 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-19 00:35:58: condition Ready=False (ContainersNotReady)
- 2026-12-19 00:35:58: condition ContainersReady=False (ContainersNotReady)
- 2026-12-19 00:37:05: Pod/oomkill-7df4bd888d-5tqxp: BackOff 21x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-5tqxp_triagem-lab(7696b68a-33d4-43dd-8cb8-890c002834ca)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-19 00:14:43
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-19 00:14:43, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 9 | OOMKilled, exit 137, end 2026-12-19 00:35:57 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-19 00:14:43 |  |
| Initialized | True |  | 2026-12-19 00:14:43 |  |
| Ready | False | ContainersNotReady | 2026-12-19 00:35:58 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-19 00:35:58 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-19 00:14:43 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-19 00:14:21 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-19 00:14:21 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-19 00:14:21 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-19 00:14:33 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 250m | 6.3% | 0 | 0.0% |
| memory | 5.8 Gi | 186 Mi | 3.1% | 736 Mi | 12.5% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-5tqxp | Running | 0/1 | 9 | OOMKilled | 32 Mi |
| kube-system/kindnet-xpzdp | Running | 1/1 | 0 | - | 50 Mi |
| triagem/triagem-54d4c77997-xcgwz | Running | 1/1 | 0 | - | 64 Mi |
| triagem-lab/imagepull-949f7965b-vdpk8 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-5qbv5 | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-19 00:14:21 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-19 00:14:23 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-19 00:14:33 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-19 00:14:43 | Pod/oomkill-7df4bd888d-5tqxp | pod created |
| 2026-12-19 00:14:43 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-5tqxp to triagem-worker |
| 2026-12-19 00:14:43 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-19 00:14:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-5tqxp |
| 2026-12-19 00:14:48 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.614s (4.614s including waiting). Image size: 18585591 bytes. |
| 2026-12-19 00:30:55 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Created: Container created (9x, first at 2026-12-19 00:14:48) |
| 2026-12-19 00:30:55 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Started: Container started (9x, first at 2026-12-19 00:14:48) |
| 2026-12-19 00:35:57 | container/app | previous run started |
| 2026-12-19 00:35:57 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-19 00:35:57 |
| 2026-12-19 00:35:57 | Pod/oomkill-7df4bd888d-5tqxp | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (9x, first at 2026-12-19 00:14:49) |
| 2026-12-19 00:37:05 | Pod/oomkill-7df4bd888d-5tqxp | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-5tqxp_triagem-lab(7696b68a-33d4-43dd-8cb8-890c002834ca) (21x, first at 2026-12-19 00:14:50) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
