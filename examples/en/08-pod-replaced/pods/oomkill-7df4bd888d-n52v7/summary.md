# Evidence: pod triagem-lab/oomkill-7df4bd888d-n52v7

> Automated read-only collection: observed data, plus hypotheses from fixed rules that cite it.

- Collected at: 2026-12-18 15:12:56
- Timezone: America/Sao_Paulo (UTC-03:00)

## Hypotheses

From fixed rules, not a confirmed root cause: check the cited evidence before acting.

### MemoryLimitExceeded: Pod/oomkill-7df4bd888d-n52v7, container app

Container app was killed for using more memory than its limit (64Mi): the process likely needs more memory than that, or it leaks.

Evidence:

- `evidence.json` `/pod/containers/0/lastTermination/reason`: `OOMKilled`
- `evidence.json` `/pod/containers/0/lastTermination/exitCode`: `137`
- `evidence.json` `/pod/containers/0/limits/memory`: `64Mi`
- `evidence.json` `/pod/containers/0/restartCount`: `1`

Next steps (the commands only read):

- compare the current usage with the limit: `kubectl -n triagem-lab top pod oomkill-7df4bd888d-n52v7 --containers`
- see what the container did before it was killed: `kubectl -n triagem-lab logs oomkill-7df4bd888d-n52v7 -c app --previous`
- then raise the limit, or find what grows (usage history in your monitoring, heap or cache settings of the app)

## Key facts

- 2026-12-18 15:12:54: container app: last termination OOMKilled, exit 137; 1 restart(s)
- 2026-12-18 15:12:55: container app terminated: OOMKilled, exit 137
- 2026-12-18 15:12:56: condition Ready=False (ContainersNotReady)
- 2026-12-18 15:12:56: condition ContainersReady=False (ContainersNotReady)
- 2026-12-18 15:12:56: Pod/oomkill-7df4bd888d-n52v7: BackOff 1x; last message: Back-off restarting failed container app in pod oomkill-7df4bd888d-n52v7_triagem-lab(53164aa6-c438-4db4-8c57-61b8c0e07880)

## Pod

- Phase: Running
- Ready containers: 0/1
- Node: triagem-worker2
- QoS: Burstable
- Created at: 2026-12-18 15:12:49
- Owner: Deployment/oomkill (revision 1, replicas ready 0/1, updated 1) → ReplicaSet/oomkill-7df4bd888d (revision 1, created at 2026-12-18 15:08:42, replicas ready 0/1) → Pod

### Containers

| Container | State | Ready | Restarts | Last termination | Requests | Limits |
|---|---|---|---|---|---|---|
| app | terminated: OOMKilled, exit 137, end 2026-12-18 15:12:55 | false | 1 | OOMKilled, exit 137, end 2026-12-18 15:12:54 | cpu=50m, memory=32Mi | memory=64Mi |

### Container configuration

- **app**: image `python:3.12-alpine` (digest `sha256:3ed2b2d6f92e`)
  - no probes
  - env: `FAKE_PASSWORD` (literal, redacted)
  - logs: current log empty

### Pod conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| PodReadyToStartContainers | True |  | 2026-12-18 15:12:49 |  |
| Initialized | True |  | 2026-12-18 15:12:49 |  |
| Ready | False | ContainersNotReady | 2026-12-18 15:12:56 | containers with unready status: [app] |
| ContainersReady | False | ContainersNotReady | 2026-12-18 15:12:56 | containers with unready status: [app] |
| PodScheduled | True |  | 2026-12-18 15:12:49 |  |

## Pod's node: triagem-worker2

- Kubelet v1.37.0, runtime containerd://2.3.4, kernel 6.8.0-117-generic, Debian GNU/Linux 13 (trixie) (arm64)

### Node conditions

| Condition | Status | Reason | Since | Message |
|---|---|---|---|---|
| MemoryPressure | False | KubeletHasSufficientMemory | 2026-12-18 15:07:55 | kubelet has sufficient memory available |
| DiskPressure | False | KubeletHasNoDiskPressure | 2026-12-18 15:07:55 | kubelet has no disk pressure |
| PIDPressure | False | KubeletHasSufficientPID | 2026-12-18 15:07:55 | kubelet has sufficient PID available |
| Ready | True | KubeletReady | 2026-12-18 15:08:07 | kubelet is posting ready status |

### Allocation (sum of non-terminated pods against allocatable)

