# Evidence: pod triagem-lab/oomkill-7df4bd888d-wr74f

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-19 00:37:58
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-wr74f, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-wr74f --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-wr74f -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-19 00:37:56: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-19 00:37:56: container app terminated: OOMKilled, exit 137
- 2026-12-19 00:37:57: condition Ready=False (ContainersNotReady)
- 2026-12-19 00:37:57: condition ContainersReady=False (ContainersNotReady)
- 2026-12-19 00:37:57: Pod/oomkill-7df4bd888d-wr74f: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-wr74f_triagem-lab(b71c6014-72bb-4406-90a9-acf683931006)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-19 00:37:51
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-19 00:14:43, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-19 00:37:56 | false | 1 | OOMKilled, exit 137, end 2026-12-19 00:37:56 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-19 00:37:51 |  |
| Initialized | True |  | 2026-12-19 00:37:51 |  |
| Ready | False | ContainersNotReady | 2026-12-19 00:37:57 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-19 00:37:57 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-19 00:37:51 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-19 00:14:21 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-19 00:14:21 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-19 00:14:21 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-19 00:14:34 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 190m | 4.8% | 0 | 0.0% |
| memory | 5.8 Gi | 138 Mi | 2.3% | 288 Mi | 4.9% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 6 | 5.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 1.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-dnwbz | Running | 1/1 | 12 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-gstd5 | Running | 0/1 | 9 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-wr74f | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-xljkl | Running | 1/1 | 0 | - | 50 Mi |
| triagem/alertmanager-8445495cc-frr54 | Running | 1/1 | 0 | - | 32 Mi |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-19 00:14:24 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-19 00:14:34 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-19 00:14:43 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-5tqxp |
| 2026-12-19 00:37:51 | Pod/oomkill-7df4bd888d-wr74f | pod created |
| 2026-12-19 00:37:51 | Pod/oomkill-7df4bd888d-wr74f | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-wr74f to triagem-worker2 |
| 2026-12-19 00:37:51 | Pod/oomkill-7df4bd888d-wr74f | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-19 00:37:51 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-wr74f |
| 2026-12-19 00:37:55 | Pod/oomkill-7df4bd888d-wr74f | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.315s (4.315s including waiting). Image size: 18585591 bytes. |
| 2026-12-19 00:37:56 | container/app | previous run started |
| 2026-12-19 00:37:56 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-19 00:37:56 |
| 2026-12-19 00:37:56 | container/app | ended: OOMKilled, exit 137, end 2026-12-19 00:37:56 |
| 2026-12-19 00:37:56 | Pod/oomkill-7df4bd888d-wr74f | [Normal] Created: Container created (2x, first at 2026-12-19 00:37:55) |
| 2026-12-19 00:37:56 | Pod/oomkill-7df4bd888d-wr74f | [Normal] Started: Container started (2x, first at 2026-12-19 00:37:56) |
| 2026-12-19 00:37:56 | Pod/oomkill-7df4bd888d-wr74f | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-19 00:37:57 | Pod/oomkill-7df4bd888d-wr74f | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-wr74f_triagem-lab(b71c6014-72bb-4406-90a9-acf683931006) |

## Collection gaps

- previous log of container app unavailable: unable to retrieve container logs for containerd://dbe9db7c7be3aa8db1b3c105518b2f291b304c612d9b34b146e9a4b5df5f1c36
- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
