# Evidence: pod triagem-lab/oomkill-7df4bd888d-tqkwm

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 11:27:35
- Timezone: America/Sao_Paulo (UTC-03:00)
- Context: `triagem-sa@kind-triagem`
- Cluster version: v1.37.0
- triagem version: v0.5.1
- Target received: `triagem-lab/oomkill-7df4bd888d-tqkwm`, resolved as Pod triagem-lab/oomkill-7df4bd888d-tqkwm
  - Pod triagem-lab/oomkill-7df4bd888d-tqkwm exists

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-tqkwm, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `4`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-tqkwm --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-tqkwm -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-18 11:26:22: container app: last termination OOMKilled, exit 137; 4 restart(s)
- container app in waiting: CrashLoopBackOff
- 2026-12-18 11:26:22: condition Ready=False (ContainersNotReady)
- 2026-12-18 11:26:22: condition ContainersReady=False (ContainersNotReady)
- 2026-12-18 11:27:33: Pod/oomkill-7df4bd888d-tqkwm: BackOff 6x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-tqkwm_triagem-lab(3682caa7-d32e-4086-88da-439e455b6243)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker
- QoS: Burstable
- Created at: 2026-12-18 11:24:49
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-18 11:24:49, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | waiting (CrashLoopBackOff) | false | 4 | OOMKilled, exit 137, end 2026-12-18 11:26:22 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty; previous log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 11:24:50 |  |
| Initialized | True |  | 2026-12-18 11:24:49 |  |
| Ready | False | ContainersNotReady | 2026-12-18 11:26:22 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 11:26:22 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 11:24:49 |  |

## Pod's node: triagem-worker

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 11:24:33 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 11:24:33 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 11:24:33 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 11:24:45 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 200m | 5.0% | 0 | 0.0% |
| memory | 5.8 Gi | 122 Mi | 2.1% | 224 Mi | 3.8% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/oomkill-7df4bd888d-tqkwm | Running | 0/1 | 4 | OOMKilled | 32 Mi |
| kube-system/kindnet-wwjlr | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-9zgvk | Running | 1/1 | 0 | - | 0 |
| triagem-lab/imagepull-949f7965b-df8z6 | Pending | 0/1 | 0 | ImagePullBackOff | 16 Mi |
| triagem-lab/readiness-855686655b-bgb2s | Running | 1/2 | 0 | - | 24 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 11:24:33 | Node/triagem-worker | [Normal] Starting: Starting kubelet. |
| 2026-12-18 11:24:35 | Node/triagem-worker | [Normal] Starting:  |
| 2026-12-18 11:24:45 | Node/triagem-worker | [Normal] NodeReady: Node triagem-worker status is now: NodeReady |
| 2026-12-18 11:24:49 | Pod/oomkill-7df4bd888d-tqkwm | pod created |
| 2026-12-18 11:24:49 | Pod/oomkill-7df4bd888d-tqkwm | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-tqkwm to triagem-worker |
| 2026-12-18 11:24:49 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-tqkwm |
| 2026-12-18 11:24:50 | Pod/oomkill-7df4bd888d-tqkwm | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-18 11:24:57 | Pod/oomkill-7df4bd888d-tqkwm | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 6.988s (6.988s including waiting). Image size: 18585591 bytes. |
| 2026-12-18 11:26:22 | container/app | previous run started |
| 2026-12-18 11:26:22 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-18 11:26:22 |
| 2026-12-18 11:26:22 | Pod/oomkill-7df4bd888d-tqkwm | [Normal] Created: Container created (5x, first at 2026-12-18 11:24:57) |
| 2026-12-18 11:26:22 | Pod/oomkill-7df4bd888d-tqkwm | [Normal] Started: Container started (5x, first at 2026-12-18 11:24:57) |
| 2026-12-18 11:26:22 | Pod/oomkill-7df4bd888d-tqkwm | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod (4x, first at 2026-12-18 11:24:58) |
| 2026-12-18 11:27:33 | Pod/oomkill-7df4bd888d-tqkwm | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-tqkwm_triagem-lab(3682caa7-d32e-4086-88da-439e455b6243) (6x, first at 2026-12-18 11:24:59) |

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