| Resource | Allocatable | Requests | % | Limits | % |
|---|---|---|---|---|---|
| cpu | 4 | 180m | 4.5% | 0 | 0.0% |
| memory | 5.8 Gi | 106 Mi | 1.8% | 160 Mi | 2.7% |
| ephemeral-storage | 39.1 Gi | 0 | 0.0% | 0 | 0.0% |
| pods | 110 | 5 | 4.5% | - | - |

### Node pods (by restarts)

Listed: pods in namespace triagem-lab, pods with restarts or not ready, and the 5 largest by memory request. Omitted: 0.

| Pod | Phase | Ready | Restarts | Last reason | Memory request |
|---|---|---|---|---|---|
| triagem-lab/liveness-7b94f5649c-n6qj4 | Running | 0/1 | 6 | Completed | 16 Mi |
| triagem-lab/crashloop-7c6cd645cc-hzr5p | Running | 0/1 | 5 | Error | 8 Mi |
| triagem-lab/oomkill-7df4bd888d-n52v7 | Running | 0/1 | 1 | OOMKilled | 32 Mi |
| kube-system/kindnet-k2b2k | Running | 1/1 | 0 | - | 50 Mi |
| kube-system/kube-proxy-dvs4j | Running | 1/1 | 0 | - | 0 |

## Timeline

| Time | Source | Fact |
|---|---|---|
| 2026-12-18 15:07:55 | Node/triagem-worker2 | [Normal] Starting: Starting kubelet. |
| 2026-12-18 15:07:57 | Node/triagem-worker2 | [Normal] Starting:  |
| 2026-12-18 15:08:07 | Node/triagem-worker2 | [Normal] NodeReady: Node triagem-worker2 status is now: NodeReady |
| 2026-12-18 15:08:42 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-r7pbd |
| 2026-12-18 15:12:49 | Pod/oomkill-7df4bd888d-n52v7 | pod created |
| 2026-12-18 15:12:49 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Scheduled: Successfully assigned triagem-lab/oomkill-7df4bd888d-n52v7 to triagem-worker2 |
| 2026-12-18 15:12:49 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Pulling: Pulling image "python:3.12-alpine" |
| 2026-12-18 15:12:49 | ReplicaSet/oomkill-7df4bd888d | [Normal] SuccessfulCreate: Created pod: oomkill-7df4bd888d-n52v7 |
| 2026-12-18 15:12:54 | container/app | previous run started |
| 2026-12-18 15:12:54 | container/app | previous run ended: OOMKilled, exit 137, end 2026-12-18 15:12:54 |
| 2026-12-18 15:12:54 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Pulled: Successfully pulled image "python:3.12-alpine" in 4.486s (4.486s including waiting). Image size: 18585591 bytes. |
| 2026-12-18 15:12:55 | container/app | ended: OOMKilled, exit 137, end 2026-12-18 15:12:55 |
| 2026-12-18 15:12:55 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Created: Container created (2x, first at 2026-12-18 15:12:54) |
| 2026-12-18 15:12:55 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Started: Container started (2x, first at 2026-12-18 15:12:54) |
| 2026-12-18 15:12:55 | Pod/oomkill-7df4bd888d-n52v7 | [Normal] Pulled: Container image "python:3.12-alpine" already present on machine and can be accessed by the pod |
| 2026-12-18 15:12:56 | Pod/oomkill-7df4bd888d-n52v7 | [Warning] BackOff: Back-off restarting failed container app in pod oomkill-7df4bd888d-n52v7_triagem-lab(53164aa6-c438-4db4-8c57-61b8c0e07880) |

## Logs

Lines carry the kubelet timestamp in UTC, unlike the timezone used in the rest of this summary.

### app, previous run (previous)

1 lines in total; below, the last 1 distinct ones (repeats condensed). Full log in `raw/logs/app.previous.log` (115 bytes).

````
unable to retrieve container logs for containerd://32f66fab7e0f9da78555428fc948c1c99042d813c5101481df61ef223197e5b4
````

## Collection gaps

- real CPU and memory usage unavailable (metrics-server missing or without data); only configured requests and limits

## Notes

- Timestamps in the JSON are in UTC.
- Kubernetes events expire (1h by default in kube-apiserver); the absence of an event does not prove the fact did not happen.
- Kubernetes keeps only the last termination of each container; earlier terminations show up only in restartCount.
- Environment variable values were redacted and known credentials were masked in the logs.
- Hypotheses come from fixed rules over the collected data; each one cites its evidence, and none is a confirmed root cause.
